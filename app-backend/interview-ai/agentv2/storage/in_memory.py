from __future__ import annotations

from dataclasses import dataclass, field

from agentv2.contracts import AuditLogEntry, InterviewState
from agentv2.ports import AuditLogStore, SessionStateStore


@dataclass(slots=True)
class InMemorySessionStateStore(SessionStateStore):
    _states: dict[str, InterviewState] = field(default_factory=dict)

    async def get(self, workspace_id: str, session_id: str) -> InterviewState | None:
        return self._states.get(self._key(workspace_id, session_id))

    async def save(self, workspace_id: str, session_id: str, state: InterviewState) -> None:
        self._states[self._key(workspace_id, session_id)] = state

    @staticmethod
    def _key(workspace_id: str, session_id: str) -> str:
        return f"{workspace_id}:{session_id}"


@dataclass(slots=True)
class InMemoryAuditLogStore(AuditLogStore):
    _entries: list[AuditLogEntry] = field(default_factory=list)

    async def append(self, entry: AuditLogEntry) -> None:
        self._entries.append(entry)
