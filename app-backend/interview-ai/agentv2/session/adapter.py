from __future__ import annotations

from dataclasses import dataclass, field

from agentv2.contracts import AgentResponse, CandidateMessage, EditorTelemetry, JsonObject
from agentv2.orchestrator import Orchestrator
from agentv2.ports import TelemetrySink
from agentv2.telemetry import NoOpTelemetrySink
from agentv2.session.context import SessionContext
from agentv2.session.identity import SessionIdentityProvider


@dataclass(slots=True)
class SessionAdapter:
    orchestrator: Orchestrator
    identity_provider: SessionIdentityProvider
    telemetry_sink: TelemetrySink = field(default_factory=NoOpTelemetrySink)

    def on_candidate_message(
        self,
        *,
        context: SessionContext,
        text: str,
    ) -> AgentResponse:
        identity = self.identity_provider.resolve(context)
        message = CandidateMessage(text=text)
        return self.orchestrator.handle_candidate_message(
            identity.session_id,
            identity.workspace_id,
            message,
        )

    def on_editor_telemetry(
        self,
        *,
        context: SessionContext,
        payload: JsonObject,
    ) -> EditorTelemetry:
        identity = self.identity_provider.resolve(context)
        telemetry = EditorTelemetry(payload=payload)
        self.telemetry_sink.handle(
            session_id=identity.session_id,
            workspace_id=identity.workspace_id,
            telemetry=telemetry,
        )
        return telemetry
