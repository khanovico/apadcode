from __future__ import annotations

from typing import Protocol

from agentv2.contracts import (
    ApprovedAction,
    CandidateMessage,
    IntentResult,
    Proposal,
    InterviewState,
    AgentResponse,
)


class IntentClassifier(Protocol):
    def classify(self, message: CandidateMessage, state: InterviewState) -> IntentResult:
        ...


class DecisionProposer(Protocol):
    def propose(
        self,
        message: CandidateMessage,
        state: InterviewState,
        intent: IntentResult,
    ) -> Proposal:
        ...


class PolicyEngine(Protocol):
    def approve(self, state: InterviewState, proposal: Proposal) -> ApprovedAction:
        ...


class Interviewer(Protocol):
    def respond(
        self,
        message: CandidateMessage,
        state: InterviewState,
        approved_action: ApprovedAction,
    ) -> AgentResponse:
        ...
