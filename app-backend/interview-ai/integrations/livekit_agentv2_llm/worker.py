from __future__ import annotations

import asyncio
import logging
import time
from typing import Protocol

from livekit.agents import JobContext, WorkerOptions, cli

from agentv2.bootstrap import build_default_orchestrator
from agentv2.contracts.context import RoomContext
from integrations.livekit_agentv2.identity import RoomMetadataIdentityResolver
from integrations.livekit_agentv2_llm.agent import AgentV2Interviewer
from integrations.livekit_agentv2_llm.session import build_default_voice_session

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

        def _on_transcribed(event: object) -> None:
            created_at = getattr(event, "created_at", None)
            is_final = getattr(event, "is_final", None)
            transcript = getattr(event, "transcript", None)
            if not isinstance(transcript, str):
                transcript = None
            if isinstance(created_at, float):
                lag = max(0.0, time.time() - created_at)
                logger.info(
                    "STT event received final=%s len=%s lag=%.3fs",
                    is_final,
                    len(transcript) if transcript else 0,
                    lag,
                )
                return
            logger.info(
                "STT event received final=%s len=%s",
                is_final,
                len(transcript) if transcript else 0,
            )

        session.on("user_input_transcribed")(_on_transcribed)
        orchestrator = build_default_orchestrator()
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
