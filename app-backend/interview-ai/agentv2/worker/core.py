from __future__ import annotations

"""Transport-agnostic core that turns inbound events into agent responses."""

from dataclasses import dataclass
import logging
from typing import Generic

from agentv2.contracts import AgentResponse, CandidateMessage, EventType
from agentv2.contracts.json_types import require_str
from agentv2.orchestrator import Orchestrator
from agentv2.worker.events import InboundEvent, InboundPayload
from agentv2.worker.identity import ContextT, IdentityResolver
from agentv2.worker.parser import InboundEventParser
from agentv2.worker.publisher import ResponsePublisher

logger = logging.getLogger(__name__)

@dataclass(slots=True)
class WorkerCore(Generic[ContextT]):
    """
    Entry point for normalized inbound events from any transport.
    Validates event types, resolves session identity, invokes the orchestrator,
    and publishes the resulting agent response.

    *ContextT* - for static typing: transports can supply a custom
    RoomContext subclass and identity resolvers can type against that same
    subclass without casts. At runtime, any RoomContext subclass works.
    """
    orchestrator: Orchestrator
    identity_resolver: IdentityResolver[ContextT]
    parser: InboundEventParser
    publisher: ResponsePublisher

    async def handle_payload(self, *, context: ContextT, payload: InboundPayload) -> None:
        """Parse a payload, resolve identity, run orchestration, publish response."""
        event = self.parser.parse(payload)
        if event is None:
            logger.debug("Dropped payload: unable to parse event")
            return
        if event.event_type != EventType.CANDIDATE_MESSAGE:
            logger.debug("Ignored event type: %s", event.event_type)
            return
        text = self._extract_text(event)
        if text is None:
            logger.debug("Dropped candidate_message: missing text")
            return
        identity = self.identity_resolver.resolve(context)
        if identity is None:
            logger.error("Dropped candidate_message: missing identity")
            return
        logger.info("Candidate message received for session=%s", identity.session_id)
        response = self.orchestrator.handle_candidate_message(
            identity.session_id,
            identity.workspace_id,
            CandidateMessage(text=text),
        )
        logger.info("Agent response ready for session=%s", identity.session_id)
        await self.publisher.publish(context, response)

    @staticmethod
    def _extract_text(event: InboundEvent) -> str | None:
        """Extract candidate text payload and normalize whitespace."""
        try:
            text = require_str(event.payload.get("text"), "candidate_message.text")
            return text.strip() or None
        except Exception:
            return None
