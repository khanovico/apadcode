from __future__ import annotations

import asyncio
import json
import logging
from dataclasses import dataclass
from threading import Lock
from typing import Protocol

from livekit.agents import JobContext, WorkerOptions, cli

from agentv2.bootstrap import build_redis_orchestrator, default_interviewer_runtime_info
from agentv2.contracts import build_initial_interview_state
from agentv2.contracts.context import RoomContext
from agentv2.storage import RedisAuditLogStore, RedisSessionStateStore
from agentv2.storage import RedisChatHistoryStore
from agentv2.worker.finalization import persist_session_snapshot_and_enqueue_evaluation
from integrations.livekit_agentv2.identity import RoomMetadataIdentityResolver
from agentv2.interviewer import CodeLogBook, CodeLogSubscriber
from integrations.livekit_agentv2_llm.agent import AgentV2Interviewer

from integrations.livekit_agentv2_llm.session import (
    build_default_voice_session,
    resolve_allow_interruptions,
)
from core.rabbitmq.client import RabbitMQClient
from core.redis import (
    AsyncRedisClient,
    close_shared_async_clients,
    get_shared_async_client,
)

logger = logging.getLogger(__name__)
DEFAULT_PROBLEM_ID = "problem1"
_rmq_client: RabbitMQClient | None = None
_code_log_subscriber: CodeLogSubscriber | None = None
_code_log_lock = Lock()
_active_job_count = 0
_active_job_lock = Lock()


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
    _mark_job_started()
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

        allow_interruptions = resolve_allow_interruptions()
        session = build_default_voice_session(allow_interruptions=allow_interruptions)
        job_stop_event = asyncio.Event()
        finalization_lock = asyncio.Lock()
        finalization_done = False
        redis_client = await _get_redis_client()
        state_store = RedisSessionStateStore(redis_client)
        audit_store = RedisAuditLogStore(redis_client)
        chat_history_store = RedisChatHistoryStore(redis_client)

        await _ensure_initial_interview_state(
            state_store,
            workspace_id=identity.workspace_id,
            session_id=identity.session_id,
            room_name=room.name,
            room_metadata=room.metadata,
        )
        orchestrator = build_redis_orchestrator(redis_client=redis_client)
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
            allow_interruptions=allow_interruptions,
            on_finish_requested=job_stop_event.set,
        )

        await session.start(agent=agent, room=room)
        logger.info("AgentV2 LLM-compatible session started for room: %s", room.name)

        @session.on("close")
        def on_session_close() -> None:
            """
            Trigger worker finalization when AgentSession closes.

            Why this hook exists:
            - The interviewer can leave the room for reasons beyond explicit
              `finish_interview` tool calls (room teardown, transport issues,
              remote disconnect cascades, worker stop).
            - Final snapshot persistence/evaluation dispatch must happen for all
              leave paths, not only tool-driven shutdown.

            This callback only sets an event; actual finalization remains
            centralized and idempotent in `finalize_session()`.
            """
            job_stop_event.set()

        async def handle_evaluate_code_run(rpc_invocation: object) -> str:
            """
            Handle panel RPC event after candidate presses Run.

            This mirrors v1 entrypoint behavior by accepting run results over
            LiveKit RPC, but delegates response generation to AgentV2 by
            enqueueing a forced turn on `AgentV2Interviewer`.
            """
            try:
                raw_payload = getattr(rpc_invocation, "payload", None)
                if not isinstance(raw_payload, str):
                    return json.dumps({"error": "Invalid RPC payload"})
                payload = json.loads(raw_payload)
                if not isinstance(payload, dict):
                    return json.dumps({"error": "RPC payload must be a JSON object"})

                code_raw = payload.get("code", "")
                language_raw = payload.get("language", "python")
                success_raw = payload.get("success", False)
                output_raw = payload.get("output")
                error_raw = payload.get("error")

                code = code_raw.strip() if isinstance(code_raw, str) else ""
                if not code:
                    return json.dumps({"error": "No code provided"})

                language = (
                    language_raw.strip()
                    if isinstance(language_raw, str) and language_raw.strip()
                    else "python"
                )
                success = bool(success_raw)
                output = output_raw if isinstance(output_raw, str) else None
                error = error_raw if isinstance(error_raw, str) else None

                await agent.enqueue_code_run_turn(
                    code=code,
                    language=language,
                    success=success,
                    output=output,
                    error=error,
                )
                return json.dumps(
                    {
                        "success": True,
                        "message": "Code run result queued for interviewer turn",
                    }
                )
            except Exception as exc:
                logger.exception("Failed to handle evaluate_code_run RPC")
                return json.dumps({"error": str(exc)})

        room.local_participant.register_rpc_method("evaluate_code_run", handle_evaluate_code_run)
        logger.info("Registered RPC method: evaluate_code_run")

        async def finalize_session() -> None:
            """
            Finalize one interview room lifecycle exactly once.

            Responsibilities:
            - Persist final AgentV2 runtime artifacts (`InterviewState`,
              `ChatHistory`) into the corresponding `candidate_invites` document.
            - Mark invite as `evaluating` and enqueue evaluation job so the
              downstream evaluation service starts without requiring panel-side
              manual trigger.
            - Close session resources and detach code-log routing.
            - Clean Redis session state after persistence/dispatch.

            Concurrency model:
            - Protected by `finalization_lock` + `finalization_done` guard to
              stay idempotent across multiple callers (finish callback, shutdown
              callback, and normal return path).
            """
            nonlocal finalization_done
            async with finalization_lock:
                if finalization_done:
                    return
                finalization_done = True
            try:
                await persist_session_snapshot_and_enqueue_evaluation(
                    state_store=state_store,
                    chat_history_store=chat_history_store,
                    workspace_id=identity.workspace_id,
                    session_id=identity.session_id,
                    room_name=room.name,
                    room_metadata=room.metadata,
                )
            except Exception:
                logger.exception(
                    "Failed to persist final interview snapshot and enqueue evaluation "
                    "workspace=%s session=%s room=%s",
                    identity.workspace_id,
                    identity.session_id,
                    room.name,
                )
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
                await chat_history_store.delete(identity.workspace_id, identity.session_id)
            except Exception:
                logger.exception("Failed to delete Redis interview session data")
        ctx.add_shutdown_callback(finalize_session)
        await job_stop_event.wait()
        await finalize_session()
    except Exception:
        logger.exception("LiveKit v2 LLM worker crashed")
    finally:
        if _mark_job_finished():
            await _close_shared_redis_clients()


