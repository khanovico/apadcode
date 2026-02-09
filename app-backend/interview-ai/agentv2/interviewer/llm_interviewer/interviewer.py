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
from core.llm import TextGenerator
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

    async def opening_response(
        self,
        *,
        state: InterviewState,
        stage: ProblemStage,
        problem: ActiveProblemDetails | None,
        default_opening_line: str,
    ) -> AgentResponse:
        base = await super().opening_response(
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
        except Exception:
            logger.exception("LLM opening response generation failed")
            return AgentResponse(
                speak=base.speak,
                log_summary=f"{base.log_summary}; llm=fallback",
                stage_update=base.stage_update,
                system_hints=base.system_hints,
            )
