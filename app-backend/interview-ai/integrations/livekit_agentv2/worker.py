from __future__ import annotations

import logging
from typing import Protocol

from livekit.agents import JobContext, WorkerOptions, cli

from agentv2.bootstrap import build_default_orchestrator
from agentv2.worker import WorkerCore, WorkerRunner
from integrations.livekit_agentv2.identity import RoomMetadataIdentityResolver
from integrations.livekit_agentv2.parser import LiveKitInboundEventParser
from integrations.livekit_agentv2.publisher import LiveKitResponsePublisher, SessionSpeaker
from integrations.livekit_agentv2.transport import (
    LiveKitVoiceTransportSession,
    build_default_voice_session,
)

logger = logging.getLogger(__name__)


class JobRequest(Protocol):
    async def accept(self) -> None:
        ...


async def accept_all_jobs(job_request: JobRequest) -> None:
    await job_request.accept()


async def _handle_job(ctx: JobContext) -> None:
    voice_session = build_default_voice_session()
    core = WorkerCore(
        orchestrator=build_default_orchestrator(),
        identity_resolver=RoomMetadataIdentityResolver(),
        parser=LiveKitInboundEventParser(),
        publisher=LiveKitResponsePublisher(
            room_provider=lambda: ctx.room,
            speaker=SessionSpeaker(session=voice_session),
        ),
    )
    runner = WorkerRunner(session=LiveKitVoiceTransportSession(ctx, voice_session), core=core)
    try:
        await runner.run()
    except Exception:
        logger.exception("LiveKit worker session failed")


def start_worker() -> None:
    cli.run_app(
        WorkerOptions(
            entrypoint_fnc=_handle_job,
            request_fnc=accept_all_jobs,
        )
    )
