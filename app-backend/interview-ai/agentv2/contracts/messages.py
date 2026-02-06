from __future__ import annotations

from dataclasses import dataclass
from datetime import datetime

from agentv2.contracts.enums import AgentState, EventType, GlobalStage, ProblemStage, SpeakerRole
from agentv2.contracts.json_types import JsonObject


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
    Includes the global stage, problem stage, and active problem id.
    """
    global_stage: GlobalStage
    problem_stage: ProblemStage
    active_problem_id: str


@dataclass(frozen=True, slots=True)
class AgentResponse:
    """
    Response produced by the interviewer module.
    The speak field is the primary output; the rest is telemetry and UI hints.
    """
    speak: str
    log_summary: str
    stage_update: StageUpdate | None = None
    system_hints: JsonObject | None = None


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


def stage_update_payload(stage_update: StageUpdate | None) -> JsonObject | None:
    """Convert a stage update into a JSON payload."""
    if stage_update is None:
        return None
    return {
        "global_stage": stage_update.global_stage.value,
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
