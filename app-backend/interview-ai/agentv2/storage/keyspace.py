from __future__ import annotations

from dataclasses import dataclass


@dataclass(frozen=True, slots=True)
class Keyspace:
    session_prefix: str = "agentv2:session:"
    audit_prefix: str = "agentv2:audit:"

    def session_key(self, workspace_id: str, session_id: str) -> str:
        return f"{self.session_prefix}{workspace_id}:{session_id}"

    def audit_key(self, workspace_id: str, session_id: str) -> str:
        return f"{self.audit_prefix}{workspace_id}:{session_id}"
