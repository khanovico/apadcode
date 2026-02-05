# AgentV2 Overview

This is the clean, strongly‑typed core for the Interview AI V2 agent. It is
transport‑agnostic and can be wired to LiveKit or any other real‑time system.

## How It Works (One Turn)
1) **SessionAdapter** receives a candidate message (from the real‑time layer),
   along with a trusted `workspace_id`.
2) **Orchestrator** runs the control loop:
   - IntentClassifier → DecisionProposer → PolicyEngine → Interviewer
3) **SessionState** is updated and **AuditLog** is appended.
4) **AgentResponse** is returned to the transport layer to speak back.

Session state is always namespaced by `workspace_id` for isolation.

## Why This Structure
- **Separation of concerns**: transport, orchestration, policy, and LLM logic are isolated.
- **Determinism**: policy rules can override model proposals for fairness.
- **Auditability**: every decision is recorded with inputs and outputs.
- **Replaceability**: stubs can be replaced with real LLMs without rewriting the core.

## Key Modules
- `contracts/` – Typed schemas, enums, state, and event models.
- `ports/` – Interfaces for classifiers, proposers, interviewers, storage, and clocks.
- `orchestrator/` – The core control loop.
- `policy/` – Deterministic approval rules.
- `classifier/` – Intent classification (stub now).
- `proposer/` – Control action proposals (stub now).
- `interviewer/` – Candidate‑facing response generator (stub now).
- `storage/` – Session state + audit log persistence (in‑memory or Redis).
- `session/` – Transport‑agnostic adapter for real‑time input/output.

## Minimal Flow Example
Candidate: “I’ll start coding now.”

- IntentClassifier → `START_CODING`
- DecisionProposer → `REQUEST_CODE_START`
- PolicyEngine → approves
- Interviewer → “Sounds good. Go ahead and start coding.”

## Next Steps
- Add a LiveKit adapter **outside** `agentv2` that feeds the SessionAdapter.
- Replace stub classifiers/proposers/interviewer with LLM‑backed versions.
- Add Redis state store + append‑only audit log store.
