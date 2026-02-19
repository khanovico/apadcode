from __future__ import annotations

from pydantic import BaseModel, ConfigDict, Field, model_validator

from agentv2.contracts import ActionType, ProblemStage


class LLMCriteriaEvaluationModel(BaseModel):
    """
    Pydantic schema for one criterion evaluation block from LLM output.

    This mirrors the target contract:
    - `evaluated` always required.
    - `score` and `reason` required only when evaluated=True.
    """

    evaluated: bool = Field(
        description=(
            "Whether this turn produced a meaningful evaluation signal for this "
            "criterion."
        )
    )
    score: float | None = Field(
        default=None,
        description=(
            "Evaluation score for this criterion on this turn. Required when "
            "evaluated=true."
        ),
    )
    reason: str | None = Field(
        default=None,
        description=(
            "Evidence explaining why this score was assigned. Required when "
            "evaluated=true."
        ),
    )
    model_config = ConfigDict(extra="forbid")

    @model_validator(mode="after")
    def validate_dependencies(self) -> "LLMCriteriaEvaluationModel":
        if self.evaluated and self.score is None:
            raise ValueError("score is required when evaluated=true")
        if self.evaluated and (self.reason is None or not self.reason.strip()):
            raise ValueError("reason is required when evaluated=true")
        return self


class LLMCriteriaEvaluationEntryModel(LLMCriteriaEvaluationModel):
    """
    One criteria-evaluation entry for structured LLM output.

    OpenAI structured output is more reliable with explicit arrays of objects
    than dynamic map keys (`dict[str, ...]`). We therefore model rubric
    evaluation as a list where each item carries its criterion name.
    """

    criterion: str = Field(
        min_length=1,
        description=(
            "Scoring criterion key this evaluation refers to. Must match one of "
            "the configured scoring criteria."
        ),
    )


class LLMToolArgumentEntryModel(BaseModel):
    """
    One tool-argument key/value pair.

    Why this array shape is used:
    - It is schema-stable for OpenAI strict structured output.
    - It remains generic as new tools and argument keys are added.
    - Runtime still reconstructs a JSON-object argument map per tool.
    """

    key: str = Field(
        min_length=1,
        description=(
            "Argument key name for this tool call."
        ),
    )
    value: bool | int | float | str | None = Field(
        default=None,
        description=(
            "Argument value for this key. Primitive JSON values only."
        ),
    )
    model_config = ConfigDict(extra="forbid")


class LLMToolCallModel(BaseModel):
    """
    Structured tool call emitted by the LLM for side-effect actions.
    """

    name: str = Field(
        min_length=1,
        description=(
            "Tool name to invoke. Must be one of the tools listed in the "
            "current stage prompt."
        ),
    )
    arguments: list[LLMToolArgumentEntryModel] = Field(
        default_factory=list,
        description=(
            "Tool argument entries. Convert this list into an argument object "
            "using each item's `key` and `value`."
        ),
    )
    model_config = ConfigDict(extra="forbid")

    def arguments_as_object(self) -> dict[str, object]:
        """
        Reconstruct tool arguments as a JSON-object map.

        This keeps duplicate-key validation close to tool-call schema parsing
        so caller code can consume one canonical argument object.
        """
        raw_arguments: dict[str, object] = {}
        for argument in self.arguments:
            if argument.key in raw_arguments:
                raise ValueError(
                    "tool_calls contains duplicate argument key: "
                    f"{self.name}.{argument.key}"
                )
            raw_arguments[argument.key] = argument.value
        return raw_arguments


class LLMInterviewerStructuredOutputModel(BaseModel):
    """
    Strict schema for LLM interviewer output across AgentV2 turns.

    This is passed directly into OpenAI `chat.completions.parse(...)` as the
    required response format so output validation happens at API boundary.
    """

    # Keep confidence ahead of script so the first emitted fields encode
    # "should speak now" intent before the actual utterance text.
    should_speak_confidence: float = Field(
        ge=0.0,
        le=1.0,
        description=(
            "Confidence that the agent should speak the proposed script now "
            "(0.0 to 1.0)."
        ),
    )
    speak_script: str = Field(
        min_length=1,
        description=(
            "Natural language utterance to speak to the candidate for this turn."
        ),
    )
    reasoning: str = Field(
        min_length=1,
        description=(
            "Internal decision rationale for this turn. Explain why the chosen "
            "action is appropriate given the current stage, candidate input, and "
            "problem context."
        ),
    )
    action: ActionType = Field(
        description=(
            "Action label selected for this turn. Must align with stage rules "
            "and available action taxonomy."
        )
    )
    criteria_evaluation: list[LLMCriteriaEvaluationEntryModel] = Field(
        default_factory=list,
        description=(
            "Per-criterion evaluation entries. Include only criteria that can "
            "be evaluated from current turn context. Each entry's `criterion` "
            "must be one of the configured scoring criteria."
        )
    )
    tool_calls: list[LLMToolCallModel] = Field(
        default_factory=list,
        description=(
            "Optional list of tool calls to invoke this turn. Each call must "
            "use a tool listed in the current stage prompt."
        ),
    )
    next_stage_proposal: ProblemStage = Field(
        description=(
            "Proposed next problem stage after this turn based on current "
            "interaction and progression."
        )
    )
    model_config = ConfigDict(extra="forbid")
