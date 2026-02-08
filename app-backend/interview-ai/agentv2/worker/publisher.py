from __future__ import annotations

from typing import Protocol

from agentv2.contracts import AgentResponse
from agentv2.worker.context import RoomContext


class ResponsePublisher(Protocol):
    """
    Adapter that delivers AgentResponse back to the transport layer.

    Role:
    - Called by WorkerCore after orchestration completes.
    - Responsible for speaking the response and/or emitting a data payload.

    Customization:
    - LiveKit: speak via AgentSession + publish data channel payloads.
    - HTTP/WebSocket: write to a socket, push to a queue, or call a webhook.
    - Testing: record responses in memory for assertions.
    """
    async def publish(self, context: RoomContext, response: AgentResponse) -> None:
        ...
