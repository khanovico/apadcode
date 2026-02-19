from __future__ import annotations

import asyncio
import hashlib
import json
import logging
import os
import time
from typing import AsyncIterable, AsyncIterator, Callable

from livekit.agents import Agent, ChatContext, ChatMessage

from agentv2.contracts import (
    AgentResponse,
    AgentResponseDelta,
    AgentResponseFinal,
    AgentState,
    CandidateCodeLogPayload,
    CandidateMessage,
    EventEnvelope,
    EventType,
    StructuredAgentOutput,
    ActiveProblemDetails,
)
from agentv2.contracts.context import RoomContext
from agentv2.interviewer import CodeLogBook
from agentv2.orchestrator import Orchestrator
from agentv2.tools import tool_event_from_call
from agentv2.worker.identity import SessionIdentity
from integrations.livekit_agentv2_llm.turn_coordinator import TurnCoordinator

logger = logging.getLogger(__name__)

DEFAULT_OPENING_LINE = os.getenv("AGENT_OPENING_LINE") or os.getenv("AGENT_GREETING", "Hello")


def _resolve_final_transcript_debounce_seconds() -> float:
    """
    Resolve the short post-final-transcript debounce window.

    This debounce is intentionally small and bounded so it coalesces bursty
    finalized transcript fragments without introducing a fixed wait-based
    turn gate. LiveKit final user turn callbacks (VAD/STT-driven) remain the
    primary trigger; debounce only smooths near-simultaneous fragments.
    """
    raw = (os.getenv("AGENT_FINAL_TRANSCRIPT_DEBOUNCE_MS") or "300").strip()
    try:
        debounce_ms = int(raw)
    except ValueError:
        logger.warning(
            "Invalid AGENT_FINAL_TRANSCRIPT_DEBOUNCE_MS=%s; using default 300ms",
            raw,
        )
        debounce_ms = 300
    clamped = max(250, min(400, debounce_ms))
    if clamped != debounce_ms:
        logger.warning(
            "Clamped AGENT_FINAL_TRANSCRIPT_DEBOUNCE_MS from %s to %s (allowed range 250-400ms)",
            debounce_ms,
            clamped,
        )
    return clamped / 1000.0


