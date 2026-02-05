from __future__ import annotations

from abc import ABC, abstractmethod
from dataclasses import dataclass, field
from typing import Protocol

from agentv2.contracts import AgentResponse
from agentv2.contracts.json_types import require_json_object, require_str
from agentv2.session.adapter import SessionAdapter
from agentv2.session.context import SessionContext
from agentv2.session.events import SessionEvent, SessionEventType
from agentv2.session.transport import InboundSessionEvent, SessionEventPublisher
from agentv2.storage.serialization import response_to_dict


class SessionEventHandler(Protocol):
    def handles(self, event_type: SessionEventType) -> bool:
        ...

    def handle(self, inbound: InboundSessionEvent) -> None:
        ...


@dataclass(frozen=True, slots=True)
class BaseSessionEventHandler(ABC):
    event_type: SessionEventType

    def handles(self, event_type: SessionEventType) -> bool:
        return self.event_type == event_type

    @abstractmethod
    def handle(self, inbound: InboundSessionEvent) -> None:
        ...


@dataclass(frozen=True, slots=True)
class CandidateMessagePayloadParser:
    def parse(self, payload: object) -> str | None:
        try:
            data = require_json_object(payload, "candidate_message.payload")
            text = require_str(data.get("text"), "candidate_message.text")
            return text.strip() or None
        except Exception:
            return None


@dataclass(frozen=True, slots=True)
class CandidateMessageHandler(BaseSessionEventHandler):
    event_type: SessionEventType = field(default=SessionEventType.CANDIDATE_MESSAGE, init=False)
    adapter: SessionAdapter
    publisher: SessionEventPublisher
    parser: CandidateMessagePayloadParser = field(default_factory=CandidateMessagePayloadParser)

    def handle(self, inbound: InboundSessionEvent) -> None:
        text = self.parser.parse(inbound.payload)
        if text is None:
            return
        response = self.adapter.on_candidate_message(
            context=inbound.context,
            text=text,
        )
        self._publish_response(inbound.context, response)

    def _publish_response(self, context: SessionContext, response: AgentResponse) -> None:
        response_payload = response_to_dict(response)
        self.publisher.publish(
            context,
            SessionEvent(SessionEventType.AGENT_RESPONSE, response_payload),
        )
        if response.system_hints:
            self.publisher.publish(
                context,
                SessionEvent(SessionEventType.SYSTEM_HINTS, response.system_hints),
            )
        if response.stage_update:
            stage_payload = response_payload.get("stage_update")
            if isinstance(stage_payload, dict):
                self.publisher.publish(
                    context,
                    SessionEvent(SessionEventType.STAGE_UPDATE, stage_payload),
                )


@dataclass(frozen=True, slots=True)
class EditorTelemetryHandler(BaseSessionEventHandler):
    event_type: SessionEventType = field(default=SessionEventType.EDITOR_TELEMETRY, init=False)
    adapter: SessionAdapter

    def handle(self, inbound: InboundSessionEvent) -> None:
        payload = require_json_object(inbound.payload, "editor_telemetry.payload")
        self.adapter.on_editor_telemetry(
            context=inbound.context,
            payload=payload,
        )
