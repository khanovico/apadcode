from __future__ import annotations

import json
from datetime import datetime, timezone

from agentv2.contracts import (
    ActionType,
    AgentResponse,
    ApprovedAction,
    AuditInputs,
    AuditLogEntry,
    ChatTurn,
    GlobalStage,
    HelpBudget,
    IntentLabel,
    IntentResult,
    JsonObject,
    ProblemCounters,
    ProblemStage,
    ProblemState,
    Proposal,
    RubricItem,
    RubricStatus,
    SessionState,
    SpeakerRole,
    TimeBudgets,
)
from agentv2.contracts.json_types import (
    optional_str,
    require_float,
    require_int,
    require_json_object,
    require_list,
    require_str,
)
from agentv2.contracts.parsing import EnumParser

SCHEMA_VERSION = 1


def dumps_session_state(state: SessionState) -> str:
    return json.dumps(session_state_to_dict(state))


def loads_session_state(raw: str) -> SessionState:
    data = json.loads(raw)
    return session_state_from_dict(require_json_object(data, "session_state"))


def dumps_audit_log(entry: AuditLogEntry) -> str:
    return json.dumps(audit_log_to_dict(entry))


def loads_audit_log(raw: str) -> AuditLogEntry:
    data = json.loads(raw)
    return audit_log_from_dict(require_json_object(data, "audit_log"))


def _dt_to_str(value: datetime) -> str:
    utc_value = value.astimezone(timezone.utc)
    return utc_value.isoformat().replace("+00:00", "Z")


def _dt_from_str(value: str) -> datetime:
    normalized = value.replace("Z", "+00:00")
    return datetime.fromisoformat(normalized)


def session_state_to_dict(state: SessionState) -> dict[str, object]:
    return {
        "schema_version": SCHEMA_VERSION,
        "session_id": state.session_id,
        "workspace_id": state.workspace_id,
        "time_started_utc": _dt_to_str(state.time_started_utc),
        "time_elapsed_sec": state.time_elapsed_sec,
        "active_problem_id": state.active_problem_id,
        "active_stage": state.active_stage.value,
        "global_stage": state.global_stage.value,
        "time_budgets": time_budgets_to_dict(state.time_budgets),
        "help_budget": help_budget_to_dict(state.help_budget),
        "rubric_global": {
            key: rubric_item_to_dict(item) for key, item in state.rubric_global.items()
        },
        "problems": {
            key: problem_state_to_dict(problem) for key, problem in state.problems.items()
        },
        "chat_ctx": [chat_turn_to_dict(turn) for turn in state.chat_ctx],
    }


def session_state_from_dict(data: JsonObject) -> SessionState:
    _ = require_int(data.get("schema_version", SCHEMA_VERSION), "schema_version")
    session_id = require_str(data.get("session_id"), "session_id")
    workspace_id = require_str(data.get("workspace_id"), "workspace_id")
    time_started = require_str(data.get("time_started_utc"), "time_started_utc")
    time_elapsed = require_int(data.get("time_elapsed_sec"), "time_elapsed_sec")
    active_problem_id = require_str(data.get("active_problem_id"), "active_problem_id")
    active_stage = require_str(data.get("active_stage"), "active_stage")
    global_stage = require_str(data.get("global_stage"), "global_stage")

    time_budgets = time_budgets_from_dict(
        require_json_object(data.get("time_budgets"), "time_budgets")
    )
    help_budget = help_budget_from_dict(
        require_json_object(data.get("help_budget"), "help_budget")
    )

    rubric_global_raw = require_json_object(data.get("rubric_global"), "rubric_global")
    rubric_global = {
        key: rubric_item_from_dict(require_json_object(value, f"rubric_global.{key}"))
        for key, value in rubric_global_raw.items()
    }

    problems_raw = require_json_object(data.get("problems"), "problems")
    problems = {
        key: problem_state_from_dict(require_json_object(value, f"problems.{key}"))
        for key, value in problems_raw.items()
    }

    chat_ctx_raw = require_list(data.get("chat_ctx", []), "chat_ctx")
    chat_ctx = tuple(
        chat_turn_from_dict(require_json_object(value, "chat_ctx.item"))
        for value in chat_ctx_raw
    )

    stage_parser = EnumParser(ProblemStage, name="active_stage")
    global_parser = EnumParser(GlobalStage, name="global_stage")
    return SessionState(
        session_id=session_id,
        workspace_id=workspace_id,
        time_started_utc=_dt_from_str(time_started),
        time_elapsed_sec=time_elapsed,
        active_problem_id=active_problem_id,
        active_stage=stage_parser.parse(active_stage),
        global_stage=global_parser.parse(global_stage),
        time_budgets=time_budgets,
        help_budget=help_budget,
        rubric_global=rubric_global,
        problems=problems,
        chat_ctx=chat_ctx,
    )


