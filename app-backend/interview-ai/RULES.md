# Interview AI Rules

These rules apply to all work under `app-backend/interview-ai`, including
`agentv2`. They prioritize a LiveKit-friendly, strongly typed, modular, and
scalable codebase with a transport-agnostic core.

## Architecture and Boundaries
- Keep the real-time loop LiveKit-driven (audio/text in, audio/text out) in
  integration layers; keep the core transport-agnostic.
- Separate concerns: transport, orchestration (control loop), policy/rules, LLM
  adapters, and storage.
- Avoid cross-module reach-throughs. Prefer clean interfaces and dependency
  injection.

## Typing and Validation
- New code must be fully typed. Avoid `Any` and untyped dicts.
- All external payloads (LiveKit data channel, LLM outputs, telemetry) must be
  validated with typed models (e.g., pydantic or dataclasses + validators).
- Use enums for stages/actions/intents. No magic strings outside model
  definitions.

## Modularity and Clean Structure
- Keep `agentv2` modules small and focused.
- Prefer pure functions for policy logic and deterministic transformations.
- Centralize shared types in a single module to avoid duplication.
- Avoid circular imports; define interfaces in a `contracts` or `types` layer.

## LiveKit Integration
- Treat room/participant metadata as the source for session identity.
- Do not start a control loop without a valid session binding.
- Use data channels for UI hints and stage updates; keep payloads versioned.

## State and Storage
- Session state is the single source of truth. Always read from and write back.
- Use append-only audit logs for control decisions.
- Namespace any caches by session ID at minimum.

## Observability
- Log every control decision with inputs, proposal, policy decision, and action.
- Include correlation IDs in logs for each session/turn.

## Testing
- Add unit tests for policy rules and schema validators.
- Provide deterministic fixtures for the control loop.
