"""LiveKit transport adapters for data channel and voice/STT input."""

import asyncio
import json
import logging
import os
import time
from dataclasses import dataclass

from livekit.agents import JobContext
from livekit.agents import Agent

from agentv2.contracts import EventEnvelope
from agentv2.worker import PayloadHandler, RoomContext
from agentv2.worker.runner import TransportSession

logger = logging.getLogger(__name__)

try:
    from livekit.agents.voice import (
        AgentSession,
        AgentStateChangedEvent,
        SpeechCreatedEvent,
        UserInputTranscribedEvent,
    )
except Exception:  # pragma: no cover - fallback for older SDKs
    from livekit.agents import AgentSession

from livekit.plugins import openai, silero

DEFAULT_VOICE = os.getenv("AGENT_VOICE") or os.getenv("GREETER_VOICE", "marin")
DEFAULT_GREETING = os.getenv("AGENT_GREETING", "Hello")
DEFAULT_MIN_GAP_SEC = float(os.getenv("AGENT_MIN_TRANSCRIPT_GAP_SEC", "0"))
DEFAULT_MIN_TRANSCRIPT_CHARS = int(os.getenv("AGENT_MIN_TRANSCRIPT_CHARS", "1"))
DEFAULT_READY_TIMEOUT_SEC = float(os.getenv("AGENT_READY_TIMEOUT_SEC", "8"))


@dataclass(slots=True)
class LiveKitTransportSession(TransportSession):
    """
    Transport adapter that reads LiveKit data channel payloads.
    It subscribes to room data events and forwards payloads to the core.
    """
    ctx: JobContext

    async def connect(self) -> None:
        """Connect to the LiveKit room."""
        await self.ctx.connect()
        logger.info("LiveKit data transport connected")

    def get_context(self) -> RoomContext:
        """Provide room identity and metadata to the core."""
        room = self.ctx.room
        if room is None:
            raise RuntimeError("LiveKit job has no room context")
        return RoomContext(room_name=room.name, room_metadata=room.metadata)

    def on_payload(self, handler: PayloadHandler) -> None:
        """Subscribe to data channel events and enqueue payloads."""
        TransportSession.on_payload(self, handler)
        room = self.ctx.room
        if room is None:
            raise RuntimeError("LiveKit job has no room context")

        def _on_data(payload: object, *_args: object, **_kwargs: object) -> None:
            self.emit_payload(payload)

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


