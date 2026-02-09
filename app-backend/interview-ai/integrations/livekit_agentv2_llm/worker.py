from __future__ import annotations

import asyncio
import json
import logging
from typing import Protocol

from livekit.agents import JobContext, WorkerOptions, cli

from agentv2.bootstrap import build_redis_orchestrator
from agentv2.contracts import build_initial_interview_state
from agentv2.contracts.context import RoomContext
from agentv2.storage import RedisSessionStateStore
from integrations.livekit_agentv2.identity import RoomMetadataIdentityResolver
from integrations.livekit_agentv2_llm.agent import AgentV2Interviewer
from integrations.livekit_agentv2_llm.session import build_default_voice_session
from core.redis import RedisClient

logger = logging.getLogger(__name__)
DEFAULT_PROBLEM_ID = "problem1"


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

        await _ensure_initial_interview_state(
            redis_client.client,
            workspace_id=identity.workspace_id,
            session_id=identity.session_id,
            room_name=room.name,
            room_metadata=room.metadata,
        )
        orchestrator = build_redis_orchestrator(redis_client=redis_client.client)
        agent = AgentV2Interviewer(
            orchestrator=orchestrator,
            identity=identity,
            context=context,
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
            try:
                await redis_client.close()
            except Exception:
                logger.exception("Failed to close Redis client")

        ctx.add_shutdown_callback(shutdown_handler)
        await asyncio.Event().wait()
    except Exception:
        logger.exception("LiveKit v2 LLM worker crashed")


async def _ensure_initial_interview_state(
    redis_client,
    *,
    workspace_id: str,
    session_id: str,
    room_name: str,
    room_metadata: str | None,
) -> None:
    state_store = RedisSessionStateStore(redis_client)
    existing = await state_store.get(workspace_id, session_id)
    if existing is not None:
        return

    problem_id, time_limit_minutes, scoring = _parse_room_metadata(room_metadata)
    state = build_initial_interview_state(
        room_id=room_name,
        problem_id=problem_id or DEFAULT_PROBLEM_ID,
        time_limit_minutes=time_limit_minutes,
        scoring_criterias=scoring,
    )
    await state_store.save(workspace_id, session_id, state)


def _parse_room_metadata(metadata: str | None) -> tuple[str | None, int | None, tuple[str, ...]]:
    if not metadata:
        return None, None, tuple()
    try:
        data = json.loads(metadata)
    except json.JSONDecodeError:
        logger.warning("Room metadata is not valid JSON")
        return None, None, tuple()
    if not isinstance(data, dict):
        logger.warning("Room metadata is not a JSON object")
        return None, None, tuple()

    raw_problem_id = data.get("problem_id") or data.get("id")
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

    return problem_id, time_limit_minutes, tuple(scoring)


def start_worker() -> None:
    cli.run_app(
        WorkerOptions(
            entrypoint_fnc=_handle_job,
            request_fnc=accept_all_jobs,
        )
    )
