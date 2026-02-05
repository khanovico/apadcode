from __future__ import annotations

from dataclasses import dataclass

from agentv2.contracts import CandidateMessage, IntentResult, SessionState
from agentv2.classifier.rules import IntentRule


@dataclass(frozen=True, slots=True)
class RuleBasedIntentClassifier:
    rules: tuple[IntentRule, ...]
    fallback: IntentResult

    def classify(self, message: CandidateMessage, state: SessionState) -> IntentResult:
        for rule in self.rules:
            result = rule.match(message, state)
            if result is not None:
                return result
        return self.fallback
