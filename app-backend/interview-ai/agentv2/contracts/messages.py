from __future__ import annotations

from dataclasses import dataclass
from datetime import datetime

from agentv2.contracts.enums import EventType, GlobalStage, ProblemStage, SpeakerRole
from agentv2.contracts.json_types import JsonObject


@dataclass(frozen=True, slots=True)
class CandidateMessage:
    text: str
    timestamp_utc: datetime | None = None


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


@dataclass(frozen=True, slots=True)
class CandidateMessagePayload:
    text: str

    def to_json(self) -> JsonObject:
        return {"text": self.text}


@dataclass(frozen=True, slots=True)
class EventEnvelope:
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


def stage_update_payload(stage_update: StageUpdate | None) -> JsonObject | None:
    if stage_update is None:
        return None
    return {
        "global_stage": stage_update.global_stage.value,
        "problem_stage": stage_update.problem_stage.value,
        "active_problem_id": stage_update.active_problem_id,
    }


def agent_response_payload(response: AgentResponse) -> JsonObject:
    return {
        "speak": response.speak,
        "log_summary": response.log_summary,
        "stage_update": stage_update_payload(response.stage_update),
        "system_hints": response.system_hints,
    }
