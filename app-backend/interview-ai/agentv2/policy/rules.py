from __future__ import annotations

from dataclasses import dataclass

from agentv2.contracts import ActionType, Proposal, SessionState
from agentv2.policy.base import BasePolicyRule
from agentv2.policy.decision import PolicyDecision, decision_for


@dataclass(frozen=True, slots=True)
class ClarificationBeforeCodingRule(BasePolicyRule):
    min_clarifications: int = 1
    applies_to: frozenset[ActionType] | None = frozenset({ActionType.REQUEST_CODE_START})

    def is_triggered(self, state: SessionState, proposal: Proposal) -> bool:
        problem = state.problems.get(state.active_problem_id)
        clarifications = problem.counters.clarifying_q_count if problem else 0
        return clarifications < self.min_clarifications

    def make_decision(self, state: SessionState, proposal: Proposal) -> PolicyDecision:
        return decision_for(
            ActionType.ASK_CLARIFYING_QUESTION,
            policy_notes="clarification_required_before_coding",
            target_problem_id=state.active_problem_id,
        )


@dataclass(frozen=True, slots=True)
class MaxNudgeRule(BasePolicyRule):
    applies_to: frozenset[ActionType] | None = frozenset({ActionType.NUDGE_LEVEL_2})

    def is_triggered(self, state: SessionState, proposal: Proposal) -> bool:
        return state.help_budget.nudges_used >= state.help_budget.max_nudges

    def make_decision(self, state: SessionState, proposal: Proposal) -> PolicyDecision:
        return decision_for(
            ActionType.NUDGE_LEVEL_1,
            policy_notes="max_nudges_reached_downgrade",
            target_problem_id=state.active_problem_id,
        )


@dataclass(frozen=True, slots=True)
class WrapUpTimeRule(BasePolicyRule):
    applies_to: frozenset[ActionType] | None = None

    def is_triggered(self, state: SessionState, proposal: Proposal) -> bool:
        time_remaining = state.time_budgets.total_sec - state.time_elapsed_sec
        if time_remaining >= state.time_budgets.wrap_up_sec:
            return False
        if proposal.proposed_action in (ActionType.MOVE_TO_WRAP_UP, ActionType.END_INTERVIEW):
            return False
        return True

    def make_decision(self, state: SessionState, proposal: Proposal) -> PolicyDecision:
        return decision_for(
            ActionType.MOVE_TO_WRAP_UP,
            policy_notes="wrap_up_time_enforced",
            target_problem_id=state.active_problem_id,
        )
