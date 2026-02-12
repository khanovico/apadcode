from __future__ import annotations

from dataclasses import dataclass
from typing import AsyncIterator

from agentv2.contracts import (
    ActionType,
    ActiveProblemDetails,
    AgentResponse,
    AgentResponseFinal,
    ApprovedAction,
    CandidateMessage,
    ChatTurn,
    ProblemLogGroup,
    InterviewState,
    ProblemStage,
)


@dataclass(frozen=True, slots=True)
class TemplateInterviewer:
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
        Build a deterministic response from interview state + optional turn input. 
        This is used as fallback for downstream interviewers.

        This single method handles both:
        - Session start / problem-intro turns (candidate_message=None).
        - Regular candidate-message turns (candidate_message provided).

        `chat_history` is accepted for interface consistency with richer
        interviewer implementations. The deterministic template fallback does
        not currently depend on dialogue history.
        """
        _ = candidate_message
        _ = chat_history
        stage = current_stage if current_stage is not None else self._current_stage(state)
        if stage == ProblemStage.NOT_YET_STARTED:
            if active_problem is not None:
                return AgentResponse(
                    speak=self._compose_problem_intro(active_problem),
                    log_summary="opening_problem_intro",
                )
            if default_opening_line and default_opening_line.strip():
                return AgentResponse(
                    speak=default_opening_line.strip(),
                    log_summary="opening_default_line",
                )
            return AgentResponse(
                speak="Hello.",
                log_summary="opening_default_line",
            )
        if approved_action is None:
            return AgentResponse(
                speak="Okay, keep going.",
                log_summary="action=none",
            )
        speak = self._response_for_action(approved_action.approved_action)
        return AgentResponse(
            speak=speak,
            log_summary=f"action={approved_action.approved_action.value}",
        )

    async def respond_stream(
        self,
        *,
        state: InterviewState,
        current_stage: ProblemStage | None,
        chat_history: tuple[ChatTurn, ...] | None,
        candidate_message: CandidateMessage | None,
        approved_action: ApprovedAction | None,
        active_problem: ActiveProblemDetails | None = None,
        default_opening_line: str | None = None,
    ) -> AsyncIterator[AgentResponseFinal]:
        """
        Streaming-compatible wrapper for deterministic fallback interviewer.

        Template mode has no incremental generation, so this method emits only
        one final response event.
        """
        response = await self.respond(
            state=state,
            current_stage=current_stage,
            chat_history=chat_history,
            candidate_message=candidate_message,
            approved_action=approved_action,
            active_problem=active_problem,
            default_opening_line=default_opening_line,
        )
        yield AgentResponseFinal(response=response)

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

    @staticmethod
    def _current_stage(state: InterviewState) -> ProblemStage:
        active_log: ProblemLogGroup | None = state.logs.get(state.active_problem_id)
        if active_log is None:
            return ProblemStage.NOT_YET_STARTED
        return active_log.last_active_stage
