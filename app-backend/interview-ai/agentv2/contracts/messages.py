from __future__ import annotations

import json
from dataclasses import dataclass
from datetime import datetime
from json import JSONDecodeError
from typing import Mapping

from agentv2.contracts.enums import ActionType, AgentState, EventType, ProblemStage, SpeakerRole
from agentv2.contracts.json_types import (
    JsonObject,
    optional_str,
    require_bool,
    require_float,
    require_json_object,
    require_list,
    require_str,
)
from agentv2.tools.types import ToolCall


@dataclass(frozen=True, slots=True)
class CandidateMessage:
    """
    Candidate utterance captured from STT or text input.
    The timestamp is optional and can be filled by the caller if available.
    """
    text: str
    timestamp_utc: datetime | None = None


@dataclass(frozen=True, slots=True)
class ChatTurn:
    """
    A single chat turn stored in session history.
    Used to reconstruct the conversation and maintain context.
    """
    speaker: SpeakerRole
    text: str
    timestamp_utc: datetime


@dataclass(frozen=True, slots=True)
class StageUpdate:
    """
    Structured stage information for UI hints.
    Includes problem stage and active problem id for turn-level UI sync.
    """
    problem_stage: ProblemStage
    active_problem_id: str


@dataclass(frozen=True, slots=True)
class AgentResponse:
    """
    Response produced by the interviewer module.
    The speak field is the primary output that transports should speak.

    Fields:
    - `should_speak`: explicit gate for whether this turn should publish speech.
      This lets upstream logic produce structured reasoning/stage updates without
      always forcing a spoken utterance.
    - `speak_confidence`: optional confidence score (0.0-1.0) used by model-driven
      interviewers to explain why speech was/was not emitted.
    """
    speak: str
    log_summary: str
    stage_update: StageUpdate | None = None
    system_hints: JsonObject | None = None
    should_speak: bool = True
    speak_confidence: float | None = None


@dataclass(frozen=True, slots=True)
class AgentResponseDelta:
    """
    Incremental text chunk emitted while an agent response is being generated.

    This event is transport-agnostic and allows upper layers to start
    low-latency processing (for example, streaming TTS) before final structured
    response validation completes.
    """

    text: str


@dataclass(frozen=True, slots=True)
class AgentResponseFinal:
    """
    Final response event emitted exactly once per successful streamed turn.

    Carries the validated `AgentResponse` that is safe for persistence and
    state transitions.
    """

    response: AgentResponse


@dataclass(frozen=True, slots=True)
class CriteriaEvaluation:
    """
    Structured rubric evaluation for a single criterion.

    Fields map directly to the agent output contract:
    - `evaluated`: whether the current turn contains a meaningful evaluation.
    - `score`: optional score for this turn when evaluated=True.
    - `reason`: optional short evidence text when evaluated=True.
    """
    evaluated: bool
    score: float | None = None
    reason: str | None = None

    def __post_init__(self) -> None:
        if self.evaluated and self.score is None:
            raise ValueError("criteria_evaluation.score is required when evaluated=True")
        if self.evaluated and (self.reason is None or not self.reason.strip()):
            raise ValueError("criteria_evaluation.reason is required when evaluated=True")

    def to_json(self) -> JsonObject:
        payload: dict[str, object] = {
            "evaluated": self.evaluated,
        }
        if self.score is not None:
            payload["score"] = self.score
        if self.reason is not None:
            payload["reason"] = self.reason
        return payload

    @staticmethod
    def from_json(data: object, name: str) -> "CriteriaEvaluation":
        obj = require_json_object(data, name)
        score_raw = obj.get("score")
        reason_raw = obj.get("reason")
        return CriteriaEvaluation(
            evaluated=require_bool(obj.get("evaluated"), f"{name}.evaluated"),
            score=require_float(score_raw, f"{name}.score") if score_raw is not None else None,
            reason=optional_str(reason_raw, f"{name}.reason"),
        )


