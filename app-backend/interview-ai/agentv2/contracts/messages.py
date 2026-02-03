from __future__ import annotations

from dataclasses import dataclass
from datetime import datetime

from agentv2.contracts.enums import GlobalStage, ProblemStage, SpeakerRole
from agentv2.contracts.json_types import JsonObject


@dataclass(frozen=True, slots=True)
class CandidateMessage:
    text: str
    timestamp_utc: datetime | None = None
    language: str | None = None


@dataclass(frozen=True, slots=True)
class EditorTelemetry:
    payload: JsonObject


@dataclass(frozen=True, slots=True)
class ChatTurn:
    speaker: SpeakerRole
    text: str
    timestamp_utc: datetime


@dataclass(frozen=True, slots=True)
class StageUpdate:
    global_stage: GlobalStage
    problem_stage: ProblemStage
    active_problem_id: str


@dataclass(frozen=True, slots=True)
class AgentResponse:
    speak: str
    log_summary: str
    stage_update: StageUpdate | None = None
    system_hints: JsonObject | None = None
