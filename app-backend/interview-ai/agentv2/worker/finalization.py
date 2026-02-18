from __future__ import annotations

"""
AgentV2 session finalization helpers.

This module owns end-of-interview persistence behavior that should be shared
across transports. Integration layers (LiveKit variants, future transports)
should call these helpers rather than implementing candidate-invite persistence
or evaluation-queue dispatch on their own.
"""

import asyncio
import json
import logging
import os
from dataclasses import dataclass
from datetime import datetime, timezone
from threading import Lock

from bson import ObjectId

from agentv2.contracts import ChatTurn, InterviewState
from agentv2.ports import ChatHistoryStore, SessionStateStore
from core.mongo.client import MongoClient
from core.rabbitmq.channel import close_channel, get_channel
from core.rabbitmq.client import RabbitMQClient
from core.rabbitmq.consumer import declare_queue
from core.rabbitmq.publisher import PublishOptions, publish

logger = logging.getLogger(__name__)

EVALUATION_QUEUE = os.getenv("EVALUATION_QUEUE", "portal.candidate_invites.evaluation")
DEFAULT_CHAT_HISTORY_SNAPSHOT_LIMIT = 200

_mongo_client: MongoClient | None = None
_mongo_lock = Lock()
_rmq_client: RabbitMQClient | None = None
_rmq_lock = Lock()


@dataclass(frozen=True, slots=True)
class SessionFinalizationResult:
    """
    Finalization outcome for one interview session.

    Fields:
    - `invite_id`: resolved invite id used for persistence/dispatch, or None.
    - `snapshot_persisted`: whether invite document snapshot update succeeded.
    - `evaluation_job_published`: whether evaluation job was published.
    """

    invite_id: str | None
    snapshot_persisted: bool
    evaluation_job_published: bool


def _get_mongo_client() -> MongoClient | None:
    """
    Return a shared Mongo client for candidate-invite updates.
    """
    global _mongo_client
    with _mongo_lock:
        if _mongo_client is not None and _mongo_client.is_connected():
            return _mongo_client
        try:
            _mongo_client = MongoClient.create()
            return _mongo_client
        except Exception:
            logger.exception("Failed to create Mongo client for finalization")
            return None


def _get_rmq_client() -> RabbitMQClient | None:
    """
    Return a shared RabbitMQ client for evaluation job publication.
    """
    global _rmq_client
    with _rmq_lock:
        if _rmq_client is not None and _rmq_client.is_connected():
            return _rmq_client
        try:
            _rmq_client = RabbitMQClient.create()
            return _rmq_client
        except Exception:
            logger.exception("Failed to create RabbitMQ client for finalization")
            return None


def _resolve_invite_id(*, room_metadata: str | None, fallback_session_id: str) -> str | None:
    """
    Resolve candidate invite id using room metadata-first policy.

    Priority:
    1. `invite_id` / `inviteId` from room metadata.
    2. `session_id` / `sessionId` from room metadata.
    3. resolved session identity fallback.
    """
    if room_metadata:
        try:
            data = json.loads(room_metadata)
            if isinstance(data, dict):
                for key in ("invite_id", "inviteId", "session_id", "sessionId"):
                    raw = data.get(key)
                    if isinstance(raw, str) and raw.strip():
                        return raw.strip()
        except Exception:
            logger.warning("Failed to parse room metadata while resolving invite id")
    session_id = fallback_session_id.strip()
    return session_id or None


def _chat_history_to_json(turns: tuple[ChatTurn, ...]) -> list[dict[str, str]]:
    """
    Convert typed chat turns to JSON payload stored on candidate invite.
    """
    out: list[dict[str, str]] = []
    for turn in turns:
        ts = turn.timestamp_utc.astimezone(timezone.utc).isoformat().replace("+00:00", "Z")
        out.append(
            {
                "speaker": turn.speaker.value,
                "text": turn.text,
                "timestamp_utc": ts,
            }
        )
    return out


