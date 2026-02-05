from __future__ import annotations

from dataclasses import dataclass, field

from agentv2.classifier import SimpleIntentClassifier
from agentv2.interviewer import TemplateInterviewer
from agentv2.orchestrator import DefaultAuditLogBuilder, DefaultSessionStateReducer, Orchestrator
from agentv2.policy import ClarificationBeforeCodingRule, DefaultPolicyEngine, MaxNudgeRule, WrapUpTimeRule
from agentv2.proposer import StaticDecisionProposer
from agentv2.contracts import SessionDefaults
from agentv2.ports import (
    AuditLogBuilder,
    AuditLogStore,
    DecisionProposer,
    IntentClassifier,
    Interviewer,
    PolicyEngine,
    SessionStateReducer,
    SessionStateStore,
)
from agentv2.storage import (
    InMemoryAuditLogStore,
    InMemorySessionStateStore,
    RedisAuditLogStore,
    RedisSessionStateStore,
)

from core.redis.client import RedisClient


@dataclass(frozen=True, slots=True)
class OrchestratorFactory:
    intent_classifier: IntentClassifier = field(default_factory=SimpleIntentClassifier)
    proposer: DecisionProposer = field(default_factory=StaticDecisionProposer)
    policy_engine: PolicyEngine = field(
        default_factory=lambda: DefaultPolicyEngine(
            rules=(
                WrapUpTimeRule(),
                ClarificationBeforeCodingRule(),
                MaxNudgeRule(),
            )
        )
    )
    interviewer: Interviewer = field(default_factory=TemplateInterviewer)
    audit_builder: AuditLogBuilder = field(default_factory=DefaultAuditLogBuilder)
    state_reducer: SessionStateReducer = field(default_factory=DefaultSessionStateReducer)
    session_defaults: SessionDefaults = field(default_factory=SessionDefaults)

    def build(self, *, state_store: SessionStateStore, audit_store: AuditLogStore) -> Orchestrator:
        return Orchestrator(
            state_store=state_store,
            audit_store=audit_store,
            audit_builder=self.audit_builder,
            intent_classifier=self.intent_classifier,
            proposer=self.proposer,
            policy_engine=self.policy_engine,
            interviewer=self.interviewer,
            state_reducer=self.state_reducer,
            session_defaults=self.session_defaults,
        )


def build_default_orchestrator(factory: OrchestratorFactory | None = None) -> Orchestrator:
    factory = factory or OrchestratorFactory()
    return factory.build(
        state_store=InMemorySessionStateStore(),
        audit_store=InMemoryAuditLogStore(),
    )


def build_orchestrator_with_redis(
    redis_client: RedisClient,
    factory: OrchestratorFactory | None = None,
) -> Orchestrator:
    factory = factory or OrchestratorFactory()
    return factory.build(
        state_store=RedisSessionStateStore(redis_client),
        audit_store=RedisAuditLogStore(redis_client),
    )
