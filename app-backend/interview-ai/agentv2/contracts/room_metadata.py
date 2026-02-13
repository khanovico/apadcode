from __future__ import annotations

import json
from dataclasses import dataclass

from agentv2.contracts.json_types import (
    optional_str,
    optional_str_any,
    require_json_object,
    require_list,
    require_str,
)


@dataclass(frozen=True, slots=True)
class ProblemSample:
    """
    Example I/O pair from room metadata.

    This is a minimal representation used for opening context and
    should not be confused with full test case payloads.
    """
    input: str
    output: str

    @staticmethod
    def from_json(data: object) -> "ProblemSample":
        obj = require_json_object(data, "problem_sample")
        return ProblemSample(
            input=require_str(obj.get("input"), "sample.input"),
            output=require_str(obj.get("output"), "sample.output"),
        )


@dataclass(frozen=True, slots=True)
class ActiveProblemDetails:
    """
    Active problem details embedded in LiveKit room metadata.

    This mirrors the JoinProblem payload used by panel backend,
    but keeps fields optional so the greeting logic can degrade
    gracefully when metadata is incomplete.
    """
    problem_id: str
    title: str | None
    description: str | None
    difficulty: str | None
    input_spec: str | None
    output_spec: str | None
    constraints: str | None
    samples: tuple[ProblemSample, ...]

    @staticmethod
    def from_room_metadata(metadata: str | None) -> "ActiveProblemDetails | None":
        """
        Parse active problem details from the room metadata JSON string.

        Returns None when metadata is missing or does not contain a valid
        problem id. This keeps greeting generation defensive and avoids
        crashing the LiveKit session on malformed metadata.
        """
        if not metadata:
            return None
        try:
            data = require_json_object(json.loads(metadata), "room.metadata")
        except Exception:
            return None

        raw_problem_id = data.get("id") or data.get("problem_id")
        if not isinstance(raw_problem_id, str) or not raw_problem_id.strip():
            return None
        problem_id = raw_problem_id.strip()

        title = optional_str(data.get("title"), "title")
        description = optional_str(data.get("description"), "description")
        difficulty = optional_str(data.get("difficulty"), "difficulty")
        constraints = optional_str(data.get("constraints"), "constraints")
        input_spec = optional_str_any(data, "inputSpec", "input_spec")
        output_spec = optional_str_any(data, "outputSpec", "output_spec")

        samples: list[ProblemSample] = []
        raw_samples = data.get("samples")
        if raw_samples is not None:
            try:
                for item in require_list(raw_samples, "samples"):
                    samples.append(ProblemSample.from_json(item))
            except Exception:
                samples = []

        return ActiveProblemDetails(
            problem_id=problem_id,
            title=title,
            description=description,
            difficulty=difficulty,
            input_spec=input_spec,
            output_spec=output_spec,
            constraints=constraints,
            samples=tuple(samples),
        )
