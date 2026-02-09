from __future__ import annotations

import asyncio
import json
import logging
import os

from livekit.agents import Agent, ChatContext, ChatMessage

from agentv2.contracts import AgentResponse, AgentState, CandidateMessage, EventEnvelope
from agentv2.contracts.context import RoomContext
from agentv2.interviewer import CodeLogBook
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
        "_state_listener_registered",
        "_pending_response",
        "code_log_book",
    )

    def __init__(
        self,
        *,
        orchestrator: Orchestrator,
        identity: SessionIdentity,
        context: RoomContext,
        code_log_book: CodeLogBook | None = None,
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
        self.code_log_book = code_log_book or CodeLogBook()
        self.greeting = greeting
        self.allow_interruptions = allow_interruptions
        self._state_listener_registered = False
        self._pending_response = False

    async def on_enter(self) -> None:
        """Optionally greet once when the session starts."""
        self._register_state_listener()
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
        self._pending_response = True
        self._publish_state(AgentState.THINKING)
        response = await self._handle_message(text)
        if not response.speak.strip():
            self._pending_response = False
            self._publish_state(AgentState.LISTENING)
            return
        if not self._say(response.speak, allow_interruptions=self.allow_interruptions):
            self._pending_response = False
            self._publish_state(AgentState.LISTENING)

    async def _handle_message(self, text: str) -> AgentResponse:
        try:
            message = CandidateMessage(text=text)
            context = self._current_context()
            self.context = context
            return await self.orchestrator.handle_candidate_message(
                context=context,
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

    def _say(self, text: str, *, allow_interruptions: bool) -> bool:
        say = getattr(self.session, "say", None)
        if not callable(say):
            logger.error("Agent session does not support say()")
            return False
        try:
            say(text, allow_interruptions=allow_interruptions)
        except Exception:
            logger.exception("Failed to schedule speech")
            return False
        return True

    def _current_context(self) -> RoomContext:
        try:
            room = self.session.room_io.room
        except Exception:
            return self.context
        metadata = getattr(room, "metadata", None)
        if not isinstance(metadata, str):
            return self.context
        return RoomContext(room_name=room.name, room_metadata=metadata)

    def _register_state_listener(self) -> None:
        if self._state_listener_registered:
            return
        self._state_listener_registered = True

        def _on_state(event: object) -> None:
            try:
                new_state = getattr(event, "new_state", None)
                if not isinstance(new_state, str):
                    return
                try:
                    agent_state = AgentState(new_state)
                except ValueError:
                    return
                if self._pending_response and agent_state in (
                    AgentState.IDLE,
                    AgentState.LISTENING,
                ):
                    return
                if agent_state == AgentState.SPEAKING:
                    self._pending_response = False
                self._publish_state(agent_state)
            except Exception:
                logger.exception("Failed to handle agent state change")

        try:
            self.session.on("agent_state_changed")(_on_state)
        except Exception:
            logger.exception("Failed to register agent_state_changed listener")

    def _publish_state(self, state: AgentState) -> None:
        try:
            room = self.session.room_io.room
        except Exception:
            logger.error("Room IO not available for agent state publish")
            return
        payload = json.dumps(EventEnvelope.agent_state(state).to_json())

        async def _send() -> None:
            try:
                await room.local_participant.publish_data(payload, reliable=True)
            except Exception:
                logger.exception("Failed to publish agent state update")

        try:
            asyncio.create_task(_send())
        except Exception:
            logger.exception("Failed to schedule agent state publish")
