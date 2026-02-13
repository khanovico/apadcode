from __future__ import annotations

from typing import Protocol

from agentv2.contracts import AuditLogEntry, ChatTurn, InterviewState


class SessionStateStore(Protocol):
    async def get(self, workspace_id: str, session_id: str) -> InterviewState | None:
        ...

    async def save(self, workspace_id: str, session_id: str, state: InterviewState) -> None:
        ...

    async def delete(self, workspace_id: str, session_id: str) -> None:
        ...


class AuditLogStore(Protocol):
    async def append(self, entry: AuditLogEntry) -> None:
        ...

    async def delete(self, workspace_id: str, session_id: str) -> None:
        ...


class ChatHistoryStore(Protocol):
    """
    Persistent chat-turn storage for interview context reconstruction.

    The interviewer uses this store to fetch recent turns as prompt context.
    Implementations should preserve per-session ordering and keep data scoped
    by workspace and session identifiers.
    """

    async def get_recent(
        self,
        workspace_id: str,
        session_id: str,
        limit: int,
    ) -> tuple[ChatTurn, ...]:
        ...

    async def append(
        self,
        workspace_id: str,
        session_id: str,
        turn: ChatTurn,
    ) -> None:
        ...

    async def delete(self, workspace_id: str, session_id: str) -> None:
        ...
