from __future__ import annotations

from typing import Protocol

from agentv2.contracts import EditorTelemetry


class TelemetrySink(Protocol):
    def handle(
        self,
        *,
        session_id: str,
        workspace_id: str,
        telemetry: EditorTelemetry,
    ) -> None:
        ...
