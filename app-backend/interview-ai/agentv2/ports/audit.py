from __future__ import annotations

from datetime import datetime
from typing import Protocol

from agentv2.contracts import (
    ApprovedAction,
    AuditLogEntry,
    CandidateMessage,
    IntentResult,
    Proposal,
    SessionState,
    AgentResponse,
)


class AuditLogBuilder(Protocol):
    def build(
        self,
        *,
        session_id: str,
        workspace_id: str,
        state: SessionState,
        message: CandidateMessage,
        intent: IntentResult,
        proposal: Proposal,
        approved_action: ApprovedAction,
        response: AgentResponse,
        timestamp: datetime,
    ) -> AuditLogEntry:
        ...
