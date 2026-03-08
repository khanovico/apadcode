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
from typing import Any
from uuid import uuid4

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


@dataclass(frozen=True, slots=True)
class _ReasoningLogRow:
    """
    Legacy interview-state reasoning row used for snapshot migration.

    During runtime, AgentV2 stores only agent reasoning/action rows in
    `InterviewState.logs[*].problem_logs`, while literal dialogue is stored in
    chat history. Finalization now emits a unified `problem_logs` timeline for
    candidate-invite persistence, so we first normalize legacy reasoning rows
    into this internal structure before merging with chat turns.
    """

    problem_id: str
    log_id: str
    timestamp_utc: datetime | None
    reasoning: str
    action: str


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


def _parse_rfc3339_utc(value: object) -> datetime | None:
    text = value.strip() if isinstance(value, str) else ""
    if not text:
        return None
    if text.endswith("Z"):
        text = text[:-1] + "+00:00"
    try:
        parsed = datetime.fromisoformat(text)
    except ValueError:
        return None
    if parsed.tzinfo is None:
        return parsed.replace(tzinfo=timezone.utc)
    return parsed.astimezone(timezone.utc)


def _seconds_from_start(*, timestamp_utc: datetime | None, start_utc: datetime | None, fallback: int) -> int:
    if timestamp_utc is None or start_utc is None:
        return max(0, fallback)
    seconds = int((timestamp_utc - start_utc).total_seconds())
    return max(0, seconds)


