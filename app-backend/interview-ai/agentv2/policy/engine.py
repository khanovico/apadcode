from __future__ import annotations

from dataclasses import dataclass
from typing import Protocol

from agentv2.contracts import ApprovedAction, Proposal, InterviewState


class PolicyRule(Protocol):
    def apply(self, state: InterviewState, proposal: Proposal) -> ApprovedAction | None:
        ...


@dataclass(frozen=True, slots=True)
class DefaultPolicyEngine:
    rules: tuple[PolicyRule, ...] = ()

    def approve(self, state: InterviewState, proposal: Proposal) -> ApprovedAction:
        for rule in self.rules:
            decision = rule.apply(state, proposal)
            if decision is not None:
                return decision
        return ApprovedAction(
            approved_action=proposal.proposed_action,
            target_problem_id=proposal.target_problem_id,
            policy_notes="approved_by_default_policy",
        )
