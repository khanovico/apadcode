from __future__ import annotations

import logging
import os

from livekit.agents import Agent, ChatContext, ChatMessage

from agentv2.contracts import AgentResponse, CandidateMessage
from agentv2.contracts.context import RoomContext
from agentv2.orchestrator import Orchestrator
from agentv2.worker.identity import SessionIdentity

logger = logging.getLogger(__name__)

DEFAULT_GREETING = os.getenv("AGENT_GREETING", "Hello")
DEFAULT_ALLOW_INTERRUPTIONS = os.getenv("AGENT_ALLOW_INTERRUPTIONS", "true").lower() == "true"


class AgentV2Interviewer(Agent):
    """
    LiveKit Agent that keeps the v1 turn flow but delegates responses to AgentV2.

    LiveKit still handles STT/VAD end-of-turn detection. This agent only:
    - receives finalized user turns,
    - calls the AgentV2 orchestrator,
    - speaks the orchestrated response through the session.
    """
    __slots__ = (
        "orchestrator",
        "identity",
        "context",
        "greeting",
        "allow_interruptions",
    )

    def __init__(
        self,
        *,
        orchestrator: Orchestrator,
        identity: SessionIdentity,
        context: RoomContext,
        greeting: str | None = DEFAULT_GREETING,
        allow_interruptions: bool = DEFAULT_ALLOW_INTERRUPTIONS,
    ) -> None:
        super().__init__(
            instructions=(
                "You are an interview agent. Responses are produced by the AgentV2 orchestrator."
            ),
            allow_interruptions=allow_interruptions,
        )
        self.orchestrator = orchestrator
        self.identity = identity
        self.context = context
        self.greeting = greeting
        self.allow_interruptions = allow_interruptions

    async def on_enter(self) -> None:
        """Optionally greet once when the session starts."""
        if not self.greeting:
            return
        self._say(self.greeting, allow_interruptions=False)

    async def on_user_turn_completed(
        self, turn_ctx: ChatContext, new_message: ChatMessage
    ) -> None:
        """Handle a finalized user turn and speak the orchestrator response."""
        _ = turn_ctx
        text = new_message.text_content or ""
        text = text.strip()
        if not text:
            return
        response = self._handle_message(text)
        if not response.speak.strip():
            return
        self._say(response.speak, allow_interruptions=self.allow_interruptions)

    def _handle_message(self, text: str) -> AgentResponse:
        try:
            message = CandidateMessage(text=text)
            return self.orchestrator.handle_candidate_message(
                context=self.context,
                session_id=self.identity.session_id,
                workspace_id=self.identity.workspace_id,
                message=message,
            )
        except Exception:
            logger.exception("Orchestrator failed to handle candidate message")
            return AgentResponse(
                speak="Sorry, I hit an error. Please try again.",
                log_summary="orchestrator_error",
            )

    def _say(self, text: str, *, allow_interruptions: bool) -> None:
        say = getattr(self.session, "say", None)
        if not callable(say):
            logger.error("Agent session does not support say()")
            return
        try:
            say(text, allow_interruptions=allow_interruptions)
        except Exception:
            logger.exception("Failed to schedule speech")
