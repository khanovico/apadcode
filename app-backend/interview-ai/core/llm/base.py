from __future__ import annotations

from typing import Protocol, TypeVar

from pydantic import BaseModel


class LLMEmptyContentError(RuntimeError):
    """
    Raised when the LLM request succeeds but returns no usable text content.

    This is treated as a soft generation failure by higher-level interviewer
    logic, which can safely fall back to deterministic responses.
    """


class LLMStructuredOutputError(RuntimeError):
    """
    Raised when a structured-output request returns no parsed object.

    This indicates the model call succeeded at transport level but did not
    produce a valid schema-conforming payload.
    """


class TextGenerator(Protocol):
    """
    Minimal async interface for generating a short response from an LLM.

    Providers (OpenAI, Anthropic, etc.) should implement this protocol so
    agent logic can remain provider-agnostic.
    """

    async def generate(self, *, system_prompt: str, user_prompt: str) -> str:
        ...


StructuredModelT = TypeVar("StructuredModelT", bound=BaseModel)


class StructuredTextGenerator(Protocol):
    """
    Optional extension for providers that support strict schema-based output.

    Implementations should call model APIs that enforce JSON schema and return
    an instance of the provided pydantic model type.
    """

    async def generate_structured(
        self,
        *,
        system_prompt: str,
        user_prompt: str,
        response_model: type[StructuredModelT],
    ) -> StructuredModelT:
        ...