def audit_log_to_dict(entry: AuditLogEntry) -> dict[str, object]:
    return {
        "schema_version": SCHEMA_VERSION,
        "session_id": entry.session_id,
        "workspace_id": entry.workspace_id,
        "timestamp_utc": _dt_to_str(entry.timestamp_utc),
        "inputs": audit_inputs_to_dict(entry.inputs),
        "proposal": proposal_to_dict(entry.proposal),
        "approved_action": approved_action_to_dict(entry.approved_action),
        "response_summary": entry.response_summary,
    }


def audit_log_from_dict(data: JsonObject) -> AuditLogEntry:
    _ = require_int(data.get("schema_version", SCHEMA_VERSION), "schema_version")
    session_id = require_str(data.get("session_id"), "audit_log.session_id")
    workspace_id = require_str(data.get("workspace_id"), "audit_log.workspace_id")
    timestamp = require_str(data.get("timestamp_utc"), "audit_log.timestamp_utc")
    inputs = audit_inputs_from_dict(require_json_object(data.get("inputs"), "audit_log.inputs"))
    proposal = proposal_from_dict(require_json_object(data.get("proposal"), "audit_log.proposal"))
    approved_action = approved_action_from_dict(
        require_json_object(data.get("approved_action"), "audit_log.approved_action")
    )
    response_summary = require_str(data.get("response_summary"), "audit_log.response_summary")
    return AuditLogEntry(
        session_id=session_id,
        workspace_id=workspace_id,
        timestamp_utc=_dt_from_str(timestamp),
        inputs=inputs,
        proposal=proposal,
        approved_action=approved_action,
        response_summary=response_summary,
    )


def audit_inputs_to_dict(inputs: AuditInputs) -> dict[str, object]:
    return {
        "candidate_message": inputs.candidate_message,
        "intent": intent_result_to_dict(inputs.intent),
        "active_stage": inputs.active_stage.value,
        "active_problem_id": inputs.active_problem_id,
    }


def audit_inputs_from_dict(data: JsonObject) -> AuditInputs:
    candidate_message = require_str(data.get("candidate_message"), "audit_inputs.candidate_message")
    intent_raw = require_json_object(data.get("intent"), "audit_inputs.intent")
    intent = intent_from_dict(intent_raw)
    active_stage = require_str(data.get("active_stage"), "audit_inputs.active_stage")
    active_problem_id = require_str(data.get("active_problem_id"), "audit_inputs.active_problem_id")
    stage_parser = EnumParser(ProblemStage, name="audit_inputs.active_stage")
    return AuditInputs(
        candidate_message=candidate_message,
        intent=intent,
        active_stage=stage_parser.parse(active_stage),
        active_problem_id=active_problem_id,
    )


def intent_result_to_dict(intent: IntentResult) -> dict[str, object]:
    return {"label": intent.label.value, "confidence": intent.confidence}