def _build_unified_problem_logs_snapshot(
    *,
    interview_state: InterviewState,
    chat_history: tuple[ChatTurn, ...],
) -> dict[str, Any]:
    """
    Build candidate-invite interviewState snapshot in the unified `problem_logs` shape.

    Responsibilities:
    - Read runtime `InterviewState` (legacy reasoning-only logs) and recent
      literal chat turns.
    - Merge both streams into per-problem timelines where each row has
      `speaker`, `text`, `time_from_begining`, `log_id`, and optional
      `reasoning_log`.
    - Preserve existing per-problem metadata (`time_elapsed_sec`,
      `last_active_stage`) and global scoring structures unchanged.

    Design choices:
    - Agent turns are paired with reasoning rows in chronological order; the
      reasoning row's `problem_id` decides where the pair is stored.
    - Candidate turns between two agent turns are attributed to the next agent
      turn's problem, which reflects the conversational request->response flow.
    - Any unmatched trailing candidate turns are attached to the last observed
      problem (or current active problem as fallback).
    """
    snapshot = interview_state.to_json()
    logs_raw = snapshot.get("logs")
    if not isinstance(logs_raw, dict) or not logs_raw:
        return snapshot

    start_utc = _parse_rfc3339_utc(snapshot.get("time_started_utc"))
    active_problem_id = str(snapshot.get("active_problem_id") or "").strip()

    reasoning_rows: list[_ReasoningLogRow] = []
    problem_order = list(logs_raw.keys())
    unified_by_problem: dict[str, list[dict[str, Any]]] = {
        str(problem_id): []
        for problem_id in problem_order
    }

    for problem_id in problem_order:
        key = str(problem_id)
        group = logs_raw.get(key)
        if not isinstance(group, dict):
            continue
        entries = group.get("problem_logs")
        if not isinstance(entries, list):
            continue
        for entry in entries:
            if not isinstance(entry, dict):
                continue
            reasoning_rows.append(
                _ReasoningLogRow(
                    problem_id=key,
                    log_id=str(entry.get("log_id") or "").strip(),
                    timestamp_utc=_parse_rfc3339_utc(entry.get("timestamp_utc")),
                    reasoning=str(entry.get("reasoning") or "").strip(),
                    action=str(entry.get("action") or "").strip(),
                )
            )

    reasoning_rows.sort(
        key=lambda row: (
            row.timestamp_utc or datetime.max.replace(tzinfo=timezone.utc),
            row.problem_id,
            row.log_id,
        )
    )

    turns = sorted(chat_history, key=lambda turn: turn.timestamp_utc)
    pending_candidate_turns: list[ChatTurn] = []
    reasoning_index = 0
    last_problem_id = active_problem_id if active_problem_id else (problem_order[0] if problem_order else "")
    fallback_seconds = 0

    for turn in turns:
        speaker = turn.speaker.value.strip().upper()
        if speaker == "CANDIDATE":
            pending_candidate_turns.append(turn)
            continue

        paired_reasoning = reasoning_rows[reasoning_index] if reasoning_index < len(reasoning_rows) else None
        if paired_reasoning is not None:
            reasoning_index += 1
            target_problem_id = paired_reasoning.problem_id
        else:
            target_problem_id = last_problem_id
        if not target_problem_id:
            target_problem_id = active_problem_id
        if not target_problem_id:
            continue

        unified_by_problem.setdefault(target_problem_id, [])

        for pending_turn in pending_candidate_turns:
            candidate_seconds = _seconds_from_start(
                timestamp_utc=pending_turn.timestamp_utc,
                start_utc=start_utc,
                fallback=fallback_seconds,
            )
            unified_by_problem[target_problem_id].append(
                {
                    "speaker": "CANDIDATE",
                    "text": pending_turn.text,
                    "time_from_begining": candidate_seconds,
                    "log_id": uuid4().hex,
                }
            )
            fallback_seconds = candidate_seconds
        pending_candidate_turns.clear()

        agent_seconds = _seconds_from_start(
            timestamp_utc=turn.timestamp_utc,
            start_utc=start_utc,
            fallback=fallback_seconds,
        )
        merged_entry: dict[str, Any] = {
            "speaker": "AGENT",
            "text": turn.text,
            "time_from_begining": agent_seconds,
            "log_id": (
                paired_reasoning.log_id
                if paired_reasoning is not None and paired_reasoning.log_id
                else uuid4().hex
            ),
        }
        if paired_reasoning is not None and (paired_reasoning.reasoning or paired_reasoning.action):
            merged_entry["reasoning_log"] = {
                "reasoning": paired_reasoning.reasoning,
                "action": paired_reasoning.action,
            }
        unified_by_problem[target_problem_id].append(merged_entry)
        fallback_seconds = agent_seconds
        last_problem_id = target_problem_id

    trailing_problem_id = last_problem_id or active_problem_id
    if trailing_problem_id:
        unified_by_problem.setdefault(trailing_problem_id, [])
        for pending_turn in pending_candidate_turns:
            candidate_seconds = _seconds_from_start(
                timestamp_utc=pending_turn.timestamp_utc,
                start_utc=start_utc,
                fallback=fallback_seconds,
            )
            unified_by_problem[trailing_problem_id].append(
                {
                    "speaker": "CANDIDATE",
                    "text": pending_turn.text,
                    "time_from_begining": candidate_seconds,
                    "log_id": uuid4().hex,
                }
            )
            fallback_seconds = candidate_seconds

    for row in reasoning_rows[reasoning_index:]:
        target_problem_id = row.problem_id or trailing_problem_id or active_problem_id
        if not target_problem_id:
            continue
        unified_by_problem.setdefault(target_problem_id, [])
        row_seconds = _seconds_from_start(
            timestamp_utc=row.timestamp_utc,
            start_utc=start_utc,
            fallback=fallback_seconds + 1,
        )
        unified_by_problem[target_problem_id].append(
            {
                "speaker": "AGENT",
                "text": "",
                "time_from_begining": row_seconds,
                "log_id": row.log_id if row.log_id else uuid4().hex,
                "reasoning_log": {
                    "reasoning": row.reasoning,
                    "action": row.action,
                },
            }
        )
        fallback_seconds = row_seconds

    for problem_id in problem_order:
        key = str(problem_id)
        group = logs_raw.get(key)
        if not isinstance(group, dict):
            continue
        merged = unified_by_problem.get(key, [])
        merged.sort(key=lambda item: int(item.get("time_from_begining", 0)))
        group["problem_logs"] = merged
        logs_raw[key] = group

    snapshot["logs"] = logs_raw
    return snapshot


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
    }
    if interview_state is not None:
        update_payload["interviewState"] = _build_unified_problem_logs_snapshot(
            interview_state=interview_state,
            chat_history=chat_history,
        )

    coll = mongo_client.database["candidate_invites"]
    result = coll.update_one(
        {"_id": invite_oid, "workspaceId": workspace_oid},
        {
            "$set": update_payload,
            "$unset": {"chatHistory": ""},
        },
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
