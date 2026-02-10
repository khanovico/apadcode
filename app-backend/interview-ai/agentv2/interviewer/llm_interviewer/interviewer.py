from __future__ import annotations

from dataclasses import dataclass
import logging

from agentv2.contracts import (
    ActiveProblemDetails,
    AgentResponse,
    InterviewState,
    ProblemStage,
)
from agentv2.interviewer.template import TemplateInterviewer
from core.llm import LLMEmptyContentError, TextGenerator
from core.llm.prompts import (
    PromptProvider,
    PromptValue,
    PromptVariables,
    render_prompt,
)
from agentv2.interviewer.llm_interviewer.prompts import OPENING_PROMPT

logger = logging.getLogger(__name__)

@dataclass(frozen=True, slots=True)
class LLMInterviewer(TemplateInterviewer):
    """
    Interviewer that uses LLM wording only for the opening turn.

    This class inherits deterministic turn-by-turn behavior from
    TemplateInterviewer. Only `opening_response` is overridden to allow
    an LLM-polished introduction. Normal interview turns stay deterministic.

    Why this exists:
    - Keeps day-to-day interaction stable and predictable during early rollout.
    - Uses LLM only where tone matters most (first impression/opening).
    - Preserves a strict fallback path to deterministic opening text.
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

    async def opening_response(
        self,
        *,
        state: InterviewState,
        stage: ProblemStage,
        problem: ActiveProblemDetails | None,
        default_opening_line: str,
    ) -> AgentResponse:
        # NOTE:
        # This class uses `@dataclass(slots=True)`. In some runtime paths,
        # zero-arg `super()` can fail with:
        # "TypeError: super(type, obj): obj must be an instance or subtype of type".
        # Use explicit two-arg super for deterministic behavior.
        base = await super(LLMInterviewer, self).opening_response(
            state=state,
            stage=stage,
            problem=problem,
            default_opening_line=default_opening_line,
        )
        try:
            rendered = await render_prompt(
                spec=OPENING_PROMPT,
                variables=PromptVariables(
                    values=(
                        PromptValue(
                            key="fallback",
                            value=base.speak,
                        ),
                        PromptValue(
                            key="stage",
                            value=stage.value,
                        ),
                        PromptValue(
                            key="active_problem_id",
                            value=state.active_problem_id,
                        ),
                    )
                ),
                provider=self.prompt_provider,
            )
            text = await self.generator.generate(
                system_prompt=rendered.system,
                user_prompt=rendered.user,
            )
            return AgentResponse(
                speak=text,
                log_summary=f"{base.log_summary}; llm=ok",
                stage_update=base.stage_update,
                system_hints=base.system_hints,
            )
        except LLMEmptyContentError:
            logger.warning("LLM opening returned empty content; using deterministic fallback")
            return AgentResponse(
                speak=base.speak,
                log_summary=f"{base.log_summary}; llm=empty_fallback",
                stage_update=base.stage_update,
                system_hints=base.system_hints,
            )
        except Exception:
            logger.exception("LLM opening response generation failed")
            return AgentResponse(
                speak=base.speak,
                log_summary=f"{base.log_summary}; llm=fallback",
                stage_update=base.stage_update,
                system_hints=base.system_hints,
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
