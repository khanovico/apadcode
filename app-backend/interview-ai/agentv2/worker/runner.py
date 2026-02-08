from __future__ import annotations

"""Transport runner and base transport session with queue handling."""

import asyncio
import logging
from abc import ABC, abstractmethod
from dataclasses import dataclass
from typing import Awaitable, Callable, Generic

from agentv2.worker.core import WorkerCore
from agentv2.worker.events import InboundPayload
from agentv2.worker.identity import ContextT

PayloadHandler = Callable[[InboundPayload], Awaitable[None]]

logger = logging.getLogger(__name__)

# ContextT exists purely for static typing so transports can return a custom
# RoomContext subclass and identity resolvers can accept that same type
# without casting. At runtime any subclass of RoomContext still works.

class TransportSession(ABC, Generic[ContextT]):
    """
    Base transport with a built-in payload queue and consumer loop.
    Concrete transports push raw payloads into the queue while the core
    consumes them sequentially via the registered handler.
    """
    _handler: PayloadHandler | None = None
    _queue: asyncio.Queue[InboundPayload] | None = None
    _consumer: asyncio.Task[None] | None = None

    @abstractmethod
    async def connect(self) -> None:
        ...

    @abstractmethod
    def get_context(self) -> ContextT:
        ...

    def on_payload(self, handler: PayloadHandler) -> None:
        """Register the payload handler and start the consumer loop."""
        self._handler = handler
        self._start_consumer()

    @abstractmethod
    async def wait_forever(self) -> None:
        ...

    def emit_payload(self, payload: InboundPayload) -> None:
        """Enqueue a payload from a transport callback."""
        if self._queue is None:
            logger.warning("Dropped payload: transport queue not started")
            return
        try:
            self._queue.put_nowait(payload)
        except Exception as exc:
            logger.error("Failed to enqueue payload: %s", exc)
            return

    def _start_consumer(self) -> None:
        """Start the background consumer task once."""
        if self._consumer is not None:
            return
        try:
            loop = asyncio.get_running_loop()
        except RuntimeError as exc:
            raise RuntimeError("Transport queue requires a running event loop") from exc
        if self._queue is None:
            self._queue = asyncio.Queue()
        self._consumer = loop.create_task(self._consume())
        self._consumer.add_done_callback(self._log_task_error)

    async def _consume(self) -> None:
        """Sequentially dispatch payloads to the handler."""
        if self._handler is None or self._queue is None:
            return
        while True:
            payload = await self._queue.get()
            try:
                await self._handler(payload)
            except Exception:
                logger.exception("Payload handler failed")

    @staticmethod
    def _log_task_error(task: asyncio.Task[None]) -> None:
        """Log unhandled errors from the consumer task."""
        try:
            task.result()
        except asyncio.CancelledError:
            return
        except Exception as exc:
            logger.error("Background task failed: %s", exc)


@dataclass(slots=True)
class WorkerRunner(Generic[ContextT]):
    """
    Wire up a transport session to the core and keep the worker alive.
    This keeps transport-specific code out of the orchestration layer.
    """
    session: TransportSession[ContextT]
    core: WorkerCore[ContextT]

    async def run(self) -> None:
        async def _handle(payload: InboundPayload) -> None:
            context = self.session.get_context()
            await self.core.handle_payload(context=context, payload=payload)

        self.session.on_payload(_handle)
        await self.session.connect()
        await self.session.wait_forever()
