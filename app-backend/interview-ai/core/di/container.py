import logging
import os
from typing import Optional

import pika
from dependency_injector import containers, providers
from pika.exceptions import AMQPConnectionError

from ..ably.client import AblyClient
from ..rabbitmq.client import RabbitMQClient
from ..redis.client import RedisClient, create_redis_client, load_redis_config
from ..redis.config import RedisConfig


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

    redis_config = providers.Factory(
        RedisConfig,
        host=config.redis.host,
        port=config.redis.port,
        password=config.redis.password,
        db=config.redis.db,
    )

    redis_client = providers.Singleton(
        create_redis_client,
        config=redis_config,
    )


def create_container(
    rabbitmq_conn_str: Optional[str] = None,
    ably_api_key: Optional[str] = None,
    redis_host: Optional[str] = None,
    redis_port: Optional[int] = None,
    redis_password: Optional[str] = None,
    redis_db: Optional[int] = None,
    require_rabbitmq: bool = True,
    require_ably: bool = True,
    require_redis: bool = False,
) -> ApplicationContainer:
    if require_rabbitmq:
        if rabbitmq_conn_str is None:
            rabbitmq_conn_str = os.getenv("RMQ_CONN_STR")
            if not rabbitmq_conn_str:
                logger.error("RMQ_CONN_STR environment variable is not set")
                raise ValueError("RMQ_CONN_STR environment variable is not set")

    if require_ably:
        if ably_api_key is None:
            ably_api_key = os.getenv("ABLY_FULL_ACCESS_KEY")
            if not ably_api_key:
                logger.error("ABLY_FULL_ACCESS_KEY environment variable is not set")
                raise ValueError("ABLY_FULL_ACCESS_KEY environment variable is not set")

    if require_redis:
        if redis_host is None or redis_port is None:
            cfg = load_redis_config()
            if redis_host is None:
                redis_host = cfg.host
            if redis_port is None:
                redis_port = cfg.port
            if redis_password is None:
                redis_password = cfg.password
            if redis_db is None:
                redis_db = cfg.db
        if redis_db is None:
            redis_db = 0

    container = ApplicationContainer()
    if rabbitmq_conn_str is not None:
        container.config.rabbitmq.connection_string.from_value(rabbitmq_conn_str)
    if ably_api_key is not None:
        container.config.ably.api_key.from_value(ably_api_key)
    if redis_host is not None and redis_port is not None:
        container.config.redis.host.from_value(redis_host)
        container.config.redis.port.from_value(redis_port)
        container.config.redis.password.from_value(redis_password)
        container.config.redis.db.from_value(redis_db or 0)

    if require_rabbitmq:
        try:
            container.rabbitmq_client()
            logger.info("RabbitMQ connected successfully")
        except AMQPConnectionError as e:
            logger.error(f"Failed to connect to RabbitMQ: {e}")
            raise ConnectionError(f"Failed to connect to RabbitMQ: {e}") from e

    if require_ably:
        logger.info("Ably client will be initialized lazily when first accessed")

    if require_redis:
        try:
            client = container.redis_client()
            client.client.ping()
            logger.info("Redis connected successfully")
        except Exception as e:
            logger.error(f"Failed to connect to Redis: {e}")
            raise ConnectionError(f"Failed to connect to Redis: {e}") from e
    return container


def close_container(container: ApplicationContainer) -> None:
    if _is_configured(container, "rabbitmq", "connection_string"):
        try:
            rabbitmq_client = container.rabbitmq_client()
            rabbitmq_client.close()
        except Exception as e:
            logger.error(f"Error closing RabbitMQ client: {e}")

    if _is_configured(container, "ably", "api_key"):
        try:
            ably_client = container.ably_client()
            ably_client.close()
        except Exception as e:
            logger.error(f"Error closing Ably client: {e}")

    if _is_configured(container, "redis", "host"):
        try:
            redis_client = container.redis_client()
            redis_client.client.close()
        except Exception as e:
            logger.error(f"Error closing Redis client: {e}")

    container.shutdown_resources()


def _is_configured(container: ApplicationContainer, section: str, key: str) -> bool:
    try:
        provider = getattr(container.config, section)
        value = getattr(provider, key)()
        return value is not None
    except Exception:
        return False
