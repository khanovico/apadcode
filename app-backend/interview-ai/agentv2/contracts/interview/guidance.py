from __future__ import annotations

"""
Domain guidance catalog for stage/action semantics in AgentV2.

This module is intentionally transport- and LLM-agnostic. It defines
authoritative meaning for:
- Each `ProblemStage`.
- Each `ActionType`.
- Which actions are allowed by stage.

Any layer (policy, interviewer, analytics, prompt builder, UI hints) can
reuse these constants without coupling to a specific LLM implementation.
"""

from agentv2.contracts.enums import ActionType, ProblemStage
from agentv2.tools.allow_candidate_start_coding import TOOL_NAME as ALLOW_CANDIDATE_START_CODING_TOOL
from agentv2.tools.finish_interview import TOOL_NAME as FINISH_INTERVIEW_TOOL


STAGE_DESCRIPTIONS: dict[ProblemStage, str] = {
    ProblemStage.NOT_YET_STARTED: (
        "Candidate has not started problem solving yet. Focus on introducing "
        "the problem and confirming understanding."
    ),
    ProblemStage.PROBLEM_EXPLANATION: (
        "Agent is explaining problem statement, expectations, and boundaries."
    ),
    ProblemStage.CLARIFICATION: (
        "Candidate is asking clarifying questions about requirements or constraints."
    ),
    ProblemStage.DESIGN: (
        "Candidate is discussing solution strategy and tradeoffs before coding."
    ),
    ProblemStage.CODING: (
        "Candidate is implementing the solution; agent should guide without over-solving."
    ),
    ProblemStage.DEBUGGING: (
        "Candidate is troubleshooting failures, incorrect outputs, or runtime issues."
    ),
    ProblemStage.OPTIMIZATION: (
        "Candidate is improving complexity, readability, robustness, or edge-case handling."
    ),
    ProblemStage.FINISHED: (
        "Candidate completed main implementation and is validating or summarizing."
    ),
}


ACTION_DESCRIPTIONS: dict[ActionType, str] = {
    ActionType.PROBLEM_EXPLANATION: "Explain the problem statement and core expectations.",
    ActionType.CLARIFICATION: "Answer clarifying question on requirements/constraints.",
    ActionType.ASK_CLARIFYING_QUESTION: "Ask targeted requirement question to reduce ambiguity.",
    ActionType.ASK_FOR_APPROACH_SUMMARY: "Ask candidate to summarize algorithmic approach.",
    ActionType.ASK_COMPLEXITY: "Ask for time/space complexity analysis.",
    ActionType.ASK_EDGE_CASES: "Prompt candidate to reason about edge cases.",
    ActionType.PROMPT_TEST_CASES: "Ask candidate to propose validating test cases.",
    ActionType.REQUEST_CODE_START: "Prompt candidate to begin implementation.",
    ActionType.REQUEST_CODE_EXPLANATION: "Ask candidate to explain logic of code he has written.",
    ActionType.POINT_OUT_ISSUE_HIGH_LEVEL: "Highlight an issue at high level without full solution.",
    ActionType.NUDGE_LEVEL_1: "Light hint toward the next step.",
    ActionType.NUDGE_LEVEL_2: "Stronger hint when candidate remains stuck.",
    ActionType.ASK_OPTIMIZATION: "Prompt optimization discussion/refinement.",
    ActionType.INTRODUCE_FOLLOWUP_PROBLEM: "Introduce a follow-up challenge.",
    ActionType.SWITCH_ACTIVE_PROBLEM: "Switch to another active problem context.",
    ActionType.MOVE_TO_WRAP_UP: "Transition toward final summary/wrap-up.",
    ActionType.END_INTERVIEW: "Conclude interview session.",
    ActionType.HELP_LEVEL_1: "Minimal guidance hint.",
    ActionType.HELP_LEVEL_2: "Moderate guidance hint.",
    ActionType.HELP_LEVEL_3: "Direct, high-support guidance.",
    ActionType.IN_DEPTH: "Request or provide deeper technical discussion.",
}


