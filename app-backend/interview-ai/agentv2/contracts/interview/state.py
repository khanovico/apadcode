from __future__ import annotations

from dataclasses import dataclass
from datetime import datetime, timezone
from agentv2.contracts.enums import ActionType, ProblemStage
from agentv2.contracts.json_types import (
    JsonObject,
    require_float,
    require_int,
    require_json_object,
    require_list,
    require_str,
)
from agentv2.tools.types import ToolCall


@dataclass(frozen=True, slots=True)
class TimeBudget:
    total_sec: int  # total time budget in seconds
    per_problem_sec: dict[str, int]  # <problem_id>: <time_limit_sec>
    wrap_up_sec: int  # wrap up time budget in seconds

    def to_json(self) -> JsonObject:
        return {
            "total_sec": self.total_sec,
            "per_problem_sec": dict(self.per_problem_sec),
            "wrap_up_sec": self.wrap_up_sec,
        }

    @staticmethod
    def from_json(data: object) -> "TimeBudget":
        obj = require_json_object(data, "time_budget")
        per_problem_raw = require_json_object(obj.get("per_problem_sec"), "per_problem_sec")
        per_problem = {
            require_str(key, "per_problem_key"): require_int(value, "per_problem_value")
            for key, value in per_problem_raw.items()
        }
        return TimeBudget(
            total_sec=require_int(obj.get("total_sec"), "total_sec"),
            per_problem_sec=per_problem,
            wrap_up_sec=require_int(obj.get("wrap_up_sec"), "wrap_up_sec"),
        )


@dataclass(frozen=True, slots=True)
class CriteriaEvaluationEntry:
    reference_log: str  # reference log id
    score: float  # score between 0.0 and 1.0
    reason: str  # reason for the score

    def to_json(self) -> JsonObject:
        return {
            "reference_log": self.reference_log,
            "score": self.score,
            "reason": self.reason,
        }

    @staticmethod
    def from_json(data: object) -> "CriteriaEvaluationEntry":
        obj = require_json_object(data, "criteria_evaluation")
        return CriteriaEvaluationEntry(
            reference_log=require_str(obj.get("reference_log"), "reference_log"),
            score=require_float(obj.get("score"), "score"),
            reason=require_str(obj.get("reason"), "reason"),
        )


@dataclass(frozen=True, slots=True)
class ProblemLogEntry:
    """
    One persisted decision log for a problem turn.

    Responsibilities:
    - Preserve the canonical reasoning/action trail used for auditing and
      scoring linkage.
    - Optionally persist emitted tool calls for turns where the model
      requested side-effect actions.

    Design notes:
    - `tool_calls` is intentionally optional and defaults to empty for
      backward compatibility with existing Redis payloads.
    - Prompt context builders may choose to ignore `tool_calls` to avoid
      polluting reasoning context with operational details.
    """

    log_id: str
    timestamp_utc: datetime
    reasoning: str
    action: ActionType
    tool_calls: tuple[ToolCall, ...] = tuple()

    def to_json(self) -> JsonObject:
        payload: dict[str, object] = {
            "log_id": self.log_id,
            "timestamp_utc": self.timestamp_utc.replace(tzinfo=timezone.utc).isoformat().replace("+00:00", "Z"),
            "reasoning": self.reasoning,
            "action": self.action.value,
        }
        if self.tool_calls:
            payload["tool_calls"] = [tool_call.to_json() for tool_call in self.tool_calls]
        return payload

    @staticmethod
    def from_json(data: object) -> "ProblemLogEntry":
        obj = require_json_object(data, "problem_log")
        timestamp = require_str(obj.get("timestamp_utc"), "timestamp_utc")
        if timestamp.endswith("Z"):
            timestamp = timestamp.replace("Z", "+00:00")
        tool_calls_raw = require_list(obj.get("tool_calls") or [], "tool_calls")
        return ProblemLogEntry(
            log_id=require_str(obj.get("log_id"), "log_id"),
            timestamp_utc=datetime.fromisoformat(timestamp),
            reasoning=require_str(obj.get("reasoning"), "reasoning"),
            action=ActionType(require_str(obj.get("action"), "action")),
            tool_calls=tuple(
                ToolCall.from_json(tool_call, f"tool_calls.{index}")
                for index, tool_call in enumerate(tool_calls_raw)
            ),
        )


@dataclass(frozen=True, slots=True)
class ProblemLogGroup:
    time_elapsed_sec: int
    last_active_stage: ProblemStage
    problem_logs: tuple[ProblemLogEntry, ...]

    def to_json(self) -> JsonObject:
        return {
            "time_elapsed_sec": self.time_elapsed_sec,
            "last_active_stage": self.last_active_stage.value,
            "problem_logs": [entry.to_json() for entry in self.problem_logs],
        }

    @staticmethod
    def from_json(data: object) -> "ProblemLogGroup":
        obj = require_json_object(data, "problem_log_group")
        logs_raw = require_list(obj.get("problem_logs"), "problem_logs")
        return ProblemLogGroup(
            time_elapsed_sec=require_int(obj.get("time_elapsed_sec"), "time_elapsed_sec"),
            last_active_stage=ProblemStage(require_str(obj.get("last_active_stage"), "last_active_stage")),
            problem_logs=tuple(ProblemLogEntry.from_json(entry) for entry in logs_raw),
        )


