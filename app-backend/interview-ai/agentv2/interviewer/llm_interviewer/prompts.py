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
# - Turn state + active problem context into a natural spoken opening.
# - Keep generation anchored to current stage and active problem context.
# - Require JSON-only output that can be validated against contracts.
OPENING_PROMPT = PromptSpec(
    name="agentv2-opening",
    variables=(
        PromptVariable(
            key="stage",
            description=(
                "Current active problem stage, used to align output action "
                "and next_stage_proposal."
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
# - Convert latest candidate message + active problem context into structured output.
# - Let model choose action using stage + history + output contract guidance.
# - Produce JSON payload using the same strict output contract.
ACTION_PROMPT = PromptSpec(
    name="agentv2-action",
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
