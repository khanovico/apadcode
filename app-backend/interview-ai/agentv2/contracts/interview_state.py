from __future__ import annotations

from dataclasses import dataclass
from datetime import datetime, timezone
from agentv2.contracts.enums import InterviewLogAction, ProblemStage
from agentv2.contracts.json_types import JsonObject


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


@dataclass(frozen=True, slots=True)
class ProblemLogEntry:
    log_id: str
    timestamp_utc: datetime
    reasoning: str
    action: InterviewLogAction

    def to_json(self) -> JsonObject:
        return {
            "log_id": self.log_id,
            "timestamp_utc": self.timestamp_utc.replace(tzinfo=timezone.utc).isoformat().replace("+00:00", "Z"),
            "reasoning": self.reasoning,
            "action": self.action.value,
        }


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


def build_initial_interview_state(
    *,
    room_id: str,
    problem_id: str,
    time_limit_minutes: int | None,
    scoring_criterias: tuple[str, ...] = tuple(),
) -> InterviewState:
    per_problem_sec = {
        problem_id: max(0, time_limit_minutes or 0) * 60,
    }
    time_budget = TimeBudget(
        total_sec=sum(per_problem_sec.values()),
        per_problem_sec=per_problem_sec,
        wrap_up_sec=0,
    )
    logs = {
        problem_id: ProblemLogGroup(
            time_elapsed_sec=0,
            last_active_stage=ProblemStage.PROBLEM_EXPLANATION,
            problem_logs=tuple(),
        )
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
