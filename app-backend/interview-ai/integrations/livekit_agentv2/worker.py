from __future__ import annotations

import asyncio
import logging

from livekit.agents import JobContext, WorkerOptions, cli

from agentv2.bootstrap import build_orchestrator_with_redis
from agentv2.session import (
    CandidateMessageHandler,
    EditorTelemetryHandler,
    JsonSessionEventCodec,
    SessionAdapter,
    SessionEventRouter,
)
from core.di import close_container, create_container
from integrations.livekit_agentv2.session_resolver import RoomMetadataSessionResolver
from integrations.livekit_agentv2.transport import LiveKitSessionPublisher, LiveKitSessionSubscriber

logger = logging.getLogger(__name__)


async def accept_all_jobs(job_request) -> None:
    await job_request.accept()


async def _handle_job(ctx: JobContext) -> None:
    await ctx.connect()
    if not ctx.room:
        logger.error("LiveKit job has no room context")
        return

    room = ctx.room
    metadata = room.metadata or "{}"
    resolver = RoomMetadataSessionResolver(expected_room_name=room.name)

    container = create_container(require_rabbitmq=False, require_ably=False, require_redis=True)
    redis_client = container.redis_client()
    orchestrator = build_orchestrator_with_redis(redis_client)
    adapter = SessionAdapter(orchestrator=orchestrator, identity_provider=resolver)
    codec = JsonSessionEventCodec()
    publisher = LiveKitSessionPublisher(room=room, codec=codec)
    subscriber = LiveKitSessionSubscriber(
        room=room,
        room_name=room.name,
        room_metadata=metadata,
        codec=codec,
    )
    router = SessionEventRouter(
        handlers=(
            CandidateMessageHandler(adapter=adapter, publisher=publisher),
            EditorTelemetryHandler(adapter=adapter),
        )
    )

    subscriber.subscribe(router.handle_event)
    try:
        await asyncio.Event().wait()
    finally:
        close_container(container)


def start_worker() -> None:
    cli.run_app(
        WorkerOptions(
            entrypoint=_handle_job,
            request_handler=accept_all_jobs,
        )
    )
