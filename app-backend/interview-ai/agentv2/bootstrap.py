from __future__ import annotations

from agentv2.classifier import SimpleIntentClassifier
from agentv2.interviewer import TemplateInterviewer
from agentv2.orchestrator import Orchestrator
from agentv2.policy import DefaultPolicyEngine
from agentv2.proposer import StaticDecisionProposer
from agentv2.storage import InMemoryAuditLogStore, InMemorySessionStateStore


def build_default_orchestrator() -> Orchestrator:
    return Orchestrator(
        state_store=InMemorySessionStateStore(),
        audit_store=InMemoryAuditLogStore(),
        intent_classifier=SimpleIntentClassifier(),
        proposer=StaticDecisionProposer(),
        policy_engine=DefaultPolicyEngine(),
        interviewer=TemplateInterviewer(),
    )
