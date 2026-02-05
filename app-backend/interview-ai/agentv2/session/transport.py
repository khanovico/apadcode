from __future__ import annotations

from dataclasses import dataclass
from typing import Callable, Protocol

from agentv2.contracts import JsonObject
from agentv2.session.context import SessionContext
from agentv2.session.events import SessionEvent, SessionEventType


@dataclass(frozen=True, slots=True)
class InboundSessionEvent:
    context: SessionContext
    event_type: SessionEventType
    payload: JsonObject


class SessionEventPublisher(Protocol):
    def publish(self, context: SessionContext, event: SessionEvent) -> None:
        ...


class SessionEventSubscriber(Protocol):
    def subscribe(self, handler: Callable[[InboundSessionEvent], None]) -> None:
        ...
