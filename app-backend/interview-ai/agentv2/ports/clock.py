from __future__ import annotations

from dataclasses import dataclass
from datetime import datetime, timezone
from typing import Protocol


class Clock(Protocol):
    def now_utc(self) -> datetime:
        ...


@dataclass(frozen=True, slots=True)
class SystemClock:
    def now_utc(self) -> datetime:
        return datetime.now(timezone.utc)
