# Interview AI

This directory contains the interview agent runtime and integrations used by the
APAD platform. It supports two generations of agents:

- Agent v1: the legacy LiveKit voice agent in `agent/`.
- Agent v2: the new, strongly typed, modular architecture in `agentv2/`.

Agent v2 is the current focus. It keeps the LiveKit real-time loop while making
policy, orchestration, and storage testable and replaceable.

## Repository Layout

- `agent/`: Agent v1 (legacy). LiveKit voice agent with LLM-driven flow.
- `agentv2/`: Agent v2 core (transport-agnostic orchestration, contracts, ports).
- `integrations/livekit_agentv2/`: LiveKit-specific adapters for Agent v2.
- `run_agentv2.py`: Entry point that starts the Agent v2 LiveKit worker.
- `RULES.md`: Project rules and architecture constraints.

## Quick Start (Dev)

From `app-backend/interview-ai`:

Agent v2:
```
uv run python -m run_agentv2 start
```

Agent v1 (legacy):
```
uv run python -m agent.run start
```

Required environment:
- `LIVEKIT_URL`
- `LIVEKIT_API_KEY`
- `LIVEKIT_API_SECRET`
- `OPENAI_API_KEY`

Optional Agent v2 settings:
- `AGENT_GREETING` (default: "Hello")
- `AGENT_VOICE` (default: "marin")
- `AGENT_MIN_TRANSCRIPT_GAP_SEC` (default: 0)
- `AGENT_MIN_TRANSCRIPT_CHARS` (default: 1)
- `AGENT_READY_TIMEOUT_SEC` (default: 8)

## How the System Flows (High Level)

1) LiveKit connects the worker to a room.
2) The LiveKit voice session produces STT events.
3) Agent v2 converts those events into internal envelopes.
4) The core orchestrator generates a response.
5) The response is spoken (TTS) and optionally emitted on the data channel.

For a full breakdown of the Agent v2 pipeline, see:
- `app-backend/interview-ai/agentv2/README.md`

## Data Contracts (Internal)

Agent v2 uses a stable internal envelope so transports can vary without
changing the orchestration layer:

```
{"type": "candidate_message", "payload": {"text": "..."}}
```

This envelope is created inside the LiveKit transport and consumed by the core.

## Contributing

- Read `app-backend/interview-ai/RULES.md` before changes.
- Start from `agentv2/README.md` for the full flow and extension points.
- Keep LiveKit integration in `integrations/livekit_agentv2/` only.
- Keep core logic transport-agnostic inside `agentv2/`.

## Troubleshooting

- No audio: confirm the LiveKit room has a remote participant and the client
  subscribes to the agent audio track.
- Slow responses: check STT latency and VAD settings; Agent v2 uses default
  Silero VAD.
- Identity errors: ensure room metadata contains `workspace_id` and `session_id`.
