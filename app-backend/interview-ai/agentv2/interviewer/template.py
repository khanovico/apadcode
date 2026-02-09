from __future__ import annotations

from dataclasses import dataclass

from agentv2.contracts import (
    ActionType,
    ActiveProblemDetails,
    AgentResponse,
    ApprovedAction,
    CandidateMessage,
    InterviewState,
    ProblemStage,
)


@dataclass(frozen=True, slots=True)
class TemplateInterviewer:
    async def respond(
        self,
        message: CandidateMessage,
        state: InterviewState,
        approved_action: ApprovedAction,
    ) -> AgentResponse:
        _ = (message, state)
        speak = self._response_for_action(approved_action.approved_action)
        return AgentResponse(
            speak=speak,
            log_summary=f"action={approved_action.approved_action.value}",
        )

    async def opening_response(
        self,
        *,
        state: InterviewState,
        stage: ProblemStage,
        problem: ActiveProblemDetails | None,
        default_opening_line: str,
    ) -> AgentResponse:
        """
        Build the opening response for a session.

        Inputs:
        - *state*: current InterviewState (used for active problem id).
        - *stage*: active problem stage, derived by the orchestrator.
        - *problem*: parsed active problem details from room metadata.
        - *default_opening_line*: fallback line when no structured intro is needed.

        Behavior:
        - If the active problem has not started and metadata is available,
          produce a concise problem intro + clarification prompt.
        - Otherwise, return the provided default greeting.
        """
        _ = state
        if stage != ProblemStage.NOT_YET_STARTED or problem is None:
            return AgentResponse(
                speak=default_opening_line,
                log_summary="opening_default_line",
            )
        return AgentResponse(
            speak=self._compose_problem_intro(problem),
            log_summary="opening_problem_intro",
        )

    @staticmethod
    def _response_for_action(action: ActionType) -> str:
        if action == ActionType.ASK_FOR_APPROACH_SUMMARY:
            return "Can you walk me through your approach before you start coding?"
        if action == ActionType.REQUEST_CODE_START:
            return "Sounds good. Go ahead and start coding when you're ready."
        if action == ActionType.NUDGE_LEVEL_1:
            return "Try breaking the problem into smaller steps. What would be the first step?"
        if action == ActionType.PROMPT_TEST_CASES:
            return "Before we finalize, what test cases would you run?"
        if action == ActionType.ASK_CLARIFYING_QUESTION:
            return "What assumptions are you making about the inputs?"
        return "Okay, keep going."

    @staticmethod
    def _compose_problem_intro(problem: ActiveProblemDetails) -> str:
        """
        Construct a deterministic problem introduction.

        The goal is to give the candidate the problem statement,
        highlight key I/O expectations, mention constraints when available,
        and prompt for clarifying questions.
        """
        title = problem.title or "the problem"
        parts = [f"Hello. Here's your problem: {title}."]
        if problem.difficulty:
            parts.append(f"Difficulty: {problem.difficulty}.")
        if problem.description:
            desc = TemplateInterviewer._trim(problem.description, 600)
            parts.append(desc if desc.endswith(".") else f"{desc}.")
        if problem.input_spec:
            parts.append(f"Input: {TemplateInterviewer._trim(problem.input_spec, 300)}.")
        if problem.output_spec:
            parts.append(f"Output: {TemplateInterviewer._trim(problem.output_spec, 300)}.")
        if problem.constraints:
            constraints = TemplateInterviewer._trim(problem.constraints, 400)
            parts.append(f"Constraints: {constraints}.")
        parts.append("Do you have any questions about the problem statement?")
        return " ".join(part for part in parts if part)

    @staticmethod
    def _trim(text: str, limit: int) -> str:
        cleaned = text.strip()
        if len(cleaned) <= limit:
            return cleaned
        return f"{cleaned[: limit - 3].rstrip()}..."
