from __future__ import annotations

from dataclasses import dataclass
from typing import Protocol

from agentv2.worker.context import RoomContext


@dataclass(frozen=True, slots=True)
class SessionIdentity:
    workspace_id: str
    session_id: str


class IdentityResolver(Protocol):
    def resolve(self, context: RoomContext) -> SessionIdentity | None:
        ...
