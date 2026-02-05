from __future__ import annotations

from dataclasses import dataclass

from agentv2.contracts import ActionType, IntentLabel
from agentv2.proposer.base import MappingDecisionProposer


@dataclass(frozen=True, slots=True)
class StaticDecisionProposer(MappingDecisionProposer):
    def __init__(self) -> None:
        super().__init__(
            mapping={
                IntentLabel.GREET: ActionType.ASK_FOR_APPROACH_SUMMARY,
                IntentLabel.STUCK: ActionType.NUDGE_LEVEL_1,
                IntentLabel.DONE_CLAIM: ActionType.PROMPT_TEST_CASES,
                IntentLabel.START_CODING: ActionType.REQUEST_CODE_START,
            },
            fallback_action=ActionType.ASK_CLARIFYING_QUESTION,
        )