@dataclass(frozen=True, slots=True)
class StructuredAgentOutput:
    """
    Strict structured output contract produced by the LLM interviewer.

    This contract mirrors the documented format in `agent_state.example.yml`.
    It is intentionally strict so malformed LLM responses are rejected early.
    """
    reasoning: str
    action: ActionType
    criteria_evaluation: dict[str, CriteriaEvaluation]
    should_speak_confidence: float
    speak_script: str
    next_stage_proposal: ProblemStage
    tool_calls: tuple[ToolCall, ...] = tuple()

    def __post_init__(self) -> None:
        if not self.reasoning.strip():
            raise ValueError("reasoning must be non-empty")
        if not self.speak_script.strip():
            raise ValueError("speak_script must be non-empty")
        if self.should_speak_confidence < 0.0 or self.should_speak_confidence > 1.0:
            raise ValueError("should_speak_confidence must be in range [0.0, 1.0]")

    def to_json(self) -> JsonObject:
        return {
            "reasoning": self.reasoning,
            "action": self.action.value,
            "criteria_evaluation": {
                criterion: value.to_json()
                for criterion, value in self.criteria_evaluation.items()
            },
            "should_speak_confidence": self.should_speak_confidence,
            "speak_script": self.speak_script,
            "next_stage_proposal": self.next_stage_proposal.value,
            "tool_calls": [tool_call.to_json() for tool_call in self.tool_calls],
        }

    @staticmethod
    def from_json(data: object) -> "StructuredAgentOutput":
        obj = require_json_object(data, "structured_agent_output")
        criteria_raw = require_json_object(
            obj.get("criteria_evaluation"),
            "criteria_evaluation",
        )
        criteria: dict[str, CriteriaEvaluation] = {}
        for criterion_name, criterion_value in criteria_raw.items():
            criterion = require_str(criterion_name, "criteria_evaluation_key")
            criteria[criterion] = CriteriaEvaluation.from_json(
                criterion_value,
                f"criteria_evaluation.{criterion}",
            )
        tool_calls_raw = require_list(obj.get("tool_calls") or [], "tool_calls")
        return StructuredAgentOutput(
            reasoning=require_str(obj.get("reasoning"), "reasoning"),
            action=ActionType(require_str(obj.get("action"), "action")),
            criteria_evaluation=criteria,
            should_speak_confidence=require_float(
                obj.get("should_speak_confidence"),
                "should_speak_confidence",
            ),
            speak_script=require_str(obj.get("speak_script"), "speak_script"),
            next_stage_proposal=ProblemStage(
                require_str(obj.get("next_stage_proposal"), "next_stage_proposal")
            ),
            tool_calls=tuple(
                ToolCall.from_json(tool_call, f"tool_calls.{index}")
                for index, tool_call in enumerate(tool_calls_raw)
            ),
        )

    @staticmethod
    def from_json_text(text: str) -> "StructuredAgentOutput":
        """
        Parse and validate a structured output JSON object from raw LLM text.

        The parser accepts plain JSON and JSON wrapped in markdown fences.
        """
        raw_obj = _parse_json_object_from_text(text)
        return StructuredAgentOutput.from_json(raw_obj)


@dataclass(frozen=True, slots=True)
class AgentStatePayload:
    """
    Wire payload for agent state updates.
    """
    state: AgentState

    def to_json(self) -> JsonObject:
        return {"state": self.state.value}


@dataclass(frozen=True, slots=True)
class CandidateMessagePayload:
    """
    Wire payload for a candidate message event.
    This is the JSON payload used inside EventEnvelope.
    """
    text: str

    def to_json(self) -> JsonObject:
        return {"text": self.text}


