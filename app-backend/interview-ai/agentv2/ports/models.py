from __future__ import annotations

from typing import Protocol

from agentv2.contracts import (
    ApprovedAction,
    ActiveProblemDetails,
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
    async def respond(
        self,
        *,
        state: InterviewState,
        candidate_message: CandidateMessage | None,
        approved_action: ApprovedAction | None,
        active_problem: ActiveProblemDetails | None = None,
        default_opening_line: str | None = None,
    ) -> AgentResponse:
        ...
