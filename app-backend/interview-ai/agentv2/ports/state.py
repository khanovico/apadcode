from __future__ import annotations

from datetime import datetime
from typing import Protocol

from agentv2.contracts import SessionState


class SessionStateReducer(Protocol):
    def reduce_after_response(
        self,
        *,
        state: SessionState,
        now: datetime,
        candidate_message: str,
        agent_message: str,
    ) -> SessionState:
        ...
