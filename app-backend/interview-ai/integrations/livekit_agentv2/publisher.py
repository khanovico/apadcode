from __future__ import annotations

import json
import logging
import inspect
from dataclasses import dataclass
from typing import Protocol

from agentv2.contracts import AgentResponse, EventType
from agentv2.worker import RoomContext
from agentv2.worker.publisher import ResponsePublisher

logger = logging.getLogger(__name__)

DATA_VERSION = 1


class RoomProvider(Protocol):
    def __call__(self) -> object | None:
        ...


class SpeechEmitter(Protocol):
    async def say(self, text: str) -> object:
        ...


@dataclass(frozen=True, slots=True)
class SessionSpeaker(SpeechEmitter):
    session: object
    allow_interruptions: bool = True

    async def say(self, text: str) -> object:
        say = getattr(self.session, "say", None)
        if not callable(say):
            raise RuntimeError("Session does not support say()")
        return await say(text, allow_interruptions=self.allow_interruptions)


@dataclass(frozen=True, slots=True)
class LiveKitResponsePublisher(ResponsePublisher):
    room_provider: RoomProvider
    speaker: SpeechEmitter | None = None

    async def publish(self, context: RoomContext, response: AgentResponse) -> None:
        _ = context
        logger.info("Publishing agent response")
        await self._speak(response.speak)
        room = self.room_provider()
        if room is None:
            logger.error("Room not available for publishing data")
            return
        payload = {
            "type": EventType.AGENT_RESPONSE.value,
            "v": DATA_VERSION,
            "payload": {
                "speak": response.speak,
                "log_summary": response.log_summary,
                "stage_update": _stage_payload(response),
                "system_hints": response.system_hints,
            },
        }
        await _publish_data(room, payload)

    async def _speak(self, text: str) -> None:
        if not self.speaker:
            return
        message = text.strip()
        if not message:
            return
        logger.info("Speaking agent response")
        await self.speaker.say(message)


def _stage_payload(response: AgentResponse) -> dict[str, str] | None:
    if response.stage_update is None:
        return None
    return {
        "global_stage": response.stage_update.global_stage.value,
        "problem_stage": response.stage_update.problem_stage.value,
        "active_problem_id": response.stage_update.active_problem_id,
    }


async def _publish_data(room: object, message: dict[str, object]) -> None:
    payload = json.dumps(message).encode("utf-8")
    if hasattr(room, "local_participant") and hasattr(room.local_participant, "publish_data"):
        try:
            result = room.local_participant.publish_data(payload, reliable=True)
            if inspect.isawaitable(result):
                await result
            return
        except Exception as exc:
            logger.error(f"Failed to publish data via local participant: {exc}")
    if hasattr(room, "publish_data"):
        try:
            result = room.publish_data(payload, reliable=True)
            if inspect.isawaitable(result):
                await result
            return
        except Exception as exc:
            logger.error(f"Failed to publish data via room: {exc}")
    logger.warning("Room does not support publish_data")
