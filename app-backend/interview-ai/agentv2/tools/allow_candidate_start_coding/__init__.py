from __future__ import annotations

from agentv2.contracts.enums import EventType
from agentv2.contracts.json_types import JsonObject, require_bool
from agentv2.tools.types import ToolDefinition

TOOL_NAME = "allow_candidate_start_coding"
TOOL_DESCRIPTION = (
    "Publish a data-channel event that enables the candidate Run button. This tool is for indicating `CODING` stage is started."
)
TOOL_ARGUMENTS_DESCRIPTION = (
    '{"allowed": boolean}. When omitted, defaults to true.'
)


def normalize_arguments(arguments: JsonObject) -> JsonObject:
    allowed_raw = arguments.get("allowed", True)
    allowed = require_bool(
        allowed_raw,
        "tool_calls.allow_candidate_start_coding.arguments.allowed",
    )
    return {"allowed": allowed}


def to_event(arguments: JsonObject) -> tuple[EventType, JsonObject]:
    normalized = normalize_arguments(arguments)
    return EventType.ALLOW_CANDIDATE_START_CODING, normalized


TOOL_DEFINITION = ToolDefinition(
    name=TOOL_NAME,
    description=TOOL_DESCRIPTION,
    arguments_description=TOOL_ARGUMENTS_DESCRIPTION,
    normalize_arguments=normalize_arguments,
    to_event=to_event,
)
