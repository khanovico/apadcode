from __future__ import annotations

from typing import Protocol, TypeVar

T = TypeVar("T")


class ValueParser(Protocol[T]):
    def parse(self, value: object) -> T:
        ...


class EnumParser(ValueParser[T]):
    def __init__(self, enum_cls: type[T], *, name: str):
        self._enum_cls = enum_cls
        self._name = name

    def parse(self, value: object) -> T:
        if not isinstance(value, str):
            raise TypeError(f"{self._name} must be a string")
        return self._enum_cls(value)
