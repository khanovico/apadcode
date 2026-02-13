from __future__ import annotations

from dataclasses import dataclass, field
import logging

from agentv2.classifier import SimpleIntentClassifier
from agentv2.interviewer import LLMInterviewer, TemplateInterviewer
from core.llm import OpenAITextGenerator
from core.llm.prompts import LangSmithPromptProvider
from core.redis import AsyncRedisClient
from agentv2.orchestrator import Orchestrator
from agentv2.policy import DefaultPolicyEngine
from agentv2.proposer import StaticDecisionProposer
from agentv2.ports import AuditLogStore, ChatHistoryStore, SessionStateStore
from agentv2.storage import (
    InMemoryAuditLogStore,
    InMemoryChatHistoryStore,
    InMemorySessionStateStore,
    RedisAuditLogStore,
    RedisChatHistoryStore,
    RedisSessionStateStore,
)

logger = logging.getLogger(__name__)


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

    def build(
        self,
        *,
        state_store: SessionStateStore,
        audit_store: AuditLogStore,
        chat_history_store: ChatHistoryStore,
    ) -> Orchestrator:
        interviewer_type, provider, model = _interviewer_runtime_info(self.interviewer)
        logger.info(
            "Building orchestrator interviewer=%s provider=%s model=%s",
            interviewer_type,
            provider,
            model,
        )
        return Orchestrator(
            state_store=state_store,
            audit_store=audit_store,
            chat_history_store=chat_history_store,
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
        chat_history_store=InMemoryChatHistoryStore(),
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
        chat_history_store=RedisChatHistoryStore(redis_client),
    )


def default_interviewer_runtime_info() -> tuple[str, str, str]:
    """
    Return interviewer runtime metadata for startup diagnostics.

    This uses the default orchestrator factory wiring, so logs at worker boot
    reflect what a new session will use unless an explicit custom factory is
    injected.
    """
    factory = OrchestratorFactory()
    return _interviewer_runtime_info(factory.interviewer)


def _interviewer_runtime_info(interviewer: TemplateInterviewer) -> tuple[str, str, str]:
    interviewer_type = type(interviewer).__name__
    generator = getattr(interviewer, "generator", None)
    if generator is None:
        return interviewer_type, "none", "none"
    provider = getattr(generator, "provider", None)
    model = getattr(generator, "model", None)
    provider_name = provider.strip() if isinstance(provider, str) and provider.strip() else type(generator).__name__
    model_name = model.strip() if isinstance(model, str) and model.strip() else "unknown"
    return interviewer_type, provider_name, model_name
