from __future__ import annotations

from dataclasses import dataclass
from typing import Protocol

from agentv2.session.context import SessionContext


@dataclass(frozen=True, slots=True)
class SessionIdentity:
    session_id: str
    workspace_id: str


class SessionIdentityProvider(Protocol):
    def resolve(self, context: SessionContext) -> SessionIdentity:
        ...


@dataclass(frozen=True, slots=True)
class CompositeSessionIdentityProvider(SessionIdentityProvider):
    providers: tuple[SessionIdentityProvider, ...]

    def resolve(self, context: SessionContext) -> SessionIdentity:
        last_error: Exception | None = None
        for provider in self.providers:
            try:
                return provider.resolve(context)
            except Exception as exc:
                last_error = exc
        if last_error:
            raise last_error
        raise ValueError("No session identity providers configured")
