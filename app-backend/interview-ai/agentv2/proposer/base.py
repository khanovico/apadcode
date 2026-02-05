from __future__ import annotations

from dataclasses import dataclass

from agentv2.contracts import ActionType, CandidateMessage, IntentLabel, IntentResult, Proposal, SessionState


@dataclass(frozen=True, slots=True)
class MappingDecisionProposer:
    mapping: dict[IntentLabel, ActionType]
    fallback_action: ActionType
    base_confidence: float = 0.5

    def propose(
        self,
        message: CandidateMessage,
        state: SessionState,
        intent: IntentResult,
    ) -> Proposal:
        _ = message
        action = self.mapping.get(intent.label, self.fallback_action)
        return Proposal(
            proposed_action=action,
            reason=f"mapped_intent_{intent.label.value}",
            confidence=self.base_confidence,
            target_problem_id=state.active_problem_id,
        )