@dataclass(slots=True)
class LiveKitVoiceTransportSession(TransportSession):
    """
    Transport adapter that converts STT transcripts into core events.
    It starts a voice session, listens for transcript events, and enqueues
    normalized candidate messages for the core.
    """
    ctx: JobContext
    session: AgentSession
    agent_instructions: str = "You are a transcription bridge. Do not respond."
    greeting: str | None = DEFAULT_GREETING
    min_transcript_chars: int = DEFAULT_MIN_TRANSCRIPT_CHARS
    min_gap_sec: float = DEFAULT_MIN_GAP_SEC
    ready_timeout_sec: float = DEFAULT_READY_TIMEOUT_SEC
    _ready_for_input: bool = False
    _agent_speaking: bool = False
    _last_accepted_at: float = 0.0
    _linked_participant_id: str | None = None
    _local_participant_id: str | None = None
    _active_speech_count: int = 0

    async def connect(self) -> None:
        """Connect, start voice session, and register STT callbacks."""
        await self.ctx.connect()
        room = self.ctx.room
        if room is None:
            raise RuntimeError("LiveKit job has no room context")
        self._local_participant_id = getattr(room.local_participant, "identity", None)
        logger.info("Starting voice session for room: %s", room.name)

        self.session.on("user_input_transcribed")(self._on_transcribed)
        self.session.on("agent_state_changed")(self._on_agent_state)
        self.session.on("speech_created")(self._on_speech_created)
        self.session.on("error")(self._on_session_error)

        await self.session.start(
            agent=Agent(instructions=self.agent_instructions),
            room=room,
        )
        logger.info("Voice session started")
        await self._await_audio_subscription()
        self._ready_for_input = True
        await self._greet()

    def get_context(self) -> RoomContext:
        """Provide room identity and metadata to the core."""
        room = self.ctx.room
        if room is None:
            raise RuntimeError("LiveKit job has no room context")
        return RoomContext(room_name=room.name, room_metadata=room.metadata)

    def on_payload(self, handler: PayloadHandler) -> None:
        """Register the core handler for queued transcript payloads."""
        TransportSession.on_payload(self, handler)

    async def wait_forever(self) -> None:
        await asyncio.Event().wait()

    async def _greet(self) -> None:
        """Speak an initial greeting when joining the room."""
        if not self.greeting:
            return
        say = getattr(self.session, "say", None)
        if not callable(say):
            logger.error("Voice session does not support say() for greeting")
            return
        await say(self.greeting, allow_interruptions=False)
        logger.info("Greeting delivered")

    def _refresh_linked_participant(self) -> None:
        """Update the cached linked participant identity for speaker filtering."""
        room_io = self._get_room_io()
        linked = getattr(room_io, "linked_participant", None) if room_io else None
        identity = getattr(linked, "identity", None)
        if isinstance(identity, str) and identity != self._linked_participant_id:
            self._linked_participant_id = identity
            logger.info("Linked participant set to %s", identity)

    async def _await_audio_subscription(self) -> None:
        """Wait for audio output subscription so greetings are audible."""
        room_io = self._get_room_io()
        subscribed = getattr(room_io, "subscribed_fut", None) if room_io else None
        if subscribed is None:
            return
        try:
            await asyncio.wait_for(subscribed, timeout=self.ready_timeout_sec)
            logger.info("Audio output subscribed")
        except asyncio.TimeoutError:
            logger.warning("Timed out waiting for audio output subscription")
        self._refresh_linked_participant()

    def _get_room_io(self) -> object | None:
        try:
            return getattr(self.session, "room_io")
        except Exception:
            return None

    def _on_transcribed(self, event: UserInputTranscribedEvent) -> None:
        """
        Handle LiveKit user_input_transcribed events.

        Called by the LiveKit AgentSession whenever STT produces a transcript
        for the linked participant. We only act on final transcripts, filter
        by linked participant identity, and emit our internal EventEnvelope
        into the transport queue.

        Event payload shape (fixed by SDK):
        - transcript: str
        - is_final: bool
        - speaker_id: str | None
        - language: str | None
        """
        try:
            transcript, is_final = _extract_transcript(event)
            speaker_id = _extract_speaker_id(event)
            logger.info(
                "STT event received name=%s final=%s len=%s speaker_id=%s",
                "user_input_transcribed",
                is_final,
                len(transcript) if transcript else 0,
                speaker_id,
            )
            if not is_final or transcript is None:
                return
            text = transcript.strip()
            if not self._ready_for_input:
                logger.info("Ignored transcript: not ready for input")
                return
            self._refresh_linked_participant()
            if self._linked_participant_id is None:
                logger.info("Ignored transcript: no linked participant")
                return
            if self._local_participant_id and speaker_id == self._local_participant_id:
                logger.info("Ignored transcript: speaker is local participant")
                return
            if speaker_id and speaker_id != self._linked_participant_id:
                logger.info("Ignored transcript: speaker mismatch")
                return
            # if self._agent_speaking:
            #     logger.info("Ignored transcript: agent is speaking")
            #     return
            now = time.monotonic()
            if now - self._last_accepted_at < self.min_gap_sec:
                logger.info("Ignored transcript: within cooldown window")
                return
            if len(text) < self.min_transcript_chars:
                logger.info("Ignored transcript: below length threshold")
                return
            if not text:
                return
            self._last_accepted_at = now

            # Transport emits a JSON string payload; TransportSession enforces InboundPayload
            # (bytes | str | data carrier). The core/parser validate the envelope schema.
            payload = json.dumps(EventEnvelope.candidate_message(text).to_json())
            self.emit_payload(payload)
        except Exception:
            logger.exception("LiveKit transcript handler failed")

    def _on_agent_state(self, event: AgentStateChangedEvent) -> None:
        """
        Handle LiveKit agent_state_changed events.

        Called whenever the AgentSession changes state (initializing, listening,
        thinking, speaking). We use this to gate STT handling while the agent
        is speaking to avoid echo and self-triggered transcripts.

        AgentStateChangedEvent payload shape (fixed by SDK):
        - old_state: "initializing" | "idle" | "listening" | "thinking" | "speaking"
        - new_state: "initializing" | "idle" | "listening" | "thinking" | "speaking"
        """
        try:
            state = event.new_state
            if state == "speaking":
                self._agent_speaking = True
            elif self._active_speech_count == 0:
                self._agent_speaking = False
        except Exception:
            logger.exception("LiveKit agent_state handler failed")

    def _on_speech_created(self, event: SpeechCreatedEvent) -> None:
        """
        Handle LiveKit speech_created events.

        Called whenever a speech handle is created (say/generate_reply).
        We increment an in-flight speech counter and clear the speaking gate
        only after the handle completes, which is more reliable than state
        changes alone.

        SpeechCreatedEvent payload shape (fixed by SDK):
        - user_initiated: bool
        - source: "say" | "generate_reply"
        - speech_handle: SpeechHandle
        """
        try:
            handle = event.speech_handle
            add_done = getattr(handle, "add_done_callback", None)
            if not callable(add_done):
                return
            self._active_speech_count += 1
            self._agent_speaking = True

            def _on_done(_handle: object) -> None:
                self._active_speech_count = max(0, self._active_speech_count - 1)
                if self._active_speech_count == 0:
                    self._agent_speaking = False
                logger.info("Speech handle completed")

            add_done(_on_done)
        except Exception:
            logger.exception("LiveKit speech_created handler failed")

    def _on_session_error(self, event: object) -> None:
        """Log LiveKit session errors for STT/TTS diagnostics."""
        try:
            error = getattr(event, "error", None) or event
            logger.error("LiveKit session error: %s", error)
        except Exception:
            logger.exception("LiveKit session error handler failed")


def _extract_transcript(event: UserInputTranscribedEvent) -> tuple[str | None, bool]:
    """Extract transcript text and finality from the LiveKit event."""
    transcript = event.transcript
    is_final = event.is_final
    return _normalize_transcript(transcript, is_final)


def _extract_speaker_id(event: UserInputTranscribedEvent) -> str | None:
    """Extract speaker identity from the LiveKit event."""
    return event.speaker_id


def _normalize_transcript(transcript: object, is_final: object) -> tuple[str | None, bool]:
    """Normalize transcript types and finality."""
    if not isinstance(transcript, str):
        return None, False
    if is_final is None:
        return transcript, True
    return transcript, bool(is_final)


def build_default_voice_session() -> AgentSession:
    """Create the default LiveKit voice session with STT/TTS/VAD."""
    vad = silero.VAD.load()
    return AgentSession(
        stt=openai.STT(),
        tts=openai.TTS(voice=DEFAULT_VOICE),
        vad=vad,
        allow_interruptions=True,
    )
