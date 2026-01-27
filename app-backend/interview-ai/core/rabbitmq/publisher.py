import logging
from typing import Any, Dict, Optional

import pika
from pika.channel import Channel

from .channel import close_channel, get_channel
from .client import RabbitMQClient


logger = logging.getLogger(__name__)


class PublishOptions:
    def __init__(
        self,
        exchange: str = "",
        routing_key: str = "",
        mandatory: bool = False,
        immediate: bool = False,
        headers: Optional[Dict[str, Any]] = None,
    ):
        self.exchange = exchange
        self.routing_key = routing_key
        self.mandatory = mandatory
        self.immediate = immediate
        self.headers = headers or {}


def publish(client: RabbitMQClient, body: bytes, options: PublishOptions) -> None:
    channel = get_channel(client)
    try:
        channel.basic_publish(
            exchange=options.exchange,
            routing_key=options.routing_key,
            body=body,
            properties=pika.BasicProperties(
                headers=options.headers,
                content_type="application/json",
                delivery_mode=2,
            ),
            mandatory=options.mandatory,
            immediate=options.immediate,
        )
    finally:
        close_channel(channel)


def declare_exchange(
    channel: Channel,
    name: str,
    exchange_type: str = "direct",
    durable: bool = False,
    auto_delete: bool = False,
    internal: bool = False,
    arguments: Optional[Dict[str, Any]] = None,
) -> None:
    channel.exchange_declare(
        exchange=name,
        exchange_type=exchange_type,
        durable=durable,
        auto_delete=auto_delete,
        internal=internal,
        arguments=arguments or {},
    )
