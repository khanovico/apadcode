from __future__ import annotations

from dataclasses import dataclass

from agentv2.contracts import (
    ActionType,
    AgentResponse,
    ApprovedAction,
    CandidateMessage,
    InterviewState,
)


@dataclass(frozen=True, slots=True)
class TemplateInterviewer:
    def respond(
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