@dataclass(frozen=True, slots=True)
class InterviewState:
    # Global State of the Interview Session
    room_id: str
    time_started_utc: datetime
    time_budget: TimeBudget
    scoring_criterias: tuple[str, ...]
    global_criteria_evaluations: dict[str, tuple[CriteriaEvaluationEntry, ...]]
    active_problem_id: str
    logs: dict[str, ProblemLogGroup]
    time_ended_utc: datetime | None = None
    time_elapsed_sec: int | None = None

    def to_json(self) -> JsonObject:
        data: dict[str, object] = {
            "room_id": self.room_id,
            "time_started_utc": self.time_started_utc.replace(tzinfo=timezone.utc).isoformat().replace("+00:00", "Z"),
            "time_budget": self.time_budget.to_json(),
            "scoring_criterias": list(self.scoring_criterias),
            "global_criteria_evaluations": {
                key: [entry.to_json() for entry in entries]
                for key, entries in self.global_criteria_evaluations.items()
            },
            "active_problem_id": self.active_problem_id,
            "logs": {key: value.to_json() for key, value in self.logs.items()},
        }
        if self.time_ended_utc is not None:
            data["time_ended_utc"] = self.time_ended_utc.replace(tzinfo=timezone.utc).isoformat().replace("+00:00", "Z")
        if self.time_elapsed_sec is not None:
            data["time_elapsed_sec"] = self.time_elapsed_sec
        return data

    @staticmethod
    def from_json(data: object) -> "InterviewState":
        obj = require_json_object(data, "interview_state")
        time_started = require_str(obj.get("time_started_utc"), "time_started_utc")
        if time_started.endswith("Z"):
            time_started = time_started.replace("Z", "+00:00")
        criteria_raw = require_list(obj.get("scoring_criterias"), "scoring_criterias")
        evaluations_raw = require_json_object(obj.get("global_criteria_evaluations"), "global_criteria_evaluations")
        logs_raw = require_json_object(obj.get("logs"), "logs")
        return InterviewState(
            room_id=require_str(obj.get("room_id"), "room_id"),
            time_started_utc=datetime.fromisoformat(time_started),
            time_budget=TimeBudget.from_json(obj.get("time_budget")),
            scoring_criterias=tuple(require_str(item, "scoring_criteria") for item in criteria_raw),
            global_criteria_evaluations={
                require_str(key, "criteria_key"): tuple(
                    CriteriaEvaluationEntry.from_json(entry)
                    for entry in require_list(value, "criteria_entries")
                )
                for key, value in evaluations_raw.items()
            },
            active_problem_id=require_str(obj.get("active_problem_id"), "active_problem_id"),
            logs={
                require_str(key, "log_key"): ProblemLogGroup.from_json(value)
                for key, value in logs_raw.items()
            },
            time_ended_utc=_parse_optional_datetime(obj.get("time_ended_utc"), "time_ended_utc"),
            time_elapsed_sec=_optional_int(obj.get("time_elapsed_sec"), "time_elapsed_sec"),
        )


def _optional_int(value: object, name: str) -> int | None:
    if value is None:
        return None
    return require_int(value, name)


def _parse_optional_datetime(value: object, name: str) -> datetime | None:
    if value is None:
        return None
    text = require_str(value, name)
    if text.endswith("Z"):
        text = text.replace("Z", "+00:00")
    return datetime.fromisoformat(text)


def build_initial_interview_state(
    *,
    room_id: str,
    problem_id: str,
    time_limit_minutes: int | None,
    scoring_criterias: tuple[str, ...] = tuple(),
    problem_ids: tuple[str, ...] | None = None,
    problem_time_limits: dict[str, int] | None = None,
) -> InterviewState:
    resolved_problem_ids = problem_ids or (problem_id,)
    per_problem_sec: dict[str, int] = {}
    if problem_time_limits:
        for pid in resolved_problem_ids:
            per_problem_sec[pid] = max(0, problem_time_limits.get(pid, 0)) * 60
    else:
        for pid in resolved_problem_ids:
            if pid == problem_id:
                per_problem_sec[pid] = max(0, time_limit_minutes or 0) * 60
            else:
                per_problem_sec[pid] = 0
    time_budget = TimeBudget(
        total_sec=sum(per_problem_sec.values()),
        per_problem_sec=per_problem_sec,
        wrap_up_sec=0,
    )
    logs = {
        pid: ProblemLogGroup(
            time_elapsed_sec=0,
            last_active_stage=ProblemStage.NOT_YET_STARTED,
            problem_logs=tuple(),
        )
        for pid in resolved_problem_ids
    }
    return InterviewState(
        room_id=room_id,
        time_started_utc=datetime.now(timezone.utc),
        time_budget=time_budget,
        scoring_criterias=scoring_criterias,
        global_criteria_evaluations={},
        active_problem_id=problem_id,
        logs=logs,
    )
