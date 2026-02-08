from __future__ import annotations

"""Control loop for a single interview session."""

from dataclasses import dataclass, field, replace
from datetime import datetime

from agentv2.contracts import (
    AgentResponse,
    AuditInputs,
    AuditLogEntry,
    CandidateMessage,
    ChatTurn,
    SessionDefaults,
    SessionState,
    SpeakerRole,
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
    - Loads or initializes session state for (workspace_id, session_id).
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
    - *state_store*: SessionStateStore - loads and persists SessionState by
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
    - *max_chat_turns*: int - cap on stored chat turns to keep memory bounded;
      older turns are discarded as new ones arrive.
    - *default_problem_id*: str - fallback problem ID when initializing a new
      SessionState with no active problem.
    - *session_defaults*: SessionDefaults - default settings for new sessions
      (stages, timers, and other baseline config).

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
    max_chat_turns: int = 8
    default_problem_id: str = "problem1"
    session_defaults: SessionDefaults = field(default_factory=SessionDefaults)

    async def handle_candidate_message(
        self,
        context: RoomContext,
        session_id: str,
        workspace_id: str,
        message: CandidateMessage,
    ) -> AgentResponse:
        """Process one candidate utterance and return the agent response."""
        _ = context
        now = self.clock.now_utc()
        state = await self.state_store.get(workspace_id, session_id)
        if state is None:
            state = SessionState.initial(
                session_id,
                workspace_id=workspace_id,
                default_problem_id=self.default_problem_id,
                now_utc=now,
                defaults=self.session_defaults,
            )

        intent = self.intent_classifier.classify(message, state)
        proposal = self.proposer.propose(message, state, intent)
        approved_action = self.policy_engine.approve(state, proposal)
        response = self.interviewer.respond(message, state, approved_action)

        updated_state = self._update_state(
            state=state,
            now=now,
            candidate_message=message.text,
            agent_message=response.speak,
        )

        audit_entry = AuditLogEntry(
            session_id=session_id,
            workspace_id=workspace_id,
            timestamp_utc=now,
            inputs=AuditInputs(
                candidate_message=message.text,
                intent=intent,
                active_stage=state.active_stage,
                active_problem_id=state.active_problem_id,
            ),
            proposal=proposal,
            approved_action=approved_action,
            response_summary=response.log_summary,
        )

        await self.state_store.save(updated_state)
        await self.audit_store.append(audit_entry)
        return response

    def _update_state(
        self,
        *,
        state: SessionState,
        now: datetime,
        candidate_message: str,
        agent_message: str,
    ) -> SessionState:
        """Append chat turns and update elapsed time."""
        candidate_turn = ChatTurn(
            speaker=SpeakerRole.CANDIDATE,
            text=candidate_message,
            timestamp_utc=now,
        )
        agent_turn = ChatTurn(
            speaker=SpeakerRole.AGENT,
            text=agent_message,
            timestamp_utc=now,
        )
        updated = state.append_chat_turn(candidate_turn, max_turns=self.max_chat_turns)
        updated = updated.append_chat_turn(agent_turn, max_turns=self.max_chat_turns)
        elapsed_sec = int((now - updated.time_started_utc).total_seconds())
        return replace(updated, time_elapsed_sec=elapsed_sec)
