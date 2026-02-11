from __future__ import annotations

import os

from livekit.agents import AgentSession
from livekit.plugins import openai, silero
from livekit.plugins import cartesia
from core.env_parser import EnvParser

DEFAULT_VOICE = os.getenv("AGENT_VOICE") or os.getenv("GREETER_VOICE", "marin")


def resolve_allow_interruptions() -> bool:
    """
    Resolve the single interruption policy source for AgentV2 livekit sessions.

    This value is reused for both:
    - AgentSession-level interruption handling
    - Agent-level speech scheduling behavior
    """
    return EnvParser.bool("AGENT_ALLOW_INTERRUPTIONS", True)


def build_default_voice_session(*, allow_interruptions: bool | None = None) -> AgentSession:
    """Create the default voice session (STT + TTS + VAD)."""
    if allow_interruptions is None:
        allow_interruptions = resolve_allow_interruptions()
    vad = silero.VAD.load()
    return AgentSession(
        stt=openai.STT(),
        tts=cartesia.TTS(),
        vad=vad,
        allow_interruptions=allow_interruptions,
    )
