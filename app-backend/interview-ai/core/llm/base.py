from __future__ import annotations

from typing import Protocol


class LLMEmptyContentError(RuntimeError):
    """
    Raised when the LLM request succeeds but returns no usable text content.

    This is treated as a soft generation failure by higher-level interviewer
    logic, which can safely fall back to deterministic responses.
    """


class TextGenerator(Protocol):
    """
    Minimal async interface for generating a short response from an LLM.

    Providers (OpenAI, Anthropic, etc.) should implement this protocol so
    agent logic can remain provider-agnostic.
    """

    async def generate(self, *, system_prompt: str, user_prompt: str) -> str:
        ...
