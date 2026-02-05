from __future__ import annotations

from dataclasses import dataclass, replace
from datetime import datetime

from agentv2.contracts import ChatTurn, SessionState, SpeakerRole
from agentv2.ports.state import SessionStateReducer


@dataclass(slots=True)
class DefaultSessionStateReducer(SessionStateReducer):
    max_chat_turns: int = 8

    def reduce_after_response(
        self,
        *,
        state: SessionState,
        now: datetime,
        candidate_message: str,
        agent_message: str,
    ) -> SessionState:
        candidate_turn = ChatTurn(
            speaker=SpeakerRole.CANDIDATE,
            text=candidate_message,
            timestamp_utc=now,
        )
        agent_turn = ChatTurn(
            speaker=SpeakerRole.AGENT,
            text=agent_message,
            timestamp_utc=now,
        )
        updated = state.append_chat_turn(candidate_turn, max_turns=self.max_chat_turns)
        updated = updated.append_chat_turn(agent_turn, max_turns=self.max_chat_turns)
        elapsed_sec = int((now - updated.time_started_utc).total_seconds())
        return replace(updated, time_elapsed_sec=elapsed_sec)
