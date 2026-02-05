from __future__ import annotations

from dataclasses import dataclass


@dataclass(frozen=True, slots=True)
class SessionContext:
    room_name: str
    participant_id: str
    room_metadata: str | None = None
