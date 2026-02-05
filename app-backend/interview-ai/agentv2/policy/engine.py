from __future__ import annotations

from dataclasses import dataclass
from typing import Protocol

from agentv2.contracts import ApprovedAction, Proposal, SessionState
from agentv2.policy.decision import PolicyDecision


class PolicyRule(Protocol):
    def decide(self, state: SessionState, proposal: Proposal) -> PolicyDecision | None:
        ...


@dataclass(frozen=True, slots=True)
class DefaultPolicyEngine:
    rules: tuple[PolicyRule, ...] = ()

    def approve(self, state: SessionState, proposal: Proposal) -> ApprovedAction:
        for rule in self.rules:
            decision = rule.decide(state, proposal)
            if decision is not None:
                return ApprovedAction(
                    approved_action=decision.action,
                    policy_notes=decision.policy_notes,
                    target_problem_id=decision.target_problem_id,
                )
        return ApprovedAction(
            approved_action=proposal.proposed_action,
            target_problem_id=proposal.target_problem_id,
            policy_notes="approved_by_default_policy",
        )
