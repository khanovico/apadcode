from __future__ import annotations

from dataclasses import dataclass


@dataclass(frozen=True, slots=True)
class RedisConfig:
    host: str
    port: int
    password: str | None = None
    db: int = 0
