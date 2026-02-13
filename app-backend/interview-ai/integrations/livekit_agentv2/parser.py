from __future__ import annotations

import json
import logging
from dataclasses import dataclass

from agentv2.contracts.json_types import JsonObject, require_json_object, require_str
from agentv2.worker import InboundEvent
from agentv2.worker.events import InboundPayload
from agentv2.worker.events import coerce_payload, parse_event_type
from agentv2.worker.parser import InboundEventParser

logger = logging.getLogger(__name__)


@dataclass(frozen=True, slots=True)
class LiveKitInboundEventParser(InboundEventParser):
    """
    Parse LiveKit data channel payloads into InboundEvent.
    Validates the envelope and drops unknown event types.
    """
    def parse(self, payload: InboundPayload) -> InboundEvent | None:
        """Decode JSON payloads and validate event envelopes."""
        try:
            decoded = coerce_payload(payload)
            if not decoded:
                return None
            data = require_json_object(json.loads(decoded), "data_channel.payload")
            event_type = parse_event_type(require_str(data.get("type"), "data_channel.type"))
            if event_type is None:
                return None
            raw_payload = data.get("payload")
            event_payload = require_json_object(raw_payload, "data_channel.payload")
            return InboundEvent(event_type=event_type, payload=event_payload)
        except Exception as exc:
            logger.error(f"Failed to parse data payload: {exc}")
            return None
