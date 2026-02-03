from __future__ import annotations

from dataclasses import dataclass, field

from agentv2.contracts import AuditLogEntry, SessionState
from agentv2.ports import AuditLogStore, SessionStateStore


@dataclass(slots=True)
class InMemorySessionStateStore(SessionStateStore):
    _states: dict[str, SessionState] = field(default_factory=dict)

    def get(self, session_id: str) -> SessionState | None:
        return self._states.get(session_id)

    def save(self, state: SessionState) -> None:
        self._states[state.session_id] = state


@dataclass(slots=True)
class InMemoryAuditLogStore(AuditLogStore):
    _entries: list[AuditLogEntry] = field(default_factory=list)

    def append(self, entry: AuditLogEntry) -> None:
        self._entries.append(entry)

    def entries(self) -> tuple[AuditLogEntry, ...]:
        return tuple(self._entries)
