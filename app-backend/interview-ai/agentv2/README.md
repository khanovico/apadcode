# AgentV2 Orchestration Guide

AgentV2 is the new interview agent architecture. It keeps LiveKit as the
real-time transport, but moves decisioning and state into a typed, modular
core. This README is intended to be a complete, readable guide so new
contributors can understand the flow and extend it safely.

## What AgentV2 Does Today

- Voice in via LiveKit STT.
- Rule-based orchestration with LLM wording via AgentV2 interviewer.
- Voice out via LiveKit TTS.
- Optional structured data payloads to the UI via LiveKit data channel.

## Design Goals

- Transport-agnostic core (LiveKit only in `integrations/`).
- Strong typing and clear contracts at every boundary.
- Single source of truth for session state and audit logs.
- Easy to replace policy, proposer, interviewer, storage.

---

## End-to-End Flow (ASCII Diagram)

```
[Candidate speaks]
        |
        v
[LiveKit room audio]
        |
        v
[AgentSession: VAD + STT]
        |
        v
[user_input_transcribed event]
        |
        v
[LiveKitVoiceTransportSession]
        |
        v
[TransportSession queue]
        |
        v
[WorkerCore]
   |       |        |
   |       |        +--> IdentityResolver (workspace_id + session_id)
   |       +------------ InboundEventParser (validate envelope)
   +-------------------- Orchestrator (intent -> proposal -> policy -> response)
        |
        v
[ResponsePublisher]
   |          |
   |          +--> LiveKit data channel (optional UI payload)
   +--------------> AgentSession TTS -> LiveKit audio
```

---

## Step-by-Step Flow (1 Turn)

1) **Worker start**
   - `run_agentv2.py` calls `start_worker()` and registers the LiveKit entrypoint.
   - Files: `run_agentv2.py`, `integrations/livekit_agentv2/worker.py`

2) **Job accepted**
   - LiveKit assigns a room; `_handle_job()` builds the core + transport and starts the runner.
   - Files: `integrations/livekit_agentv2/worker.py`, `agentv2/worker/runner.py`

3) **Transport connects**
   - `WorkerRunner.run()` registers the payload handler, then calls `session.connect()`.
   - Files: `agentv2/worker/runner.py`

4) **LiveKit voice session starts**
   - `LiveKitVoiceTransportSession.connect()` starts `AgentSession` and registers STT callbacks.
   - Files: `integrations/livekit_agentv2/transport.py`

5) **STT event arrives**
   - `user_input_transcribed` events are filtered, then wrapped into our internal envelope.
   - Files: `integrations/livekit_agentv2/transport.py`, `agentv2/contracts/messages.py`

6) **Payload queued**
   - The payload enters the transport queue and is dispatched to `WorkerCore`.
   - Files: `agentv2/worker/runner.py`, `agentv2/worker/core.py`

7) **Identity + orchestration**
   - `WorkerCore` resolves identity and calls the orchestrator.
   - Files: `agentv2/worker/core.py`, `integrations/livekit_agentv2/identity.py`, `agentv2/orchestrator/loop.py`

8) **Decision pipeline**
   - Orchestrator runs: intent -> proposal -> policy -> interviewer.
   - State and audit logs are updated.
   - Files: `agentv2/orchestrator/loop.py`, `agentv2/ports/*`, `agentv2/storage/*`

9) **Publish response**
   - Response is spoken via TTS and optionally sent as a structured data message.
   - Files: `integrations/livekit_agentv2/publisher.py`, `integrations/livekit_agentv2/livekit_io.py`

---

## Data Contracts (Inputs and Outputs)

### A) LiveKit STT Event (Input)
LiveKit emits `user_input_transcribed` with:
```
transcript: str
is_final: bool
speaker_id: str | None
language: str | None
```
Handled in: `integrations/livekit_agentv2/transport.py`

### B) Internal Envelope (Transport -> Core)
```
{"type": "candidate_message", "payload": {"text": "..."}}
```
Defined in: `agentv2/contracts/messages.py`

### C) InboundEvent (Parser -> Core)
```
{ event_type: EventType.CANDIDATE_MESSAGE, payload: {"text": "..."} }
```
Defined in: `agentv2/worker/events.py`

### D) SessionIdentity (Resolver -> Core)
```
{ workspace_id: "...", session_id: "..." }
```
Resolved from room metadata in: `integrations/livekit_agentv2/identity.py`

### E) AgentResponse (Orchestrator -> Publisher)
```
{
  speak: "...",
  log_summary: "...",
  stage_update: { problem_stage, active_problem_id } | null,
  system_hints: { ... } | null
}
```
Defined in: `agentv2/contracts/messages.py`

### F) LiveKit Data Channel Message (Optional Outbound)
```
{
  "type": "agent_response",
  "v": 1,
  "payload": { ...AgentResponse... }
}
```
Built via `LiveKitDataMessage` in `integrations/livekit_agentv2/livekit_io.py`

