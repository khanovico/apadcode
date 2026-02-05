from __future__ import annotations

from dataclasses import dataclass
from typing import Callable, Protocol

from agentv2.worker.context import RoomContext
from agentv2.worker.core import WorkerCore

PayloadHandler = Callable[[object], None]


class TransportSession(Protocol):
    async def connect(self) -> None:
        ...

    def get_context(self) -> RoomContext:
        ...

    def on_payload(self, handler: PayloadHandler) -> None:
        ...

    async def wait_forever(self) -> None:
        ...


@dataclass(slots=True)
class WorkerRunner:
    session: TransportSession
    core: WorkerCore

    async def run(self) -> None:
        await self.session.connect()
        context = self.session.get_context()

        def _handle(payload: object) -> None:
            self.core.handle_payload(context=context, payload=payload)

        self.session.on_payload(_handle)
        await self.session.wait_forever()
