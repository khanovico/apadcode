from __future__ import annotations

from typing import Protocol

from agentv2.worker.events import InboundEvent, InboundPayload


class InboundEventParser(Protocol):
    def parse(self, payload: InboundPayload) -> InboundEvent | None:
        ...
