from __future__ import annotations

from typing import Protocol

from agentv2.worker.events import InboundEvent, InboundPayload


class InboundEventParser(Protocol):
    """
    Adapter that normalizes raw transport payloads into InboundEvent.

    Role:
    - Transforms transport-specific payloads (bytes/str/data packets) into
      a validated EventType + JSON payload.
    - Drops unknown or malformed events by returning None.

    Customization:
    - LiveKit data channel: decode JSON and validate EventEnvelope.
    - HTTP/WebSocket: parse request bodies into the same EventEnvelope.
    - Testing: feed already-normalized payloads without transport concerns.
    """
    def parse(self, payload: InboundPayload) -> InboundEvent | None:
        ...
