from __future__ import annotations

import json
import pickle
from dataclasses import dataclass

import redis.asyncio as redis_async

from agentv2.contracts import AuditLogEntry, InterviewState
from agentv2.ports import AuditLogStore, SessionStateStore
from core.redis import workspace_key

SESSION_STATE_PREFIX = "interview_state"
AUDIT_LOG_PREFIX = "audit_log"
DEFAULT_SESSION_TTL_SECONDS = 60 * 60 * 24


@dataclass(slots=True)
class RedisSessionStateStore(SessionStateStore):
    client: redis_async.Redis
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
    client: redis_async.Redis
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
