from __future__ import annotations

import os
from dataclasses import dataclass

import redis

from core.redis.config import RedisConfig


@dataclass(frozen=True, slots=True)
class RedisClient:
    client: redis.Redis


def load_redis_config() -> RedisConfig:
    host = os.getenv("REDIS_HOST")
    if not host:
        raise ValueError("REDIS_HOST environment variable is not set")

    port_raw = os.getenv("REDIS_PORT", "6379")
    try:
        port = int(port_raw)
    except ValueError as exc:
        raise ValueError("REDIS_PORT must be an integer") from exc

    password = os.getenv("REDIS_PASSWORD")
    db_raw = os.getenv("REDIS_DB", "0")
    try:
        db = int(db_raw)
    except ValueError as exc:
        raise ValueError("REDIS_DB must be an integer") from exc

    return RedisConfig(host=host, port=port, password=password, db=db)


def create_redis_client(config: RedisConfig) -> RedisClient:
    client = redis.Redis(
        host=config.host,
        port=config.port,
        password=config.password,
        db=config.db,
        decode_responses=True,
    )
    return RedisClient(client=client)
