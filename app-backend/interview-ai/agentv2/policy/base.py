from __future__ import annotations

from abc import ABC, abstractmethod
from dataclasses import dataclass

from agentv2.contracts import ActionType, Proposal, SessionState
from agentv2.policy.decision import PolicyDecision


@dataclass(frozen=True, slots=True)
class BasePolicyRule(ABC):
    applies_to: frozenset[ActionType] | None = None

    def decide(self, state: SessionState, proposal: Proposal) -> PolicyDecision | None:
        if self.applies_to is not None and proposal.proposed_action not in self.applies_to:
            return None
        if not self.is_triggered(state, proposal):
            return None
        return self.make_decision(state, proposal)

    @abstractmethod
    def is_triggered(self, state: SessionState, proposal: Proposal) -> bool:
        ...

    @abstractmethod
    def make_decision(self, state: SessionState, proposal: Proposal) -> PolicyDecision:
        ...
