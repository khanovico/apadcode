from __future__ import annotations

from dataclasses import dataclass

from agentv2.contracts.json_types import JsonObject


@dataclass(frozen=True, slots=True)
class InboundEvent:
    event_type: str
    payload: JsonObject
