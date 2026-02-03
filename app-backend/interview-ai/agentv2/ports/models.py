from __future__ import annotations

from typing import Protocol

from agentv2.contracts import (
    ApprovedAction,
    CandidateMessage,
    IntentResult,
    Proposal,
    SessionState,
    AgentResponse,
)


class IntentClassifier(Protocol):
    def classify(self, message: CandidateMessage, state: SessionState) -> IntentResult:
        ...


class DecisionProposer(Protocol):
    def propose(
        self,
        message: CandidateMessage,
        state: SessionState,
        intent: IntentResult,
    ) -> Proposal:
        ...


class PolicyEngine(Protocol):
    def approve(self, state: SessionState, proposal: Proposal) -> ApprovedAction:
        ...


class Interviewer(Protocol):
    def respond(
        self,
        message: CandidateMessage,
        state: SessionState,
        approved_action: ApprovedAction,
    ) -> AgentResponse:
        ...
