from __future__ import annotations

from dataclasses import dataclass

from agentv2.contracts import (
    ActionType,
    CandidateMessage,
    IntentLabel,
    IntentResult,
    Proposal,
    InterviewState,
)


@dataclass(frozen=True, slots=True)
class StaticDecisionProposer:
    def propose(
        self,
        message: CandidateMessage | None,
        state: InterviewState,
        intent: IntentResult,
    ) -> Proposal:
        _ = message
        action = self._action_for_intent(intent.label)
        return Proposal(
            proposed_action=action,
            reason=f"static_proposal_for_{intent.label.value}",
            confidence=0.5,
            target_problem_id=state.active_problem_id,
        )

    @staticmethod
    def _action_for_intent(intent: IntentLabel) -> ActionType:
        if intent == IntentLabel.GREET:
            return ActionType.ASK_FOR_APPROACH_SUMMARY
        if intent == IntentLabel.STUCK:
            return ActionType.NUDGE_LEVEL_1
        if intent == IntentLabel.DONE_CLAIM:
            return ActionType.PROMPT_TEST_CASES
        if intent == IntentLabel.START_CODING:
            return ActionType.REQUEST_CODE_START
        return ActionType.ASK_CLARIFYING_QUESTION
