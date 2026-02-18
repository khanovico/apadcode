from __future__ import annotations

from agentv2.contracts.enums import EventType
from agentv2.contracts.json_types import JsonObject
from agentv2.tools.types import ToolDefinition

TOOL_NAME = "finish_interview"
TOOL_DESCRIPTION = (
    "Publish a finish-interview event so transport can stop the agent loop and "
    "leave the room."
)
TOOL_ARGUMENTS_DESCRIPTION = (
    "{} (no arguments). Use this tool only when interview should end."
)


def normalize_arguments(arguments: JsonObject) -> JsonObject:
    """
    Validate finish-interview tool arguments.

    This tool intentionally accepts no arguments so runtime behavior remains
    deterministic and tool usage stays easy to audit in persisted logs.
    """
    if arguments:
        keys = ", ".join(sorted(arguments.keys()))
        raise ValueError(
            "tool_calls.finish_interview.arguments must be empty. "
            f"Unexpected keys: {keys}"
        )
    return {}


def to_event(arguments: JsonObject) -> tuple[EventType, JsonObject]:
    normalize_arguments(arguments)
    return EventType.FINISH_INTERVIEW, {"requested": True}


TOOL_DEFINITION = ToolDefinition(
    name=TOOL_NAME,
    description=TOOL_DESCRIPTION,
    arguments_description=TOOL_ARGUMENTS_DESCRIPTION,
    normalize_arguments=normalize_arguments,
    to_event=to_event,
)
