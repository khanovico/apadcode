from __future__ import annotations

from dataclasses import dataclass


@dataclass(frozen=True, slots=True)
class RoomContext:
    room_name: str
    room_metadata: str | None
