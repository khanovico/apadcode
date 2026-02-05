from __future__ import annotations

import inspect
import json
import logging

logger = logging.getLogger(__name__)


async def publish_data(room: object, message: dict[str, object]) -> None:
    """
    Publish a JSON message over the LiveKit data channel.
    Supports both local participant and room-level publish methods.
    """
    payload = json.dumps(message).encode("utf-8")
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
