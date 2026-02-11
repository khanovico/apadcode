from __future__ import annotations

import asyncio
from dataclasses import dataclass, field
import logging
from typing import Awaitable, Callable, TypeVar

TurnResultT = TypeVar("TurnResultT")
logger = logging.getLogger(__name__)


@dataclass(slots=True)
class TurnCoordinator:
    """
    Per-session turn coordinator for LiveKit AgentV2 integration.

    Purpose:
    - Provide one explicit coordination primitive for turn execution in a room.
    - Keep concurrency policy centralized so future interruption/cancel logic can
      evolve in one place without spreading ad-hoc state across the agent class.

    Current responsibilities:
    - Serialize turn handlers via a per-session async lock.
    - Track exactly one in-flight turn task per session.

    Why this exists even before cancellation logic:
    - Makes one-room execution guarantees explicit in code.
    - Prevents accidental overlap of opening/candidate turn handlers under
      callback races.
    - Creates the correct extension point for upcoming "latest wins" behavior.

    Future extension points (planned):
    - In-flight generation tracking.
    - Stale generation invalidation by generation id.
    - Candidate fragment buffering and coalescing.
    """

    workspace_id: str
    session_id: str
    _turn_lock: asyncio.Lock = field(default_factory=asyncio.Lock, init=False, repr=False)
    _inflight_task: asyncio.Task[object] | None = field(default=None, init=False, repr=False)
    _inflight_operation: str | None = field(default=None, init=False, repr=False)

    async def run_turn(
        self,
        operation_name: str,
        handler: Callable[[], Awaitable[TurnResultT]],
    ) -> TurnResultT:
        """
        Execute one turn operation under the session lock and register it as
        the session's in-flight task.

        Args:
        - operation_name: human-readable operation label for future telemetry.
        - handler: async callable that performs the turn operation.

        Returns:
        - Whatever the handler returns.

        Note:
        - Exactly one in-flight task is tracked at a time for this session.
        - Future cancellation logic will use this tracked task handle.
        """
        async with self._turn_lock:
            if self._inflight_task is not None and not self._inflight_task.done():
                logger.warning(
                    (
                        "Detected existing inflight task while starting new turn "
                        "workspace=%s session=%s existing_op=%s new_op=%s"
                    ),
                    self.workspace_id,
                    self.session_id,
                    self._inflight_operation,
                    operation_name,
                )

            task = asyncio.create_task(handler())
            self._inflight_task = task
            self._inflight_operation = operation_name
            try:
                result = await task
                return result
            finally:
                if self._inflight_task is task:
                    self._inflight_task = None
                    self._inflight_operation = None

    async def run_serial(
        self,
        operation_name: str,
        handler: Callable[[], Awaitable[TurnResultT]],
    ) -> TurnResultT:
        """
        Backward-compatible alias for `run_turn`.
        """
        return await self.run_turn(operation_name, handler)

    def has_inflight_turn(self) -> bool:
        """
        Return whether this session currently has an active in-flight turn task.
        """
        task = self._inflight_task
        return task is not None and not task.done()

    def cancel_inflight_turn(self, reason: str) -> bool:
        """
        Cancel the current in-flight turn task, if one exists.

        Returns:
        - True when a running task was found and cancel signal was sent.
        - False when there was no running in-flight task.

        This is the primitive used by "latest-wins" interruption policy:
        when a new user turn arrives, we cancel the old generation so the
        session can spend compute on the most recent utterance.
        """
        task = self._inflight_task
        if task is None or task.done():
            return False
        task.cancel()
        return True
