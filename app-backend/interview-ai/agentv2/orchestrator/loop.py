from __future__ import annotations

"""Control loop for a single interview session."""

from dataclasses import dataclass, field, replace
from datetime import datetime, timezone
import logging
from typing import AsyncIterator, Callable
from uuid import uuid4

from agentv2.contracts import (
    ActionType,
    ActiveProblemDetails,
    AgentResponse,
    AgentResponseDelta,
    AgentResponseFinal,
    ApprovedAction,
    CriteriaEvaluationEntry,
    AuditInputs,
    AuditLogEntry,
    build_initial_interview_state,
    CandidateMessage,
    ChatTurn,
    InterviewState,
    ProblemLogEntry,
    ProblemLogGroup,
    ProblemStage,
    SpeakerRole,
    StructuredAgentOutput,
)
from agentv2.ports import (
    AuditLogStore,
    ChatHistoryStore,
    Clock,
    DecisionProposer,
    IntentClassifier,
    Interviewer,
    PolicyEngine,
    SessionStateStore,
    SystemClock,
)
from agentv2.contracts.context import RoomContext

logger = logging.getLogger(__name__)


@dataclass(slots=True)
class Orchestrator:
    """
    Decision pipeline for a single interview session turn.

    Role in AgentV2:
    - Loads or initializes interview state for (workspace_id, session_id).
    - Classifies intent from the candidate message.
    - Proposes the next action based on state + intent.
    - Applies policy rules to approve/adjust the action.
    - Produces the agent response and updates state + audit log.

    Structure:
    - Async pipeline that returns a single AgentResponse.
    - Ports are injected for storage, classification, policy, and response.
    - State is the single source of truth; audit logs are append-only.

    Orchestrator flow (single message):
        CandidateMessage
            -> chat_history_store.get_recent(...)
            -> intent_classifier.classify(...)
            -> proposer.propose(...)
            -> policy_engine.approve(...)
            -> interviewer.respond(...)
            -> state_store.save(...)
            -> audit_store.append(...)
            -> return AgentResponse

    *session_id* and *workspace_id* are the primary correlation IDs for the
    session. They are propagated into state and audit logs for scoping.
    *context* is the room-scoped context provided by the transport.
    *message* is the candidate message from the transport.
    *response* is the final agent response to be published back to the transport.

    Parameters:
    - *state_store*: SessionStateStore - loads and persists InterviewState by
      (workspace_id, session_id); the single source of truth for state.
    - *audit_store*: AuditLogStore - append-only log of each decision, intent,
      proposal, and response for later review and debugging.
    - *chat_history_store*: ChatHistoryStore - persistent recent dialogue store
      used for literal candidate/agent conversation context in prompt generation.
    - *intent_classifier*: IntentClassifier - converts the latest candidate
      message into an intent label that drives downstream decisions.
    - *proposer*: DecisionProposer - proposes the next action based on state,
      intent, and the new message; does not apply policy.
    - *policy_engine*: PolicyEngine - enforces business rules, approves or
      adjusts proposals, and prevents unsafe actions.
    - *interviewer*: Interviewer - renders the approved action into an
      AgentResponse (spoken text + log summary + optional stage update).
    - *clock*: Clock - time source for timestamps and elapsed time; injectable
      for deterministic tests.
    - *default_problem_id*: str - fallback problem ID when initializing a new
      InterviewState with no active problem.
    - *chat_history_limit*: int - number of recent turns fetched from
      chat-history storage for each interviewer generation call.

    Returns:
    - *AgentResponse* - the final agent response to be published back to the transport.
    """
    state_store: SessionStateStore
    audit_store: AuditLogStore
    chat_history_store: ChatHistoryStore
    intent_classifier: IntentClassifier
    proposer: DecisionProposer
    policy_engine: PolicyEngine
    interviewer: Interviewer
    clock: Clock = field(default_factory=SystemClock)
    default_problem_id: str = "problem1"
    chat_history_limit: int = 12

    async def handle_candidate_message(
        self,
        context: RoomContext,
        session_id: str,
        workspace_id: str,
        message: CandidateMessage,
    ) -> AgentResponse:
        """
        Process one candidate utterance.

        Thin wrapper over the unified core pipeline.
        """
        return await self._run_turn_core(
            context=context,
            session_id=session_id,
            workspace_id=workspace_id,
            candidate_message=message,
            default_opening_line=None,
        )

    async def handle_candidate_message_stream(
        self,
        *,
        context: RoomContext,
        session_id: str,
        workspace_id: str,
        message: CandidateMessage,
    ) -> AsyncIterator[AgentResponseDelta | AgentResponseFinal]:
        """
        Streaming variant of candidate-message handling.

        Emits interviewer deltas as they are generated, then one final response
        event after state/audit persistence succeeds.
        """
        async for event in self._run_turn_core_stream(
            context=context,
            session_id=session_id,
            workspace_id=workspace_id,
            candidate_message=message,
            default_opening_line=None,
        ):
            yield event

    async def handle_session_start(
        self,
        *,
        context: RoomContext,
        session_id: str,
        workspace_id: str,
        default_opening_line: str,
    ) -> AgentResponse:
        """
        Produce the initial session response.

        Thin wrapper over the unified core pipeline.
        """
        return await self._run_turn_core(
            context=context,
            session_id=session_id,
            workspace_id=workspace_id,
            candidate_message=None,
            default_opening_line=default_opening_line,
        )

    async def handle_session_start_stream(
        self,
        *,
        context: RoomContext,
        session_id: str,
        workspace_id: str,
        default_opening_line: str,
    ) -> AsyncIterator[AgentResponseDelta | AgentResponseFinal]:
        """
        Streaming variant of session-start handling.

        Emits interviewer deltas as they are generated, then one final response
        event after state/audit persistence succeeds.
        """
        async for event in self._run_turn_core_stream(
            context=context,
            session_id=session_id,
            workspace_id=workspace_id,
            candidate_message=None,
            default_opening_line=default_opening_line,
        ):
            yield event

    async def _run_turn_core(
        self,
        *,
        context: RoomContext,
        session_id: str,
        workspace_id: str,
        candidate_message: CandidateMessage | None,
        default_opening_line: str | None,
    ) -> AgentResponse:
        """
        Non-streaming wrapper over streaming core.
        """
        final_response: AgentResponse | None = None
        async for event in self._run_turn_core_stream(
            context=context,
            session_id=session_id,
            workspace_id=workspace_id,
            candidate_message=candidate_message,
            default_opening_line=default_opening_line,
        ):
            if isinstance(event, AgentResponseFinal):
                final_response = event.response
        if final_response is None:
            raise RuntimeError("Orchestrator stream completed without final response")
        return final_response

    async def _run_turn_core_stream(
        self,
        *,
        context: RoomContext,
        session_id: str,
        workspace_id: str,
        candidate_message: CandidateMessage | None,
        default_opening_line: str | None,
    ) -> AsyncIterator[AgentResponseDelta | AgentResponseFinal]:
        """
        Unified streaming core for session-start and candidate-message turns.
        """
        state = await self._load_or_init_state(
            context=context,
            workspace_id=workspace_id,
            session_id=session_id,
        )
        problem = ActiveProblemDetails.from_room_metadata(context.room_metadata)

        now = self.clock.now_utc()
        current_stage = self.active_problem_stage(state)
        candidate_text = candidate_message.text if candidate_message is not None else ""
        chat_history = await self.chat_history_store.get_recent(
            workspace_id=workspace_id,
            session_id=session_id,
            limit=self.chat_history_limit,
        )

        intent = self.intent_classifier.classify(candidate_message, state)
        proposal = self.proposer.propose(candidate_message, state, intent)
        approved_action = self.policy_engine.approve(state, proposal)

        response: AgentResponse | None = None
        interviewer_stream = self._interviewer_stream()
        if interviewer_stream is None:
            response = await self.interviewer.respond(
                state=state,
                current_stage=current_stage,
                chat_history=chat_history,
                candidate_message=candidate_message,
                approved_action=approved_action,
                active_problem=problem,
                default_opening_line=default_opening_line,
            )
        else:
            async for event in interviewer_stream(
                state=state,
                current_stage=current_stage,
                chat_history=chat_history,
                candidate_message=candidate_message,
                approved_action=approved_action,
                active_problem=problem,
                default_opening_line=default_opening_line,
            ):
                if isinstance(event, AgentResponseDelta):
                    yield event
                    continue
                if isinstance(event, AgentResponseFinal):
                    response = event.response
            if response is None:
                raise RuntimeError("Interviewer stream completed without final response")

        updated_state = self._update_state(
            state=state,
            now=now,
            response=response,
            approved_action=approved_action,
        )

        audit_entry = AuditLogEntry(
            session_id=session_id,
            workspace_id=workspace_id,
            timestamp_utc=now,
            inputs=AuditInputs(
                candidate_message=candidate_text,
                intent=intent,
                active_stage=self.active_problem_stage(state),
                active_problem_id=state.active_problem_id,
            ),
            proposal=proposal,
            approved_action=approved_action,
            response_summary=response.log_summary,
        )

        await self.state_store.save(workspace_id, session_id, updated_state)
        await self.audit_store.append(audit_entry)
        yield AgentResponseFinal(response=response)

    async def append_chat_turns_after_publish(
        self,
        *,
        workspace_id: str,
        session_id: str,
        candidate_message: CandidateMessage | None,
        response: AgentResponse,
    ) -> None:
        """
        Persist chat turns only after response publish/speak succeeds.

        Why this is separate from `_run_turn_core`:
        - `_run_turn_core` can produce responses that are later canceled or
          dropped due to interruption/stale-turn guards.
        - Chat history should represent committed conversation continuity only,
          i.e., what was actually accepted for speaking.
        """
        await self._append_chat_turns(
            workspace_id=workspace_id,
            session_id=session_id,
            now=self.clock.now_utc(),
            candidate_message=candidate_message,
            response=response,
        )

    def _interviewer_stream(
        self,
    ) -> Callable[..., AsyncIterator[AgentResponseDelta | AgentResponseFinal]] | None:
        """
        Return interviewer streaming entrypoint when implemented.

        This keeps orchestrator compatible with both streaming and
        non-streaming interviewer implementations.
        """
        respond_stream = getattr(self.interviewer, "respond_stream", None)
        if callable(respond_stream):
            return respond_stream
        return None

    async def _load_or_init_state(
        self,
        *,
        context: RoomContext,
        workspace_id: str,
        session_id: str,
    ) -> InterviewState:
        """
        Load InterviewState from storage, or create initial state.
        """
        state = await self.state_store.get(workspace_id, session_id)
        if state is not None:
            return state
        return build_initial_interview_state(
            room_id=context.room_name,
            problem_id=self.default_problem_id,
            time_limit_minutes=None,
        )

    def _update_state(
        self,
        *,
        state: InterviewState,
        now: datetime,
        response: AgentResponse,
        approved_action: ApprovedAction,
    ) -> InterviewState:
        """
        Persist turn outcome back into InterviewState.

        Mapping strategy:
        - `AgentResponse.stage_update` drives active problem and stage progression.
        - `AgentResponse.system_hints.agent_output` (structured output) drives
          reasoning/action when available.
        - Policy-approved action is the deterministic fallback action source.
        - A new `ProblemLogEntry` is appended for the active problem every turn.
        - Per-problem and total elapsed times are incremented consistently.
        - Global criteria evaluations persist only evaluated criteria; per-turn
          updates are appended with reference to the turn log id.
        """
        elapsed_sec = int((now - state.time_started_utc).total_seconds())
        previous_elapsed = state.time_elapsed_sec or 0
        elapsed_delta = max(0, elapsed_sec - previous_elapsed)

        structured_output = self._extract_structured_output(response)
        active_problem_id = (
            response.stage_update.active_problem_id
            if response.stage_update is not None
            else state.active_problem_id
        )

        logs = dict(state.logs)
        active_log = logs.get(active_problem_id)
        if active_log is None:
            active_log = ProblemLogGroup(
                time_elapsed_sec=0,
                last_active_stage=ProblemStage.NOT_YET_STARTED,
                problem_logs=tuple(),
            )

        next_stage = self._resolve_next_stage(
            response=response,
            structured_output=structured_output,
            default_stage=active_log.last_active_stage,
        )
        action = (
            structured_output.action
            if structured_output is not None
            else approved_action.approved_action
        )
        reasoning = (
            structured_output.reasoning
            if structured_output is not None
            else response.log_summary
        )
        log_entry = ProblemLogEntry(
            log_id=uuid4().hex,
            timestamp_utc=now,
            reasoning=reasoning,
            action=action,
            tool_calls=(
                structured_output.tool_calls
                if structured_output is not None
                else tuple()
            ),
        )

        global_criteria_evaluations = dict[str, tuple[CriteriaEvaluationEntry, ...]](state.global_criteria_evaluations)
        if structured_output is not None and structured_output.criteria_evaluation:
            for criterion, evaluation in structured_output.criteria_evaluation.items():
                if not evaluation.evaluated:
                    continue
                existing = global_criteria_evaluations.get(criterion, tuple())
                global_criteria_evaluations[criterion] = (
                    *existing,
                    CriteriaEvaluationEntry(
                        reference_log=log_entry.log_id,
                        score=evaluation.score,
                        reason=evaluation.reason or "",
                    ),
                )
        logs[active_problem_id] = ProblemLogGroup(
            time_elapsed_sec=active_log.time_elapsed_sec + elapsed_delta,
            last_active_stage=next_stage,
            problem_logs=(*active_log.problem_logs, log_entry),
        )

        ended_utc = state.time_ended_utc
        if action == ActionType.END_INTERVIEW:
            ended_utc = now

        return replace(
            state,
            active_problem_id=active_problem_id,
            logs=logs,
            time_elapsed_sec=elapsed_sec,
            time_ended_utc=ended_utc,
            global_criteria_evaluations=global_criteria_evaluations,
        )

    @staticmethod
    def _extract_structured_output(response: AgentResponse) -> StructuredAgentOutput | None:
        """
        Parse structured output from response hints when available.

        The interviewer attaches the canonical payload at:
        `response.system_hints["agent_output"]`.
        """
        if response.system_hints is None:
            return None
        raw = response.system_hints.get("agent_output")
        if raw is None:
            return None
        try:
            return StructuredAgentOutput.from_json(raw)
        except Exception:
            return None

    @staticmethod
    def _resolve_next_stage(
        *,
        response: AgentResponse,
        structured_output: StructuredAgentOutput | None,
        default_stage: ProblemStage,
    ) -> ProblemStage:
        """
        Resolve the stage to persist for the active problem.

        Priority:
        1. `response.stage_update.problem_stage` (transport-facing contract).
        2. structured output `next_stage_proposal`.
        3. previously persisted stage.
        """
        if response.stage_update is not None:
            return response.stage_update.problem_stage
        if structured_output is not None:
            return structured_output.next_stage_proposal
        return default_stage

    @staticmethod
    def active_problem_stage(state: InterviewState) -> ProblemStage:
        """
        Return the current ProblemStage for the active problem.

        Defaults to NOT_YET_STARTED when the log entry is missing, which
        matches the initial InterviewState contract for a fresh problem turn.
        """
        active_log = state.logs.get(state.active_problem_id)
        if active_log is None:
            return ProblemStage.NOT_YET_STARTED
        return active_log.last_active_stage

    async def _append_chat_turns(
        self,
        *,
        workspace_id: str,
        session_id: str,
        now: datetime,
        candidate_message: CandidateMessage | None,
        response: AgentResponse,
    ) -> None:
        """
        Persist candidate/agent chat turns for prompt-time conversational context.

        This store is intentionally separate from InterviewState logs:
        - InterviewState logs capture reasoning/action trail.
        - Chat history captures literal dialogue continuity.
        """
        try:
            if candidate_message is not None and candidate_message.text.strip():
                await self.chat_history_store.append(
                    workspace_id=workspace_id,
                    session_id=session_id,
                    turn=ChatTurn(
                        speaker=SpeakerRole.CANDIDATE,
                        text=candidate_message.text.strip(),
                        timestamp_utc=self._normalize_timestamp(candidate_message.timestamp_utc, now),
                    ),
                )
            if response.speak.strip():
                await self.chat_history_store.append(
                    workspace_id=workspace_id,
                    session_id=session_id,
                    turn=ChatTurn(
                        speaker=SpeakerRole.AGENT,
                        text=response.speak.strip(),
                        timestamp_utc=now.astimezone(timezone.utc),
                    ),
                )
        except Exception:
            logger.exception(
                "Failed to persist chat turns workspace=%s session=%s",
                workspace_id,
                session_id,
            )

    @staticmethod
    def _normalize_timestamp(value: datetime | None, fallback: datetime) -> datetime:
        if value is None:
            return fallback.astimezone(timezone.utc)
        if value.tzinfo is None:
            return value.replace(tzinfo=timezone.utc)
        return value.astimezone(timezone.utc)
