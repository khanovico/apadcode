from __future__ import annotations

from dataclasses import dataclass, field

from agentv2.classifier import SimpleIntentClassifier
from agentv2.interviewer import LLMInterviewer, TemplateInterviewer
from core.llm import OpenAITextGenerator
from core.llm.prompts import LangSmithPromptProvider
from core.redis import AsyncRedisClient
from agentv2.orchestrator import Orchestrator
from agentv2.policy import DefaultPolicyEngine
from agentv2.proposer import StaticDecisionProposer
from agentv2.ports import AuditLogStore, SessionStateStore
from agentv2.storage import (
    InMemoryAuditLogStore,
    InMemorySessionStateStore,
    RedisAuditLogStore,
    RedisSessionStateStore,
)


@dataclass(frozen=True, slots=True)
class OrchestratorFactory:
    intent_classifier: SimpleIntentClassifier = field(default_factory=SimpleIntentClassifier)
    proposer: StaticDecisionProposer = field(default_factory=StaticDecisionProposer)
    policy_engine: DefaultPolicyEngine = field(default_factory=DefaultPolicyEngine)
    interviewer: TemplateInterviewer = field(
        default_factory=lambda: LLMInterviewer(
            generator=OpenAITextGenerator(),
            prompt_provider=LangSmithPromptProvider(),
        )
    )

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


def build_redis_orchestrator(
    *,
    factory: OrchestratorFactory | None = None,
    redis_client: AsyncRedisClient | None = None,
) -> Orchestrator:
    factory = factory or OrchestratorFactory()
    if redis_client is None:
        raise ValueError("redis_client is required for Redis orchestrator")
    return factory.build(
        state_store=RedisSessionStateStore(redis_client),
        audit_store=RedisAuditLogStore(redis_client),
    )
