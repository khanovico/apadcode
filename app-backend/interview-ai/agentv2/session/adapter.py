from __future__ import annotations

from dataclasses import dataclass
from typing import Protocol

from agentv2.contracts import CandidateMessage, EditorTelemetry, JsonObject
from agentv2.orchestrator import Orchestrator


class SessionResolver(Protocol):
    def resolve_session_id(self, room_name: str, participant_id: str) -> str:
        ...


@dataclass(slots=True)
class SessionAdapter:
    orchestrator: Orchestrator
    session_resolver: SessionResolver

    def on_candidate_message(
        self,
        *,
        room_name: str,
        participant_id: str,
        text: str,
    ):
        session_id = self.session_resolver.resolve_session_id(room_name, participant_id)
        message = CandidateMessage(text=text)
        return self.orchestrator.handle_candidate_message(session_id, message)

    def on_editor_telemetry(
        self,
        *,
        room_name: str,
        participant_id: str,
        payload: JsonObject,
    ) -> EditorTelemetry:
        session_id = self.session_resolver.resolve_session_id(room_name, participant_id)
        telemetry = EditorTelemetry(payload=payload)
        _ = session_id
        return telemetry
