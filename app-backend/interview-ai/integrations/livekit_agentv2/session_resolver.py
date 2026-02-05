from __future__ import annotations

import json
from dataclasses import dataclass, field
from typing import Protocol

from agentv2.session import SessionContext, SessionIdentity
from agentv2.session.identity import SessionIdentityProvider
from agentv2.contracts.json_types import require_json_object, require_str


class MetadataIdentityExtractor(Protocol):
    def extract(self, *, metadata: dict[str, object], fallback_session_id: str) -> SessionIdentity:
        ...


@dataclass(frozen=True, slots=True)
class DefaultMetadataIdentityExtractor(MetadataIdentityExtractor):
    def extract(self, *, metadata: dict[str, object], fallback_session_id: str) -> SessionIdentity:
        workspace_id = _extract_required(metadata, "workspace_id", "workspaceId")
        session_id = _extract_optional(metadata, "session_id", "sessionId")
        if session_id is None:
            session_id = _extract_optional(metadata, "invite_id", "inviteId")
        if session_id is None:
            session_id = fallback_session_id
        return SessionIdentity(session_id=session_id, workspace_id=workspace_id)


@dataclass(frozen=True, slots=True)
class RoomMetadataSessionResolver(SessionIdentityProvider):
    expected_room_name: str | None = None
    extractor: MetadataIdentityExtractor = field(default_factory=DefaultMetadataIdentityExtractor)

    def resolve(self, context: SessionContext) -> SessionIdentity:
        if self.expected_room_name and context.room_name != self.expected_room_name:
            raise ValueError("Room name mismatch for session resolver")
        if not context.room_metadata:
            raise ValueError("Missing room metadata for session resolution")
        data = require_json_object(json.loads(context.room_metadata), "room_metadata")
        return self.extractor.extract(metadata=data, fallback_session_id=context.room_name)


def _extract_required(data: dict[str, object], snake_key: str, camel_key: str) -> str:
    if snake_key in data:
        return require_str(data.get(snake_key), snake_key)
    if camel_key in data:
        return require_str(data.get(camel_key), camel_key)
    raise KeyError(f"Missing required key: {snake_key}/{camel_key}")


def _extract_optional(data: dict[str, object], snake_key: str, camel_key: str) -> str | None:
    if snake_key in data:
        return require_str(data.get(snake_key), snake_key)
    if camel_key in data:
        return require_str(data.get(camel_key), camel_key)
    return None
