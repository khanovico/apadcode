import asyncio
import logging
from typing import Callable, Optional

from ably.types.message import Message

from .channel import subscribe, unsubscribe
from .client import AblyClient


logger = logging.getLogger(__name__)


MessageHandler = Callable[[Message], None]


class AblySubscriber:
    def __init__(self, client: AblyClient, channel_name: str):
        self._client = client
        self._channel_name = channel_name
        self._channel = None
        self._is_subscribed = False

    async def subscribe_async(
        self,
        event_name: str,
        handler: MessageHandler,
        on_error: Optional[Callable[[Exception], None]] = None,
    ) -> None:
        if self._is_subscribed:
            logger.warning(f"Already subscribed to channel {self._channel_name}")
            return

        def message_handler(message: Message):
            if message.name == event_name:
                try:
                    handler(message)
                except Exception as e:
                    logger.error(f"Error handling message: {e}", exc_info=True)
                    if on_error:
                        on_error(e)

        try:
            from .channel import subscribe
            self._channel = await subscribe(
                self._client,
                self._channel_name,
                message_handler,
                on_error,
            )
            self._is_subscribed = True
            logger.info(f"Subscribed to channel {self._channel_name} for event {event_name}")
        except Exception as e:
            logger.error(f"Failed to subscribe to channel {self._channel_name}: {e}", exc_info=True)
            raise

    def subscribe(
        self,
        event_name: str,
        handler: MessageHandler,
        on_error: Optional[Callable[[Exception], None]] = None,
    ) -> None:
        import asyncio
        try:
            loop = asyncio.get_running_loop()
            asyncio.create_task(self.subscribe_async(event_name, handler, on_error))
        except RuntimeError:
            raise RuntimeError("subscribe() must be called from within an async context. Use subscribe_async() instead.")

    def unsubscribe(self) -> None:
        if self._channel is not None:
            try:
                unsubscribe(self._channel)
                self._is_subscribed = False
                self._channel = None
                logger.info(f"Unsubscribed from channel {self._channel_name}")
            except Exception as e:
                logger.error(f"Error unsubscribing from channel {self._channel_name}: {e}")

    def is_subscribed(self) -> bool:
        return self._is_subscribed