def _persist_snapshot_and_publish_job_sync(
    *,
    workspace_id: str,
    invite_id: str,
    room_name: str,
    interview_state: InterviewState | None,
    chat_history: tuple[ChatTurn, ...],
) -> SessionFinalizationResult:
    """
    Persist final interview artifacts and publish evaluation queue message.

    Workspace isolation:
    - Mongo update filter is strictly scoped by both invite `_id` and
      `workspaceId`.
    """
    mongo_client = _get_mongo_client()
    if mongo_client is None:
        logger.error("Mongo unavailable; skipping finalization persistence")
        return SessionFinalizationResult(
            invite_id=invite_id,
            snapshot_persisted=False,
            evaluation_job_published=False,
        )
    try:
        workspace_oid = ObjectId(workspace_id)
        invite_oid = ObjectId(invite_id)
    except Exception:
        logger.warning(
            "Invalid workspace/invite id for finalization workspace=%s invite=%s",
            workspace_id,
            invite_id,
        )
        return SessionFinalizationResult(
            invite_id=invite_id,
            snapshot_persisted=False,
            evaluation_job_published=False,
        )

    now = datetime.utcnow()
    update_payload: dict[str, object] = {
        "status": "evaluating",
        "evaluationStatus": "queued",
        "roomName": room_name,
        "updatedAt": now,
        "chatHistory": _chat_history_to_json(chat_history),
    }
    if interview_state is not None:
        update_payload["interviewState"] = interview_state.to_json()

    coll = mongo_client.database["candidate_invites"]
    result = coll.update_one(
        {"_id": invite_oid, "workspaceId": workspace_oid},
        {"$set": update_payload},
    )
    if result.matched_count == 0:
        logger.warning(
            "Candidate invite not found for finalization workspace=%s invite=%s room=%s",
            workspace_id,
            invite_id,
            room_name,
        )
        return SessionFinalizationResult(
            invite_id=invite_id,
            snapshot_persisted=False,
            evaluation_job_published=False,
        )

    rmq_client = _get_rmq_client()
    if rmq_client is None:
        logger.error(
            "RabbitMQ unavailable; snapshot persisted but evaluation job not enqueued "
            "workspace=%s invite=%s room=%s",
            workspace_id,
            invite_id,
            room_name,
        )
        return SessionFinalizationResult(
            invite_id=invite_id,
            snapshot_persisted=True,
            evaluation_job_published=False,
        )

    channel = get_channel(rmq_client)
    try:
        declare_queue(channel, EVALUATION_QUEUE, durable=True)
    finally:
        close_channel(channel)

    payload = json.dumps(
        {
            "inviteId": invite_id,
            "workspaceId": workspace_id,
            "roomName": room_name,
        }
    ).encode("utf-8")
    publish(
        rmq_client,
        payload,
        PublishOptions(exchange="", routing_key=EVALUATION_QUEUE),
    )
    logger.info(
        "Persisted final interview snapshot and published evaluation job workspace=%s invite=%s room=%s",
        workspace_id,
        invite_id,
        room_name,
    )
    return SessionFinalizationResult(
        invite_id=invite_id,
        snapshot_persisted=True,
        evaluation_job_published=True,
    )


async def persist_session_snapshot_and_enqueue_evaluation(
    *,
    state_store: SessionStateStore,
    chat_history_store: ChatHistoryStore,
    workspace_id: str,
    session_id: str,
    room_name: str,
    room_metadata: str | None,
    chat_history_snapshot_limit: int = DEFAULT_CHAT_HISTORY_SNAPSHOT_LIMIT,
) -> SessionFinalizationResult:
    """
    Persist final AgentV2 session snapshot and enqueue evaluation.

    Lifecycle contract:
    - Call this before deleting session data from state/history stores.
    - Reads current `InterviewState` and bounded latest `ChatHistory`.
    - Resolves invite id from room metadata/session identity.
    - Runs blocking Mongo/RMQ operations in threadpool.
    """
    invite_id = _resolve_invite_id(
        room_metadata=room_metadata,
        fallback_session_id=session_id,
    )
    if invite_id is None:
        logger.warning(
            "Skipping snapshot persistence: invite id unresolved workspace=%s session=%s room=%s",
            workspace_id,
            session_id,
            room_name,
        )
        return SessionFinalizationResult(
            invite_id=None,
            snapshot_persisted=False,
            evaluation_job_published=False,
        )

    interview_state = await state_store.get(workspace_id, session_id)
    chat_history = await chat_history_store.get_recent(
        workspace_id=workspace_id,
        session_id=session_id,
        limit=max(1, chat_history_snapshot_limit),
    )
    return await asyncio.to_thread(
        _persist_snapshot_and_publish_job_sync,
        workspace_id=workspace_id,
        invite_id=invite_id,
        room_name=room_name,
        interview_state=interview_state,
        chat_history=chat_history,
    )
