from __future__ import annotations

from dataclasses import dataclass, field
import logging
import re
import string
from datetime import timezone
from typing import AsyncIterator

from agentv2.contracts import (
    ActiveProblemDetails,
    ApprovedAction,
    AgentResponse,
    AgentResponseDelta,
    AgentResponseFinal,
    CandidateMessage,
    ChatTurn,
    ProblemLogGroup,
    InterviewState,
    ProblemStage,
    StageUpdate,
    StructuredAgentOutput,
    CriteriaEvaluation,
)
from agentv2.contracts.interview.guidance import allowed_tools_for_stage
from agentv2.interviewer.template import TemplateInterviewer
from agentv2.tools import normalize_tool_arguments, render_available_tools
from agentv2.tools.types import ToolCall
from core.llm import (
    LLMEmptyContentError,
    LLMStructuredOutputError,
    StructuredStreamDelta,
    StructuredStreamFinal,
    StructuredStreamingTextGenerator,
    StructuredTextGenerator,
    TextGenerator,
)
from core.llm.prompts import (
    PromptProvider,
    RenderedPrompt,
    PromptSpec,
    PromptValue,
    PromptVariables,
    render_prompt,
)
from agentv2.interviewer.llm_interviewer.prompts import (
    GLOBAL_NO_EVAL_PROMPT,
    GLOBAL_PROMPT,
    STAGE_DESIGN_PROMPT,
    STAGE_EXECUTION_LOOP_PROMPT,
    STAGE_FINISHED_PROMPT,
    STAGE_NOT_YET_STARTED_PROMPT,
    STAGE_PROBLEM_CLARIFICATION_PROMPT,
    UNIFIED_USER_PROMPT,
)
from agentv2.interviewer.llm_interviewer.output_contract import render_structured_output_contract
from agentv2.interviewer.llm_interviewer.schema import LLMInterviewerStructuredOutputModel
from core.env_parser import EnvParser

logger = logging.getLogger(__name__)
ENABLE_ENGINE_2 = EnvParser.bool("ENABLE_ENGINE_2", False)

GLOBAL_FINISH_INTERVIEW_TOOL_INSTRUCTION = (
    "Global tool rule: If the candidate clearly asks to end/finish/stop the "
    "interview, call tool `finish_interview` with empty arguments `{}` and "
    "proceed to finish safely, regardless of current stage."
)

GLOBAL_FINISH_INTERVIEW_TOOL_INSTRUCTION = (
    "Global tool rule: If the candidate clearly asks to end/finish/stop the "
    "interview, call tool `finish_interview` with empty arguments `{}` and "
    "proceed to finish safely, regardless of current stage."
)


class _SpeakScriptDeltaExtractor:
    """
    Incrementally extract only `speak_script` characters from streamed JSON text.

    OpenAI structured streaming emits raw JSON text deltas for the whole output
    object. We only want the `speak_script` field for low-latency speech playout.
    This parser tracks the first `"speak_script": "..."` value and returns newly
    decoded characters as they arrive, including common JSON escapes.
    """

    __slots__ = (
        "_buffer",
        "_search_start",
        "_cursor",
        "_done",
        "_escape",
        "_unicode_remaining",
        "_unicode_buffer",
    )

    _SPEAK_PATTERN = re.compile(r'"speak_script"\s*:\s*"')

    def __init__(self) -> None:
        self._buffer = ""
        self._search_start = 0
        self._cursor: int | None = None
        self._done = False
        self._escape = False
        self._unicode_remaining = 0
        self._unicode_buffer = ""

    def feed(self, delta_text: str) -> str:
        """
        Consume one raw structured-output delta and return new speak text.

        Returns an empty string when:
        - `speak_script` has not appeared yet,
        - or no newly decodable characters were emitted in this chunk.
        """
        if self._done or not delta_text:
            return ""

        self._buffer += delta_text
        if self._cursor is None:
            match = self._SPEAK_PATTERN.search(self._buffer, self._search_start)
            if match is None:
                # Keep only a small rolling search window until key appears.
                self._search_start = max(0, len(self._buffer) - 64)
                return ""
            self._cursor = match.end()

        out: list[str] = []
        cursor = self._cursor
        while cursor < len(self._buffer) and not self._done:
            ch = self._buffer[cursor]
            cursor += 1

            if self._unicode_remaining > 0:
                if ch in string.hexdigits:
                    self._unicode_buffer += ch
                    self._unicode_remaining -= 1
                    if self._unicode_remaining == 0:
                        out.append(chr(int(self._unicode_buffer, 16)))
                        self._unicode_buffer = ""
                    continue
                # Malformed unicode sequence: degrade gracefully.
                out.append("\\u")
                out.append(self._unicode_buffer)
                out.append(ch)
                self._unicode_remaining = 0
                self._unicode_buffer = ""
                continue

            if self._escape:
                self._escape = False
                if ch == "u":
                    self._unicode_remaining = 4
                    self._unicode_buffer = ""
                    continue
                escape_map = {
                    '"': '"',
                    "\\": "\\",
                    "/": "/",
                    "b": "\b",
                    "f": "\f",
                    "n": "\n",
                    "r": "\r",
                    "t": "\t",
                }
                out.append(escape_map.get(ch, ch))
                continue

            if ch == "\\":
                self._escape = True
                continue
            if ch == '"':
                self._done = True
                break
            out.append(ch)

        self._cursor = cursor
        return "".join(out)


