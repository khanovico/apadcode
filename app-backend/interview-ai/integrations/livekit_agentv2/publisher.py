from __future__ import annotations

import logging
import asyncio
import os
from dataclasses import dataclass, field
from typing import Protocol

from agentv2.contracts import (
    AgentResponse,
    EventType,
    StructuredAgentOutput,
    agent_response_payload,
)
from agentv2.worker import RoomContext
from agentv2.worker.publisher import ResponsePublisher
from integrations.livekit_agentv2.livekit_io import LiveKitDataMessage, publish_data
from agentv2.tools import tool_event_from_call

logger = logging.getLogger(__name__)

DATA_VERSION = 1


class RoomProvider(Protocol):
    def __call__(self) -> object | None:
        ...


class SpeechEmitter(Protocol):
    async def say(self, text: str) -> object:
        ...
    async def interrupt(self) -> None:
        ...


DEFAULT_SPEECH_TIMEOUT_SEC = float(os.getenv("AGENT_SPEECH_TIMEOUT_SEC", "30"))


@dataclass(slots=True)
class SpeechQueue:
    """Serialize speech playback so core processing never blocks on TTS."""
    speaker: SpeechEmitter
    max_pending: int = 8
    speech_timeout_sec: float = DEFAULT_SPEECH_TIMEOUT_SEC
    _queue: asyncio.Queue[str] = field(init=False)
    _task: asyncio.Task[None] | None = field(default=None, init=False)

    def __post_init__(self) -> None:
        self._queue = asyncio.Queue(maxsize=self.max_pending)

    def start(self) -> None:
        if self._task is not None:
            return
        self._task = asyncio.create_task(self._run())

    async def enqueue(self, text: str) -> None:
        message = text.strip()
        if not message:
            return
        self.start()
        await self._queue.put(message)

    async def _run(self) -> None:
        while True:
            message = await self._queue.get()
            try:
                logger.info("Speaking agent response")
                handle = await self.speaker.say(message)
                await self._wait_for_playout(handle)
                logger.info("Speech completed")
            except Exception:
                logger.exception("Speech failed")
            finally:
                self._queue.task_done()

    async def _wait_for_playout(self, handle: object) -> None:
        waiter = getattr(handle, "wait_for_playout", None)
        if not callable(waiter):
            return
        if self.speech_timeout_sec <= 0:
            await waiter()
            return
        try:
            await asyncio.wait_for(waiter(), timeout=self.speech_timeout_sec)
        except asyncio.TimeoutError:
            logger.error(
                "Speech timed out after %.1fs; forcing interruption",
                self.speech_timeout_sec,
            )
            await self._force_interrupt(handle)

    async def _force_interrupt(self, handle: object) -> None:
        interrupt = getattr(handle, "interrupt", None)
        if callable(interrupt):
            try:
                interrupt(force=True)
            except Exception:
                logger.exception("Failed to force-interrupt speech handle")
        try:
            await self.speaker.interrupt()
        except Exception:
            logger.exception("Failed to interrupt speaker")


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
        return say(text, allow_interruptions=self.allow_interruptions)

    async def interrupt(self) -> None:
        interrupt = getattr(self.session, "interrupt", None)
        if not callable(interrupt):
            return
        await interrupt(force=True)


@dataclass(frozen=True, slots=True)
class LiveKitResponsePublisher(ResponsePublisher):
    """
    Publish responses via TTS and optional data channel payloads.
    The data channel payload is useful for UI hints or telemetry.
    """
    room_provider: RoomProvider
    speaker: SpeechEmitter | None = None
    _speech_queue: SpeechQueue | None = field(default=None, init=False, repr=False)

    async def publish(self, context: RoomContext, response: AgentResponse) -> None:
        """Speak the response and publish a structured payload to the room."""
        _ = context
        logger.info("Publishing agent response")
        await self._enqueue_speech(response.speak)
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
            await self._publish_tool_calls(room, response)
            await publish_data(room, message)
        except Exception:
            logger.exception("Failed to publish agent response payload")

    async def _enqueue_speech(self, text: str) -> None:
        if not self.speaker:
            return
        queue = self._get_speech_queue()
        try:
            await queue.enqueue(text)
        except Exception:
            logger.exception("Failed to queue speech")

    def _get_speech_queue(self) -> SpeechQueue:
        queue = self._speech_queue
        if queue is None:
            queue = SpeechQueue(self.speaker)
            object.__setattr__(self, "_speech_queue", queue)
        return queue

    async def _publish_tool_calls(self, room: object, response: AgentResponse) -> None:
        structured_output = self._extract_structured_output(response)
        if structured_output is None or not structured_output.tool_calls:
            return
        for tool_call in structured_output.tool_calls:
            try:
                event_type, payload = tool_event_from_call(
                    tool_name=tool_call.name,
                    arguments=tool_call.arguments,
                )
                await publish_data(
                    room,
                    LiveKitDataMessage(
                        event_type=event_type,
                        payload=payload,
                        version=DATA_VERSION,
                    ),
                )
            except Exception:
                logger.exception("Failed to publish tool call %s", tool_call.name)

    @staticmethod
    def _extract_structured_output(response: AgentResponse) -> StructuredAgentOutput | None:
        if response.system_hints is None:
            return None
        raw_output = response.system_hints.get("agent_output")
        if raw_output is None:
            return None
        try:
            return StructuredAgentOutput.from_json(raw_output)
        except Exception:
            logger.exception("Failed to parse structured output for tool dispatch")
            return None