STAGE_ALLOWED_ACTIONS: dict[ProblemStage, tuple[ActionType, ...]] = {
    ProblemStage.NOT_YET_STARTED: (
        ActionType.PROBLEM_EXPLANATION,
    ),
    ProblemStage.PROBLEM_EXPLANATION: (
        ActionType.PROBLEM_EXPLANATION,
        ActionType.CLARIFICATION
    ),
    ProblemStage.CLARIFICATION: (
        ActionType.CLARIFICATION,
    ),
    ProblemStage.DESIGN: (
        ActionType.ASK_FOR_APPROACH_SUMMARY,
        ActionType.ASK_CLARIFYING_QUESTION,
        ActionType.ASK_COMPLEXITY,
        ActionType.ASK_EDGE_CASES,
        ActionType.REQUEST_CODE_START,
    ),
    ProblemStage.CODING: (
        ActionType.REQUEST_CODE_EXPLANATION,
        ActionType.POINT_OUT_ISSUE_HIGH_LEVEL,
        ActionType.NUDGE_LEVEL_1,
        ActionType.NUDGE_LEVEL_2,
        ActionType.HELP_LEVEL_1,
        ActionType.HELP_LEVEL_2,
        ActionType.HELP_LEVEL_3,
        ActionType.PROMPT_TEST_CASES,
    ),
    ProblemStage.DEBUGGING: (
        ActionType.POINT_OUT_ISSUE_HIGH_LEVEL,
        ActionType.NUDGE_LEVEL_1,
        ActionType.NUDGE_LEVEL_2,
        ActionType.HELP_LEVEL_1,
        ActionType.HELP_LEVEL_2,
        ActionType.HELP_LEVEL_3,
        ActionType.ASK_EDGE_CASES,
        ActionType.PROMPT_TEST_CASES,
    ),
    ProblemStage.OPTIMIZATION: (
        ActionType.ASK_OPTIMIZATION,
        ActionType.IN_DEPTH,
        ActionType.ASK_COMPLEXITY,
        ActionType.ASK_EDGE_CASES,
    ),
    ProblemStage.FINISHED: (
        ActionType.PROMPT_TEST_CASES,
        ActionType.MOVE_TO_WRAP_UP,
        ActionType.END_INTERVIEW,
    ),
}

STAGE_ALLOWED_TOOLS: dict[ProblemStage, tuple[str, ...]] = {
    ProblemStage.NOT_YET_STARTED: tuple(),
    ProblemStage.PROBLEM_EXPLANATION: tuple(),
    ProblemStage.CLARIFICATION: tuple(),
    ProblemStage.DESIGN: (ALLOW_CANDIDATE_START_CODING_TOOL,),
    ProblemStage.CODING: tuple(),
    ProblemStage.DEBUGGING: tuple(),
    ProblemStage.OPTIMIZATION: tuple(),
    ProblemStage.FINISHED: (FINISH_INTERVIEW_TOOL,),
}

GLOBAL_ALLOWED_TOOLS: tuple[str, ...] = (
    FINISH_INTERVIEW_TOOL,
)


STAGE_TRANSITION_POLICIES: dict[ProblemStage, str] = {
    ProblemStage.NOT_YET_STARTED: (
        "One-time bootstrap stage. Explain the problem, then move to "
        "CLARIFICATION."
    ),
    ProblemStage.PROBLEM_EXPLANATION: (
        "Stay for additional explanation when needed, or move to "
        "CLARIFICATION when candidate starts asking requirement questions."
    ),
    ProblemStage.CLARIFICATION: (
        "Remain while the candidate is asking problem-related questions."
        "Transition to DESIGN once the candidate signals readiness or begins describing an approach."
    ),
    ProblemStage.DESIGN: (
        "Stay only if the core approach is unclear or fundamentally flawed.",
        "Move to CODING once the candidate presents a coherent and directionally sound plan."
    ),
    ProblemStage.CODING: (
        "Stay during active implementation. Move to DEBUGGING for correctness "
        "issues, or move to OPTIMIZATION after baseline correctness."
    ),
    ProblemStage.DEBUGGING: (
        "Stay while isolating/fixing failures. Move back to CODING for "
        "implementation updates, or to OPTIMIZATION when root cause indicates "
        "structural/performance refinement."
        "Or move to FINISHED when:"
        "- The solution is correct, reasonably efficient, and no critical issues remain, OR"
        "- Meaningful signal has plateaued and further probing is unlikely to change evaluation."
    ),
    ProblemStage.OPTIMIZATION: (
        "Stay while meaningful improvements remain. Move to CODING when "
        "candidate needs to implement agreed optimization changes,"
        "Or move to FINISHED when:"
        "- The solution is correct, reasonably efficient, and no critical issues remain, OR"
        "- Meaningful signal has plateaued and further probing is unlikely to change evaluation."
    ),
    ProblemStage.FINISHED: (
        "Stay for final validation and wrap-up checks. Propose interview end "
        "when no meaningful technical follow-up remains."
    ),
}


def allowed_actions_for_stage(stage: ProblemStage) -> tuple[ActionType, ...]:
    """
    Return stage-allowed actions from the typed guidance table.

    Consistency is owned at definition level (`STAGE_ALLOWED_ACTIONS` type and
    enum-based constants), not via runtime coercion or guard branches.
    """
    return STAGE_ALLOWED_ACTIONS[stage]


def allowed_tools_for_stage(stage: ProblemStage) -> tuple[str, ...]:
    """
    Return stage-allowed tools from the typed guidance table.

    Design:
    - `STAGE_ALLOWED_TOOLS` contains stage-specific tools.
    - `GLOBAL_ALLOWED_TOOLS` are always permitted regardless of stage.
    - Return value is deduplicated while preserving deterministic order.
    """
    stage_tools = STAGE_ALLOWED_TOOLS[stage]
    merged: list[str] = []
    for tool_name in (*stage_tools, *GLOBAL_ALLOWED_TOOLS):
        if tool_name not in merged:
            merged.append(tool_name)
    return tuple(merged)
