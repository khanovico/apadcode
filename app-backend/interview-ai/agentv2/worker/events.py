from __future__ import annotations

from dataclasses import dataclass
import logging

from agentv2.contracts import EventType
from agentv2.contracts.json_types import JsonObject


@dataclass(frozen=True, slots=True)
class InboundEvent:
    """
    Normalized event parsed from transport payloads.
    The payload is validated JSON and event_type is a known EventType.
    """
    event_type: EventType
    payload: JsonObject


logger = logging.getLogger(__name__)


def coerce_payload(payload: object) -> str | None:
    """Extract a UTF-8 JSON string from payload variants."""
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


def parse_event_type(value: str) -> EventType | None:
    """Convert a string to an EventType, logging unknown values."""
    try:
        return EventType(value)
    except ValueError:
        logger.warning("Unknown data channel event type: %s", value)
        return None
