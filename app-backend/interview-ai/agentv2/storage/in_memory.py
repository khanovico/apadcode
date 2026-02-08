from __future__ import annotations

from dataclasses import dataclass, field

from agentv2.contracts import AuditLogEntry, SessionState
from agentv2.ports import AuditLogStore, SessionStateStore


@dataclass(slots=True)
class InMemorySessionStateStore(SessionStateStore):
    _states: dict[str, SessionState] = field(default_factory=dict)

    async def get(self, workspace_id: str, session_id: str) -> SessionState | None:
        return self._states.get(self._key(workspace_id, session_id))

    async def save(self, state: SessionState) -> None:
        self._states[self._key(state.workspace_id, state.session_id)] = state

    @staticmethod
    def _key(workspace_id: str, session_id: str) -> str:
        return f"{workspace_id}:{session_id}"


@dataclass(slots=True)
class InMemoryAuditLogStore(AuditLogStore):
    _entries: list[AuditLogEntry] = field(default_factory=list)

    async def append(self, entry: AuditLogEntry) -> None:
        self._entries.append(entry)
