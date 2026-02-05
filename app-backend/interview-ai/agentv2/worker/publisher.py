from __future__ import annotations

from typing import Protocol

from agentv2.contracts import AgentResponse
from agentv2.worker.context import RoomContext


class ResponsePublisher(Protocol):
    async def publish(self, context: RoomContext, response: AgentResponse) -> None:
        ...
