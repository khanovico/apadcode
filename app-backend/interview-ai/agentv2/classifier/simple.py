from __future__ import annotations

from dataclasses import dataclass

from agentv2.classifier.base import RuleBasedIntentClassifier
from agentv2.classifier.rules import KeywordIntentRule
from agentv2.contracts import IntentLabel, IntentResult


@dataclass(frozen=True, slots=True)
class SimpleIntentClassifier(RuleBasedIntentClassifier):
    def __init__(self) -> None:
        super().__init__(
            rules=(
                KeywordIntentRule(IntentLabel.GREET, ("hello", "hi", "hey"), 0.7),
                KeywordIntentRule(IntentLabel.STUCK, ("stuck",), 0.8),
                KeywordIntentRule(IntentLabel.DEBUGGING, ("debug",), 0.7),
                KeywordIntentRule(IntentLabel.DONE_CLAIM, ("done", "finished", "completed"), 0.6),
                KeywordIntentRule(IntentLabel.START_CODING, ("start coding", "implement", "code"), 0.55),
                KeywordIntentRule(IntentLabel.PROPOSE_APPROACH, ("approach",), 0.55),
            ),
            fallback=IntentResult(IntentLabel.PROGRESS_UPDATE, 0.4),
        )
