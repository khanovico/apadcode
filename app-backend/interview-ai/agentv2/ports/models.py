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
    ProblemStage,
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
        message: CandidateMessage,
        state: InterviewState,
        approved_action: ApprovedAction,
    ) -> AgentResponse:
        ...

    async def opening_response(
        self,
        *,
        state: InterviewState,
        stage: ProblemStage,
        problem: ActiveProblemDetails | None,
        default_opening_line: str,
    ) -> AgentResponse:
        ...
