"""
Prompt definitions for the LLM interviewer.

This module defines the prompt contract used by the state-driven prompt
composition pipeline:
- global prompt (always-on behavior/identity),
- stage-group prompt (behavior by current stage family),
- output contract prompt (strict JSON schema instruction),
- unified user prompt template (turn payload).
"""

from core.llm.prompts import PromptSpec, PromptVariable

STAGE_PROMPT_VARIABLES = (
    PromptVariable(
        key="available_tools",
        description=(
            "Bullet-list of tools available in this stage, with descriptions "
            "and argument contracts. Use '(none)' when unavailable."
        ),
    ),
)

GLOBAL_PROMPT = PromptSpec(
    name="agentv2-global",
    variables=tuple(),
)

GLOBAL_NO_EVAL_PROMPT = PromptSpec(
    name="agentv2-global-no-eval",
    variables=tuple(),
)

STAGE_NOT_YET_STARTED_PROMPT = PromptSpec(
    name="agentv2-stage-not-yet-started",
    variables=tuple(),
)

STAGE_PROBLEM_CLARIFICATION_PROMPT = PromptSpec(
    name="agentv2-stage-problem-clarification",
    variables=tuple(),
)

STAGE_DESIGN_PROMPT = PromptSpec(
    name="agentv2-stage-design",
    variables=STAGE_PROMPT_VARIABLES,
)

STAGE_EXECUTION_LOOP_PROMPT = PromptSpec(
    name="agentv2-stage-execution-loop",
    variables=tuple(),
)

STAGE_FINISHED_PROMPT = PromptSpec(
    name="agentv2-stage-finished",
    variables=STAGE_PROMPT_VARIABLES,
)

UNIFIED_USER_PROMPT = PromptSpec(
    name="agentv2-user-template",
    variables=(
        PromptVariable(
            key="stage",
            description="Current active problem stage.",
        ),
        PromptVariable(
            key="candidate_message",
            description="Latest candidate utterance text.",
        ),
        PromptVariable(
            key="chat_history",
            description=(
                "Recent literal chat turns between candidate and agent "
                "(latest N turns) for conversational continuity."
            ),
        ),
        PromptVariable(
            key="problem_history",
            description=(
                "Recent reasoning/action history for the currently active "
                "problem from InterviewState logs."
            ),
        ),
    ),
)

OUTPUT_CONTRACT_SHARED_VARIABLES = (
    PromptVariable(
        key="current_stage",
        description="Current active problem stage enum value.",
    ),
    PromptVariable(
        key="current_stage_description",
        description="Human-readable meaning of current stage.",
    ),
    PromptVariable(
        key="current_stage_transition_policy",
        description=(
            "Policy text describing how next_stage_proposal should be "
            "chosen from the current stage."
        ),
    ),
    PromptVariable(
        key="allowed_actions_for_stage",
        description=(
            "Bullet-list text of action enum values allowed for current "
            "stage with short descriptions."
        ),
    ),
    # PromptVariable(
    #     key="stage_transition_catalog",
    #     description=(
    #         "Bullet-list text of transition policies for all stages."
    #     ),
    # ),
    PromptVariable(
        key="stage_catalog",
        description=(
            "Bullet-list text of all stage enum values with descriptions "
            "for next_stage_proposal guidance."
        ),
    ),
)

OUTPUT_CONTRACT_PROMPT = PromptSpec(
    name="agentv2-output-contract",
    variables=(
        PromptVariable(
            key="scoring_criteria_keys",
            description=(
                "Comma-separated expected keys for criteria_evaluation. "
                "Use '(none)' when no criteria are configured."
            ),
        ),
        *OUTPUT_CONTRACT_SHARED_VARIABLES,
    ),
)

OUTPUT_CONTRACT_NO_EVAL_PROMPT = PromptSpec(
    name="agentv2-output-contract-no-eval",
    variables=OUTPUT_CONTRACT_SHARED_VARIABLES,
)