def proposal_to_dict(proposal: Proposal) -> dict[str, object]:
    return {
        "proposed_action": proposal.proposed_action.value,
        "reason": proposal.reason,
        "confidence": proposal.confidence,
        "target_problem_id": proposal.target_problem_id,
        "checkpoint_reference": proposal.checkpoint_reference,
    }


def approved_action_to_dict(action: ApprovedAction) -> dict[str, object]:
    return {
        "approved_action": action.approved_action.value,
        "policy_notes": action.policy_notes,
        "target_problem_id": action.target_problem_id,
    }


def chat_turn_to_dict(turn: ChatTurn) -> dict[str, object]:
    return {
        "speaker": turn.speaker.value,
        "text": turn.text,
        "timestamp_utc": _dt_to_str(turn.timestamp_utc),
    }


def chat_turn_from_dict(data: JsonObject) -> ChatTurn:
    speaker = require_str(data.get("speaker"), "chat_turn.speaker")
    text = require_str(data.get("text"), "chat_turn.text")
    timestamp = require_str(data.get("timestamp_utc"), "chat_turn.timestamp_utc")
    speaker_parser = EnumParser(SpeakerRole, name="chat_turn.speaker")
    return ChatTurn(
        speaker=speaker_parser.parse(speaker),
        text=text,
        timestamp_utc=_dt_from_str(timestamp),
    )


def time_budgets_to_dict(budgets: TimeBudgets) -> dict[str, object]:
    return {
        "total_sec": budgets.total_sec,
        "per_problem_sec": budgets.per_problem_sec,
        "wrap_up_sec": budgets.wrap_up_sec,
    }


def time_budgets_from_dict(data: JsonObject) -> TimeBudgets:
    total_sec = require_int(data.get("total_sec"), "time_budgets.total_sec")
    wrap_up_sec = require_int(data.get("wrap_up_sec"), "time_budgets.wrap_up_sec")
    per_problem_raw = require_json_object(data.get("per_problem_sec"), "time_budgets.per_problem_sec")
    per_problem = {key: require_int(value, f"time_budgets.per_problem_sec.{key}") for key, value in per_problem_raw.items()}
    return TimeBudgets(total_sec=total_sec, per_problem_sec=per_problem, wrap_up_sec=wrap_up_sec)


def help_budget_to_dict(budget: HelpBudget) -> dict[str, object]:
    return {
        "nudges_used": budget.nudges_used,
        "max_nudges": budget.max_nudges,
        "reveals_used": budget.reveals_used,
        "max_reveals": budget.max_reveals,
    }


def help_budget_from_dict(data: JsonObject) -> HelpBudget:
    return HelpBudget(
        nudges_used=require_int(data.get("nudges_used"), "help_budget.nudges_used"),
        max_nudges=require_int(data.get("max_nudges"), "help_budget.max_nudges"),
        reveals_used=require_int(data.get("reveals_used"), "help_budget.reveals_used"),
        max_reveals=require_int(data.get("max_reveals"), "help_budget.max_reveals"),
    )


def problem_state_to_dict(problem: ProblemState) -> dict[str, object]:
    return {
        "stage": problem.stage.value,
        "last_active_time_utc": _dt_to_str(problem.last_active_time_utc),
        "rubric": {key: rubric_item_to_dict(item) for key, item in problem.rubric.items()},
        "counters": problem_counters_to_dict(problem.counters),
        "solution_summary": problem.solution_summary,
        "latest_snapshot_id": problem.latest_snapshot_id,
        "test_status": problem.test_status,
    }


