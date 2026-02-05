from __future__ import annotations

import logging
from dataclasses import dataclass
from typing import Callable

from agentv2.session import (
    InboundSessionEvent,
    SessionContext,
    SessionEvent,
    SessionEventCodec,
    SessionEventPublisher,
    SessionEventSubscriber,
)

logger = logging.getLogger(__name__)


@dataclass(slots=True)
class LiveKitSessionPublisher(SessionEventPublisher):
    room: object
    codec: SessionEventCodec

    def publish(self, context: SessionContext, event: SessionEvent) -> None:
        _ = context
        payload = self.codec.encode(event)
        if hasattr(self.room, "local_participant") and hasattr(self.room.local_participant, "publish_data"):
            try:
                self.room.local_participant.publish_data(payload, reliable=True)
                return
            except Exception as exc:
                logger.error(f"Failed to publish data via local participant: {exc}")
        if hasattr(self.room, "publish_data"):
            try:
                self.room.publish_data(payload, reliable=True)
                return
            except Exception as exc:
                logger.error(f"Failed to publish data via room: {exc}")
        logger.warning("Room does not support publish_data")


@dataclass(slots=True)
class LiveKitSessionSubscriber(SessionEventSubscriber):
    room: object
    room_name: str
    room_metadata: str | None
    codec: SessionEventCodec

    def subscribe(self, handler: Callable[[InboundSessionEvent], None]) -> None:
        if hasattr(self.room, "on"):
            try:
                self.room.on("data_received", self._build_handler(handler))
                logger.info("Subscribed to LiveKit data_received events")
                return
            except Exception as exc:
                logger.error(f"Failed to subscribe to data_received events: {exc}")
        logger.warning("Room does not support data event subscriptions")

    def _build_handler(self, handler: Callable[[InboundSessionEvent], None]):
        async def on_data_received(payload: object, participant: object | None = None) -> None:
            participant_id = getattr(participant, "identity", "unknown")
            context = SessionContext(
                room_name=self.room_name,
                participant_id=participant_id,
                room_metadata=self.room_metadata,
            )
            event = self.codec.decode(payload, context=context)
            if event is None:
                return
            handler(event)

        return on_data_received
