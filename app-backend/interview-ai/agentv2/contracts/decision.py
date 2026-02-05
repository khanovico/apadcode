from __future__ import annotations

from dataclasses import dataclass
from datetime import datetime

from agentv2.contracts.enums import ActionType, IntentLabel, ProblemStage


@dataclass(frozen=True, slots=True)
class IntentResult:
    label: IntentLabel
    confidence: float


@dataclass(frozen=True, slots=True)
class Proposal:
    proposed_action: ActionType
    reason: str
    confidence: float
    target_problem_id: str | None = None
    checkpoint_reference: str | None = None


@dataclass(frozen=True, slots=True)
class ApprovedAction:
    approved_action: ActionType
    policy_notes: str
    target_problem_id: str | None = None


@dataclass(frozen=True, slots=True)
class AuditInputs:
    candidate_message: str
    intent: IntentResult
    active_stage: ProblemStage
    active_problem_id: str


@dataclass(frozen=True, slots=True)
class AuditLogEntry:
    session_id: str
    workspace_id: str
    timestamp_utc: datetime
    inputs: AuditInputs
    proposal: Proposal
    approved_action: ApprovedAction
    response_summary: str
