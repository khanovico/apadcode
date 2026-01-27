import logging
from typing import Optional

import pika
from pika.channel import Channel
from pika.exceptions import AMQPChannelError

from .client import RabbitMQClient


logger = logging.getLogger(__name__)


def get_channel(client: RabbitMQClient) -> Channel:
    try:
        return client.connection.channel()
    except AMQPChannelError as e:
        logger.error(f"Failed to open channel: {e}")
        raise ConnectionError(f"Failed to open channel: {e}") from e


def close_channel(channel: Optional[Channel]) -> None:
    if channel is not None and not channel.is_closed:
        channel.close()
