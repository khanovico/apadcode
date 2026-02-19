from __future__ import annotations

from agentv2.contracts.enums import EventType
from agentv2.contracts.json_types import JsonObject, require_json_object
from agentv2.tools.allow_candidate_start_coding import TOOL_DEFINITION as ALLOW_CANDIDATE_START_CODING_TOOL
from agentv2.tools.finish_interview import TOOL_DEFINITION as FINISH_INTERVIEW_TOOL
from agentv2.tools.types import ToolDefinition

TOOL_DEFINITIONS: dict[str, ToolDefinition] = {
    ALLOW_CANDIDATE_START_CODING_TOOL.name: ALLOW_CANDIDATE_START_CODING_TOOL,
    FINISH_INTERVIEW_TOOL.name: FINISH_INTERVIEW_TOOL,
}


def render_available_tools(tool_names: tuple[str, ...]) -> str:
    if not tool_names:
        return "(none)"
    lines: list[str] = []
    for tool_name in tool_names:
        definition = TOOL_DEFINITIONS.get(tool_name)
        if definition is None:
            lines.append(f"- {tool_name}: Unknown tool. Do not call.")
            continue
        lines.append(
            f"- {definition.name}: {definition.description} "
            f"Arguments: {definition.arguments_description}"
        )
    return "\n".join(lines)


def normalize_tool_arguments(*, tool_name: str, arguments: object) -> JsonObject:
    definition = TOOL_DEFINITIONS.get(tool_name)
    if definition is None:
        raise ValueError(f"Unknown tool: {tool_name}")
    raw_arguments = require_json_object(
        arguments,
        f"tool_calls.{tool_name}.arguments",
    )
    return definition.normalize_arguments(raw_arguments)


def tool_event_from_call(
    *,
    tool_name: str,
    arguments: JsonObject,
) -> tuple[EventType, JsonObject]:
    definition = TOOL_DEFINITIONS.get(tool_name)
    if definition is None:
        raise ValueError(f"Unknown tool: {tool_name}")
    return definition.to_event(arguments)
