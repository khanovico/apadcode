from __future__ import annotations

from dataclasses import dataclass, field

from openai import AsyncOpenAI

from core.env_parser import EnvParser
from core.llm.base import TextGenerator
from core.llm.langsmith import traceable, wrap_openai_client


@dataclass(slots=True)
class OpenAITextGenerator(TextGenerator):
    """
    OpenAI Chat Completions-backed text generator.

    This stays transport-agnostic and is used by interviewer logic to
    produce spoken text without coupling to LiveKit session APIs.
    """

    model: str = field(default_factory=lambda: EnvParser.str("AGENT_LLM_MODEL", "gpt-4o"))
    temperature: float = field(default_factory=lambda: EnvParser.float("AGENT_LLM_TEMPERATURE", 0.2))
    max_tokens: int = field(default_factory=lambda: EnvParser.int("AGENT_LLM_MAX_TOKENS", 220))
    client: AsyncOpenAI = field(default_factory=AsyncOpenAI)

    def __post_init__(self) -> None:
        # Optional LangSmith tracing for OpenAI requests.
        self.client = wrap_openai_client(self.client)

    @traceable(name="agentv2.llm.generate")
    async def generate(self, *, system_prompt: str, user_prompt: str) -> str:
        response = await self.client.chat.completions.create(
            model=self.model,
            temperature=self.temperature,
            max_tokens=self.max_tokens,
            messages=[
                {"role": "system", "content": system_prompt},
                {"role": "user", "content": user_prompt},
            ],
        )
        if not response.choices:
            raise RuntimeError("LLM returned no choices")
        content = response.choices[0].message.content or ""
        if not content.strip():
            raise RuntimeError("LLM returned empty content")
        return content.strip()