@dataclass(frozen=True, slots=True)
class CandidateCodeLogPayload:
    """
    Wire payload for candidate code execution logs.
    """
    problem_id: str
    language: str
    code: str
    success: bool
    output: str | None = None
    error: str | None = None
    timestamp_utc: datetime | None = None
    execution_time_ms: float | None = None

    def to_json(self) -> JsonObject:
        return {
            "problem_id": self.problem_id,
            "language": self.language,
            "code": self.code,
            "success": self.success,
            "output": self.output,
            "error": self.error,
            "timestamp_utc": self._format_timestamp(self.timestamp_utc),
            "execution_time_ms": self.execution_time_ms,
        }

    @staticmethod
    def from_json(data: JsonObject) -> "CandidateCodeLogPayload":
        timestamp = optional_str(data.get("timestamp_utc"), "timestamp_utc")
        execution_time_ms = data.get("execution_time_ms")
        return CandidateCodeLogPayload(
            problem_id=require_str(data.get("problem_id"), "problem_id"),
            language=require_str(data.get("language"), "language"),
            code=require_str(data.get("code"), "code"),
            success=require_bool(data.get("success"), "success"),
            output=optional_str(data.get("output"), "output"),
            error=optional_str(data.get("error"), "error"),
            timestamp_utc=_parse_optional_datetime(timestamp, "timestamp_utc"),
            execution_time_ms=_parse_optional_float(execution_time_ms, "execution_time_ms"),
        )

    @staticmethod
    def _format_timestamp(value: datetime | None) -> str | None:
        if value is None:
            return None
        text = value.isoformat()
        if text.endswith("+00:00"):
            return text.replace("+00:00", "Z")
        return text


@dataclass(frozen=True, slots=True)
class EventEnvelope:
    """
    Typed event wrapper used by transports.
    Encodes event type and payload for the data channel contract.
    """
    event_type: EventType
    payload: JsonObject

    def to_json(self) -> JsonObject:
        return {"type": self.event_type.value, "payload": self.payload}

    @staticmethod
    def candidate_message(text: str) -> "EventEnvelope":
        return EventEnvelope(
            event_type=EventType.CANDIDATE_MESSAGE,
            payload=CandidateMessagePayload(text=text).to_json(),
        )

    @staticmethod
    def agent_state(state: AgentState) -> "EventEnvelope":
        return EventEnvelope(
            event_type=EventType.AGENT_STATE,
            payload=AgentStatePayload(state=state).to_json(),
        )

def _parse_optional_datetime(value: str | None, name: str) -> datetime | None:
    if value is None:
        return None
    try:
        text = value
        if text.endswith("Z"):
            text = text.replace("Z", "+00:00")
        return datetime.fromisoformat(text)
    except ValueError as exc:
        raise ValueError(f"{name} must be ISO datetime") from exc


def _parse_optional_float(value: object, name: str) -> float | None:
    if value is None:
        return None
    return require_float(value, name)


def stage_update_payload(stage_update: StageUpdate | None) -> JsonObject | None:
    """Convert a stage update into a JSON payload."""
    if stage_update is None:
        return None
    return {
        "problem_stage": stage_update.problem_stage.value,
        "active_problem_id": stage_update.active_problem_id,
    }


def agent_response_payload(response: AgentResponse) -> JsonObject:
    """Convert an agent response into a JSON payload."""
    return {
        "speak": response.speak,
        "log_summary": response.log_summary,
        "stage_update": stage_update_payload(response.stage_update),
        "system_hints": response.system_hints,
    }


def _parse_json_object_from_text(text: str) -> Mapping[str, object]:
    stripped = _strip_markdown_fence(text)
    direct = _try_parse_json_object(stripped)
    if direct is not None:
        return direct
    decoder = json.JSONDecoder()
    for index, char in enumerate(stripped):
        if char != "{":
            continue
        try:
            parsed, _ = decoder.raw_decode(stripped[index:])
        except JSONDecodeError:
            continue
        obj = _try_parse_json_object(parsed)
        if obj is not None:
            return obj
    raise ValueError("LLM response is not a valid JSON object")


def _try_parse_json_object(value: object) -> Mapping[str, object] | None:
    if isinstance(value, str):
        try:
            parsed = json.loads(value)
        except JSONDecodeError:
            return None
        return _try_parse_json_object(parsed)
    if not isinstance(value, Mapping):
        return None
    # We already validated key types in require_json_object; convert to object
    # mapping for typed dataclass parsing utilities.
    raw_obj = require_json_object(value, "structured_agent_output")
    return {key: val for key, val in raw_obj.items()}


def _strip_markdown_fence(text: str) -> str:
    stripped = text.strip()
    if not stripped.startswith("```"):
        return stripped
    lines = stripped.splitlines()
    if len(lines) >= 3 and lines[-1].strip() == "```":
        return "\n".join(lines[1:-1]).strip()
    return stripped
