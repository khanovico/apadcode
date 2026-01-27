import logging
from typing import Callable, Optional

from ably import AblyRealtime
from ably.types.message import Message

from .client import AblyClient


logger = logging.getLogger(__name__)


async def get_channel(client: AblyClient, channel_name: str):
    try:
        await client.ensure_initialized()
        channel = client.client.channels.get(channel_name)
        return channel
    except Exception as e:
        logger.error(f"Failed to get Ably channel: {e}", exc_info=True)
        raise ConnectionError(f"Failed to get Ably channel: {e}") from e


MessageHandler = Callable[[Message], None]


async def subscribe(
    client: AblyClient,
    channel_name: str,
    handler: MessageHandler,
    on_error: Optional[Callable[[Exception], None]] = None,
):
    channel = await get_channel(client, channel_name)

    def message_handler(message: Message):
        try:
            handler(message)
        except Exception as e:
            logger.error(f"Message handler error: {e}")
            if on_error:
                on_error(e)
            raise

    await channel.subscribe(message_handler)

    if on_error:
        channel.on("failed", lambda state_change: on_error(
            Exception(state_change.reason.message if state_change.reason else "Channel subscription failed")
        ))
    
    channel.on("detached", lambda state_change: logger.warning(f"Channel {channel_name} detached"))
    channel.on("suspended", lambda state_change: logger.warning(f"Channel {channel_name} suspended"))

    return channel


def unsubscribe(channel) -> None:
    if channel is not None:
        try:
            channel.unsubscribe()
        except Exception as e:
            logger.error(f"Error unsubscribing from channel: {e}")

