from __future__ import annotations

from typing import Protocol

from agentv2.worker.events import InboundEvent


class InboundEventParser(Protocol):
    def parse(self, payload: object) -> InboundEvent | None:
        ...
