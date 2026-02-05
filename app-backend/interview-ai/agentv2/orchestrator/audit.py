from __future__ import annotations

from dataclasses import dataclass
from datetime import datetime

from agentv2.contracts import (
    AgentResponse,
    ApprovedAction,
    AuditInputs,
    AuditLogEntry,
    CandidateMessage,
    IntentResult,
    Proposal,
    SessionState,
)
from agentv2.ports.audit import AuditLogBuilder


@dataclass(frozen=True, slots=True)
class DefaultAuditLogBuilder(AuditLogBuilder):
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
        return AuditLogEntry(
            session_id=session_id,
            workspace_id=workspace_id,
            timestamp_utc=timestamp,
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
