from __future__ import annotations

from dataclasses import dataclass

from agentv2.contracts import AgentResponse, CandidateMessage
from agentv2.contracts.json_types import require_str
from agentv2.orchestrator import Orchestrator
from agentv2.worker.context import RoomContext
from agentv2.worker.events import InboundEvent
from agentv2.worker.identity import IdentityResolver
from agentv2.worker.parser import InboundEventParser
from agentv2.worker.publisher import ResponsePublisher


@dataclass(slots=True)
class WorkerCore:
    orchestrator: Orchestrator
    identity_resolver: IdentityResolver
    parser: InboundEventParser
    publisher: ResponsePublisher

    def handle_payload(self, *, context: RoomContext, payload: object) -> None:
        event = self.parser.parse(payload)
        if event is None:
            return
        if event.event_type != "candidate_message":
            return
        text = self._extract_text(event)
        if text is None:
            return
        identity = self.identity_resolver.resolve(context)
        if identity is None:
            return
        response = self.orchestrator.handle_candidate_message(
            identity.session_id,
            identity.workspace_id,
            CandidateMessage(text=text),
        )
        self.publisher.publish(context, response)

    @staticmethod
    def _extract_text(event: InboundEvent) -> str | None:
        try:
            text = require_str(event.payload.get("text"), "candidate_message.text")
            return text.strip() or None
        except Exception:
            return None
