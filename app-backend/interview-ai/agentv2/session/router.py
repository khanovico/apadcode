from __future__ import annotations

from dataclasses import dataclass

from agentv2.session.handlers import SessionEventHandler
from agentv2.session.transport import InboundSessionEvent


@dataclass(slots=True)
class SessionEventRouter:
    handlers: tuple[SessionEventHandler, ...]

    def handle_event(self, inbound: InboundSessionEvent) -> None:
        for handler in self.handlers:
            if handler.handles(inbound.event_type):
                handler.handle(inbound)
                return
