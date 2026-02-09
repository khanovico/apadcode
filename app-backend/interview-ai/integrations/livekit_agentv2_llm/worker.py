from __future__ import annotations

import asyncio
import json
import logging
from dataclasses import dataclass
from threading import Lock
from typing import Protocol

from livekit.agents import JobContext, WorkerOptions, cli

from agentv2.bootstrap import build_redis_orchestrator
from agentv2.contracts import build_initial_interview_state
from agentv2.contracts.context import RoomContext
from agentv2.storage import RedisAuditLogStore, RedisSessionStateStore
from integrations.livekit_agentv2.identity import RoomMetadataIdentityResolver
from agentv2.interviewer import CodeLogBook, CodeLogSubscriber
from integrations.livekit_agentv2_llm.agent import AgentV2Interviewer
 
from integrations.livekit_agentv2_llm.session import build_default_voice_session
from core.rabbitmq.client import RabbitMQClient
from core.redis import RedisClient

logger = logging.getLogger(__name__)
DEFAULT_PROBLEM_ID = "problem1"
_rmq_client: RabbitMQClient | None = None
_code_log_subscriber: CodeLogSubscriber | None = None
_code_log_lock = Lock()


@dataclass(frozen=True)
class ParsedRoomMetadata:
    active_problem_id: str | None
    active_time_limit_minutes: int | None
    scoring_criterias: tuple[str, ...]
    problem_ids: tuple[str, ...]
    problem_time_limits: dict[str, int]


class JobRequest(Protocol):
    async def accept(self) -> None:
        ...


async def accept_all_jobs(job_request: JobRequest) -> None:
    await job_request.accept()


async def _handle_job(ctx: JobContext) -> None:
    try:
        await ctx.connect()
        room = ctx.room
        if room is None:
            logger.error("LiveKit job has no room context")
            return

        context = RoomContext(room_name=room.name, room_metadata=room.metadata)
        identity = RoomMetadataIdentityResolver().resolve(context)
        if identity is None:
            logger.error("Failed to resolve session identity; refusing to start")
            return

        session = build_default_voice_session()
        redis_client = await RedisClient.create(decode_responses=False)
        state_store = RedisSessionStateStore(redis_client.client)
        audit_store = RedisAuditLogStore(redis_client.client)

        await _ensure_initial_interview_state(
            state_store,
            workspace_id=identity.workspace_id,
            session_id=identity.session_id,
            room_name=room.name,
            room_metadata=room.metadata,
        )
        orchestrator = build_redis_orchestrator(redis_client=redis_client.client)
        code_log_book = CodeLogBook()
        # Single RabbitMQ consumer per worker; sessions only register/unregister routing keys.
        code_log_subscriber = _get_code_log_subscriber()
        if code_log_subscriber is not None:
            code_log_subscriber.register_session(
                workspace_id=identity.workspace_id,
                session_id=identity.session_id,
                code_log_book=code_log_book,
            )
        else:
            logger.warning("RabbitMQ unavailable; code log subscriber disabled")
        agent = AgentV2Interviewer(
            orchestrator=orchestrator,
            identity=identity,
            context=context,
            code_log_book=code_log_book,
        )

        await session.start(agent=agent, room=room)
        logger.info("AgentV2 LLM-compatible session started for room: %s", room.name)

        async def shutdown_handler() -> None:
            try:
                close = getattr(session, "aclose", None) or getattr(session, "close", None)
                if callable(close):
                    await close()
            except Exception:
                logger.exception("Failed to close AgentSession")
            if code_log_subscriber is not None:
                try:
                    code_log_subscriber.unregister_session(identity.session_id)
                except Exception:
                    logger.exception("Failed to unregister code log subscriber")
            try:
                await state_store.delete(identity.workspace_id, identity.session_id)
                await audit_store.delete(identity.workspace_id, identity.session_id)
            except Exception:
                logger.exception("Failed to delete Redis interview state")
            try:
                await redis_client.close()
            except Exception:
                logger.exception("Failed to close Redis client")

        ctx.add_shutdown_callback(shutdown_handler)
        await asyncio.Event().wait()
    except Exception:
        logger.exception("LiveKit v2 LLM worker crashed")


def _get_rmq_client() -> RabbitMQClient | None:
    global _rmq_client
    if _rmq_client is not None and _rmq_client.is_connected():
        return _rmq_client
    try:
        _rmq_client = RabbitMQClient.create()
        return _rmq_client
    except Exception:
        logger.exception("Failed to create RabbitMQ client")
        return None


def _get_code_log_subscriber() -> CodeLogSubscriber | None:
    rmq_client = _get_rmq_client()
    if rmq_client is None:
        return None
    global _code_log_subscriber
    with _code_log_lock:
        if _code_log_subscriber is None:
            _code_log_subscriber = CodeLogSubscriber()
        subscriber = _code_log_subscriber
    subscriber.start(rmq_client)
    return subscriber


