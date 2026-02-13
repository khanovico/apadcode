from __future__ import annotations

from dataclasses import dataclass
from typing import AsyncIterator, Generic, Protocol, TypeVar

from pydantic import BaseModel

StructuredModelT = TypeVar("StructuredModelT", bound=BaseModel)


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


@dataclass(frozen=True, slots=True)
class StructuredStreamDelta:
    """
    Incremental visible-text token delta from a streaming structured call.

    This is emitted while the model is generating output so downstream
    components (for example, streaming TTS) can start early without waiting
    for final schema parsing.
    """

    text: str


@dataclass(frozen=True, slots=True)
class StructuredStreamFinal(Generic[StructuredModelT]):
    """
    Finalized structured payload from a streaming generation call.

    Emitted once at stream completion, after the provider SDK has produced
    and validated a parsed object against `response_model`.
    """

    parsed: StructuredModelT
    full_text: str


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


class StructuredStreamingTextGenerator(Protocol):
    """
    Optional extension for providers that support streaming + strict schema.

    The stream emits zero or more `StructuredStreamDelta` events and exactly
    one `StructuredStreamFinal` event on success.
    """

    async def generate_structured_stream(
        self,
        *,
        system_prompt: str,
        user_prompt: str,
        response_model: type[StructuredModelT],
    ) -> AsyncIterator[StructuredStreamDelta | StructuredStreamFinal[StructuredModelT]]:
        ...
