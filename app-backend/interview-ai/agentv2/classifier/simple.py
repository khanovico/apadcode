from __future__ import annotations

from dataclasses import dataclass

from agentv2.contracts import CandidateMessage, IntentLabel, IntentResult, InterviewState


@dataclass(frozen=True, slots=True)
class SimpleIntentClassifier:
    def classify(self, message: CandidateMessage | None, state: InterviewState) -> IntentResult:
        _ = state
        # Unified turn flow allows non-candidate-triggered turns; treat those as empty input.
        text = (message.text if message is not None else "").strip().lower()
        if any(token in text for token in ("hello", "hi", "hey")):
            return IntentResult(IntentLabel.GREET, 0.7)
        if "stuck" in text:
            return IntentResult(IntentLabel.STUCK, 0.8)
        if "debug" in text:
            return IntentResult(IntentLabel.DEBUGGING, 0.7)
        if any(token in text for token in ("done", "finished", "completed")):
            return IntentResult(IntentLabel.DONE_CLAIM, 0.6)
        if any(token in text for token in ("start coding", "implement", "code")):
            return IntentResult(IntentLabel.START_CODING, 0.55)
        if "approach" in text:
            return IntentResult(IntentLabel.PROPOSE_APPROACH, 0.55)
        return IntentResult(IntentLabel.PROGRESS_UPDATE, 0.4)
