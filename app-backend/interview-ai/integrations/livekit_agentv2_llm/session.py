from __future__ import annotations

import os

from livekit.agents import AgentSession
from livekit.plugins import openai, silero

DEFAULT_VOICE = os.getenv("AGENT_VOICE") or os.getenv("GREETER_VOICE", "marin")


def build_default_voice_session() -> AgentSession:
    """Create the default voice session (STT + TTS + VAD) without LLM."""
    vad = silero.VAD.load()
    return AgentSession(
        stt=openai.STT(),
        tts=openai.TTS(voice=DEFAULT_VOICE),
        vad=vad,
        allow_interruptions=False,
    )
