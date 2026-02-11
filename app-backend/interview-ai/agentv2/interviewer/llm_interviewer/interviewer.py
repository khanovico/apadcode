from __future__ import annotations

from dataclasses import dataclass
import logging
from datetime import timezone

from agentv2.contracts import (
    ActiveProblemDetails,
    ApprovedAction,
    AgentResponse,
    CandidateMessage,
    ChatTurn,
    ProblemLogGroup,
    InterviewState,
    ProblemStage,
    StageUpdate,
    StructuredAgentOutput,
    CriteriaEvaluation,
)
from agentv2.interviewer.template import TemplateInterviewer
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

logger = logging.getLogger(__name__)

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
        return await self._generate_state_driven_response(
            state=state,
            stage=stage,
            fallback=base,
            chat_history=chat_history or tuple(),
            candidate_message=candidate_message.text if candidate_message else None,
            approved_action=approved_action,
            active_problem=active_problem,
        )

    async def _generate_state_driven_response(
        self,
        *,
        state: InterviewState,
        stage: ProblemStage,
        fallback: AgentResponse,
        chat_history: tuple[ChatTurn, ...],
        candidate_message: str | None,
        approved_action: ApprovedAction | None,
        active_problem: ActiveProblemDetails | None,
    ) -> AgentResponse:
        """
        Unified response generation path driven by InterviewState.

        Internally this delegates stage-aware prompt composition to
        `_select_prompt_render`, which builds a layered prompt from:
        - global prompt,
        - stage-group prompt,
        - output contract,
        - unified user payload prompt.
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
            structured = await self._build_structured_output(
                rendered=rendered,
                expected_criteria=state.scoring_criterias,
            )
            return AgentResponse(
                speak=structured.speak_script,
                log_summary=self._structured_log_summary(structured),
                stage_update=self._structured_stage_update(
                    state=state,
                    structured=structured,
                    active_problem=active_problem,
                ),
                system_hints={"agent_output": structured.to_json()},
            )
        except LLMEmptyContentError:
            logger.warning("LLM response returned empty content; using deterministic fallback")
            return AgentResponse(
                speak=fallback.speak,
                log_summary=f"{fallback.log_summary}; llm=empty_fallback",
                stage_update=fallback.stage_update,
                system_hints=fallback.system_hints,
            )
        except LLMStructuredOutputError:
            logger.exception("LLM structured output failed; using deterministic fallback")
            return AgentResponse(
                speak=fallback.speak,
                log_summary=f"{fallback.log_summary}; llm=structured_fallback",
                stage_update=fallback.stage_update,
                system_hints=fallback.system_hints,
            )
        except Exception:
            logger.exception("LLM response generation failed")
            return AgentResponse(
                speak=fallback.speak,
                log_summary=f"{fallback.log_summary}; llm=fallback",
                stage_update=fallback.stage_update,
                system_hints=fallback.system_hints,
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
            spec=GLOBAL_PROMPT,
            variables=PromptVariables(values=tuple()),
            provider=self.prompt_provider,
        )
        stage_render = await render_prompt(
            spec=self._stage_prompt_spec(stage),
            variables=PromptVariables(values=tuple()),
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

    async def _build_structured_output(
        self,
        *,
        rendered: RenderedPrompt,
        expected_criteria: tuple[str, ...],
    ) -> StructuredAgentOutput:
        """
        Run structured generation + contract validation.
        """
        structured_generator = self._structured_generator(self.generator)
        streaming_generator = self._structured_streaming_generator(self.generator)

        parsed: LLMInterviewerStructuredOutputModel
        if streaming_generator is not None:
            parsed = await self._collect_structured_stream_output(
                streaming_generator=streaming_generator,
                rendered=rendered,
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
        )

        return output

    @staticmethod
    async def _collect_structured_stream_output(
        *,
        streaming_generator: StructuredStreamingTextGenerator,
        rendered: RenderedPrompt,
    ) -> LLMInterviewerStructuredOutputModel:
        """
        Consume a structured stream and return the final parsed payload.

        Delta events are intentionally ignored here for now; this step only
        switches current setup to the streaming client while preserving existing
        behavior in upper layers.
        """
        final: LLMInterviewerStructuredOutputModel | None = None
        async for event in streaming_generator.generate_structured_stream(
            system_prompt=rendered.system,
            user_prompt=rendered.user,
            response_model=LLMInterviewerStructuredOutputModel,
        ):
            if isinstance(event, StructuredStreamDelta):
                continue
            if isinstance(event, StructuredStreamFinal):
                final = event.parsed
        if final is None:
            raise LLMStructuredOutputError("Structured streaming completed without final parsed output")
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

        return StructuredAgentOutput(
            reasoning=parsed.reasoning,
            action=parsed.action,
            criteria_evaluation=criteria_output,
            should_speak_confidence=parsed.should_speak_confidence,
            speak_script=parsed.speak_script,
            next_stage_proposal=parsed.next_stage_proposal,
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
