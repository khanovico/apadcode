from __future__ import annotations

from dataclasses import dataclass, field

from agentv2.classifier import SimpleIntentClassifier
from agentv2.interviewer import TemplateInterviewer
from agentv2.orchestrator import Orchestrator
from agentv2.policy import DefaultPolicyEngine
from agentv2.proposer import StaticDecisionProposer
from agentv2.ports import AuditLogStore, SessionStateStore
from agentv2.storage import InMemoryAuditLogStore, InMemorySessionStateStore


@dataclass(frozen=True, slots=True)
class OrchestratorFactory:
    intent_classifier: SimpleIntentClassifier = field(default_factory=SimpleIntentClassifier)
    proposer: StaticDecisionProposer = field(default_factory=StaticDecisionProposer)
    policy_engine: DefaultPolicyEngine = field(default_factory=DefaultPolicyEngine)
    interviewer: TemplateInterviewer = field(default_factory=TemplateInterviewer)

    def build(self, *, state_store: SessionStateStore, audit_store: AuditLogStore) -> Orchestrator:
        return Orchestrator(
            state_store=state_store,
            audit_store=audit_store,
            intent_classifier=self.intent_classifier,
            proposer=self.proposer,
            policy_engine=self.policy_engine,
            interviewer=self.interviewer,
        )


def build_default_orchestrator(factory: OrchestratorFactory | None = None) -> Orchestrator:
    factory = factory or OrchestratorFactory()
    return factory.build(
        state_store=InMemorySessionStateStore(),
        audit_store=InMemoryAuditLogStore(),
    )
