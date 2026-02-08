from __future__ import annotations

import asyncio
import logging
from typing import Protocol

from livekit.agents import JobContext, WorkerOptions, cli

from agentv2.bootstrap import build_redis_orchestrator
from agentv2.contracts.context import RoomContext
from integrations.livekit_agentv2.identity import RoomMetadataIdentityResolver
from integrations.livekit_agentv2_llm.agent import AgentV2Interviewer
from integrations.livekit_agentv2_llm.session import build_default_voice_session
from core.redis import RedisClient

logger = logging.getLogger(__name__)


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


def start_worker() -> None:
    cli.run_app(
        WorkerOptions(
            entrypoint_fnc=_handle_job,
            request_fnc=accept_all_jobs,
        )
    )
