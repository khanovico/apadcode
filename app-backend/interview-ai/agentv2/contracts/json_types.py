from __future__ import annotations

from collections.abc import Mapping, Sequence
from typing import TypeAlias, cast

JsonPrimitive: TypeAlias = str | int | float | bool | None
JsonValue: TypeAlias = JsonPrimitive | Mapping[str, "JsonValue"] | Sequence["JsonValue"]
JsonObject: TypeAlias = Mapping[str, JsonValue]


def require_json_object(value: object, name: str) -> JsonObject:
    if not isinstance(value, Mapping):
        raise TypeError(f"{name} must be a JSON object")
    for key in value.keys():
        if not isinstance(key, str):
            raise TypeError(f"{name} must have string keys")
    return cast(JsonObject, value)


def require_str(value: object, name: str) -> str:
    if not isinstance(value, str):
        raise TypeError(f"{name} must be a string")
    return value


def optional_str(value: object, name: str) -> str | None:
    if value is None:
        return None
    return require_str(value, name)
