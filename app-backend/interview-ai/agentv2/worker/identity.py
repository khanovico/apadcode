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
    def resolve(self, context: ContextT) -> SessionIdentity | None:
        ...
