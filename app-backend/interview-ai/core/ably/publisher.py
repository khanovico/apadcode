import logging
from typing import Any, Dict, Optional

from .channel import get_channel
from .client import AblyClient


logger = logging.getLogger(__name__)


async def publish(
    client: AblyClient,
    channel_name: str,
    event_name: str,
    data: Any,
    extras: Optional[Dict[str, Any]] = None,
) -> None:
    try:
        channel = await get_channel(client, channel_name)
        await channel.publish(event_name, data, extras=extras)
    except Exception as e:
        logger.error(f"Failed to publish message to Ably: {e}")
        raise ConnectionError(f"Failed to publish message to Ably: {e}") from e

