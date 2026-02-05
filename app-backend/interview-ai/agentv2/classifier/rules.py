from __future__ import annotations

from dataclasses import dataclass
from typing import Protocol

from agentv2.contracts import CandidateMessage, IntentLabel, IntentResult, SessionState


class IntentRule(Protocol):
    def match(self, message: CandidateMessage, state: SessionState) -> IntentResult | None:
        ...


@dataclass(frozen=True, slots=True)
class KeywordIntentRule(IntentRule):
    label: IntentLabel
    keywords: tuple[str, ...]
    confidence: float

    def match(self, message: CandidateMessage, state: SessionState) -> IntentResult | None:
        _ = state
        text = message.text.strip().lower()
        if any(keyword in text for keyword in self.keywords):
            return IntentResult(self.label, self.confidence)
        return None