def _mark_job_started() -> None:
    """
    Increment process-local active job count.

    Each worker process can host multiple concurrent room jobs. We use this
    count to keep shared Redis clients alive while at least one room job is
    running in the process.
    """
    global _active_job_count
    with _active_job_lock:
        _active_job_count += 1


def _mark_job_finished() -> bool:
    """
    Decrement process-local active job count.

    Returns True only when this completion transitions the process from one
    active job to zero active jobs. The caller can use that edge transition
    to safely release shared, process-wide resources.
    """
    global _active_job_count
    with _active_job_lock:
        if _active_job_count <= 0:
            logger.warning("Active job counter was already zero during job completion")
            _active_job_count = 0
            return False
        _active_job_count -= 1
        return _active_job_count == 0


async def _close_shared_redis_clients() -> None:
    """
    Close process-wide shared async Redis clients when no jobs remain.

    The prompt cache and interview state stores reuse the same shared async
    clients. Closing them only when the last job ends avoids churn under
    concurrent sessions while still releasing resources when the process goes
    idle.
    """
    try:
        await close_shared_async_clients()
    except Exception:
        logger.exception("Failed to close shared Redis clients")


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


async def _get_redis_client() -> AsyncRedisClient:
    """
    Return a shared async Redis client for this worker process.

    All room sessions handled by this process reuse the same client, which
    avoids repeated connection setup and keeps Redis usage efficient under
    concurrent rooms.
    """
    return await get_shared_async_client(decode_responses=False)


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
    interviewer_type, provider, model = default_interviewer_runtime_info()
    logger.info(
        "Starting AgentV2 worker interviewer=%s provider=%s model=%s",
        interviewer_type,
        provider,
        model,
    )
    cli.run_app(
        WorkerOptions(
            entrypoint_fnc=_handle_job,
            request_fnc=accept_all_jobs,
        )
    )
