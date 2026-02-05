from __future__ import annotations

from dataclasses import dataclass

from agentv2.contracts import EditorTelemetry
from agentv2.ports.telemetry import TelemetrySink


@dataclass(frozen=True, slots=True)
class NoOpTelemetrySink(TelemetrySink):
    def handle(
        self,
        *,
        session_id: str,
        workspace_id: str,
        telemetry: EditorTelemetry,
    ) -> None:
        _ = (session_id, workspace_id, telemetry)
