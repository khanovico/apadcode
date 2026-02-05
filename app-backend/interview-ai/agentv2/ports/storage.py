from __future__ import annotations

from typing import Protocol

from agentv2.contracts import AuditLogEntry, SessionState


class SessionStateStore(Protocol):
    def get(self, workspace_id: str, session_id: str) -> SessionState | None:
        ...

    def save(self, state: SessionState) -> None:
        ...


class AuditLogStore(Protocol):
    def append(self, entry: AuditLogEntry) -> None:
        ...
