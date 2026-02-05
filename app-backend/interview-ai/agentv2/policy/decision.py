from __future__ import annotations

from dataclasses import dataclass

from agentv2.contracts import ActionType


@dataclass(frozen=True, slots=True)
class PolicyDecision:
    action: ActionType
    policy_notes: str
    target_problem_id: str | None = None


def decision_for(action: ActionType, *, policy_notes: str, target_problem_id: str | None) -> PolicyDecision:
    return PolicyDecision(
        action=action,
        policy_notes=policy_notes,
        target_problem_id=target_problem_id,
    )
