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
    Core workflow bridge between transport callbacks and orchestration.

    What is WorkerCore doing:
    - Receives transport payloads (already queued/serialized by TransportSession).
    - Parses and validates the inbound envelope via the configured parser.
    - Resolves session identity from the provided RoomContext.
    - Invokes the orchestrator to produce the next AgentResponse.
    - Publishes the response through the configured publisher.

    Structure:
    - Transport-specific logic stays outside; this class is transport-agnostic.
    - Parsing/identity/publishing are injected via interfaces for testability.
    - Only one public method (handle_payload) runs the full pipeline.

    Core flow (single payload):
        Payload (InboundPayload)
            -> parser.parse(...)
            -> identity_resolver.resolve(...)
            -> orchestrator.handle_candidate_message(...)
            -> publisher.publish(...)

    *ContextT* exists for static typing: transports can supply a custom
    RoomContext subclass and identity resolvers can type against that same
    subclass without casts. At runtime, any RoomContext subclass works.
    """
    orchestrator: Orchestrator
    identity_resolver: IdentityResolver[ContextT]
    parser: InboundEventParser
    publisher: ResponsePublisher

    async def handle_payload(self, *, context: ContextT, payload: InboundPayload) -> None:
        """Parse a payload, resolve identity, run orchestration, publish response."""
        # 1) Parse and normalize the inbound payload.
        event = self.parser.parse(payload)
        if event is None:
            logger.debug("Dropped payload: unable to parse event")
            return

        # 2) Only handle candidate_message events in this core.
        if event.event_type != EventType.CANDIDATE_MESSAGE:
            logger.debug("Ignored event type: %s", event.event_type)
            return

        # 3) Validate the candidate message payload.
        text = self._extract_text(event)
        if text is None:
            logger.debug("Dropped candidate_message: missing text")
            return

        # 4) Resolve session identity from context (workspace/session).
        identity = self.identity_resolver.resolve(context)
        if identity is None:
            logger.error("Dropped candidate_message: missing identity")
            return

        # 5) Run orchestration and publish the response.
        logger.info("Candidate message received for session=%s", identity.session_id)
        try:
            response = await self.orchestrator.handle_candidate_message(
                context,
                identity.session_id,
                identity.workspace_id,
                CandidateMessage(text=text),
            )
        except Exception:
            logger.exception("Failed to orchestrate response for session=%s", identity.session_id)
            return

        logger.info("Agent response ready for session=%s", identity.session_id)
        try:
            await self.publisher.publish(context, response)
        except Exception:
            logger.exception("Failed to publish response for session=%s", identity.session_id)

    @staticmethod
    def _extract_text(event: InboundEvent) -> str | None:
        """Extract candidate text payload and normalize whitespace."""
        try:
            text = require_str(event.payload.get("text"), "candidate_message.text")
            return text.strip() or None
        except Exception:
            return None
