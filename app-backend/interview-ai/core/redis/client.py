from __future__ import annotations

import logging
import os
import asyncio
from dataclasses import dataclass
from threading import Lock
from typing import Iterable, Protocol

import redis as redis_sync
import redis.asyncio as redis_async


logger = logging.getLogger(__name__)

DEFAULT_PORT = 6379
DEFAULT_DB = 0
DEFAULT_TIMEOUT_SECONDS = 5.0
WORKSPACE_PREFIX = "workspace"
_shared_sync_client: redis_sync.Redis | None = None
_shared_sync_lock = Lock()
_shared_async_clients: dict[bool, RedisClient] = {}
_shared_async_lock = asyncio.Lock()


class AsyncRedisClient(Protocol):
    """
    Wrapper-level async Redis interface used across Interview AI modules.

    Why this interface exists:
    - Keeps third-party Redis types contained inside `core.redis`.
    - Lets higher-level modules depend on a stable contract instead of vendor
      implementation details.
    - Simplifies testing by allowing lightweight fakes that implement this
      protocol.

    Method scope:
    - Only includes operations currently needed by storage/prompt layers.
    - Additional operations should be added intentionally as usage grows.
    """

    async def get(self, name: str) -> bytes | str | None: ...
    async def set(self, name: str, value: object, ex: int | None = None) -> object: ...
    async def delete(self, *names: str) -> int: ...
    async def rpush(self, name: str, *values: object) -> int: ...
    async def lrange(self, name: str, start: int, end: int) -> list[str | bytes]: ...
    async def ltrim(self, name: str, start: int, end: int) -> bool: ...
    async def expire(self, name: str, time: int) -> bool: ...
    async def scan(
        self,
        cursor: int = 0,
        match: str | None = None,
        count: int | None = None,
    ) -> tuple[int, list[str | bytes]]: ...
    async def aclose(self) -> None: ...


@dataclass(frozen=True, slots=True)
class RedisConfig:
    """
    Redis connection settings sourced from environment variables.
    """
    host: str
    port: int
    password: str | None
    db: int = DEFAULT_DB
    socket_connect_timeout: float = DEFAULT_TIMEOUT_SECONDS
    socket_timeout: float = DEFAULT_TIMEOUT_SECONDS

    @classmethod
    def from_env(cls) -> "RedisConfig":
        host = os.getenv("REDIS_HOST", "").strip()
        if not host:
            logger.error("REDIS_HOST environment variable is not set")
            raise ValueError("REDIS_HOST environment variable is not set")

        port_value = os.getenv("REDIS_PORT", "").strip()
        if port_value:
            try:
                port = int(port_value)
            except ValueError as exc:
                logger.error("Invalid REDIS_PORT value: %s", port_value)
                raise ValueError("REDIS_PORT must be an integer") from exc
            if port <= 0:
                raise ValueError("REDIS_PORT must be a positive integer")
        else:
            port = DEFAULT_PORT

        password = os.getenv("REDIS_PASSWORD")
        if password is not None and password.strip() == "":
            password = None

        return cls(host=host, port=port, password=password)


def _validate_key_parts(parts: Iterable[str]) -> list[str]:
    clean_parts: list[str] = []
    for part in parts:
        normalized = part.strip()
        if not normalized:
            raise ValueError("Redis key parts cannot be empty")
        clean_parts.append(normalized)
    if not clean_parts:
        raise ValueError("Redis key must include at least one part")
    return clean_parts


def build_key(*parts: str) -> str:
    """Build a Redis key. Example: build_key("room", "abc", "state") -> "room:abc:state"."""
    return ":".join(_validate_key_parts(parts))


def workspace_key(workspace_id: str, *parts: str) -> str:
    """Build a workspace-scoped key. Example: workspace_key("ws123", "session", "abc") -> "workspace:ws123:session:abc"."""
    workspace_id = workspace_id.strip()
    if not workspace_id:
        raise ValueError("workspace_id is required for Redis keys")
    return build_key(WORKSPACE_PREFIX, workspace_id, *parts)


class RedisClient:
    """
    Async Redis client with environment-backed configuration.
    """
    def __init__(self, client: AsyncRedisClient):
        self._client = client

    @property
    def client(self) -> AsyncRedisClient:
        if self._client is None:
            raise ConnectionError("Redis client is not initialized")
        return self._client

    async def close(self) -> None:
        if self._client is not None:
            await self._client.aclose()
            self._client = None

    @classmethod
    async def create(
        cls,
        config: RedisConfig | None = None,
        *,
        decode_responses: bool = True,
    ) -> "RedisClient":
        if config is None:
            config = RedisConfig.from_env()
        client = redis_async.Redis(
            host=config.host,
            port=config.port,
            password=config.password,
            db=config.db,
            socket_connect_timeout=config.socket_connect_timeout,
            socket_timeout=config.socket_timeout,
            decode_responses=decode_responses,
        )
        try:
            await client.ping()
        except Exception as exc:
            logger.error("Failed to connect to Redis: %s", exc)
            raise ConnectionError("Failed to connect to Redis") from exc

        logger.info("Redis connected successfully")
        return cls(client)


def create_sync_client(
    config: RedisConfig | None = None,
    *,
    decode_responses: bool = True,
) -> redis_sync.Redis:
    if config is None:
        config = RedisConfig.from_env()
    client = redis_sync.Redis(
        host=config.host,
        port=config.port,
        password=config.password,
        db=config.db,
        socket_connect_timeout=config.socket_connect_timeout,
        socket_timeout=config.socket_timeout,
        decode_responses=decode_responses,
    )
    try:
        client.ping()
    except Exception as exc:
        logger.error("Failed to connect to Redis: %s", exc)
        raise ConnectionError("Failed to connect to Redis") from exc
    logger.info("Redis connected successfully")
    return client


def get_shared_sync_client(
    config: RedisConfig | None = None,
    *,
    decode_responses: bool = True,
) -> redis_sync.Redis:
    """
    Return a process-wide shared sync Redis client.

    This is intended for low-latency shared utilities (for example prompt
    caching) where creating a new connection per call would be wasteful.
    """
    global _shared_sync_client
    if _shared_sync_client is not None:
        return _shared_sync_client
    with _shared_sync_lock:
        if _shared_sync_client is not None:
            return _shared_sync_client
        _shared_sync_client = create_sync_client(
            config=config,
            decode_responses=decode_responses,
        )
        return _shared_sync_client


async def get_shared_async_client(
    config: RedisConfig | None = None,
    *,
    decode_responses: bool = True,
) -> AsyncRedisClient:
    """
    Return a process-wide shared async Redis client.

    Clients are keyed by `decode_responses` to avoid mixing string/bytes
    decoding behavior across call sites with different expectations.
    """
    existing = _shared_async_clients.get(decode_responses)
    if existing is not None:
        return existing.client
    async with _shared_async_lock:
        existing = _shared_async_clients.get(decode_responses)
        if existing is not None:
            return existing.client
        created = await RedisClient.create(
            config=config,
            decode_responses=decode_responses,
        )
        _shared_async_clients[decode_responses] = created
        return created.client


async def close_shared_async_clients() -> None:
    """
    Close and clear all process-wide shared async Redis clients.

    This should be called when a worker process is shutting down, or when
    no active sessions remain and the process wants to release resources.
    """
    async with _shared_async_lock:
        entries = list(_shared_async_clients.values())
        _shared_async_clients.clear()
    for entry in entries:
        try:
            await entry.close()
        except Exception:
            logger.exception("Failed to close shared async Redis client")
