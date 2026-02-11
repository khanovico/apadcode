from __future__ import annotations

from dataclasses import dataclass, field

from agentv2.contracts import AuditLogEntry, ChatTurn, InterviewState
from agentv2.ports import AuditLogStore, ChatHistoryStore, SessionStateStore


@dataclass(slots=True)
class InMemorySessionStateStore(SessionStateStore):
    _states: dict[str, InterviewState] = field(default_factory=dict)

    async def get(self, workspace_id: str, session_id: str) -> InterviewState | None:
        return self._states.get(self._key(workspace_id, session_id))

    async def save(self, workspace_id: str, session_id: str, state: InterviewState) -> None:
        self._states[self._key(workspace_id, session_id)] = state

    async def delete(self, workspace_id: str, session_id: str) -> None:
        self._states.pop(self._key(workspace_id, session_id), None)

    @staticmethod
    def _key(workspace_id: str, session_id: str) -> str:
        return f"{workspace_id}:{session_id}"


@dataclass(slots=True)
class InMemoryAuditLogStore(AuditLogStore):
    _entries: list[AuditLogEntry] = field(default_factory=list)

    async def append(self, entry: AuditLogEntry) -> None:
        self._entries.append(entry)

    async def delete(self, workspace_id: str, session_id: str) -> None:
        self._entries = [
            entry
            for entry in self._entries
            if not (entry.workspace_id == workspace_id and entry.session_id == session_id)
        ]


@dataclass(slots=True)
class InMemoryChatHistoryStore(ChatHistoryStore):
    """
    Process-local chat history store used only for local/default orchestrator wiring.

    Production path should use Redis-backed history, but this implementation is
    still useful for quick local runs and deterministic unit tests.
    """

    _turns: dict[str, list[ChatTurn]] = field(default_factory=dict)

    async def get_recent(
        self,
        workspace_id: str,
        session_id: str,
        limit: int,
    ) -> tuple[ChatTurn, ...]:
        turns = self._turns.get(self._key(workspace_id, session_id), [])
        if limit <= 0:
            return tuple()
        return tuple(turns[-limit:])

    async def append(
        self,
        workspace_id: str,
        session_id: str,
        turn: ChatTurn,
    ) -> None:
        key = self._key(workspace_id, session_id)
        turns = self._turns.setdefault(key, [])
        turns.append(turn)

    async def delete(self, workspace_id: str, session_id: str) -> None:
        self._turns.pop(self._key(workspace_id, session_id), None)

    @staticmethod
    def _key(workspace_id: str, session_id: str) -> str:
        return f"{workspace_id}:{session_id}"
