from __future__ import annotations

import asyncio
import json
import logging
import os
from dataclasses import dataclass

from livekit.agents import JobContext
from livekit.agents import Agent

from agentv2.contracts import EventType
from agentv2.worker import PayloadHandler, RoomContext
from agentv2.worker.runner import TransportSession

logger = logging.getLogger(__name__)

try:
    from livekit.agents.voice import AgentSession
except Exception:  # pragma: no cover - fallback for older SDKs
    from livekit.agents import AgentSession

from livekit.plugins import openai, silero

DEFAULT_VOICE = os.getenv("AGENT_VOICE") or os.getenv("GREETER_VOICE", "marin")
DEFAULT_GREETING = os.getenv("AGENT_GREETING", "Hello")


@dataclass(slots=True)
class LiveKitTransportSession(TransportSession):
    ctx: JobContext
    _handler: PayloadHandler | None = None
    _queue: asyncio.Queue[object] | None = None
    _consumer: asyncio.Task[None] | None = None

    async def connect(self) -> None:
        await self.ctx.connect()
        logger.info("LiveKit data transport connected")

    def get_context(self) -> RoomContext:
        room = self.ctx.room
        if room is None:
            raise RuntimeError("LiveKit job has no room context")
        return RoomContext(room_name=room.name, room_metadata=room.metadata)

    def on_payload(self, handler: PayloadHandler) -> None:
        self._handler = handler
        self._ensure_consumer()
        room = self.ctx.room
        if room is None:
            raise RuntimeError("LiveKit job has no room context")

        def _on_data(payload: object, *_args: object, **_kwargs: object) -> None:
            self._enqueue(payload)

        if hasattr(room, "on"):
            try:
                room.on("data_received", _on_data)
                logger.info("Subscribed to LiveKit data_received events")
                return
            except Exception as exc:
                logger.error(f"Failed to subscribe to data_received events: {exc}")
        logger.warning("Room does not support data event subscriptions")

    async def wait_forever(self) -> None:
        await asyncio.Event().wait()

    def _ensure_consumer(self) -> None:
        if self._consumer is not None:
            return
        try:
            loop = asyncio.get_running_loop()
        except RuntimeError as exc:
            raise RuntimeError("LiveKit transport requires a running event loop") from exc
        self._queue = asyncio.Queue()
        self._consumer = loop.create_task(self._consume())
        self._consumer.add_done_callback(_log_task_error)

    def _enqueue(self, payload: object) -> None:
        if self._queue is None:
            return
        try:
            self._queue.put_nowait(payload)
        except Exception as exc:
            logger.error(f"Failed to enqueue payload: {exc}")

    async def _consume(self) -> None:
        if self._handler is None or self._queue is None:
            return
        while True:
            payload = await self._queue.get()
            await self._handler(payload)


@dataclass(slots=True)
class LiveKitVoiceTransportSession(TransportSession):
    ctx: JobContext
    session: AgentSession
    agent_instructions: str = "You are a transcription bridge. Do not respond."
    greeting: str | None = DEFAULT_GREETING
    _handler: PayloadHandler | None = None
    _queue: asyncio.Queue[object] | None = None
    _consumer: asyncio.Task[None] | None = None

    async def connect(self) -> None:
        await self.ctx.connect()
        room = self.ctx.room
        if room is None:
            raise RuntimeError("LiveKit job has no room context")
        logger.info("Starting voice session for room: %s", room.name)

        def _on_transcribed(event: object, event_name: str) -> None:
            transcript, is_final = _extract_transcript(event)
            logger.info(
                "STT event received name=%s final=%s len=%s",
                event_name,
                is_final,
                len(transcript) if transcript else 0,
            )
            if not is_final or transcript is None:
                return
            text = transcript.strip()
            if not text:
                return
            payload = json.dumps(
                {
                    "type": EventType.CANDIDATE_MESSAGE.value,
                    "payload": {"text": text},
                }
            )
            self._enqueue(payload)

        for event_name in (
            "user_input_transcribed",
            "speech_transcribed",
            "transcript_received",
        ):
            self.session.on(event_name)(lambda event, name=event_name: _on_transcribed(event, name))

        await self.session.start(
            agent=Agent(instructions=self.agent_instructions),
            room=room,
        )
        logger.info("Voice session started")
        await self._greet()

    def get_context(self) -> RoomContext:
        room = self.ctx.room
        if room is None:
            raise RuntimeError("LiveKit job has no room context")
        return RoomContext(room_name=room.name, room_metadata=room.metadata)

    def on_payload(self, handler: PayloadHandler) -> None:
        self._handler = handler
        self._ensure_consumer()

    async def wait_forever(self) -> None:
        await asyncio.Event().wait()

    def _ensure_consumer(self) -> None:
        if self._consumer is not None:
            return
        try:
            loop = asyncio.get_running_loop()
        except RuntimeError as exc:
            raise RuntimeError("LiveKit transport requires a running event loop") from exc
        self._queue = asyncio.Queue()
        self._consumer = loop.create_task(self._consume())
        self._consumer.add_done_callback(_log_task_error)
        logger.debug("Voice transport consumer started")

    def _enqueue(self, payload: object) -> None:
        if self._queue is None:
            return
        try:
            self._queue.put_nowait(payload)
            logger.debug("Enqueued candidate payload")
        except Exception as exc:
            logger.error(f"Failed to enqueue payload: {exc}")

    async def _consume(self) -> None:
        if self._handler is None or self._queue is None:
            return
        while True:
            payload = await self._queue.get()
            logger.debug("Dispatching candidate payload")
            await self._handler(payload)

    async def _greet(self) -> None:
        if not self.greeting:
            return
        say = getattr(self.session, "say", None)
        if not callable(say):
            logger.error("Voice session does not support say() for greeting")
            return
        await say(self.greeting, allow_interruptions=True)
        logger.info("Greeting delivered")


def _log_task_error(task: asyncio.Task[None]) -> None:
    try:
        task.result()
    except asyncio.CancelledError:
        return
    except Exception as exc:
        logger.error(f"Background task failed: {exc}")


def _extract_transcript(event: object) -> tuple[str | None, bool]:
    if isinstance(event, dict):
        transcript = event.get("transcript") or event.get("text")
        is_final = event.get("is_final")
        if is_final is None:
            is_final = event.get("final")
        return _normalize_transcript(transcript, is_final)
    transcript = getattr(event, "transcript", None) or getattr(event, "text", None)
    is_final = getattr(event, "is_final", None)
    if is_final is None:
        is_final = getattr(event, "final", None)
    return _normalize_transcript(transcript, is_final)


def _normalize_transcript(transcript: object, is_final: object) -> tuple[str | None, bool]:
    if not isinstance(transcript, str):
        return None, False
    if is_final is None:
        return transcript, True
    return transcript, bool(is_final)


def build_default_voice_session() -> AgentSession:
    return AgentSession(
        stt=openai.STT(),
        tts=openai.TTS(voice=DEFAULT_VOICE),
        vad=silero.VAD.load(),
        allow_interruptions=True,
    )
