from __future__ import annotations

import asyncio
import logging
from dataclasses import dataclass

from livekit.agents import JobContext

from agentv2.worker import PayloadHandler, RoomContext
from agentv2.worker.runner import TransportSession

logger = logging.getLogger(__name__)


@dataclass(slots=True)
class LiveKitTransportSession(TransportSession):
    ctx: JobContext

    async def connect(self) -> None:
        await self.ctx.connect()

    def get_context(self) -> RoomContext:
        room = self.ctx.room
        if room is None:
            raise RuntimeError("LiveKit job has no room context")
        return RoomContext(room_name=room.name, room_metadata=room.metadata)

    def on_payload(self, handler: PayloadHandler) -> None:
        room = self.ctx.room
        if room is None:
            raise RuntimeError("LiveKit job has no room context")

        def _on_data(payload: object, *_args: object, **_kwargs: object) -> None:
            handler(payload)

        if hasattr(room, "on"):
            try:
                room.on("data_received", _on_data)
                logger.info("Subscribed to LiveKit data_received events")
                return
            except Exception as exc:
                logger.error(f"Failed to subscribe to data_received events: {exc}")
        logger.warning("Room does not support data event subscriptions")

    async def wait_forever(self) -> None:
        await asyncio.Event().wait()
