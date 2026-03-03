from __future__ import annotations

"""
LLM output contract renderer for AgentV2 interviewer prompts.

This module converts domain-level guidance (stages/actions) into a prompt-ready
instruction block via LangSmith prompt rendering. It is LLM-specific glue,
while domain semantics remain in
`agentv2.contracts.interview.guidance`.
"""

from agentv2.contracts.enums import ProblemStage
from agentv2.contracts.interview.guidance import (
    ACTION_DESCRIPTIONS,
    STAGE_DESCRIPTIONS,
    STAGE_TRANSITION_POLICIES,
    allowed_actions_for_stage,
)
from core.env_parser import EnvParser
from core.llm.prompts import PromptProvider, PromptValue, PromptVariables, render_prompt
from agentv2.interviewer.llm_interviewer.prompts import (
    OUTPUT_CONTRACT_NO_EVAL_PROMPT,
    OUTPUT_CONTRACT_PROMPT,
)

STAGE_CATALOG_LINES = "\n".join(
    f"- {value.value}: {description}"
    for value, description in STAGE_DESCRIPTIONS.items()
)

STAGE_TRANSITION_CATALOG_LINES = "\n".join(
    f"- {value.value}: {description}"
    for value, description in STAGE_TRANSITION_POLICIES.items()
)

ENABLE_ENGINE_2 = EnvParser.bool("ENABLE_ENGINE_2", False)


async def render_structured_output_contract(
    *,
    provider: PromptProvider,
    scoring_criteria: tuple[str, ...],
    stage: ProblemStage,
) -> str:
    """
    Render strict JSON output contract text for interviewer prompts.

    Why this is rendered from LangSmith:
    - Output-contract wording is versioned outside code.
    - Runtime-typed stage/action/criteria values are still injected by code.

    Return value is a single text block that can be injected into the
    `output_contract` variable of higher-level prompts.
    """
    criteria = ", ".join(scoring_criteria) if scoring_criteria else "(none)"
    allowed_actions = allowed_actions_for_stage(stage)
    allowed_action_lines = "\n".join(
        f"- {action.value}: {ACTION_DESCRIPTIONS.get(action, 'No description.')}"
        for action in allowed_actions
    )
    shared_values = (
        PromptValue(key="current_stage", value=stage.value),
        PromptValue(
            key="current_stage_description",
            value=STAGE_DESCRIPTIONS[stage],
        ),
        PromptValue(
            key="current_stage_transition_policy",
            value=STAGE_TRANSITION_POLICIES[stage],
        ),
        PromptValue(key="allowed_actions_for_stage", value=allowed_action_lines),
        # PromptValue(
        #     key="stage_transition_catalog",
        #     value=STAGE_TRANSITION_CATALOG_LINES,
        # ),
        PromptValue(key="stage_catalog", value=STAGE_CATALOG_LINES),
    )
    if ENABLE_ENGINE_2:
        spec = OUTPUT_CONTRACT_NO_EVAL_PROMPT
        values = shared_values
    else:
        spec = OUTPUT_CONTRACT_PROMPT
        values = (
            PromptValue(key="scoring_criteria_keys", value=criteria),
            *shared_values,
        )

    rendered = await render_prompt(
        spec=spec,
        variables=PromptVariables(
            values=values
        ),
        provider=provider,
    )

    # Keep compatibility with providers that split instructions into system/user.
    return "\n\n".join(part for part in (rendered.system, rendered.user) if part.strip())