def problem_state_from_dict(data: JsonObject) -> ProblemState:
    stage = require_str(data.get("stage"), "problem.stage")
    last_active = require_str(data.get("last_active_time_utc"), "problem.last_active_time_utc")
    rubric_raw = require_json_object(data.get("rubric"), "problem.rubric")
    rubric = {
        key: rubric_item_from_dict(require_json_object(value, f"problem.rubric.{key}"))
        for key, value in rubric_raw.items()
    }
    counters = problem_counters_from_dict(
        require_json_object(data.get("counters"), "problem.counters")
    )
    stage_parser = EnumParser(ProblemStage, name="problem.stage")
    return ProblemState(
        stage=stage_parser.parse(stage),
        last_active_time_utc=_dt_from_str(last_active),
        rubric=rubric,
        counters=counters,
        solution_summary=optional_str(data.get("solution_summary"), "problem.solution_summary"),
        latest_snapshot_id=optional_str(data.get("latest_snapshot_id"), "problem.latest_snapshot_id"),
        test_status=optional_str(data.get("test_status"), "problem.test_status"),
    )


def problem_counters_to_dict(counters: ProblemCounters) -> dict[str, object]:
    return {
        "clarifying_q_count": counters.clarifying_q_count,
        "probe_count": counters.probe_count,
        "hint_level": counters.hint_level,
    }


def problem_counters_from_dict(data: JsonObject) -> ProblemCounters:
    return ProblemCounters(
        clarifying_q_count=require_int(data.get("clarifying_q_count"), "problem.counters.clarifying_q_count"),
        probe_count=require_int(data.get("probe_count"), "problem.counters.probe_count"),
        hint_level=require_int(data.get("hint_level"), "problem.counters.hint_level"),
    )


def rubric_item_to_dict(item: RubricItem) -> dict[str, object]:
    return {"status": item.status.value, "evidence": list(item.evidence)}


def rubric_item_from_dict(data: JsonObject) -> RubricItem:
    status = require_str(data.get("status"), "rubric.status")
    evidence_raw = require_list(data.get("evidence", []), "rubric.evidence")
    evidence = tuple(require_str(value, "rubric.evidence.item") for value in evidence_raw)
    status_parser = EnumParser(RubricStatus, name="rubric.status")
    return RubricItem(status=status_parser.parse(status), evidence=evidence)


def response_to_dict(response: AgentResponse) -> dict[str, object]:
    return {
        "speak": response.speak,
        "log_summary": response.log_summary,
        "stage_update": None
        if response.stage_update is None
        else {
            "global_stage": response.stage_update.global_stage.value,
            "problem_stage": response.stage_update.problem_stage.value,
            "active_problem_id": response.stage_update.active_problem_id,
        },
        "system_hints": response.system_hints,
    }


def intent_from_dict(data: JsonObject) -> IntentResult:
    label = require_str(data.get("label"), "intent.label")
    confidence = require_float(data.get("confidence"), "intent.confidence")
    label_parser = EnumParser(IntentLabel, name="intent.label")
    return IntentResult(label=label_parser.parse(label), confidence=confidence)


def proposal_from_dict(data: JsonObject) -> Proposal:
    proposed_action = require_str(data.get("proposed_action"), "proposal.proposed_action")
    reason = require_str(data.get("reason"), "proposal.reason")
    confidence = require_float(data.get("confidence"), "proposal.confidence")
    action_parser = EnumParser(ActionType, name="proposal.proposed_action")
    return Proposal(
        proposed_action=action_parser.parse(proposed_action),
        reason=reason,
        confidence=confidence,
        target_problem_id=optional_str(data.get("target_problem_id"), "proposal.target_problem_id"),
        checkpoint_reference=optional_str(data.get("checkpoint_reference"), "proposal.checkpoint_reference"),
    )


def approved_action_from_dict(data: JsonObject) -> ApprovedAction:
    approved_action = require_str(data.get("approved_action"), "approved_action.approved_action")
    policy_notes = require_str(data.get("policy_notes"), "approved_action.policy_notes")
    action_parser = EnumParser(ActionType, name="approved_action.approved_action")
    return ApprovedAction(
        approved_action=action_parser.parse(approved_action),
        policy_notes=policy_notes,
        target_problem_id=optional_str(data.get("target_problem_id"), "approved_action.target_problem_id"),
    )
