from __future__ import annotations

import inspect
import json
import logging
from dataclasses import dataclass

from agentv2.contracts import EventType
from agentv2.contracts.json_types import JsonObject

logger = logging.getLogger(__name__)


@dataclass(frozen=True, slots=True)
class LiveKitDataMessage:
    """Typed data-channel message for LiveKit publishing."""
    event_type: EventType
    payload: JsonObject
    version: int = 1

    def to_json(self) -> JsonObject:
        return {
            "type": self.event_type.value,
            "v": self.version,
            "payload": self.payload,
        }


async def publish_data(room: object, message: LiveKitDataMessage) -> None:
    """
    Publish a JSON message over the LiveKit data channel.
    Supports both local participant and room-level publish methods.
    """
    try:
        payload = json.dumps(message.to_json()).encode("utf-8")
    except (TypeError, ValueError) as exc:
        logger.error("Failed to serialize data payload: %s", exc)
        return
    if hasattr(room, "local_participant") and hasattr(room.local_participant, "publish_data"):
        try:
            result = room.local_participant.publish_data(payload, reliable=True)
            if inspect.isawaitable(result):
                await result
            return
        except Exception as exc:
            logger.error("Failed to publish data via local participant: %s", exc)
    if hasattr(room, "publish_data"):
        try:
            result = room.publish_data(payload, reliable=True)
            if inspect.isawaitable(result):
                await result
            return
        except Exception as exc:
            logger.error("Failed to publish data via room: %s", exc)
    logger.warning("Room does not support publish_data")
