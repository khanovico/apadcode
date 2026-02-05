from __future__ import annotations

import json
import logging
from dataclasses import dataclass
from typing import Protocol

from agentv2.contracts.json_types import require_json_object
from agentv2.session.events import SessionEvent, SessionEventType
from agentv2.session.context import SessionContext
from agentv2.session.transport import InboundSessionEvent

logger = logging.getLogger(__name__)


class SessionEventCodec(Protocol):
    def encode(self, event: SessionEvent) -> bytes:
        ...

    def decode(
        self,
        payload: object,
        *,
        context: SessionContext,
    ) -> InboundSessionEvent | None:
        ...


@dataclass(frozen=True, slots=True)
class JsonSessionEventCodec(SessionEventCodec):
    def encode(self, event: SessionEvent) -> bytes:
        message = {"type": event.event_type.value, "payload": event.payload}
        return json.dumps(message).encode("utf-8")

    def decode(
        self,
        payload: object,
        *,
        context: SessionContext,
    ) -> InboundSessionEvent | None:
        try:
            decoded = _coerce_payload(payload)
            if not decoded:
                logger.warning("Empty data payload received")
                return None
            data = require_json_object(json.loads(decoded), "data_channel.payload")
            event_type_raw = data.get("type")
            payload_raw = data.get("payload")
            if not isinstance(event_type_raw, str):
                raise ValueError("Missing event type")
            if not isinstance(payload_raw, dict):
                raise ValueError("Missing payload")
            return InboundSessionEvent(
                context=context,
                event_type=SessionEventType(event_type_raw),
                payload=require_json_object(payload_raw, "data_channel.payload.payload"),
            )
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
