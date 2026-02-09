"""
Prompt definitions for the LLM interviewer.

Each prompt definition is a structured contract that includes:
- A LangSmith prompt name.
- The required variables and their descriptions.

Keeping these definitions centralized ensures prompt IDs and variable
contracts stay consistent across the agent logic.
"""

from core.llm.prompts import PromptSpec, PromptVariable


# Used once when the agent session starts (on_enter flow).
# This prompt converts the deterministic opening fallback into a natural
# opening utterance that matches the current active problem stage.
OPENING_PROMPT = PromptSpec(
    name="agentv2-opening",
    variables=(
        PromptVariable(
            key="fallback",
            description="Deterministic opening line used as an anchor.",
        ),
        PromptVariable(
            key="stage",
            description="Current problem stage for the active problem.",
        ),
        PromptVariable(
            key="active_problem_id",
            description="Problem ID currently active in the interview.",
        ),
    ),
)
