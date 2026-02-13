from __future__ import annotations

from typing import AsyncIterator, Protocol

from agentv2.contracts import (
    ApprovedAction,
    ActiveProblemDetails,
    AgentResponseDelta,
    AgentResponseFinal,
    CandidateMessage,
    ChatTurn,
    IntentResult,
    Proposal,
    InterviewState,
    AgentResponse,
    ProblemStage,
)


class IntentClassifier(Protocol):
    def classify(self, message: CandidateMessage | None, state: InterviewState) -> IntentResult:
        ...


class DecisionProposer(Protocol):
    def propose(
        self,
        message: CandidateMessage | None,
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
        current_stage: ProblemStage | None,
        chat_history: tuple[ChatTurn, ...] | None,
        candidate_message: CandidateMessage | None,
        approved_action: ApprovedAction | None,
        active_problem: ActiveProblemDetails | None = None,
        default_opening_line: str | None = None,
    ) -> AgentResponse:
        ...

    async def respond_stream(
        self,
        *,
        state: InterviewState,
        current_stage: ProblemStage | None,
        chat_history: tuple[ChatTurn, ...] | None,
        candidate_message: CandidateMessage | None,
        approved_action: ApprovedAction | None,
        active_problem: ActiveProblemDetails | None = None,
        default_opening_line: str | None = None,
    ) -> AsyncIterator[AgentResponseDelta | AgentResponseFinal]:
        ...
