from __future__ import annotations

from dataclasses import dataclass
from typing import Protocol

from agentv2.contracts import AuditLogEntry, SessionState
from agentv2.storage.serialization import dumps_audit_log, dumps_session_state, loads_session_state


class SessionStateCodec(Protocol):
    def dumps(self, state: SessionState) -> str:
        ...

    def loads(self, raw: str) -> SessionState:
        ...


class AuditLogCodec(Protocol):
    def dumps(self, entry: AuditLogEntry) -> str:
        ...

    def loads(self, raw: str) -> AuditLogEntry:
        ...


@dataclass(frozen=True, slots=True)
class JsonSessionStateCodec(SessionStateCodec):
    def dumps(self, state: SessionState) -> str:
        return dumps_session_state(state)

    def loads(self, raw: str) -> SessionState:
        return loads_session_state(raw)


@dataclass(frozen=True, slots=True)
class JsonAuditLogCodec(AuditLogCodec):
    def dumps(self, entry: AuditLogEntry) -> str:
        return dumps_audit_log(entry)

    def loads(self, raw: str) -> AuditLogEntry:
        from agentv2.storage.serialization import loads_audit_log

        return loads_audit_log(raw)
