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


def require_int(value: object, name: str) -> int:
    if isinstance(value, bool) or not isinstance(value, int):
        raise TypeError(f"{name} must be an integer")
    return value


def require_float(value: object, name: str) -> float:
    if not isinstance(value, (int, float)) or isinstance(value, bool):
        raise TypeError(f"{name} must be a number")
    return float(value)


def require_list(value: object, name: str) -> list[JsonValue]:
    if not isinstance(value, list):
        raise TypeError(f"{name} must be a list")
    return value


def require_bool(value: object, name: str) -> bool:
    if not isinstance(value, bool):
        raise TypeError(f"{name} must be a boolean")
    return value


def require_str_any(data: Mapping[str, JsonValue], *keys: str) -> str:
    """Return the first present string among keys or raise."""
    for key in keys:
        if key in data:
            return require_str(data.get(key), key)
    raise KeyError(f"Missing required key: {'/'.join(keys)}")


def optional_str_any(data: Mapping[str, JsonValue], *keys: str) -> str | None:
    """Return the first present string among keys or None."""
    for key in keys:
        if key in data:
            return require_str(data.get(key), key)
    return None
