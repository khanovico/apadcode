from __future__ import annotations

from dataclasses import dataclass, field

from agentv2.contracts import (
    AgentResponse,
    CandidateMessage,
    SessionDefaults,
    SessionState,
)
from agentv2.ports import (
    AuditLogStore,
    AuditLogBuilder,
    Clock,
    DecisionProposer,
    IntentClassifier,
    Interviewer,
    PolicyEngine,
    SessionStateReducer,
    SessionStateStore,
    SystemClock,
)
from agentv2.orchestrator.audit import DefaultAuditLogBuilder
from agentv2.orchestrator.reducer import DefaultSessionStateReducer


@dataclass(slots=True)
class Orchestrator:
    state_store: SessionStateStore
    audit_store: AuditLogStore
    intent_classifier: IntentClassifier
    proposer: DecisionProposer
    policy_engine: PolicyEngine
    interviewer: Interviewer
    audit_builder: AuditLogBuilder = field(default_factory=DefaultAuditLogBuilder)
    state_reducer: SessionStateReducer = field(default_factory=DefaultSessionStateReducer)
    clock: Clock = field(default_factory=SystemClock)
    default_problem_id: str = "problem1"
    session_defaults: SessionDefaults = field(default_factory=SessionDefaults)

    def handle_candidate_message(
        self,
        session_id: str,
        workspace_id: str,
        message: CandidateMessage,
    ) -> AgentResponse:
        now = self.clock.now_utc()
        state = self.state_store.get(workspace_id, session_id)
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

        updated_state = self.state_reducer.reduce_after_response(
            state=state,
            now=now,
            candidate_message=message.text,
            agent_message=response.speak,
        )

        audit_entry = self.audit_builder.build(
            session_id=session_id,
            workspace_id=workspace_id,
            state=state,
            message=message,
            intent=intent,
            proposal=proposal,
            approved_action=approved_action,
            response=response,
            timestamp=now,
        )

        self.state_store.save(updated_state)
        self.audit_store.append(audit_entry)
        return response
