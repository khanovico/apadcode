from __future__ import annotations

from dataclasses import dataclass, field

from agentv2.contracts import AuditLogEntry, SessionState
from agentv2.ports import AuditLogStore, SessionStateStore
from agentv2.storage.codec import JsonAuditLogCodec, JsonSessionStateCodec, AuditLogCodec, SessionStateCodec
from agentv2.storage.keyspace import Keyspace
from core.redis import RedisClient


@dataclass(slots=True)
class RedisSessionStateStore(SessionStateStore):
    client: RedisClient
    keyspace: Keyspace = field(default_factory=Keyspace)
    codec: SessionStateCodec = field(default_factory=JsonSessionStateCodec)

    def get(self, workspace_id: str, session_id: str) -> SessionState | None:
        raw = self.client.client.get(self.keyspace.session_key(workspace_id, session_id))
        if raw is None:
            return None
        return self.codec.loads(raw)

    def save(self, state: SessionState) -> None:
        payload = self.codec.dumps(state)
        self.client.client.set(self.keyspace.session_key(state.workspace_id, state.session_id), payload)


@dataclass(slots=True)
class RedisAuditLogStore(AuditLogStore):
    client: RedisClient
    keyspace: Keyspace = field(default_factory=Keyspace)
    codec: AuditLogCodec = field(default_factory=JsonAuditLogCodec)

    def append(self, entry: AuditLogEntry) -> None:
        payload = self.codec.dumps(entry)
        self.client.client.rpush(self.keyspace.audit_key(entry.workspace_id, entry.session_id), payload)
