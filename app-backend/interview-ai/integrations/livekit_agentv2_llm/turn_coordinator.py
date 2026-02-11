from __future__ import annotations

import asyncio
from dataclasses import dataclass, field
from typing import Awaitable, Callable, TypeVar

TurnResultT = TypeVar("TurnResultT")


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

    async def run_serial(
        self,
        operation_name: str,
        handler: Callable[[], Awaitable[TurnResultT]],
    ) -> TurnResultT:
        """
        Execute one turn operation under the session lock.

        Args:
        - operation_name: human-readable operation label for future telemetry.
        - handler: async callable that performs the turn operation.

        Returns:
        - Whatever the handler returns.

        Note:
        - `operation_name` is intentionally kept even though currently unused.
          Upcoming observability work will emit coordinator-level turn metrics
          with this label.
        """
        _ = operation_name
        async with self._turn_lock:
            return await handler()