---

## Core Components

### WorkerCore (Transport-Agnostic)
- Location: `agentv2/worker/core.py`
- Owns the payload -> response pipeline.
- Handles parsing, identity, orchestration, and publish.

### WorkerRunner + TransportSession
- Location: `agentv2/worker/runner.py`
- Connects a transport to the core and runs the queue loop.

### Orchestrator
- Location: `agentv2/orchestrator/loop.py`
- Runs the decision pipeline and updates state + audit log.

### Ports (Interfaces)
- Location: `agentv2/ports/*`
- Allow swapping classifiers, policy engines, interviewers, storage.

### Storage
- Location: `agentv2/storage/*`
- In-memory stores by default; replace with Redis/db for production.

---

## LiveKit Integration (Current)

- `integrations/livekit_agentv2/transport.py`:
  - Creates a LiveKit voice session.
  - Converts STT events into internal envelopes.

- `integrations/livekit_agentv2/identity.py`:
  - Reads `workspace_id` and `session_id` from room metadata.

- `integrations/livekit_agentv2/publisher.py`:
  - Speaks responses via TTS.
  - Publishes optional data channel payloads.

- `integrations/livekit_agentv2/worker.py`:
  - Wires LiveKit components into the core.

---

## Running AgentV2

From `app-backend/interview-ai`:
```
uv run python -m run_agentv2 start
```

Required environment:
- `LIVEKIT_URL`
- `LIVEKIT_API_KEY`
- `LIVEKIT_API_SECRET`
- `OPENAI_API_KEY`

Optional settings:
- `AGENT_OPENING_LINE` (default: "Hello")
- `AGENT_GREETING` (legacy fallback for opening line)
- `AGENT_VOICE` (default: "marin")
- `AGENT_MIN_TRANSCRIPT_GAP_SEC` (default: 0)
- `AGENT_MIN_TRANSCRIPT_CHARS` (default: 1)
- `AGENT_READY_TIMEOUT_SEC` (default: 8)
- `AGENT_LLM_MODEL` (default: "gpt-4o")
- `AGENT_LLM_TEMPERATURE` (default: 0.2)
- `AGENT_LLM_MAX_TOKENS` (default: 220)

LangSmith setup (for prompt registry + tracing):
```
LANGCHAIN_TRACING_V2=true
LANGCHAIN_API_KEY=...
LANGCHAIN_PROJECT=apad-agentv2
LANGCHAIN_ENDPOINT=https://api.smith.langchain.com
```

LangSmith prompt expectations:
- Prompt names are defined in `agentv2/interviewer/llm_interviewer/prompts.py`.
- `agentv2-global` variables:
  - none
- `agentv2-global-no-eval` variables:
  - none
- `agentv2-stage-not-yet-started` variables:
  - none
- `agentv2-stage-problem-clarification` variables:
  - none
- `agentv2-stage-design` variables:
  - none
- `agentv2-stage-execution-loop` variables:
  - none
- `agentv2-stage-finished` variables:
  - none
- `agentv2-user-template` variables:
  - `stage`
  - `candidate_message`
  - `chat_history`
  - `problem_history`
- `agentv2-output-contract` variables:
  - `scoring_criteria_keys`
  - `current_stage`
  - `current_stage_description`
  - `current_stage_transition_policy`
  - `allowed_actions_for_stage`
  - `stage_catalog`
- `agentv2-output-contract-no-eval` variables:
  - `current_stage`
  - `current_stage_description`
  - `current_stage_transition_policy`
  - `allowed_actions_for_stage`
  - `stage_catalog`

Feature gate:
- `ENABLE_ENGINE_2=true` uses `agentv2-global-no-eval`.
- `ENABLE_ENGINE_2=false` (default) uses `agentv2-global`.
- `ENABLE_ENGINE_2=true` uses `agentv2-output-contract-no-eval`.
- `ENABLE_ENGINE_2=false` (default) uses `agentv2-output-contract`.

Prompts should return either a system/user pair or a messages list so
`LangSmithPromptProvider` can extract the system and user prompts.

---

## Extending AgentV2

### Add a new transport
- Implement `TransportSession` and `InboundEventParser`.
- Provide a `ResponsePublisher` for that transport.
- Keep all transport-specific code outside `agentv2/`.

### Customize decisioning
- Replace the classifier, proposer, policy engine, or interviewer via
  `agentv2/bootstrap.py`.

### Add a custom RoomContext
- Keep `RoomContext` as the base type.
- Add a transport-specific subclass and pass it through `get_context()`.

---

## Common Issues

- No audio: the client must subscribe to the agent audio track.
- Identity errors: ensure room metadata includes `workspace_id`.
- Slow responses: check STT latency and VAD tuning.
