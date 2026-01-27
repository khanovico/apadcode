import logging
import os
from typing import Optional

import pika
from pika.connection import Connection
from pika.exceptions import AMQPConnectionError


logger = logging.getLogger(__name__)


class RabbitMQClient:
    def __init__(self, connection: Connection):
        self._connection = connection

    @property
    def connection(self) -> Connection:
        if self._connection is None or self._connection.is_closed:
            raise ConnectionError("RabbitMQ connection is not initialized or closed")
        return self._connection

    def is_connected(self) -> bool:
        return self._connection is not None and not self._connection.is_closed

    def close(self) -> None:
        if self._connection is not None and not self._connection.is_closed:
            self._connection.close()
            self._connection = None

    @classmethod
    def create(cls, conn_str: Optional[str] = None) -> "RabbitMQClient":
        if conn_str is None:
            conn_str = os.getenv("RMQ_CONN_STR")
            if not conn_str:
                logger.error("RMQ_CONN_STR environment variable is not set")
                raise ValueError("RMQ_CONN_STR environment variable is not set")

        try:
            params = pika.URLParameters(conn_str)
            connection = pika.BlockingConnection(params)
            logger.info("RabbitMQ connected successfully")
            return cls(connection)
        except AMQPConnectionError as e:
            logger.error(f"Failed to connect to RabbitMQ: {e}")
            raise ConnectionError(f"Failed to connect to RabbitMQ: {e}") from e
