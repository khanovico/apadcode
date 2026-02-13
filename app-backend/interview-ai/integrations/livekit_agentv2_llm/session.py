from __future__ import annotations

import os

from livekit.agents import AgentSession, tokenize
from livekit.agents.tokenize import token_stream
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


class _LowLatencySentenceTokenizer(tokenize.tokenizer.SentenceTokenizer):
    """
    SentenceTokenizer-compatible adapter tuned for low-latency streaming TTS.

    Why this exists:
    - Cartesia's default sentence tokenizer prefers full sentence boundaries.
    - With streamed LLM deltas, waiting for sentence boundaries can defer
      first audio until much later in the turn.
    - This adapter emits short word groups instead, allowing audio generation
      to start earlier while still keeping chunks human-readable.
    """

    def __init__(self, *, words_per_chunk: int) -> None:
        self._words_per_chunk = max(1, words_per_chunk)
        self._punctuations = set(tokenize.tokenizer.PUNCTUATIONS)
        self._word_tokenizer = tokenize.basic.WordTokenizer(
            ignore_punctuation=False,
            retain_format=False,
        )

    def tokenize(self, text: str, *, language: str | None = None) -> list[str]:
        words = self._word_tokenizer.tokenize(text, language=language)
        if not words:
            return []
        return [
            self._format_chunk(words[i : i + self._words_per_chunk])
            for i in range(0, len(words), self._words_per_chunk)
        ]

    def stream(self, *, language: str | None = None) -> tokenize.tokenizer.SentenceStream:
        return token_stream.BufferedSentenceStream(
            tokenizer=lambda text: self.tokenize(text, language=language),
            min_token_len=1,
            min_ctx_len=1,
        )

    def _format_chunk(self, words: list[str]) -> str:
        """
        Join word tokens while avoiding space before standalone punctuation.
        """
        if not words:
            return ""
        out = words[0]
        for word in words[1:]:
            if word in self._punctuations:
                out += word
            else:
                out += f" {word}"
        return out


def _build_cartesia_tokenizer() -> _LowLatencySentenceTokenizer:
    words_per_chunk = max(1, EnvParser.int("CARTESIA_STREAM_WORDS_PER_CHUNK", 2))
    return _LowLatencySentenceTokenizer(words_per_chunk=words_per_chunk)


def build_default_voice_session(*, allow_interruptions: bool | None = None) -> AgentSession:
    """Create the default voice session (STT + TTS + VAD)."""
    if allow_interruptions is None:
        allow_interruptions = resolve_allow_interruptions()
    vad = silero.VAD.load()
    return AgentSession(
        stt=openai.STT(),
        tts=cartesia.TTS(tokenizer=_build_cartesia_tokenizer()),
        vad=vad,
        allow_interruptions=allow_interruptions,
    )
