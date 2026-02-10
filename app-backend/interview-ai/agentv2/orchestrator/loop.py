from __future__ import annotations

"""Control loop for a single interview session."""

from dataclasses import dataclass, field, replace
from datetime import datetime

from agentv2.contracts import (
    ActiveProblemDetails,
    AgentResponse,
    AuditInputs,
    AuditLogEntry,
    build_initial_interview_state,
    CandidateMessage,
    InterviewState,
    ProblemStage,
)
from agentv2.ports import (
    AuditLogStore,
    Clock,
    DecisionProposer,
    IntentClassifier,
    Interviewer,
    PolicyEngine,
    SessionStateStore,
    SystemClock,
)
from agentv2.contracts.context import RoomContext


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

    Returns:
    - *AgentResponse* - the final agent response to be published back to the transport.
    """
    state_store: SessionStateStore
    audit_store: AuditLogStore
    intent_classifier: IntentClassifier
    proposer: DecisionProposer
    policy_engine: PolicyEngine
    interviewer: Interviewer
    clock: Clock = field(default_factory=SystemClock)
    default_problem_id: str = "problem1"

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
        Unified core for both session-start and candidate-message paths.

        Behavior:
        - Always load/initialize state from one place.
        - Route opening/candidate behavior through one interviewer API.
        - Persist and audit only when processing a real candidate message.
        """
        state = await self._load_or_init_state(
            context=context,
            workspace_id=workspace_id,
            session_id=session_id,
        )
        problem = ActiveProblemDetails.from_room_metadata(context.room_metadata)

        if candidate_message is None:
            return await self.interviewer.respond(
                state=state,
                candidate_message=None,
                approved_action=None,
                active_problem=problem,
                default_opening_line=default_opening_line,
            )

        now = self.clock.now_utc()

        ###### TODO:
        ## Update the logic of state_update of InterviewState (log) and AuditLog.
        #################

        intent = self.intent_classifier.classify(candidate_message, state)
        proposal = self.proposer.propose(candidate_message, state, intent)
        approved_action = self.policy_engine.approve(state, proposal)

        #################

        response = await self.interviewer.respond(
            state=state,
            candidate_message=candidate_message,
            approved_action=approved_action,
            active_problem=problem,
            default_opening_line=default_opening_line,
        )

        updated_state = self._update_state(
            state=state,
            now=now,
            candidate_message=candidate_message.text,
            agent_message=response.speak,
        )

        audit_entry = AuditLogEntry(
            session_id=session_id,
            workspace_id=workspace_id,
            timestamp_utc=now,
            inputs=AuditInputs(
                candidate_message=candidate_message.text,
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
        return response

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
        candidate_message: str,
        agent_message: str,
    ) -> InterviewState:
        """Update elapsed time for the interview state."""
        _ = (candidate_message, agent_message)
        elapsed_sec = int((now - state.time_started_utc).total_seconds())
        return replace(state, time_elapsed_sec=elapsed_sec)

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
