from __future__ import annotations

import asyncio
from dataclasses import dataclass, field
import logging
from typing import AsyncIterator, Mapping, Sequence

from openai import APIConnectionError, APITimeoutError, AsyncOpenAI

from core.env_parser import EnvParser
from core.llm.base import (
    LLMEmptyContentError,
    LLMStructuredOutputError,
    StructuredModelT,
    StructuredStreamingTextGenerator,
    StructuredStreamDelta,
    StructuredStreamFinal,
    StructuredTextGenerator,
    TextGenerator,
)
from core.llm.langsmith import traceable, wrap_openai_client

logger = logging.getLogger(__name__)


@dataclass(frozen=True, slots=True)
class OpenAIModelRequestProfile:
    """
    Model-family request policy for OpenAI Chat Completions parameters.

    This avoids request-shape trial-and-error by deciding parameter names and
    optional fields before the API call based on known model family behavior.
    """

    name: str
    use_max_completion_tokens: bool
    allow_temperature_override: bool


@dataclass(slots=True)
class OpenAITextGenerator(TextGenerator, StructuredTextGenerator, StructuredStreamingTextGenerator):
    """
    OpenAI Chat Completions-backed text generator.

    This stays transport-agnostic and is used by interviewer logic to
    produce spoken text without coupling to LiveKit session APIs.
    """

    model: str = field(default_factory=lambda: EnvParser.str("AGENT_LLM_MODEL", "gpt-4o"))
    temperature: float = field(default_factory=lambda: EnvParser.float("AGENT_LLM_TEMPERATURE", 0.2))
    max_tokens: int = field(default_factory=lambda: EnvParser.int("AGENT_LLM_MAX_TOKENS", 4096))
    min_completion_tokens: int = field(
        default_factory=lambda: EnvParser.int("MODEL_MIN_COMPLETION_TOKENS", 4096)
    )
    stream_connect_retries: int = field(
        default_factory=lambda: max(0, EnvParser.int("AGENT_LLM_STREAM_CONNECT_RETRIES", 1))
    )
    stream_retry_backoff_ms: int = field(
        default_factory=lambda: max(0, EnvParser.int("AGENT_LLM_STREAM_RETRY_BACKOFF_MS", 300))
    )
    client: AsyncOpenAI = field(default_factory=AsyncOpenAI)

    @property
    def provider(self) -> str:
        return "openai"

    def __post_init__(self) -> None:
        # Optional LangSmith tracing for OpenAI requests.
        self.client = wrap_openai_client(self.client)
        profile = self._request_profile(self.model)
        logger.info(
            (
                "Text generator initialized provider=%s model=%s profile=%s "
                "max_tokens=%s min_completion_tokens=%s"
            ),
            self.provider,
            self.model,
            profile.name,
            self.max_tokens,
            self.min_completion_tokens,
        )

    @traceable(name="agentv2.llm.generate")
    async def generate(self, *, system_prompt: str, user_prompt: str) -> str:
        messages = [
            {"role": "system", "content": system_prompt},
            {"role": "user", "content": user_prompt},
        ]
        request_kwargs = self._build_request_kwargs(messages)
        for attempt in (1, 2):
            response = await self.client.chat.completions.create(**request_kwargs)
            if not response.choices:
                raise RuntimeError("LLM returned no choices")
            content = self._extract_content(response)
            if content is not None:
                return content
            diagnostics = self._empty_content_diagnostics(response)
            if attempt == 1:
                logger.warning(
                    "LLM returned empty content; retrying once model=%s diagnostics=%s",
                    self.model,
                    diagnostics,
                )
                continue
            raise LLMEmptyContentError(
                f"LLM returned empty content ({diagnostics})"
            )
        raise RuntimeError("LLM generation retry loop failed unexpectedly")

    @traceable(name="agentv2.llm.generate_structured")
    async def generate_structured(
        self,
        *,
        system_prompt: str,
        user_prompt: str,
        response_model: type[StructuredModelT],
    ) -> StructuredModelT:
        """
        Generate strict typed output via OpenAI parse API.

        This uses `chat.completions.parse(...)` so schema enforcement happens
        at the model API boundary not ad-hoc text parsing.
        """
        messages = [
            {"role": "system", "content": system_prompt},
            {"role": "user", "content": user_prompt},
        ]
        request_kwargs = self._build_request_kwargs(messages)
        request_kwargs["response_format"] = response_model
        response = await self.client.chat.completions.parse(**request_kwargs)
        if not response.choices:
            raise RuntimeError("LLM returned no choices")
        message = response.choices[0].message
        parsed = getattr(message, "parsed", None)
        if isinstance(parsed, response_model):
            return parsed
        refusal = getattr(message, "refusal", None)
        raise LLMStructuredOutputError(
            f"LLM did not return parsed structured output; refusal={refusal}"
        )

    @traceable(name="agentv2.llm.generate_structured_stream")
    async def generate_structured_stream(
        self,
        *,
        system_prompt: str,
        user_prompt: str,
        response_model: type[StructuredModelT],
    ) -> AsyncIterator[StructuredStreamDelta | StructuredStreamFinal[StructuredModelT]]:
        """
        Stream visible text deltas and finish with one parsed structured result.

        This uses a single OpenAI streaming request so callers can start
        downstream work from deltas while still receiving one strict parsed
        object at completion.
        """

        messages = [
            {"role": "system", "content": system_prompt},
            {"role": "user", "content": user_prompt},
        ]
        request_kwargs = self._build_request_kwargs(messages)
        request_kwargs["response_format"] = response_model

        max_attempts = self.stream_connect_retries + 1
        for attempt in range(1, max_attempts + 1):
            accumulated_text = ""
            saw_first_delta = False
            try:
                async with self.client.chat.completions.stream(**request_kwargs) as stream:
                    async for event in stream:
                        delta, _ = self._stream_text_delta(
                            event=event,
                            accumulated_text=accumulated_text,
                        )
                        if not delta:
                            continue
                        saw_first_delta = True
                        accumulated_text += delta
                        yield StructuredStreamDelta(text=delta)

                    completion = await stream.get_final_completion()
            except (APITimeoutError, APIConnectionError) as exc:
                # Retry only when the failure happened before any visible delta.
                # Once deltas are emitted, retry could duplicate spoken content.
                if saw_first_delta or attempt >= max_attempts:
                    raise
                backoff_ms = self.stream_retry_backoff_ms * attempt
                logger.warning(
                    (
                        "LLM structured stream connect failed model=%s attempt=%s/%s "
                        "retrying_in_ms=%s error=%s"
                    ),
                    self.model,
                    attempt,
                    max_attempts,
                    backoff_ms,
                    type(exc).__name__,
                )
                if backoff_ms > 0:
                    await asyncio.sleep(backoff_ms / 1000.0)
                continue

            if not completion.choices:
                raise RuntimeError("LLM returned no choices")

            message = completion.choices[0].message
            parsed = getattr(message, "parsed", None)
            if not isinstance(parsed, response_model):
                refusal = getattr(message, "refusal", None)
                raise LLMStructuredOutputError(
                    f"LLM did not return parsed structured output; refusal={refusal}"
                )

            final_text = accumulated_text.strip()
            if not final_text:
                fallback_text = self._normalize_content(getattr(message, "content", None))
                if fallback_text:
                    final_text = fallback_text

            yield StructuredStreamFinal(parsed=parsed, full_text=final_text)
            return

    @staticmethod
    def _stream_text_delta(*, event: object, accumulated_text: str) -> tuple[str, str | None]:
        """
        Extract newly generated visible text from a stream event.

        We prefer provider-native deltas (`content.delta`) but also support
        fallback extraction from `content.done` and chunk snapshots because
        some structured-output paths may not emit per-token content deltas.
        """
        event_type = getattr(event, "type", None)

        if event_type == "content.delta":
            delta = getattr(event, "delta", None)
            if isinstance(delta, str) and delta:
                return delta, "content.delta"
            snapshot = getattr(event, "snapshot", None)
            if isinstance(snapshot, str) and snapshot.startswith(accumulated_text):
                return snapshot[len(accumulated_text) :], "content.delta.snapshot"
            return "", None

        if event_type == "content.done":
            content = getattr(event, "content", None)
            if isinstance(content, str) and content:
                if content.startswith(accumulated_text):
                    return content[len(accumulated_text) :], "content.done"
                if not accumulated_text:
                    return content, "content.done"
            return "", None

        if event_type == "chunk":
            snapshot_text = OpenAITextGenerator._snapshot_content_text(getattr(event, "snapshot", None))
            if snapshot_text.startswith(accumulated_text):
                return snapshot_text[len(accumulated_text) :], "chunk.snapshot"

        return "", None

    @staticmethod
    def _snapshot_content_text(snapshot: object) -> str:
        """
        Read current visible assistant content from a chunk snapshot object.
        """
        choices = getattr(snapshot, "choices", None)
        if not isinstance(choices, Sequence) or not choices:
            return ""
        first_choice = choices[0]
        message = getattr(first_choice, "message", None)
        content = getattr(message, "content", None) if message is not None else None
        return content if isinstance(content, str) else ""

    def _build_request_kwargs(self, messages: list[dict[str, str]]) -> dict[str, object]:
        """
        Build model-family-specific request kwargs for Chat Completions.

        Rules:
        - Reasoning/newer families (gpt-5, o1/o3/o4) use
          `max_completion_tokens` and default temperature behavior.
        - Legacy/permissive families keep `max_tokens` and explicit
          temperature override.
        """

        profile = self._request_profile(self.model)
        kwargs: dict[str, object] = {
            "model": self.model,
            "messages": messages,
        }
        if profile.use_max_completion_tokens:
            # Reasoning/strict families can spend completion budget on internal
            # reasoning and return no visible text if the budget is too small.
            # Use a safer minimum for these families.
            kwargs["max_completion_tokens"] = max(
                self.max_tokens,
                self.min_completion_tokens,
            )
        else:
            kwargs["max_tokens"] = self.max_tokens
        if profile.allow_temperature_override:
            kwargs["temperature"] = self.temperature
        return kwargs

    @staticmethod
    def _request_profile(model_name: str) -> OpenAIModelRequestProfile:
        normalized = model_name.strip().lower()
        if normalized.startswith(("gpt-5", "o1", "o3", "o4")):
            return OpenAIModelRequestProfile(
                name="reasoning_strict",
                use_max_completion_tokens=True,
                allow_temperature_override=False,
            )
        return OpenAIModelRequestProfile(
            name="chat_default",
            use_max_completion_tokens=False,
            allow_temperature_override=True,
        )

    @staticmethod
    def _extract_content(response: object) -> str | None:
        """
        Extract first non-empty textual content from chat completion response.

        This method is resilient to minor response-shape differences and checks:
        - `choice.message.content` as plain string.
        - structured content parts represented as mappings/sequences.
        - every choice in order, not just index 0.
        """

        choices = getattr(response, "choices", None)
        if not isinstance(choices, Sequence):
            return None
        for choice in choices:
            message = getattr(choice, "message", None)
            if message is None:
                continue
            content = getattr(message, "content", None)
            text = OpenAITextGenerator._normalize_content(content)
            if text:
                return text
        return None

    @staticmethod
    def _normalize_content(content: object) -> str | None:
        if isinstance(content, str):
            text = content.strip()
            return text if text else None
        if isinstance(content, Sequence) and not isinstance(content, (str, bytes, bytearray)):
            parts: list[str] = []
            for item in content:
                if isinstance(item, Mapping):
                    maybe_text = item.get("text")
                    if isinstance(maybe_text, str) and maybe_text.strip():
                        parts.append(maybe_text.strip())
            if parts:
                return " ".join(parts).strip()
        return None

    @staticmethod
    def _empty_content_diagnostics(response: object) -> str:
        """
        Build compact diagnostics for empty-content responses.

        Includes:
        - finish reason of first choice (if present)
        - token usage counters (if present)
        """

        first_finish_reason = "unknown"
        choices = getattr(response, "choices", None)
        if isinstance(choices, Sequence) and choices:
            first_finish_reason = str(getattr(choices[0], "finish_reason", "unknown"))

        usage = getattr(response, "usage", None)
        prompt_tokens = getattr(usage, "prompt_tokens", None) if usage is not None else None
        completion_tokens = getattr(usage, "completion_tokens", None) if usage is not None else None
        total_tokens = getattr(usage, "total_tokens", None) if usage is not None else None

        return (
            f"finish_reason={first_finish_reason}, "
            f"prompt_tokens={prompt_tokens}, "
            f"completion_tokens={completion_tokens}, "
            f"total_tokens={total_tokens}"
        )
