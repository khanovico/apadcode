from __future__ import annotations

from dataclasses import dataclass, replace
from datetime import datetime, timezone

from agentv2.contracts.enums import GlobalStage, ProblemStage, RubricStatus
from agentv2.contracts.messages import ChatTurn


@dataclass(frozen=True, slots=True)
class TimeBudgets:
    total_sec: int
    per_problem_sec: dict[str, int]
    wrap_up_sec: int


@dataclass(frozen=True, slots=True)
class HelpBudget:
    nudges_used: int
    max_nudges: int
    reveals_used: int
    max_reveals: int


@dataclass(frozen=True, slots=True)
class RubricItem:
    status: RubricStatus
    evidence: tuple[str, ...]


@dataclass(frozen=True, slots=True)
class ProblemCounters:
    clarifying_q_count: int
    probe_count: int
    hint_level: int


@dataclass(frozen=True, slots=True)
class ProblemState:
    stage: ProblemStage
    last_active_time_utc: datetime
    rubric: dict[str, RubricItem]
    counters: ProblemCounters
    solution_summary: str | None = None
    latest_snapshot_id: str | None = None
    test_status: str | None = None


@dataclass(frozen=True, slots=True)
class SessionState:
    session_id: str
    workspace_id: str
    time_started_utc: datetime
    time_elapsed_sec: int
    active_problem_id: str
    active_stage: ProblemStage
    global_stage: GlobalStage
    time_budgets: TimeBudgets
    help_budget: HelpBudget
    rubric_global: dict[str, RubricItem]
    problems: dict[str, ProblemState]
    chat_ctx: tuple[ChatTurn, ...]


@dataclass(frozen=True, slots=True)
class SessionDefaults:
    total_sec: int = 3600
    per_problem_sec: int = 1600
    wrap_up_sec: int = 400
    max_nudges: int = 3
    max_reveals: int = 0

    @staticmethod
    def initial(
        session_id: str,
        *,
        workspace_id: str,
        default_problem_id: str,
        now_utc: datetime | None = None,
        defaults: "SessionDefaults | None" = None,
    ) -> "SessionState":
        now = now_utc or datetime.now(timezone.utc)
        defaults = defaults or SessionDefaults()
        problem_state = ProblemState(
            stage=ProblemStage.PROBLEM_EXPLANATION,
            last_active_time_utc=now,
            rubric={},
            counters=ProblemCounters(
                clarifying_q_count=0,
                probe_count=0,
                hint_level=0,
            ),
        )
        return SessionState(
            session_id=session_id,
            workspace_id=workspace_id,
            time_started_utc=now,
            time_elapsed_sec=0,
            active_problem_id=default_problem_id,
            active_stage=ProblemStage.PROBLEM_EXPLANATION,
            global_stage=GlobalStage.INTRO,
            time_budgets=TimeBudgets(
                total_sec=defaults.total_sec,
                per_problem_sec={default_problem_id: defaults.per_problem_sec},
                wrap_up_sec=defaults.wrap_up_sec,
            ),
            help_budget=HelpBudget(
                nudges_used=0,
                max_nudges=defaults.max_nudges,
                reveals_used=0,
                max_reveals=defaults.max_reveals,
            ),
            rubric_global={},
            problems={default_problem_id: problem_state},
            chat_ctx=tuple(),
        )

    def append_chat_turn(self, turn: ChatTurn, *, max_turns: int) -> "SessionState":
        turns = list(self.chat_ctx)
        turns.append(turn)
        if len(turns) > max_turns:
            turns = turns[-max_turns:]
        return replace(self, chat_ctx=tuple(turns))
