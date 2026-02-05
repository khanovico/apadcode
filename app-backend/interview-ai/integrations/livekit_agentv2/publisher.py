from __future__ import annotations

import json
import logging
from dataclasses import dataclass
from typing import Protocol

from agentv2.contracts import AgentResponse
from agentv2.worker import RoomContext
from agentv2.worker.publisher import ResponsePublisher

logger = logging.getLogger(__name__)

DATA_VERSION = 1


class RoomProvider(Protocol):
    def __call__(self) -> object | None:
        ...


@dataclass(frozen=True, slots=True)
class LiveKitResponsePublisher(ResponsePublisher):
    room_provider: RoomProvider

    def publish(self, context: RoomContext, response: AgentResponse) -> None:
        _ = context
        room = self.room_provider()
        if room is None:
            logger.error("Room not available for publishing data")
            return
        payload = {
            "type": "agent_response",
            "v": DATA_VERSION,
            "payload": {
                "speak": response.speak,
                "log_summary": response.log_summary,
                "stage_update": _stage_payload(response),
                "system_hints": response.system_hints,
            },
        }
        _publish_data(room, payload)


def _stage_payload(response: AgentResponse) -> dict[str, str] | None:
    if response.stage_update is None:
        return None
    return {
        "global_stage": response.stage_update.global_stage.value,
        "problem_stage": response.stage_update.problem_stage.value,
        "active_problem_id": response.stage_update.active_problem_id,
    }


def _publish_data(room: object, message: dict[str, object]) -> None:
    payload = json.dumps(message).encode("utf-8")
    if hasattr(room, "local_participant") and hasattr(room.local_participant, "publish_data"):
        try:
            room.local_participant.publish_data(payload, reliable=True)
            return
        except Exception as exc:
            logger.error(f"Failed to publish data via local participant: {exc}")
    if hasattr(room, "publish_data"):
        try:
            room.publish_data(payload, reliable=True)
            return
        except Exception as exc:
            logger.error(f"Failed to publish data via room: {exc}")
    logger.warning("Room does not support publish_data")
