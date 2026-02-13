from __future__ import annotations

from dataclasses import dataclass
from typing import Mapping, Protocol


@dataclass(frozen=True, slots=True)
class RenderedPrompt:
    """
    Fully rendered prompts ready for an LLM call.

    *system* provides stable style and guardrails.
    *user* contains the specific instruction for the response.
    """
    system: str
    user: str


class PromptProvider(Protocol):
    """
    Provider-agnostic prompt interface.

    Implementations (LangSmith, local prompt files, etc.) should return a
    RenderedPrompt for a given prompt name and variable mapping.
    """
    async def render(self, *, prompt_name: str, variables: Mapping[str, str]) -> RenderedPrompt:
        ...


@dataclass(frozen=True, slots=True)
class PromptVariable:
    """
    Variable definition for a prompt template.
    """
    key: str
    description: str


@dataclass(frozen=True, slots=True)
class PromptValue:
    """
    Concrete variable value used when rendering a prompt.
    """
    key: str
    value: str


@dataclass(frozen=True, slots=True)
class PromptVariables:
    """
    Strongly-typed variable bundle for prompt rendering.
    """
    values: tuple[PromptValue, ...]

    def to_mapping(self) -> dict[str, str]:
        return {variable.key: variable.value for variable in self.values}


@dataclass(frozen=True, slots=True)
class PromptSpec:
    """
    Structured prompt contract for the LangSmith registry.
    """
    name: str
    variables: tuple[PromptVariable, ...]

    def required_keys(self) -> tuple[str, ...]:
        """Return the ordered list of required variable keys."""
        return tuple(var.key for var in self.variables)


async def render_prompt(
    *,
    spec: PromptSpec,
    variables: PromptVariables,
    provider: PromptProvider,
) -> RenderedPrompt:
    """
    Render a prompt via the shared provider, validating required variables.
    """
    payload = variables.to_mapping()
    missing = [key for key in spec.required_keys() if key not in payload]
    if missing:
        raise ValueError(f"Missing prompt variables: {', '.join(missing)}")
    return await provider.render(prompt_name=spec.name, variables=payload)
