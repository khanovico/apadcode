from __future__ import annotations

from dataclasses import dataclass, field

from agentv2.contracts import AuditLogEntry, SessionState
from agentv2.ports import AuditLogStore, SessionStateStore
from agentv2.storage.codec import JsonAuditLogCodec, JsonSessionStateCodec, AuditLogCodec, SessionStateCodec
from agentv2.storage.keyspace import Keyspace


@dataclass(slots=True)
class InMemorySessionStateStore(SessionStateStore):
    _states: dict[str, str] = field(default_factory=dict)
    keyspace: Keyspace = field(default_factory=Keyspace)
    codec: SessionStateCodec = field(default_factory=JsonSessionStateCodec)

    def get(self, workspace_id: str, session_id: str) -> SessionState | None:
        raw = self._states.get(self.keyspace.session_key(workspace_id, session_id))
        if raw is None:
            return None
        return self.codec.loads(raw)

    def save(self, state: SessionState) -> None:
        self._states[self.keyspace.session_key(state.workspace_id, state.session_id)] = self.codec.dumps(state)


@dataclass(slots=True)
class InMemoryAuditLogStore(AuditLogStore):
    _entries: list[str] = field(default_factory=list)
    codec: AuditLogCodec = field(default_factory=JsonAuditLogCodec)

    def append(self, entry: AuditLogEntry) -> None:
        self._entries.append(self.codec.dumps(entry))

    def entries(self) -> tuple[AuditLogEntry, ...]:
        return tuple(self.codec.loads(entry) for entry in self._entries)
