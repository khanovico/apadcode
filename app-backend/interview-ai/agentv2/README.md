# AgentV2 Orchestration Guide

This document explains how the V2 agent is orchestrated, from inbound events to
state updates and outbound responses. The implementation is **basic but
working**, while the structure is ready for growth.

## Orchestration Flow (Diagram)
```
Candidate speaks
  |
  v
LiveKit Audio Stream
  |
  v
AgentSession (STT + VAD)
  |
  v
user_input_transcribed (final)
  |
  v
WorkerRunner
  |
  v
WorkerCore
  |-----------------------------|
  |                             |
  v                             v
IdentityResolver         InboundEventParser
  |                             |
  |                             v
  |                        InboundEvent
  |                             |
  |                             v
  |------------------------- Orchestrator -------------------------|
  |                        |            |           |             |
  |                        v            v           v             v
  |                 SessionState   IntentClassifier  DecisionProposer  PolicyEngine
  |                        |                                        |
  |                        |                                        v
  |                        |                                   Interviewer
  |                        |                                        |
  |                        |                                        v
  |                        |                                  AgentResponse
  |                        |                                        |
  |------------------------|--------------------------- ResponsePublisher
                                                      |
                                                      v
                                               AgentSession (TTS)
                                                      |
                                                      v
                                                LiveKit Audio
```

## Data Contracts (Inputs/Outputs)

### 1) Voice Input (STT Event)
**Direction:** LiveKit STT → WorkerRunner
```
user_input_transcribed:
  transcript: "..."
  is_final: true
```

### 2) Internal Candidate Message (Constructed)
**Direction:** LiveKitVoiceTransportSession → WorkerCore
```json
{ "type": "candidate_message", "payload": { "text": "..." } }
```

### 3) WorkerCore (Parsed Event)
**Direction:** InboundEventParser → WorkerCore
```json
{ "event_type": "candidate_message", "payload": { "text": "..." } }
```

### 4) Identity (Resolved from Room Metadata)
**Direction:** IdentityResolver → WorkerCore → Orchestrator
```json
{ "workspace_id": "ws_123", "session_id": "sess_abc" }
```

### 5) Orchestrator (Primary Contracts)
**Direction:** WorkerCore → Orchestrator
```json
{ "candidate_message": { "text": "..." } }
```

**Direction:** Orchestrator → ResponsePublisher
```json
{
  "speak": "...",
  "log_summary": "...",
  "stage_update": {
    "global_stage": "intro|problem|closing",
    "problem_stage": "question|followup|feedback",
    "active_problem_id": "problem_1"
  },
  "system_hints": null
}
```

### 6) Audio Output (TTS)
**Direction:** ResponsePublisher → AgentSession → LiveKit Audio
```
TTS speak: "..."
```

### 7) Data Channel (Outbound, Optional UI Hints)
**Direction:** ResponsePublisher → LiveKit → Candidate/UI
```json
{
  "type": "agent_response",
  "v": 1,
  "payload": {
    "speak": "...",
    "log_summary": "...",
    "stage_update": {
      "global_stage": "intro|problem|closing",
      "problem_stage": "question|followup|feedback",
      "active_problem_id": "problem_1"
    },
    "system_hints": null
  }
}
```

## High-Level Flow (One Turn)
1) **LiveKit data channel** receives a `candidate_message`.
2) **LiveKit worker** passes payload into the transport‑agnostic `WorkerCore`.
3) **WorkerCore** resolves session identity (workspace + session).
4) **Orchestrator** runs the control loop:
   - IntentClassifier → DecisionProposer → PolicyEngine → Interviewer
5) **SessionState** is updated and **AuditLog** is appended.
6) **AgentResponse** is published back to the data channel.

---

## Core Components

### 1) WorkerCore (Transport‑Agnostic)
Location: `agentv2/worker/core.py`

Responsibilities:
- Parse inbound payloads via `InboundEventParser`.
- Resolve `{workspace_id, session_id}` via `IdentityResolver`.
- Call the `Orchestrator`.
- Publish `AgentResponse` via `ResponsePublisher`.

### 1.1) WorkerRunner + TransportSession (Transport Abstraction)
Location: `agentv2/worker/runner.py`

Responsibilities:
- Connect the transport session (e.g., LiveKit).
- Provide `RoomContext` for the core.
- Subscribe to inbound payloads and forward them to `WorkerCore`.
- Block the process with `wait_forever()` for long‑running workers.

### 2) Orchestrator (Control Loop)
Location: `agentv2/orchestrator/loop.py`

Responsibilities:
- Load or initialize `SessionState`.
- Run the control pipeline:
  - **IntentClassifier**: detect candidate intent.
  - **DecisionProposer**: suggest next action.
  - **PolicyEngine**: approve/override action.
  - **Interviewer**: produce candidate‑facing response.
- Update session context and append audit entry.

### 3) State + Storage
Location: `agentv2/contracts/state.py`, `agentv2/storage/*`

Responsibilities:
- Maintain single source of truth for the session.
- Store state by `workspace_id:session_id`.
- Append audit log for every turn.

---

## LiveKit Integration (Current)
Location: `integrations/livekit_agentv2/*`

Adapters:
- `RoomMetadataIdentityResolver`: reads workspace/session IDs from room metadata.
- `LiveKitVoiceTransportSession`: bridges STT transcripts into the transport session.
- `LiveKitInboundEventParser`: parses candidate payloads.
- `LiveKitResponsePublisher`: speaks via TTS and publishes optional data‑channel hints.
- `worker.py`: wires the adapters into `WorkerRunner`.

---

## How to Run (Dev)
From `app-backend/interview-ai`:
```bash
python integrations/livekit_agentv2/run.py
```

Requires: `LIVEKIT_URL`, `LIVEKIT_API_KEY`, `LIVEKIT_API_SECRET`, `OPENAI_API_KEY`.

---

## Next Steps (Planned)
- Redis‑backed SessionStateStore for persistence.
- Policy rules for rubric gating and timing.
- Optional STT/TTS for voice.