async def _ensure_initial_interview_state(
    state_store: RedisSessionStateStore,
    *,
    workspace_id: str,
    session_id: str,
    room_name: str,
    room_metadata: str | None,
) -> None:
    existing = await state_store.get(workspace_id, session_id)
    if existing is not None:
        return

    parsed = _parse_room_metadata(room_metadata)
    problem_id = parsed.active_problem_id or DEFAULT_PROBLEM_ID
    time_limit_minutes = parsed.active_time_limit_minutes
    problem_ids = parsed.problem_ids or (problem_id,)
    problem_time_limits = dict(parsed.problem_time_limits)
    if problem_id not in problem_time_limits and time_limit_minutes is not None:
        problem_time_limits[problem_id] = time_limit_minutes
    state = build_initial_interview_state(
        room_id=room_name,
        problem_id=problem_id,
        time_limit_minutes=time_limit_minutes,
        scoring_criterias=parsed.scoring_criterias,
        problem_ids=problem_ids,
        problem_time_limits=problem_time_limits or None,
    )
    await state_store.save(workspace_id, session_id, state)


def _parse_room_metadata(metadata: str | None) -> ParsedRoomMetadata:
    if not metadata:
        return ParsedRoomMetadata(
            active_problem_id=None,
            active_time_limit_minutes=None,
            scoring_criterias=tuple(),
            problem_ids=tuple(),
            problem_time_limits={},
        )
    try:
        data = json.loads(metadata)
    except json.JSONDecodeError:
        logger.warning("Room metadata is not valid JSON")
        return ParsedRoomMetadata(
            active_problem_id=None,
            active_time_limit_minutes=None,
            scoring_criterias=tuple(),
            problem_ids=tuple(),
            problem_time_limits={},
        )
    if not isinstance(data, dict):
        logger.warning("Room metadata is not a JSON object")
        return ParsedRoomMetadata(
            active_problem_id=None,
            active_time_limit_minutes=None,
            scoring_criterias=tuple(),
            problem_ids=tuple(),
            problem_time_limits={},
        )

    raw_problem_id = data.get("active_problem_id") or data.get("problem_id") or data.get("id")
    problem_id = raw_problem_id.strip() if isinstance(raw_problem_id, str) and raw_problem_id.strip() else None

    raw_time_limit = data.get("timeLimitMinutes") or data.get("time_limit_minutes")
    time_limit_minutes = None
    if isinstance(raw_time_limit, (int, float)) and not isinstance(raw_time_limit, bool):
        time_limit_minutes = max(0, int(raw_time_limit))
    elif isinstance(raw_time_limit, str) and raw_time_limit.strip():
        try:
            time_limit_minutes = max(0, int(raw_time_limit))
        except ValueError:
            logger.warning("Invalid timeLimitMinutes value in metadata")

    raw_scoring = data.get("scoring_criterias")
    scoring: list[str] = []
    if isinstance(raw_scoring, list):
        for item in raw_scoring:
            if isinstance(item, str) and item.strip():
                scoring.append(item.strip())

    problem_ids: list[str] = []
    problem_time_limits: dict[str, int] = {}

    raw_problem_ids = data.get("problem_ids")
    if isinstance(raw_problem_ids, list):
        for item in raw_problem_ids:
            if isinstance(item, str) and item.strip():
                problem_ids.append(item.strip())

    raw_problems = data.get("problems")
    if isinstance(raw_problems, list):
        for item in raw_problems:
            if not isinstance(item, dict):
                continue
            raw_id = item.get("id")
            pid = raw_id.strip() if isinstance(raw_id, str) and raw_id.strip() else None
            if not pid:
                continue
            if pid not in problem_ids:
                problem_ids.append(pid)
            raw_limit = item.get("timeLimitMinutes") or item.get("time_limit_minutes")
            if isinstance(raw_limit, (int, float)) and not isinstance(raw_limit, bool):
                problem_time_limits[pid] = max(0, int(raw_limit))
            elif isinstance(raw_limit, str) and raw_limit.strip():
                try:
                    problem_time_limits[pid] = max(0, int(raw_limit))
                except ValueError:
                    logger.warning("Invalid timeLimitMinutes value in problems metadata")

    return ParsedRoomMetadata(
        active_problem_id=problem_id,
        active_time_limit_minutes=time_limit_minutes,
        scoring_criterias=tuple(scoring),
        problem_ids=tuple(problem_ids),
        problem_time_limits=problem_time_limits,
    )


def start_worker() -> None:
    cli.run_app(
        WorkerOptions(
            entrypoint_fnc=_handle_job,
            request_fnc=accept_all_jobs,
        )
    )
