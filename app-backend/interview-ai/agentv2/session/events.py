from __future__ import annotations

from dataclasses import dataclass
from enum import Enum

from agentv2.contracts import JsonObject


class SessionEventType(str, Enum):
    CANDIDATE_MESSAGE = "candidate_message"
    EDITOR_TELEMETRY = "editor_telemetry"
    AGENT_RESPONSE = "agent_response"
    SYSTEM_HINTS = "system_hints"
    STAGE_UPDATE = "stage_update"


@dataclass(frozen=True, slots=True)
class SessionEvent:
    event_type: SessionEventType
    payload: JsonObject
