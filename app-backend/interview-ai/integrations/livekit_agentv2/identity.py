from __future__ import annotations

import json
import logging
from dataclasses import dataclass

from agentv2.contracts.json_types import optional_str_any, require_json_object, require_str_any
from agentv2.worker import RoomContext, SessionIdentity
from agentv2.worker.identity import IdentityResolver

logger = logging.getLogger(__name__)


@dataclass(frozen=True, slots=True)
class RoomMetadataIdentityResolver(IdentityResolver[RoomContext]):
    """
    Resolve session identity from LiveKit room metadata.
    Enforces workspace scoping and falls back to room name when needed.
    """
    def resolve(self, context: RoomContext) -> SessionIdentity | None:
        """Extract workspace/session IDs from room metadata."""
        if not context.room_metadata:
            logger.error("Room metadata missing")
            return None
        try:
            data = require_json_object(json.loads(context.room_metadata), "room.metadata")
            workspace_id = require_str_any(data, "workspace_id", "workspaceId")
            session_id = optional_str_any(data, "session_id", "sessionId")
            if session_id is None:
                session_id = optional_str_any(data, "invite_id", "inviteId")
            if session_id is None:
                session_id = context.room_name
            return SessionIdentity(workspace_id=workspace_id, session_id=session_id)
        except Exception as exc:
            logger.error(f"Failed to parse room metadata: {exc}")
            return None
