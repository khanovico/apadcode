from __future__ import annotations

import json
import logging
from dataclasses import dataclass

from agentv2.contracts.json_types import JsonObject, require_json_object, require_str
from agentv2.worker import InboundEvent
from agentv2.worker.parser import InboundEventParser

logger = logging.getLogger(__name__)


@dataclass(frozen=True, slots=True)
class LiveKitInboundEventParser(InboundEventParser):
    def parse(self, payload: object) -> InboundEvent | None:
        try:
            decoded = _coerce_payload(payload)
            if not decoded:
                return None
            data = require_json_object(json.loads(decoded), "data_channel.payload")
            event_type = require_str(data.get("type"), "data_channel.type")
            raw_payload = data.get("payload")
            event_payload = require_json_object(raw_payload, "data_channel.payload")
            return InboundEvent(event_type=event_type, payload=event_payload)
        except Exception as exc:
            logger.error(f"Failed to parse data payload: {exc}")
            return None


def _coerce_payload(payload: object) -> str | None:
    if isinstance(payload, (bytes, bytearray)):
        return payload.decode("utf-8")
    if isinstance(payload, str):
        return payload
    data_attr = getattr(payload, "data", None)
    if isinstance(data_attr, (bytes, bytearray)):
        return data_attr.decode("utf-8")
    if isinstance(data_attr, str):
        return data_attr
    return None
