from __future__ import annotations

from dataclasses import dataclass
from typing import Callable

from agentv2.contracts.enums import EventType
from agentv2.contracts.json_types import JsonObject


@dataclass(frozen=True, slots=True)
class ToolCall:
    """
    Structured tool-call request emitted by the LLM.

    `name` identifies which tool to invoke.
    `arguments` carries tool-specific arguments validated by tool definitions.
    """

    name: str
    arguments: JsonObject

    def __post_init__(self) -> None:
        if not self.name.strip():
            raise ValueError("tool_call.name must be non-empty")

    def to_json(self) -> JsonObject:
        return {
            "name": self.name,
            "arguments": dict(self.arguments),
        }

    @staticmethod
    def from_json(data: object, name: str) -> "ToolCall":
        if not isinstance(data, dict):
            raise ValueError(f"{name} must be a JSON object")
        obj = data
        name_raw = obj.get("name")
        if not isinstance(name_raw, str) or not name_raw.strip():
            raise ValueError(f"{name}.name must be a non-empty string")
        arguments_raw = obj.get("arguments")
        if not isinstance(arguments_raw, dict):
            raise ValueError(f"{name}.arguments must be a JSON object")
        return ToolCall(
            name=name_raw,
            arguments=arguments_raw,
        )


@dataclass(frozen=True, slots=True)
class ToolDefinition:
    """
    Static tool contract used by registry and prompt rendering.

    Each tool module exports one `ToolDefinition` so catalog wiring stays
    uniform as tool count grows.
    """

    name: str
    description: str
    arguments_description: str
    normalize_arguments: Callable[[JsonObject], JsonObject]
    to_event: Callable[[JsonObject], tuple[EventType, JsonObject]]
