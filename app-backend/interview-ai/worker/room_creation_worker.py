import asyncio
import logging

from ably.types.message import Message

from core.ably.subscriber import AblySubscriber
from core.di.container import ApplicationContainer

logger = logging.getLogger(__name__)


class RoomCreationWorker:
    def __init__(self, container: ApplicationContainer):
        self._ably_client = container.ably_client()
        self._subscriber: AblySubscriber | None = None

    def _handle_room_creation(self, message: Message) -> None:
        data = message.data
        if not isinstance(data, dict):
            logger.error(f"Invalid message data type: {type(data)}")
            return

        logger.info(
            f"Room creation event received - room_id={data.get('room_id')}, "
            f"url={data.get('url')}, problem_id={data.get('problem_id')}, "
            f"problem_title={data.get('problem_title')}, language={data.get('language')}"
        )

    async def start(self) -> None:
        await self._ably_client.ensure_initialized()

        self._subscriber = AblySubscriber(
            self._ably_client,
            channel_name="room-creation",
        )

        await self._subscriber.subscribe_async(
            event_name="room.created",
            handler=self._handle_room_creation,
        )

        logger.info("Room creation worker started - subscription is working and listening for room.created events")

    async def stop(self) -> None:
        if self._subscriber:
            self._subscriber.unsubscribe()
            self._subscriber = None
        logger.info("Room creation worker stopped")