class _StreamingSpeechGate:
    """
    Gate `speak_script` streaming on `should_speak_confidence`.

    Why this exists:
    - Structured output streams emit the whole JSON object incrementally.
    - We want low-latency TTS, but we also need a deterministic rule for
      whether speech should start at all.
    - This gate buffers script deltas until confidence is known and meets the
      configured threshold, then releases buffered text and streams new deltas.

    Behavior:
    - If confidence arrives early and is below threshold: no deltas are emitted.
    - If confidence arrives late but passes threshold: buffered deltas are
      emitted immediately once the gate opens.
    - If confidence never appears in deltas, final parsed confidence decides.
    """

    __slots__ = (
        "_threshold",
        "_speak_extractor",
        "_pending_speak",
        "_raw_buffer",
        "_confidence",
        "_confidence_search_start",
    )

    _CONFIDENCE_PATTERN = re.compile(
        r'"should_speak_confidence"\s*:\s*(-?(?:\d+\.\d+|\d+))(?=\s*[,}])'
    )

    def __init__(self, *, threshold: float) -> None:
        self._threshold = threshold
        self._speak_extractor = _SpeakScriptDeltaExtractor()
        self._pending_speak = ""
        self._raw_buffer = ""
        self._confidence: float | None = None
        self._confidence_search_start = 0

    def feed(self, raw_delta: str) -> str:
        """
        Consume one raw structured JSON delta and return speak text to emit now.
        """
        if not raw_delta:
            return ""
        self._raw_buffer += raw_delta
        match = self._CONFIDENCE_PATTERN.search(self._raw_buffer, self._confidence_search_start)
        if match is None:
            self._confidence_search_start = max(0, len(self._raw_buffer) - 96)
        else:
            try:
                self._confidence = float(match.group(1))
            except ValueError:
                self._confidence = None

        speak_delta = self._speak_extractor.feed(raw_delta)
        if not speak_delta:
            return ""
        self._pending_speak += speak_delta
        if self._is_gate_open():
            emitted = self._pending_speak
            self._pending_speak = ""
            return emitted
        return ""

    def finalize(self, *, final_confidence: float) -> tuple[bool, str]:
        """
        Finalize gate decision from parsed structured output.

        Returns:
        - whether the response should speak,
        - any buffered speak text that must still be emitted.
        """
        # Final decision must use the parsed final confidence from structured
        # output, not any provisional value seen in partial stream text.
        should_speak = final_confidence >= self._threshold
        if should_speak and self._pending_speak:
            emitted = self._pending_speak
            self._pending_speak = ""
            return should_speak, emitted
        self._pending_speak = ""
        return should_speak, ""

    def _is_gate_open(self) -> bool:
        return self._confidence is not None and self._confidence >= self._threshold


