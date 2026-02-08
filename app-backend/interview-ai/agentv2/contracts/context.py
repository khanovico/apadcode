from dataclasses import dataclass


@dataclass(frozen=True, slots=True)
class RoomContext:
    """
    Minimal room-level context shared across transports.

    Transports can extend this with subclass-specific fields. Keep this base
    stable so orchestration and identity resolution can depend on it without
    importing transport packages.
    """
    room_name: str
    room_metadata: str | None
