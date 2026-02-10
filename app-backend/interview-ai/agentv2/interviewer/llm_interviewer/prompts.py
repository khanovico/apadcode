"""
Prompt definitions for the LLM interviewer.

Each prompt definition is a structured contract that includes:
- A LangSmith prompt name.
- The required variables and their descriptions.

Keeping these definitions centralized ensures prompt IDs and variable
contracts stay consistent across the agent logic.
"""

from core.llm.prompts import PromptSpec, PromptVariable


# Opening prompt used once when the session starts.
# Purpose:
# - Turn deterministic opening text into a natural spoken opening.
# - Keep generation anchored to current stage/problem context.
# - Require JSON-only output that can be validated against contracts.
OPENING_PROMPT = PromptSpec(
    name="agentv2-opening",
    variables=(
        PromptVariable(
            key="fallback",
            description=(
                "Deterministic opening line to use when model cannot produce "
                "a valid structured response."
            ),
        ),
        PromptVariable(
            key="stage",
            description=(
                "Current active problem stage, used to align opening tone and "
                "the next_stage_proposal."
            ),
        ),
        PromptVariable(
            key="active_problem_id",
            description=(
                "Problem ID currently active in the interview session."
            ),
        ),
        PromptVariable(
            key="output_contract",
            description=(
                "Strict JSON schema and enum constraints for structured "
                "agent output; must be followed exactly."
            ),
        ),
    ),
)

# Action prompt used for every candidate turn after session start.
# Purpose:
# - Convert approved action + latest candidate message into structured output.
# - Keep action selection consistent with policy-approved action.
# - Produce JSON payload using the same strict output contract.
ACTION_PROMPT = PromptSpec(
    name="agentv2-action",
    variables=(
        PromptVariable(
            key="fallback",
            description=(
                "Deterministic response line to use if model cannot produce "
                "a valid structured response."
            ),
        ),
        PromptVariable(
            key="stage",
            description="Current active problem stage.",
        ),
        PromptVariable(
            key="active_problem_id",
            description="Current active problem id in this session.",
        ),
        PromptVariable(
            key="approved_action",
            description=(
                "Policy-approved action for this turn. Model must return the "
                "same action value unless explicit escalation is necessary."
            ),
        ),
        PromptVariable(
            key="candidate_message",
            description="Latest candidate utterance text.",
        ),
        PromptVariable(
            key="output_contract",
            description="Strict JSON output contract and stage/action guidance.",
        ),
    ),
)

# Output-contract prompt used to generate the strict structured-output
# instruction text that is injected into OPENING_PROMPT and ACTION_PROMPT.
# Purpose:
# - Keep output-format wording versioned in LangSmith.
# - Preserve runtime substitution of typed stage/action/criteria data.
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
        PromptVariable(
            key="current_stage",
            description="Current active problem stage enum value.",
        ),
        PromptVariable(
            key="current_stage_description",
            description="Human-readable meaning of current stage.",
        ),
        PromptVariable(
            key="allowed_actions_for_stage",
            description=(
                "Bullet-list text of action enum values allowed for current "
                "stage with short descriptions."
            ),
        ),
        PromptVariable(
            key="stage_catalog",
            description=(
                "Bullet-list text of all stage enum values with descriptions "
                "for next_stage_proposal guidance."
            ),
        ),
    ),
)