@dataclass(frozen=True, slots=True)
class LLMInterviewer(TemplateInterviewer):
    """
    Interviewer that generates structured responses using state-driven logic.

    One public method (`respond`) handles both session-start and normal
    candidate turns. Routing decision is based on interview state, primarily
    the active problem stage.

    Design goals:
    - One state-driven core for maintainability.
    - Strict structured output contract for reliability.
    - Deterministic fallback behavior on any model/prompt failure.
    """

    generator: TextGenerator
    prompt_provider: PromptProvider
    min_should_speak_confidence: float = field(
        default_factory=lambda: max(
            0.0,
            min(1.0, EnvParser.float("AGENT_MIN_SHOULD_SPEAK_CONFIDENCE", 0.5)),
        )
    )

    def __post_init__(self) -> None:
        logger.info(
            "Interviewer initialized type=%s provider=%s model=%s",
            type(self).__name__,
            _generator_provider(self.generator),
            _generator_model(self.generator),
        )

    async def respond(
        self,
        *,
        state: InterviewState,
        current_stage: ProblemStage | None,
        chat_history: tuple[ChatTurn, ...] | None,
        candidate_message: CandidateMessage | None,
        approved_action: ApprovedAction | None,
        active_problem: ActiveProblemDetails | None = None,
        default_opening_line: str | None = None,
    ) -> AgentResponse:
        """
        Unified state-driven response generation entrypoint.

        One method handles:
        - session start / problem intro (candidate_message=None),
        - regular candidate turns (candidate_message present).

        The call also receives `chat_history` from Redis-backed storage so the
        model can preserve literal conversational continuity in addition to the
        structured per-problem reasoning log history.
        """
        final_response: AgentResponse | None = None
        async for event in self.respond_stream(
            state=state,
            current_stage=current_stage,
            chat_history=chat_history,
            candidate_message=candidate_message,
            approved_action=approved_action,
            active_problem=active_problem,
            default_opening_line=default_opening_line,
        ):
            if isinstance(event, AgentResponseFinal):
                final_response = event.response
        if final_response is None:
            raise RuntimeError("LLM interviewer stream completed without final response")
        return final_response

    async def respond_stream(
        self,
        *,
        state: InterviewState,
        current_stage: ProblemStage | None,
        chat_history: tuple[ChatTurn, ...] | None,
        candidate_message: CandidateMessage | None,
        approved_action: ApprovedAction | None,
        active_problem: ActiveProblemDetails | None = None,
        default_opening_line: str | None = None,
    ) -> AsyncIterator[AgentResponseDelta | AgentResponseFinal]:
        """
        Unified state-driven streaming response entrypoint.

        Emits zero or more `AgentResponseDelta` events and exactly one
        `AgentResponseFinal` event.
        """
        base = await super(LLMInterviewer, self).respond(
            state=state,
            current_stage=current_stage,
            chat_history=chat_history,
            candidate_message=candidate_message,
            approved_action=approved_action,
            active_problem=active_problem,
            default_opening_line=default_opening_line,
        )
        stage = current_stage if current_stage is not None else self._current_stage(state)
        async for event in self._generate_state_driven_response_stream(
            state=state,
            stage=stage,
            fallback=base,
            chat_history=chat_history or tuple(),
            candidate_message=candidate_message.text if candidate_message else None,
            approved_action=approved_action,
            active_problem=active_problem,
        ):
            yield event

    async def _generate_state_driven_response_stream(
        self,
        *,
        state: InterviewState,
        stage: ProblemStage,
        fallback: AgentResponse,
        chat_history: tuple[ChatTurn, ...],
        candidate_message: str | None,
        approved_action: ApprovedAction | None,
        active_problem: ActiveProblemDetails | None,
    ) -> AsyncIterator[AgentResponseDelta | AgentResponseFinal]:
        """
        Streaming response generation path driven by InterviewState.

        Emits model deltas when available, then emits the final validated
        `AgentResponse`.
        """
        try:
            rendered = await self._select_prompt_render(
                state=state,
                stage=stage,
                chat_history=chat_history,
                candidate_message=candidate_message,
                approved_action=approved_action,
                active_problem=active_problem,
            )
            structured: StructuredAgentOutput | None = None
            async for event in self._build_structured_output_stream(
                stage=stage,
                rendered=rendered,
                expected_criteria=state.scoring_criterias,
            ):
                if isinstance(event, AgentResponseDelta):
                    yield event
                    continue
                structured = event
            if structured is None:
                raise LLMStructuredOutputError("Structured generation stream completed without final output")
            yield AgentResponseFinal(
                response=AgentResponse(
                    speak=structured.speak_script,
                    log_summary=self._structured_log_summary(structured),
                    stage_update=self._structured_stage_update(
                        state=state,
                        structured=structured,
                        active_problem=active_problem,
                    ),
                    system_hints={"agent_output": structured.to_json()},
                    should_speak=self._should_speak(structured.should_speak_confidence),
                    speak_confidence=structured.should_speak_confidence,
                )
            )
        except LLMEmptyContentError:
            logger.warning("LLM response returned empty content; using deterministic fallback")
            yield AgentResponseFinal(
                response=AgentResponse(
                    speak=fallback.speak,
                    log_summary=f"{fallback.log_summary}; llm=empty_fallback",
                    stage_update=fallback.stage_update,
                    system_hints=fallback.system_hints,
                    should_speak=fallback.should_speak,
                    speak_confidence=fallback.speak_confidence,
                )
            )
        except LLMStructuredOutputError:
            logger.exception("LLM structured output failed; using deterministic fallback")
            yield AgentResponseFinal(
                response=AgentResponse(
                    speak=fallback.speak,
                    log_summary=f"{fallback.log_summary}; llm=structured_fallback",
                    stage_update=fallback.stage_update,
                    system_hints=fallback.system_hints,
                    should_speak=fallback.should_speak,
                    speak_confidence=fallback.speak_confidence,
                )
            )
        except Exception:
            logger.exception("LLM response generation failed")
            yield AgentResponseFinal(
                response=AgentResponse(
                    speak=fallback.speak,
                    log_summary=f"{fallback.log_summary}; llm=fallback",
                    stage_update=fallback.stage_update,
                    system_hints=fallback.system_hints,
                    should_speak=fallback.should_speak,
                    speak_confidence=fallback.speak_confidence,
                )
            )

    async def _select_prompt_render(
        self,
        *,
        state: InterviewState,
        stage: ProblemStage,
        chat_history: tuple[ChatTurn, ...],
        candidate_message: str | None,
        approved_action: ApprovedAction | None,
        active_problem: ActiveProblemDetails | None,
    ) -> RenderedPrompt:
        """
        Select prompt + variables based on InterviewState.

        Prompt composition structure:
        - global prompt (stable interviewer behavior),
        - stage-group prompt (current stage policy),
        - output contract text (strict JSON + enum constraints),
        - unified user prompt (turn payload: latest message + histories).
        """
        _ = approved_action #### Dummy approved_action for *NOW*

        output_contract = await render_structured_output_contract(
            provider=self.prompt_provider,
            scoring_criteria=state.scoring_criterias,
            stage=stage,
        )
        global_render = await render_prompt(
            spec=GLOBAL_NO_EVAL_PROMPT if ENABLE_ENGINE_2 else GLOBAL_PROMPT,
            variables=PromptVariables(values=tuple()),
            provider=self.prompt_provider,
        )
        stage_render = await render_prompt(
            spec=self._stage_prompt_spec(stage),
            variables=self._stage_prompt_variables(stage),
            provider=self.prompt_provider,
        )
        user_render = await render_prompt(
            spec=UNIFIED_USER_PROMPT,
            variables=self._unified_user_prompt_variables(
                state=state,
                stage=stage,
                candidate_message=candidate_message or "",
                chat_history=chat_history,
            ),
            provider=self.prompt_provider,
        )
        composed = self._compose_rendered_prompt(
            global_render=global_render,
            stage_render=stage_render,
            user_render=user_render,
            output_contract=output_contract,
        )
        return self._prepend_problem_context(
            rendered=composed,
            problem_context=self._build_problem_context(active_problem),
        )

    @staticmethod
    def _stage_prompt_spec(stage: ProblemStage) -> PromptSpec:
        """
        Return stage-group prompt spec for the current problem stage.

        Grouping follows product behavior:
        - one-time bootstrap: NOT_YET_STARTED,
        - clarification group: PROBLEM_EXPLANATION, CLARIFICATION,
        - design group: DESIGN,
        - adaptive execution loop: CODING, DEBUGGING, OPTIMIZATION,
        - finalization group: FINISHED.
        """
        if stage == ProblemStage.NOT_YET_STARTED:
            return STAGE_NOT_YET_STARTED_PROMPT
        if stage in (ProblemStage.PROBLEM_EXPLANATION, ProblemStage.CLARIFICATION):
            return STAGE_PROBLEM_CLARIFICATION_PROMPT
        if stage == ProblemStage.DESIGN:
            return STAGE_DESIGN_PROMPT
        if stage in (ProblemStage.CODING, ProblemStage.DEBUGGING, ProblemStage.OPTIMIZATION):
            return STAGE_EXECUTION_LOOP_PROMPT
        return STAGE_FINISHED_PROMPT

    @staticmethod
    def _stage_prompt_variables(stage: ProblemStage) -> PromptVariables:
        """
        Build stage-specific prompt variables for stage behavior templates.

        Purpose:
        - Provide a single place to decide which stage prompts receive dynamic
          variables beyond global/user payloads.
        - Keep stage-level prompt wiring explicit and easy to audit as stage
          policies evolve.

        Current behavior:
        - `DESIGN` and `FINISHED` receive `available_tools`.
        - All other stages receive an empty variable set so their prompt
          contracts remain unchanged.

        Why this conditional injection exists:
        - Tool invocation is stage-gated by policy. We expose tool metadata in
          stages that currently permit tool calls.
        - Other stages should not see tool availability hints, which
          prevents accidental tool-call generation outside allowed flow.

        Inputs:
        - `stage`: active problem stage resolved from InterviewState.

        Output:
        - `PromptVariables` with either:
          - one `available_tools` entry (for DESIGN/FINISHED), or
          - no entries (all other stages).
        """
        if stage in (ProblemStage.DESIGN, ProblemStage.FINISHED):
            return PromptVariables(
                values=(
                    PromptValue(
                        key="available_tools",
                        value=render_available_tools(allowed_tools_for_stage(stage)),
                    ),
                ),
            )
        return PromptVariables(values=tuple())

    def _unified_user_prompt_variables(
        self,
        *,
        state: InterviewState,
        stage: ProblemStage,
        candidate_message: str,
        chat_history: tuple[ChatTurn, ...],
    ) -> PromptVariables:
        """
        Build user payload variables shared across all stage-group prompts.
        """
        problem_history = self._build_problem_history(state)
        recent_chat_history = self._build_chat_history(chat_history)
        return PromptVariables(
            values=(
                PromptValue(key="stage", value=stage.value),
                PromptValue(key="candidate_message", value=candidate_message),
                PromptValue(key="chat_history", value=recent_chat_history),
                PromptValue(key="problem_history", value=problem_history),
            )
        )

    @staticmethod
    def _compose_rendered_prompt(
        *,
        global_render: RenderedPrompt,
        stage_render: RenderedPrompt,
        user_render: RenderedPrompt,
        output_contract: str,
    ) -> RenderedPrompt:
        """
        Compose the final rendered prompt from layered prompt artifacts.

        System prompt:
        - global behavior,
        - stage behavior,
        - strict output contract.

        User prompt:
        - current turn payload with message + histories.
        """
        system_sections = [
            LLMInterviewer._rendered_to_text(global_render),
            # GLOBAL_FINISH_INTERVIEW_TOOL_INSTRUCTION,
            LLMInterviewer._rendered_to_text(stage_render),
            output_contract.strip(),
        ]
        system_text = "\n\n".join(section for section in system_sections if section)
        user_text = LLMInterviewer._rendered_to_text(user_render)
        return RenderedPrompt(system=system_text, user=user_text)

    @staticmethod
    def _rendered_to_text(rendered: RenderedPrompt) -> str:
        """
        Normalize rendered prompt into one text block.

        LangSmith templates may place content in either system or user blocks.
        We preserve both in deterministic order to avoid silent instruction loss.
        """
        chunks: list[str] = []
        if rendered.system.strip():
            chunks.append(rendered.system.strip())
        if rendered.user.strip():
            chunks.append(rendered.user.strip())
        return "\n\n".join(chunks)

    @staticmethod
    def _structured_generator(generator: TextGenerator) -> StructuredTextGenerator:
        """
        Return generator as `StructuredTextGenerator` or fail explicitly.

        AgentV2 opening flow depends on strict schema output. If a generator
        implementation does not support structured output, we fail fast and
        trigger deterministic fallback at the caller.
        """
        generate_structured = getattr(generator, "generate_structured", None)
        if callable(generate_structured):
            return generator  # type: ignore[return-value]
        raise RuntimeError("Configured generator does not support structured output")

    @staticmethod
    def _structured_streaming_generator(
        generator: TextGenerator,
    ) -> StructuredStreamingTextGenerator | None:
        """
        Return streaming structured generator when available.

        Streaming is optional at the interface level for compatibility with
        non-streaming providers; callers can fall back to `generate_structured`.
        """
        generate_structured_stream = getattr(generator, "generate_structured_stream", None)
        if callable(generate_structured_stream):
            return generator  # type: ignore[return-value]
        return None

    async def _build_structured_output_stream(
        self,
        *,
        stage: ProblemStage,
        rendered: RenderedPrompt,
        expected_criteria: tuple[str, ...],
    ) -> AsyncIterator[AgentResponseDelta | StructuredAgentOutput]:
        """
        Run structured generation as a stream and emit final contract output.

        Emits:
        - `AgentResponseDelta` for each incremental LLM text delta (when
          streaming is supported by the provider).
        - one `StructuredAgentOutput` at completion.
        """
        structured_generator = self._structured_generator(self.generator)
        streaming_generator = self._structured_streaming_generator(self.generator)

        parsed: LLMInterviewerStructuredOutputModel
        if streaming_generator is not None:
            speech_gate = _StreamingSpeechGate(
                threshold=self.min_should_speak_confidence,
            )
            parsed = None
            streamed_speech_emitted = False
            async for event in streaming_generator.generate_structured_stream(
                system_prompt=rendered.system,
                user_prompt=rendered.user,
                response_model=LLMInterviewerStructuredOutputModel,
            ):
                if isinstance(event, StructuredStreamDelta):
                    if event.text:
                        speak_delta = speech_gate.feed(event.text)
                        if speak_delta:
                            streamed_speech_emitted = True
                            yield AgentResponseDelta(text=speak_delta)
                    continue
                if isinstance(event, StructuredStreamFinal):
                    should_speak, buffered_speak = speech_gate.finalize(
                        final_confidence=event.parsed.should_speak_confidence,
                    )
                    if should_speak and buffered_speak:
                        streamed_speech_emitted = True
                        yield AgentResponseDelta(text=buffered_speak)
                    elif (
                        should_speak
                        and not streamed_speech_emitted
                        and event.parsed.speak_script.strip()
                    ):
                        # Safety net: if raw delta extraction missed speak_script,
                        # still inject final script through the same delta channel
                        # so agent layer can route it via TTS path consistently.
                        streamed_speech_emitted = True
                        yield AgentResponseDelta(text=event.parsed.speak_script)
                    parsed = event.parsed
            if parsed is None:
                raise LLMStructuredOutputError(
                    "Structured streaming completed without final parsed output"
                )
        else:
            parsed = await structured_generator.generate_structured(
                system_prompt=rendered.system,
                user_prompt=rendered.user,
                response_model=LLMInterviewerStructuredOutputModel,
            )
        output = self._to_contract_output(
            parsed=parsed,
            expected_criteria=expected_criteria,
            allowed_tools=allowed_tools_for_stage(stage),
        )
        yield output

    async def _build_structured_output(
        self,
        *,
        stage: ProblemStage,
        rendered: RenderedPrompt,
        expected_criteria: tuple[str, ...],
    ) -> StructuredAgentOutput:
        """
        Backward-compatible non-stream helper that returns only final output.
        """
        final: StructuredAgentOutput | None = None
        async for event in self._build_structured_output_stream(
            stage=stage,
            rendered=rendered,
            expected_criteria=expected_criteria,
        ):
            if isinstance(event, StructuredAgentOutput):
                final = event
        if final is None:
            raise LLMStructuredOutputError("Structured output stream completed without final output")
        return final

    @staticmethod
    def _build_chat_history(chat_history: tuple[ChatTurn, ...]) -> str:
        """
        Build compact latest-N chat transcript text for prompt continuity.

        This history is complementary to problem logs:
        - chat_history: literal dialogue continuity.
        - problem_history: reasoning/action continuity.

        The tuple is already bounded upstream by orchestrator-level
        `chat_history_limit`, so this method only formats the provided turns.
        """
        if not chat_history:
            return "No recent chat turns."
        lines: list[str] = []
        for turn in chat_history:
            timestamp = turn.timestamp_utc.astimezone(timezone.utc).isoformat().replace("+00:00", "Z")
            lines.append(f"- ts={timestamp} speaker={turn.speaker.value} text={turn.text}")
        return "\n".join(lines)

    @staticmethod
    def _prepend_problem_context(
        *,
        rendered: RenderedPrompt,
        problem_context: str,
    ) -> RenderedPrompt:
        """
        Manually prepend problem context to rendered prompt text.

        This keeps problem details out of LangSmith template variables so future
        history caching can control whether/when this context is repeated,
        instead of embedding it as a first-class template field on every turn.
        """
        context = problem_context.strip()
        if not context:
            return rendered
        prefix = (
            "BEGIN_ACTIVE_PROBLEM_CONTEXT\n"
            f"{context}\n"
            "END_ACTIVE_PROBLEM_CONTEXT\n\n"
        )
        return RenderedPrompt(system=rendered.system, user=f"{prefix}{rendered.user}")

    @staticmethod
    def _build_problem_context(active_problem: ActiveProblemDetails | None) -> str:
        """
        Build a compact, deterministic text block for the currently active problem.

        This context is passed into prompt variables so the LLM sees concrete
        problem details (statement/spec/constraints/samples) rather than
        unrelated internal identifiers.
        """
        if active_problem is None:
            return "No active problem metadata available."
        lines: list[str] = [
            f"title: {active_problem.title or '(missing)'}",
            f"difficulty: {active_problem.difficulty or '(missing)'}",
            f"description: {active_problem.description or '(missing)'}",
            f"input_spec: {active_problem.input_spec or '(missing)'}",
            f"output_spec: {active_problem.output_spec or '(missing)'}",
            f"constraints: {active_problem.constraints or '(missing)'}",
        ]
        if active_problem.samples:
            for index, sample in enumerate(active_problem.samples, start=1):
                lines.append(f"sample_{index}_input: {sample.input}")
                lines.append(f"sample_{index}_output: {sample.output}")
        else:
            lines.append("samples: (none)")
        return "\n".join(lines)

    @staticmethod
    def _build_problem_history(state: InterviewState, limit: int = 8) -> str:
        """
        Build recent active-problem log history for prompt context.

        We intentionally include previous reasoning/action entries because they
        are the interview memory that helps the model maintain continuity.
        """
        active_log = state.logs.get(state.active_problem_id)
        if active_log is None or not active_log.problem_logs:
            return "No prior logs for active problem."
        recent_entries = active_log.problem_logs[-limit:]
        lines: list[str] = []
        lines.append(f"last_active_stage: {active_log.last_active_stage.value}")
        lines.append("recent_logs:")
        for entry in recent_entries:
            timestamp = entry.timestamp_utc.astimezone(timezone.utc).isoformat().replace("+00:00", "Z")
            lines.append(
                f"- ts={timestamp} action={entry.action.value} reasoning={entry.reasoning}"
            )
        return "\n".join(lines)

    @staticmethod
    def _to_contract_output(
        *,
        parsed: LLMInterviewerStructuredOutputModel,
        expected_criteria: tuple[str, ...],
        allowed_tools: tuple[str, ...],
    ) -> StructuredAgentOutput:
        """
        Convert pydantic parsed output into domain contract and validate keys.

        Design rule:
        - Criteria evaluation is sparse per turn. The model should include only
          criteria it can reasonably evaluate from the current turn context.
        - Returned criterion names must still belong to the configured rubric.
        - Duplicate criterion entries are rejected to keep deterministic state updates.
        """
        unexpected_criteria = [
            item.criterion
            for item in parsed.criteria_evaluation
            if item.criterion not in expected_criteria
        ]
        if unexpected_criteria:
            raise ValueError(
                "criteria_evaluation contains unknown keys: "
                + ", ".join(unexpected_criteria)
            )

        criteria_output: dict[str, CriteriaEvaluation] = {}
        for item in parsed.criteria_evaluation:
            if item.criterion in criteria_output:
                raise ValueError(
                    "criteria_evaluation contains duplicate criterion: "
                    f"{item.criterion}"
                )
            criteria_output[item.criterion] = CriteriaEvaluation(
                evaluated=item.evaluated,
                score=item.score,
                reason=item.reason,
            )

        tool_calls: list[ToolCall] = []
        seen_tools: set[str] = set()
        for tool_call in parsed.tool_calls:
            if tool_call.name not in allowed_tools:
                raise ValueError(
                    "tool_calls contains disallowed tool for stage: "
                    f"{tool_call.name}"
                )
            if tool_call.name in seen_tools:
                raise ValueError(
                    "tool_calls contains duplicate tool: "
                    f"{tool_call.name}"
                )
            seen_tools.add(tool_call.name)
            normalized_arguments = normalize_tool_arguments(
                tool_name=tool_call.name,
                arguments=tool_call.arguments_as_object(),
            )
            tool_calls.append(
                ToolCall(
                    name=tool_call.name,
                    arguments=normalized_arguments,
                )
            )

        return StructuredAgentOutput(
            reasoning=parsed.reasoning,
            action=parsed.action,
            criteria_evaluation=criteria_output,
            should_speak_confidence=parsed.should_speak_confidence,
            speak_script=parsed.speak_script,
            next_stage_proposal=parsed.next_stage_proposal,
            tool_calls=tuple(tool_calls),
        )

    @staticmethod
    def _current_stage(state: InterviewState) -> ProblemStage:
        """
        Resolve current active problem stage from interview state.
        """
        active_log: ProblemLogGroup | None = state.logs.get(state.active_problem_id)
        if active_log is None:
            return ProblemStage.NOT_YET_STARTED
        return active_log.last_active_stage

    @staticmethod
    def _structured_log_summary(structured: StructuredAgentOutput) -> str:
        """
        Build log summary directly from the successful structured LLM output.
        """
        confidence = f"{structured.should_speak_confidence:.2f}"
        return (
            f"reasoning={structured.reasoning}; "
            f"llm_action={structured.action.value}; "
            f"next_stage={structured.next_stage_proposal.value}; "
            f"confidence={confidence}"
        )

    @staticmethod
    def _structured_stage_update(
        *,
        state: InterviewState,
        structured: StructuredAgentOutput,
        active_problem: ActiveProblemDetails | None,
    ) -> StageUpdate:
        """
        Build StageUpdate from successful structured output.

        Success path must reflect model output, not deterministic fallback.
        """
        problem_stage = structured.next_stage_proposal
        active_problem_id = (
            active_problem.problem_id
            if active_problem is not None
            else state.active_problem_id
        )
        return StageUpdate(
            problem_stage=problem_stage,
            active_problem_id=active_problem_id,
        )

    def _should_speak(self, confidence: float) -> bool:
        """
        Decide whether this response should be spoken.

        The threshold is configuration-driven so teams can tune behavior
        without changing model prompts or output schema.
        """
        return confidence >= self.min_should_speak_confidence


def _generator_provider(generator: TextGenerator) -> str:
    provider = getattr(generator, "provider", None)
    if isinstance(provider, str) and provider.strip():
        return provider.strip()
    return type(generator).__name__


def _generator_model(generator: TextGenerator) -> str:
    model = getattr(generator, "model", None)
    if isinstance(model, str) and model.strip():
        return model.strip()
    return "unknown"
