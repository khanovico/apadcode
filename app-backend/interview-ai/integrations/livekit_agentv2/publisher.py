from __future__ import annotations

import logging
from dataclasses import dataclass
from typing import Protocol

from agentv2.contracts import AgentResponse, EventType, agent_response_payload
from agentv2.worker import RoomContext
from agentv2.worker.publisher import ResponsePublisher
from integrations.livekit_agentv2.livekit_io import LiveKitDataMessage, publish_data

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
    """
    Adapter that speaks through a LiveKit AgentSession.
    Keeps TTS usage behind a simple async interface.
    """
    session: object
    allow_interruptions: bool = False

    async def say(self, text: str) -> object:
        say = getattr(self.session, "say", None)
        if not callable(say):
            raise RuntimeError("Session does not support say()")
        return await say(text, allow_interruptions=self.allow_interruptions)


@dataclass(frozen=True, slots=True)
class LiveKitResponsePublisher(ResponsePublisher):
    """
    Publish responses via TTS and optional data channel payloads.
    The data channel payload is useful for UI hints or telemetry.
    """
    room_provider: RoomProvider
    speaker: SpeechEmitter | None = None

    async def publish(self, context: RoomContext, response: AgentResponse) -> None:
        """Speak the response and publish a structured payload to the room."""
        _ = context
        logger.info("Publishing agent response")
        try:
            await self._speak(response.speak)
        except Exception:
            logger.exception("Failed to speak agent response")
        room = self.room_provider()
        if room is None:
            logger.error("Room not available for publishing data")
            return
        message = LiveKitDataMessage(
            event_type=EventType.AGENT_RESPONSE,
            payload=agent_response_payload(response),
            version=DATA_VERSION,
        )
        try:
            await publish_data(room, message)
        except Exception:
            logger.exception("Failed to publish agent response payload")

    async def _speak(self, text: str) -> None:
        if not self.speaker:
            return
        message = text.strip()
        if not message:
            return
        logger.info(f"Speaking agent response {message}")
        await self.speaker.say(message)
