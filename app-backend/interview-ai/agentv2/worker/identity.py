from __future__ import annotations

from dataclasses import dataclass
from typing import Protocol, TypeVar

from agentv2.worker.context import RoomContext


@dataclass(frozen=True, slots=True)
class SessionIdentity:
    workspace_id: str
    session_id: str


ContextT = TypeVar("ContextT", bound=RoomContext)


class IdentityResolver(Protocol[ContextT]):
    """
    Adapter that maps a RoomContext to a SessionIdentity.

    Role:
    - Extracts workspace_id and session_id from transport context.
    - Enforces workspace scoping before orchestration begins.

    Customization:
    - LiveKit: read from room metadata or participant attributes.
    - HTTP/WebSocket: read from auth claims or request headers.
    - Testing: provide deterministic identities for fixtures.
    """
    def resolve(self, context: ContextT) -> SessionIdentity | None:
        ...
