import logging
from typing import Any, Callable, Dict, Optional

import pika
from pika.channel import Channel
from pika.spec import Basic, BasicProperties

from .channel import close_channel, get_channel
from .client import RabbitMQClient


logger = logging.getLogger(__name__)


class ConsumeOptions:
    def __init__(
        self,
        queue: str,
        consumer_tag: str = "",
        auto_ack: bool = False,
        exclusive: bool = False,
        arguments: Optional[Dict[str, Any]] = None,
    ):
        self.queue = queue
        self.consumer_tag = consumer_tag
        self.auto_ack = auto_ack
        self.exclusive = exclusive
        self.arguments = arguments or {}


MessageHandler = Callable[[Channel, Basic.Deliver, BasicProperties, bytes], None]


def consume(client: RabbitMQClient, options: ConsumeOptions, handler: MessageHandler) -> None:
    channel = get_channel(client)
    
    def wrapped_handler(
        ch: Channel,
        method: Basic.Deliver,
        properties: BasicProperties,
        body: bytes,
    ) -> None:
        try:
            handler(ch, method, properties, body)
            if not options.auto_ack:
                ch.basic_ack(delivery_tag=method.delivery_tag)
        except Exception as e:
            logger.error(f"Message handler error: {e}")
            if not options.auto_ack:
                ch.basic_nack(delivery_tag=method.delivery_tag, requeue=True)
            raise
    
    try:
        channel.basic_consume(
            queue=options.queue,
            on_message_callback=wrapped_handler,
            auto_ack=options.auto_ack,
            exclusive=options.exclusive,
            arguments=options.arguments,
            consumer_tag=options.consumer_tag,
        )
        channel.start_consuming()
    finally:
        close_channel(channel)


def declare_queue(
    channel: Channel,
    name: str,
    durable: bool = False,
    auto_delete: bool = False,
    exclusive: bool = False,
    arguments: Optional[Dict[str, Any]] = None,
) -> pika.spec.Queue.DeclareOk:
    return channel.queue_declare(
        queue=name,
        durable=durable,
        auto_delete=auto_delete,
        exclusive=exclusive,
        arguments=arguments or {},
    )


def bind_queue(
    channel: Channel,
    queue_name: str,
    routing_key: str,
    exchange: str,
    arguments: Optional[Dict[str, Any]] = None,
) -> None:
    channel.queue_bind(
        queue=queue_name,
        routing_key=routing_key,
        exchange=exchange,
        arguments=arguments or {},
    )
