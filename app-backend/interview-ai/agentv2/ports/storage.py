from __future__ import annotations

from typing import Protocol

from agentv2.contracts import AuditLogEntry, InterviewState


class SessionStateStore(Protocol):
    async def get(self, workspace_id: str, session_id: str) -> InterviewState | None:
        ...

    async def save(self, workspace_id: str, session_id: str, state: InterviewState) -> None:
        ...


class AuditLogStore(Protocol):
    async def append(self, entry: AuditLogEntry) -> None:
        ...
