from __future__ import annotations

import logging
import os
import time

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
        "_last_speech_scheduled_at",
        "_state_listener_registered",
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
        self._last_speech_scheduled_at: float | None = None
        self._state_listener_registered = False

    async def on_enter(self) -> None:
        """Optionally greet once when the session starts."""
        self._register_state_listener()
        if not self.greeting:
            return
        self._say(self.greeting, allow_interruptions=False)
        logger.info("Greeting scheduled")

    async def on_user_turn_completed(
        self, turn_ctx: ChatContext, new_message: ChatMessage
    ) -> None:
        """Handle a finalized user turn and speak the orchestrator response."""
        _ = turn_ctx
        now = time.time()
        created_at = getattr(new_message, "created_at", None)
        if isinstance(created_at, float):
            logger.info(
                "User turn received lag=%.3fs",
                max(0.0, now - created_at),
            )
        text = new_message.text_content or ""
        text = text.strip()
        if not text:
            logger.info("Skipped empty user turn")
            return
        response = self._handle_message(text)
        if not response.speak.strip():
            logger.info("Orchestrator returned empty response")
            return
        self._say(response.speak, allow_interruptions=self.allow_interruptions)

    def _handle_message(self, text: str) -> AgentResponse:
        try:
            start = time.perf_counter()
            message = CandidateMessage(text=text)
            response = self.orchestrator.handle_candidate_message(
                context=self.context,
                session_id=self.identity.session_id,
                workspace_id=self.identity.workspace_id,
                message=message,
            )
            elapsed_ms = (time.perf_counter() - start) * 1000
            logger.info("Orchestrator latency=%.2fms", elapsed_ms)
            return response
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
            start = time.time()
            self._last_speech_scheduled_at = start
            handle = say(text, allow_interruptions=allow_interruptions)
            add_done = getattr(handle, "add_done_callback", None)
            if callable(add_done):
                def _on_done(_handle: object) -> None:
                    try:
                        logger.info(
                            "Speech playout completed duration=%.3fs",
                            max(0.0, time.time() - start),
                        )
                    except Exception:
                        logger.exception("Failed to log speech completion")

                add_done(_on_done)
            logger.info("Speech scheduled")
        except Exception:
            logger.exception("Failed to schedule speech")

    def _register_state_listener(self) -> None:
        if self._state_listener_registered:
            return
        self._state_listener_registered = True

        def _on_state(event: object) -> None:
            try:
                new_state = getattr(event, "new_state", None)
                if new_state != "speaking":
                    return
                now = time.time()
                scheduled_at = self._last_speech_scheduled_at
                if scheduled_at is None:
                    logger.info("Agent state= speaking (no schedule timestamp)")
                    return
                delay = max(0.0, now - scheduled_at)
                logger.info("Speech start delay=%.3fs", delay)
            except Exception:
                logger.exception("Failed to log speech start delay")

        try:
            self.session.on("agent_state_changed")(_on_state)
        except Exception:
            logger.exception("Failed to register agent_state_changed listener")
