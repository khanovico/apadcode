import logging
import os
from typing import Optional

import pika
from dependency_injector import containers, providers
from pika.exceptions import AMQPConnectionError

from ..ably.client import AblyClient
from ..rabbitmq.client import RabbitMQClient
from ..redis.client import RedisClient


logger = logging.getLogger(__name__)


class ApplicationContainer(containers.DeclarativeContainer):
    config = providers.Configuration()

    rabbitmq_connection_factory = providers.Factory(
        pika.BlockingConnection,
        parameters=providers.Factory(
            pika.URLParameters,
            url=config.rabbitmq.connection_string,
        ),
    )

    rabbitmq_client = providers.Singleton(
        RabbitMQClient,
        connection=rabbitmq_connection_factory,
    )

    ably_client = providers.Singleton(
        AblyClient,
        api_key=config.ably.api_key,
    )

    redis_client = providers.Object()


async def create_container(
    rabbitmq_conn_str: Optional[str] = None,
    ably_api_key: Optional[str] = None,
) -> ApplicationContainer:
    if rabbitmq_conn_str is None:
        rabbitmq_conn_str = os.getenv("RMQ_CONN_STR")
        if not rabbitmq_conn_str:
            logger.error("RMQ_CONN_STR environment variable is not set")
            raise ValueError("RMQ_CONN_STR environment variable is not set")

    if ably_api_key is None:
        ably_api_key = os.getenv("ABLY_FULL_ACCESS_KEY")
        if not ably_api_key:
            logger.error("ABLY_FULL_ACCESS_KEY environment variable is not set")
            raise ValueError("ABLY_FULL_ACCESS_KEY environment variable is not set")

    container = ApplicationContainer()
    container.config.rabbitmq.connection_string.from_value(rabbitmq_conn_str)
    container.config.ably.api_key.from_value(ably_api_key)

    try:
        container.rabbitmq_client()
        logger.info("RabbitMQ connected successfully")
    except AMQPConnectionError as e:
        logger.error(f"Failed to connect to RabbitMQ: {e}")
        raise ConnectionError(f"Failed to connect to RabbitMQ: {e}") from e

    try:
        redis_client = await RedisClient.create()
        container.redis_client.override(providers.Object(redis_client))
    except Exception as e:
        logger.error("Failed to initialize Redis: %s", e)
        raise

    logger.info("Ably client will be initialized lazily when first accessed")
    return container


async def close_container(container: ApplicationContainer) -> None:
    try:
        rabbitmq_client = container.rabbitmq_client()
        rabbitmq_client.close()
    except Exception as e:
        logger.error(f"Error closing RabbitMQ client: {e}")

    try:
        ably_client = container.ably_client()
        ably_client.close()
    except Exception as e:
        logger.error(f"Error closing Ably client: {e}")

    try:
        redis_client = container.redis_client()
        await redis_client.close()
    except Exception as e:
        logger.error(f"Error closing Redis client: {e}")

    container.shutdown_resources()
