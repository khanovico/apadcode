from __future__ import annotations

from dataclasses import dataclass, field
import logging
from typing import AsyncIterator, Mapping, Sequence
import uuid

from openai import AsyncOpenAI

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

        call_id = uuid.uuid4().hex[:10]
        logger.info(
            "LLM structured stream started model=%s response_model=%s call_id=%s",
            self.model,
            response_model.__name__,
            call_id,
        )
        accumulated_text = ""
        saw_first_delta = False
        async with self.client.chat.completions.stream(**request_kwargs) as stream:
            async for event in stream:
                if getattr(event, "type", None) != "content.delta":
                    continue
                delta = getattr(event, "delta", None)
                if not isinstance(delta, str) or not delta:
                    continue
                if not saw_first_delta:
                    saw_first_delta = True
                    logger.info(
                        "LLM structured stream first_delta model=%s call_id=%s",
                        self.model,
                        call_id,
                    )
                accumulated_text += delta
                yield StructuredStreamDelta(text=delta)

            completion = await stream.get_final_completion()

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

        logger.info(
            (
                "LLM structured stream completed model=%s response_model=%s "
                "full_text_len=%s call_id=%s"
            ),
            self.model,
            response_model.__name__,
            len(final_text),
            call_id,
        )
        yield StructuredStreamFinal(parsed=parsed, full_text=final_text)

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