def _resolve_transcript_dedupe_window_seconds() -> float:
    """
    Resolve dedupe TTL window for normalized finalized transcript fragments.

    This window suppresses repeated identical finalized fragments emitted by STT
    within a short interval, reducing redundant cancellation/restart cycles and
    LLM calls without delaying normal turns.
    """
    raw = (os.getenv("AGENT_TRANSCRIPT_DEDUPE_WINDOW_MS") or "1500").strip()
    try:
        dedupe_ms = int(raw)
    except ValueError:
        logger.warning(
            "Invalid AGENT_TRANSCRIPT_DEDUPE_WINDOW_MS=%s; using default 1500ms",
            raw,
        )
        dedupe_ms = 1500
    clamped = max(1000, min(2000, dedupe_ms))
    if clamped != dedupe_ms:
        logger.warning(
            "Clamped AGENT_TRANSCRIPT_DEDUPE_WINDOW_MS from %s to %s (allowed range 1000-2000ms)",
            dedupe_ms,
            clamped,
        )
    return clamped / 1000.0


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
        "opening_line",
        "allow_interruptions",
        "_state_listener_registered",
        "_pending_response",
        "turn_coordinator",
        "_input_revision",
        "_latest_candidate_text",
        "_candidate_turn_task",
        "_pending_candidate_text",
        "_candidate_fragment_buffer",
        "_candidate_debounce_task",
        "_final_transcript_debounce_seconds",
        "_transcript_dedupe_window_seconds",
        "_recent_transcript_hashes",
        "code_log_book",
        "_last_streaming_speech_scheduled",
        "_finish_sequence_started",
        "_finish_after_current_speech",
        "_on_finish_requested",
    )

    def __init__(
        self,
        *,
        orchestrator: Orchestrator,
        identity: SessionIdentity,
        context: RoomContext,
        code_log_book: CodeLogBook | None = None,
        opening_line: str | None = DEFAULT_OPENING_LINE,
        allow_interruptions: bool = True,
        on_finish_requested: Callable[[], None] | None = None,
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
        self.opening_line = opening_line
        self.allow_interruptions = allow_interruptions
        self._state_listener_registered = False
        self._pending_response = False
        self.turn_coordinator = TurnCoordinator(
            workspace_id=self.identity.workspace_id,
            session_id=self.identity.session_id,
        )
        # Monotonic revision for candidate input stream in this room.
        # Every finalized user turn increments this revision so we can reject
        # stale generation results deterministically.
        self._input_revision = 0
        self._latest_candidate_text: str | None = None
        self._candidate_turn_task: asyncio.Task[None] | None = None
        # Candidate text waiting to be answered. This buffer survives canceled
        # generations and is cleared only when a response is successfully
        # scheduled for speech.
        self._pending_candidate_text: str | None = None
        self._candidate_fragment_buffer: str | None = None
        self._candidate_debounce_task: asyncio.Task[None] | None = None
        self._final_transcript_debounce_seconds = _resolve_final_transcript_debounce_seconds()
        self._transcript_dedupe_window_seconds = _resolve_transcript_dedupe_window_seconds()
        self._recent_transcript_hashes: dict[str, float] = {}
        self._last_streaming_speech_scheduled = False
        self._finish_sequence_started = False
        self._finish_after_current_speech = False
        self._on_finish_requested = on_finish_requested

    async def on_enter(self) -> None:
        """Speak the opening response once when the session starts."""
        self._register_state_listener()
        if not self.opening_line:
            return
        try:
            response = await self.turn_coordinator.run_turn(
                operation_name="opening_turn",
                handler=self._build_opening_response,
            )
        except asyncio.CancelledError:
            return
        if response is None:
            return
        if not self._should_publish_speech(response):
            return
        if not response.speak.strip():
            logger.warning("Opening response is marked speakable but text is empty")
            return
        speech_scheduled = self._last_streaming_speech_scheduled
        if not speech_scheduled:
            speech_scheduled = self._say(
                response.speak,
                allow_interruptions=self.allow_interruptions,
            )
        if speech_scheduled:
            try:
                await self.orchestrator.append_chat_turns_after_publish(
                    workspace_id=self.identity.workspace_id,
                    session_id=self.identity.session_id,
                    candidate_message=None,
                    response=response,
                )
            except Exception:
                logger.exception("Failed to persist opening turn after speech schedule")

    async def on_user_turn_completed(
        self, turn_ctx: ChatContext, new_message: ChatMessage
    ) -> None:
        """
        Handle a finalized user turn with latest-wins interruption behavior.

        Design:
        - Use LiveKit finalized user turn callback as the primary trigger.
        - Coalesce rapid finalized fragments using a short debounce window.
        - Keep only one pending candidate text slot (`_latest_candidate_text`).
        - If a generation is currently in-flight, cancel it so compute budget is
          redirected to the newest user utterance.
        - Drive execution from one background loop task so repeated callbacks
          do not create overlapping turn runners in this room.
        """
        _ = turn_ctx
        if self._finish_sequence_started:
            return
        text = new_message.text_content or ""
        text = text.strip()
        if not text:
            return
        if self._is_duplicate_finalized_transcript_fragment(text):
            return
        self._enqueue_transcript_turn(text)

    async def enqueue_code_run_turn(
        self,
        *,
        code: str,
        language: str,
        success: bool,
        output: str | None,
        error: str | None,
    ) -> None:
        """
        Enqueue a forced candidate turn from code-run execution result.

        Purpose:
        - Trigger interviewer reasoning immediately when panel Run completes,
          without waiting for VAD/STT finalized user speech callbacks.
        - Keep event ingestion modular by exposing one method that worker-level
          RPC handlers can call.

        Behavior:
        - Persist the raw code-run payload in `CodeLogBook` for this session.
        - Convert execution outcome into a compact, deterministic synthetic
          candidate message.
        - Push that message through the same latest-wins turn queue used for
          normal candidate speech turns.
        """
        if self._finish_sequence_started:
            return
        normalized_code = code.strip()
        if not normalized_code:
            return

        problem_id = self._active_problem_id()
        entry = CandidateCodeLogPayload(
            problem_id=problem_id,
            language=(language or "python").strip() or "python",
            code=normalized_code,
            success=success,
            output=output,
            error=error,
        )
        self.code_log_book.append(entry)
        synthetic_turn = self._code_run_turn_text(entry)
        self._enqueue_forced_turn(synthetic_turn)

    def _enqueue_transcript_turn(self, text: str) -> None:
        """
        Queue one finalized transcript fragment through debounce coalescing.
        """
        if self._finish_sequence_started:
            return
        # Revision is advanced on each finalized callback so any older in-flight
        # generation becomes stale immediately.
        self._input_revision += 1
        merged = (
            f"{self._candidate_fragment_buffer} {text}".strip()
            if self._candidate_fragment_buffer
            else text
        )
        self._candidate_fragment_buffer = merged
        self._pending_response = True
        self._publish_state(AgentState.THINKING)
        self.turn_coordinator.cancel_inflight_turn(reason="new_candidate_turn")
        debounce_task = self._candidate_debounce_task
        if debounce_task is not None and not debounce_task.done():
            debounce_task.cancel()
        self._candidate_debounce_task = asyncio.create_task(
            self._flush_candidate_buffer_after_debounce()
        )

    def _enqueue_forced_turn(self, text: str) -> None:
        """
        Queue a non-speech-triggered turn immediately.

        This bypasses transcript debounce and lets external events (for example
        code-run results) force the same latest-wins orchestration pipeline.
        """
        if self._finish_sequence_started:
            return
        normalized = text.strip()
        if not normalized:
            return
        self._input_revision += 1
        self._pending_response = True
        self._publish_state(AgentState.THINKING)
        self.turn_coordinator.cancel_inflight_turn(reason="forced_turn")
        self._interrupt_speech_for_forced_turn()
        debounce_task = self._candidate_debounce_task
        if debounce_task is not None and not debounce_task.done():
            debounce_task.cancel()
        self._candidate_fragment_buffer = None
        self._append_pending_candidate_text(normalized)
        self._ensure_candidate_turn_task()

    def _interrupt_speech_for_forced_turn(self) -> None:
        """
        Best-effort interruption for externally forced turns.

        Run-result-triggered turns should react immediately even if the agent
        is currently speaking older content. This mirrors latest-wins behavior
        used for candidate speech turns at generation layer.
        """
        interrupt = getattr(self.session, "interrupt", None)
        if not callable(interrupt):
            return

        async def _run_interrupt() -> None:
            try:
                await interrupt(force=True)
            except TypeError:
                await interrupt()
            except Exception:
                logger.exception("Failed to interrupt session speech for forced turn")

        try:
            asyncio.create_task(_run_interrupt())
        except Exception:
            logger.exception("Failed to schedule forced-turn speech interrupt")

    def _append_pending_candidate_text(self, text: str) -> None:
        """
        Merge incoming candidate text into the pending-turn buffer.

        Responsibilities:
        - Keep one normalized pending text blob consumed by the latest-wins
          turn loop.
        - Preserve existing pending content while appending new evidence from
          transcript fragments or forced external triggers (for example run
          results).
        - Update `_latest_candidate_text` mirror used by stale-result guards.
        """
        normalized = text.strip()
        if not normalized:
            return
        merged_pending = (
            f"{self._pending_candidate_text} {normalized}".strip()
            if self._pending_candidate_text
            else normalized
        )
        self._pending_candidate_text = merged_pending
        self._latest_candidate_text = merged_pending

    def _ensure_candidate_turn_task(self) -> None:
        """
        Ensure the background candidate-turn runner is active.

        This centralizes the scheduling pattern used by multiple enqueue paths
        so all entrypoints reuse identical task-lifecycle behavior.
        """
        if self._candidate_turn_task is None or self._candidate_turn_task.done():
            self._candidate_turn_task = asyncio.create_task(self._run_candidate_turn_loop())

    def _active_problem_id(self) -> str:
        """
        Resolve active problem id from latest room context metadata.
        """
        context = self._current_context()
        details = ActiveProblemDetails.from_room_metadata(context.room_metadata)
        if details is not None and details.problem_id.strip():
            return details.problem_id
        return "problem1"

    @staticmethod
    def _code_run_turn_text(entry: CandidateCodeLogPayload) -> str:
        """
        Build a compact synthetic candidate message from run result.

        This text is intentionally concise so it carries execution signal
        without flooding prompt context with raw code content.
        """
        status = "success" if entry.success else "failure"
        output = (entry.output or "").strip()
        error = (entry.error or "").strip()
        output_line = output if output else "(none)"
        error_line = error if error else "(none)"
        return (
            "CODE_RUN_RESULT:\n"
            f"- language: {entry.language}\n"
            f"- status: {status}\n"
            f"- output: {output_line}\n"
            f"- error: {error_line}"
        )

    async def _flush_candidate_buffer_after_debounce(self) -> None:
        """
        Flush merged finalized transcript fragments after a short debounce.

        The debounce window coalesces rapid finalized transcript bursts from STT,
        then forwards one merged candidate turn into the turn runner.
        """
        try:
            await asyncio.sleep(self._final_transcript_debounce_seconds)
        except asyncio.CancelledError:
            return
        finally:
            if self._candidate_debounce_task is asyncio.current_task():
                self._candidate_debounce_task = None

        fragment = (self._candidate_fragment_buffer or "").strip()
        if not fragment:
            return
        self._candidate_fragment_buffer = None
        self._append_pending_candidate_text(fragment)
        self._ensure_candidate_turn_task()

    def _is_duplicate_finalized_transcript_fragment(self, text: str) -> bool:
        """
        Return whether this finalized fragment is a duplicate within TTL window.

        Strategy:
        - Normalize text to be case-insensitive and whitespace-stable.
        - Hash normalized text and track last-seen timestamp.
        - If same hash appears again within dedupe TTL, treat as duplicate.
        """
        normalized = " ".join(text.lower().split())
        if not normalized:
            return True
        now = time.monotonic()
        ttl = self._transcript_dedupe_window_seconds
        cutoff = now - ttl
        stale_keys = [key for key, seen_at in self._recent_transcript_hashes.items() if seen_at < cutoff]
        for key in stale_keys:
            self._recent_transcript_hashes.pop(key, None)
        digest = hashlib.sha1(normalized.encode("utf-8")).hexdigest()
        last_seen_at = self._recent_transcript_hashes.get(digest)
        self._recent_transcript_hashes[digest] = now
        return last_seen_at is not None and (now - last_seen_at) <= ttl

    async def _run_candidate_turn_loop(self) -> None:
        """
        Process pending candidate turns using latest-wins policy.

        Loop behavior:
        - Pull current pending text from `_pending_candidate_text`.
        - Run orchestrator once for that full pending text.
        - If newer text arrives before response commit, drop stale response and
          keep pending text for the next attempt.
        - Clear pending text only after response speech is successfully scheduled.
        """
        while True:
            if self._finish_sequence_started:
                self._latest_candidate_text = None
                self._pending_candidate_text = None
                return
            text = (self._pending_candidate_text or "").strip()
            if not text:
                self._latest_candidate_text = None
                return
            revision = self._input_revision
            self._latest_candidate_text = text

            async def _run_candidate_turn() -> AgentResponse:
                return await self._handle_message(text)

            try:
                response = await self.turn_coordinator.run_turn(
                    operation_name=f"candidate_turn_r{revision}",
                    handler=_run_candidate_turn,
                )
            except asyncio.CancelledError:
                continue

            # Hard stale-result guard:
            # if newer user input arrived while this generation was running,
            # never allow this result to publish speech.
            if revision != self._input_revision:
                continue
            if self._candidate_fragment_buffer:
                continue

            should_speak = self._should_publish_speech(response)
            speech_scheduled = False
            if should_speak:
                if not response.speak.strip():
                    logger.warning(
                        "Response is marked speakable but script is empty; keeping pending text"
                    )
                    self._latest_candidate_text = None
                    self._pending_response = False
                    self._publish_state(AgentState.LISTENING)
                    return
                speech_scheduled = self._last_streaming_speech_scheduled
                if not speech_scheduled:
                    speech_scheduled = self._say(
                        response.speak,
                        allow_interruptions=self.allow_interruptions,
                    )

            if not should_speak or speech_scheduled:
                await self._publish_tool_calls(response)
                try:
                    await self.orchestrator.append_chat_turns_after_publish(
                        workspace_id=self.identity.workspace_id,
                        session_id=self.identity.session_id,
                        candidate_message=CandidateMessage(text=text),
                        response=response,
                    )
                except Exception:
                    logger.exception(
                        "Failed to persist accepted candidate turn after speech schedule"
                    )
                self._pending_candidate_text = None
                self._latest_candidate_text = None
                continue

            logger.error(
                "Failed to schedule speech; preserving pending candidate text pending_len=%s",
                len(self._pending_candidate_text or ""),
            )
            self._latest_candidate_text = None
            self._pending_response = False
            self._publish_state(AgentState.LISTENING)
            return

    async def _handle_message(self, text: str) -> AgentResponse:
        self._last_streaming_speech_scheduled = False
        try:
            context = self._current_context()
            self.context = context
            stream = self.orchestrator.handle_candidate_message_stream(
                context=context,
                session_id=self.identity.session_id,
                workspace_id=self.identity.workspace_id,
                message=CandidateMessage(text=text),
            )
            return await self._collect_orchestrator_stream(stream)
        except Exception:
            logger.exception("Orchestrator failed to handle candidate message")
            return AgentResponse(
                speak="Sorry, I hit an error. Please try again.",
                log_summary="orchestrator_error",
            )

    async def _build_opening_response(self) -> AgentResponse | None:
        self._last_streaming_speech_scheduled = False
        try:
            self._publish_state(AgentState.THINKING)
            context = self._current_context()
            self.context = context
            stream = self.orchestrator.handle_session_start_stream(
                context=context,
                session_id=self.identity.session_id,
                workspace_id=self.identity.workspace_id,
                default_opening_line=self.opening_line or DEFAULT_OPENING_LINE,
            )
            return await self._collect_orchestrator_stream(stream)
        except Exception:
            logger.exception("Failed to build opening response")
            return AgentResponse(
                speak=self.opening_line or DEFAULT_OPENING_LINE,
                log_summary="opening_default_line",
            )

    async def _collect_orchestrator_stream(
        self,
        stream: AsyncIterator[AgentResponseDelta | AgentResponseFinal],
    ) -> AgentResponse:
        """
        Consume orchestrator response stream and return the final response.

        Delta events are streamed directly into `session.say(async_iterable)`
        so speech can begin before final structured parse completes.
        """
        self._last_streaming_speech_scheduled = False
        final: AgentResponse | None = None
        delta_queue: asyncio.Queue[str | None] = asyncio.Queue()
        stream_say_started = False

        async def _delta_text_iter() -> AsyncIterator[str]:
            while True:
                item = await delta_queue.get()
                if item is None:
                    return
                yield item

        try:
            async for event in stream:
                if isinstance(event, AgentResponseDelta):
                    if not event.text:
                        continue
                    if not stream_say_started:
                        stream_say_started = self._say(
                            _delta_text_iter(),
                            allow_interruptions=self.allow_interruptions,
                        )
                        self._last_streaming_speech_scheduled = stream_say_started
                    if stream_say_started:
                        delta_queue.put_nowait(event.text)
                    continue
                if isinstance(event, AgentResponseFinal):
                    final = event.response
        finally:
            if stream_say_started:
                await delta_queue.put(None)

        if final is None:
            raise RuntimeError("Orchestrator stream completed without final response")
        return final

    @staticmethod
    def _should_publish_speech(response: AgentResponse) -> bool:
        """
        Decide whether this response should be spoken.

        `should_speak` is part of the interviewer output contract and is used
        to suppress speech for turns that should only update internal state.
        """
        return response.should_speak

    def _say(
        self,
        text: str | AsyncIterable[str],
        *,
        allow_interruptions: bool,
    ) -> bool:
        say = getattr(self.session, "say", None)
        if not callable(say):
            logger.error("Agent session does not support say()")
            return False
        if isinstance(text, str) and not text.strip():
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
                if (
                    self._finish_after_current_speech
                    and not self._pending_response
                    and agent_state in (AgentState.IDLE, AgentState.LISTENING)
                ):
                    self._finish_after_current_speech = False
                    self._begin_finish_interview_sequence()
                    return
                self._publish_state(agent_state)
            except Exception:
                logger.exception("Failed to handle agent state change")

        try:
            self.session.on("agent_state_changed")(_on_state)
        except Exception:
            logger.exception("Failed to register agent_state_changed listener")

    async def _publish_state_async(self, state: AgentState) -> None:
        """
        Publish one agent-state envelope to the LiveKit data channel.

        This async variant is used by the finish sequence to preserve ordering
        between the final visible status publish and room disconnect.
        """
        try:
            room = self.session.room_io.room
        except Exception:
            logger.error("Room IO not available for agent state publish")
            return
        payload = json.dumps(EventEnvelope.agent_state(state).to_json())
        try:
            await room.local_participant.publish_data(payload, reliable=True)
        except Exception:
            logger.exception("Failed to publish agent state update")

    def _publish_state(self, state: AgentState) -> None:
        """
        Fire-and-forget state publish used by normal session lifecycle updates.
        """

        async def _send() -> None:
            await self._publish_state_async(state)

        try:
            asyncio.create_task(_send())
        except Exception:
            logger.exception("Failed to schedule agent state publish")

    async def _publish_tool_calls(self, response: AgentResponse) -> None:
        """
        Publish structured tool-call side effects to LiveKit data channel.

        Lifecycle and commit semantics:
        - This is invoked only for accepted (non-stale) turns in the candidate
          turn loop.
        - It runs only after the response has passed the same commit gate used
          for chat persistence (`not should_speak` or speech scheduled).
        - Failed tool dispatch does not abort the turn; the failure is logged
          per tool call so one bad tool does not block unrelated side effects.

        Data contract:
        - Reads canonical structured output from `response.system_hints`.
        - Maps each `ToolCall` through tool registry (`tool_event_from_call`)
          to obtain transport event type + payload.
        - Publishes envelope JSON matching frontend listener contract:
          `{ "type": "<event_type>", "payload": { ... } }`.
        """
        structured_output = self._extract_structured_output(response)
        if structured_output is None or not structured_output.tool_calls:
            return
        try:
            room = self.session.room_io.room
        except Exception:
            logger.error("Room IO not available for tool-call publish")
            return

        finish_requested = False
        for tool_call in structured_output.tool_calls:
            try:
                event_type, payload = tool_event_from_call(
                    tool_name=tool_call.name,
                    arguments=tool_call.arguments,
                )
                message = json.dumps(
                    EventEnvelope(
                        event_type=event_type,
                        payload=payload,
                    ).to_json()
                )
                await room.local_participant.publish_data(message, reliable=True)
                if event_type == EventType.FINISH_INTERVIEW:
                    finish_requested = True
            except Exception:
                logger.exception("Failed to publish tool call event tool=%s", tool_call.name)
        if finish_requested:
            if response.should_speak:
                # Preserve the closing utterance. Finish sequence starts after
                # speaking completes and session returns to listening/idle.
                self._finish_after_current_speech = True
            else:
                self._begin_finish_interview_sequence()

    def _begin_finish_interview_sequence(self) -> None:
        """
        Start one-time finish flow requested by structured tool calls.

        Responsibilities:
        - Stop accepting new transcript/code-run turns in this room.
        - Cancel in-flight reasoning so stale speech is not emitted.
        - Publish explicit left-room state for panel UX.
        - Disconnect room participant to end interviewer presence.
        """
        if self._finish_sequence_started:
            return
        self._finish_sequence_started = True
        self._finish_after_current_speech = False
        self._pending_response = False
        self.turn_coordinator.cancel_inflight_turn(reason="finish_interview")
        self._interrupt_speech_for_forced_turn()
        debounce_task = self._candidate_debounce_task
        if debounce_task is not None and not debounce_task.done():
            debounce_task.cancel()
        self._candidate_fragment_buffer = None
        self._pending_candidate_text = None
        self._latest_candidate_text = None
        try:
            asyncio.create_task(self._finish_and_leave_room())
        except Exception:
            logger.exception("Failed to schedule finish-and-leave sequence")

    async def _finish_and_leave_room(self) -> None:
        """
        Publish final status and disconnect the interviewer from room.

        Ordering matters:
        1. Publish `agent_state=left_room` so panel can show explicit status.
        2. Sleep briefly to give reliable data publish a chance to flush.
        3. Disconnect local participant from LiveKit room.
        """
        await self._publish_state_async(AgentState.LEFT_ROOM)
        await asyncio.sleep(0.15)
        try:
            room = self.session.room_io.room
        except Exception:
            logger.error("Room IO not available for finish disconnect")
            return
        try:
            await room.disconnect()
        except Exception:
            logger.exception("Failed to disconnect room during finish sequence")
        finally:
            if self._on_finish_requested is not None:
                try:
                    self._on_finish_requested()
                except Exception:
                    logger.exception("Failed to run finish callback")

    @staticmethod
    def _extract_structured_output(response: AgentResponse) -> StructuredAgentOutput | None:
        """
        Parse typed structured output from response hints.

        The interviewer writes canonical structured payload to:
        `response.system_hints["agent_output"]`.
        This helper keeps parsing centralized for both tool dispatch and any
        future transport side effects tied to structured output.
        """
        if response.system_hints is None:
            return None
        raw = response.system_hints.get("agent_output")
        if raw is None:
            return None
        try:
            return StructuredAgentOutput.from_json(raw)
        except Exception:
            logger.exception("Failed to parse structured output for tool dispatch")
            return None
