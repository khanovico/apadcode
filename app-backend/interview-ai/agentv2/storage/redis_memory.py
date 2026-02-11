from __future__ import annotations

import json
import pickle
from dataclasses import dataclass
from datetime import datetime, timezone
import logging

from agentv2.contracts import AuditLogEntry, ChatTurn, InterviewState, SpeakerRole
from agentv2.ports import AuditLogStore, ChatHistoryStore, SessionStateStore
from core.redis import AsyncRedisClient, workspace_key

SESSION_STATE_PREFIX = "interview_state"
AUDIT_LOG_PREFIX = "audit_log"
CHAT_HISTORY_PREFIX = "chat_history"
DEFAULT_SESSION_TTL_SECONDS = 60 * 60 * 24
logger = logging.getLogger(__name__)


@dataclass(slots=True)
class RedisSessionStateStore(SessionStateStore):
    client: AsyncRedisClient
    key_prefix: str = SESSION_STATE_PREFIX
    ttl_seconds: int | None = DEFAULT_SESSION_TTL_SECONDS

    async def get(self, workspace_id: str, session_id: str) -> InterviewState | None:
        key = workspace_key(workspace_id, self.key_prefix, session_id)
        payload = await self.client.get(key)
        if payload is None:
            return None
        return InterviewState.from_json(json.loads(payload))

    async def save(self, workspace_id: str, session_id: str, state: InterviewState) -> None:
        key = workspace_key(workspace_id, self.key_prefix, session_id)
        payload = json.dumps(state.to_json())
        if self.ttl_seconds and self.ttl_seconds > 0:
            await self.client.set(key, payload, ex=self.ttl_seconds)
        else:
            await self.client.set(key, payload)

    async def delete(self, workspace_id: str, session_id: str) -> None:
        key = workspace_key(workspace_id, self.key_prefix, session_id)
        await self.client.delete(key)


@dataclass(slots=True)
class RedisAuditLogStore(AuditLogStore):
    client: AsyncRedisClient
    key_prefix: str = AUDIT_LOG_PREFIX
    ttl_seconds: int | None = DEFAULT_SESSION_TTL_SECONDS

    async def append(self, entry: AuditLogEntry) -> None:
        key = workspace_key(entry.workspace_id, self.key_prefix, entry.session_id)
        payload = pickle.dumps(entry)
        await self.client.rpush(key, payload)
        if self.ttl_seconds and self.ttl_seconds > 0:
            await self.client.expire(key, self.ttl_seconds)

    async def delete(self, workspace_id: str, session_id: str) -> None:
        key = workspace_key(workspace_id, self.key_prefix, session_id)
        await self.client.delete(key)


@dataclass(slots=True)
class RedisChatHistoryStore(ChatHistoryStore):
    """
    Redis-backed chat turn history for interview prompt context.

    Key format:
    - `workspace:{workspace_id}:chat_history:{session_id}`

    Storage model:
    - Redis list where each item is one serialized `ChatTurn` JSON object.
    - Appends preserve chronological order.
    - Reads use LRANGE tail for low-latency "latest N turns".
    """

    client: AsyncRedisClient
    key_prefix: str = CHAT_HISTORY_PREFIX
    ttl_seconds: int | None = DEFAULT_SESSION_TTL_SECONDS
    max_turns: int = 200

    async def get_recent(
        self,
        workspace_id: str,
        session_id: str,
        limit: int,
    ) -> tuple[ChatTurn, ...]:
        if limit <= 0:
            return tuple()
        key = workspace_key(workspace_id, self.key_prefix, session_id)
        payloads = await self.client.lrange(key, -limit, -1)
        turns: list[ChatTurn] = []
        for payload in payloads:
            try:
                text = payload.decode("utf-8") if isinstance(payload, bytes) else str(payload)
                data = json.loads(text)
                timestamp_raw = str(data["timestamp_utc"])
                if timestamp_raw.endswith("Z"):
                    timestamp_raw = timestamp_raw.replace("Z", "+00:00")
                turns.append(
                    ChatTurn(
                        speaker=SpeakerRole(str(data["speaker"])),
                        text=str(data["text"]),
                        timestamp_utc=datetime.fromisoformat(timestamp_raw).astimezone(timezone.utc),
                    )
                )
            except Exception:
                logger.exception("Failed to parse Redis chat history payload for session=%s", session_id)
        return tuple(turns)

    async def append(
        self,
        workspace_id: str,
        session_id: str,
        turn: ChatTurn,
    ) -> None:
        key = workspace_key(workspace_id, self.key_prefix, session_id)
        payload = json.dumps(
            {
                "speaker": turn.speaker.value,
                "text": turn.text,
                "timestamp_utc": turn.timestamp_utc.astimezone(timezone.utc).isoformat().replace("+00:00", "Z"),
            }
        )
        await self.client.rpush(key, payload)
        if self.max_turns > 0:
            await self.client.ltrim(key, -self.max_turns, -1)
        if self.ttl_seconds and self.ttl_seconds > 0:
            await self.client.expire(key, self.ttl_seconds)

    async def delete(self, workspace_id: str, session_id: str) -> None:
        key = workspace_key(workspace_id, self.key_prefix, session_id)
        await self.client.delete(key)
