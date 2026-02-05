from __future__ import annotations

from dataclasses import dataclass

from agentv2.contracts import ActionType


@dataclass(frozen=True, slots=True)
class ResponseCatalog:
    mapping: dict[ActionType, str]
    fallback: str = "Okay, keep going."

    def get(self, action: ActionType) -> str:
        return self.mapping.get(action, self.fallback)
