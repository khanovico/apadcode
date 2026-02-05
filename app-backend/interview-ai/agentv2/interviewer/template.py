from __future__ import annotations

from dataclasses import dataclass, field

from agentv2.contracts import (
    ActionType,
    AgentResponse,
    ApprovedAction,
    CandidateMessage,
    SessionState,
)
from agentv2.interviewer.catalog import ResponseCatalog


@dataclass(frozen=True, slots=True)
class TemplateInterviewer:
    catalog: ResponseCatalog = field(
        default_factory=lambda: ResponseCatalog(
            mapping={
                ActionType.ASK_FOR_APPROACH_SUMMARY: "Can you walk me through your approach before you start coding?",
                ActionType.REQUEST_CODE_START: "Sounds good. Go ahead and start coding when you're ready.",
                ActionType.NUDGE_LEVEL_1: "Try breaking the problem into smaller steps. What would be the first step?",
                ActionType.PROMPT_TEST_CASES: "Before we finalize, what test cases would you run?",
                ActionType.ASK_CLARIFYING_QUESTION: "What assumptions are you making about the inputs?",
            },
            fallback="Okay, keep going.",
        )
    )

    def respond(
        self,
        message: CandidateMessage,
        state: SessionState,
        approved_action: ApprovedAction,
    ) -> AgentResponse:
        _ = (message, state)
        speak = self.catalog.get(approved_action.approved_action)
        return AgentResponse(
            speak=speak,
            log_summary=f"action={approved_action.approved_action.value}",
        )
