from __future__ import annotations

import json
import logging
from dataclasses import dataclass

from agentv2.contracts.json_types import JsonObject, require_json_object, require_str
from agentv2.worker import RoomContext, SessionIdentity
from agentv2.worker.identity import IdentityResolver

logger = logging.getLogger(__name__)


@dataclass(frozen=True, slots=True)
class RoomMetadataIdentityResolver(IdentityResolver):
    def resolve(self, context: RoomContext) -> SessionIdentity | None:
        if not context.room_metadata:
            logger.error("Room metadata missing")
            return None
        try:
            data = require_json_object(json.loads(context.room_metadata), "room.metadata")
            workspace_id = _extract_required(data, "workspace_id", "workspaceId")
            session_id = _extract_optional(data, "session_id", "sessionId")
            if session_id is None:
                session_id = _extract_optional(data, "invite_id", "inviteId")
            if session_id is None:
                session_id = context.room_name
            return SessionIdentity(workspace_id=workspace_id, session_id=session_id)
        except Exception as exc:
            logger.error(f"Failed to parse room metadata: {exc}")
            return None


def _extract_required(data: JsonObject, snake_key: str, camel_key: str) -> str:
    if snake_key in data:
        return require_str(data.get(snake_key), snake_key)
    if camel_key in data:
        return require_str(data.get(camel_key), camel_key)
    raise KeyError(f"Missing required key: {snake_key}/{camel_key}")


def _extract_optional(data: JsonObject, snake_key: str, camel_key: str) -> str | None:
    if snake_key in data:
        return require_str(data.get(snake_key), snake_key)
    if camel_key in data:
        return require_str(data.get(camel_key), camel_key)
    return None
