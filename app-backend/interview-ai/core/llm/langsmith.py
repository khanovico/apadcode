from __future__ import annotations

import logging
import os
from typing import Any, Callable, TypeVar

logger = logging.getLogger(__name__)

F = TypeVar("F", bound=Callable[..., Any])


def is_langsmith_enabled() -> bool:
    """
    Decide whether LangSmith tracing is enabled by environment.

    Supported flags (any true-like value enables tracing):
    - LANGCHAIN_TRACING_V2
    - LANGSMITH_TRACING
    """
    for key in ("LANGCHAIN_TRACING_V2", "LANGSMITH_TRACING"):
        value = os.getenv(key)
        if value and value.strip().lower() in ("1", "true", "yes", "on"):
            return True
    return False


def _apply_runtime_defaults() -> None:
    """
    Apply minimal LangSmith runtime defaults for worker safety.

    Setting daemon mode prevents non-daemon tracing helper threads from
    blocking process teardown in short-lived LiveKit job workers.
    """
    os.environ.setdefault("LANGSMITH_USE_DAEMON", "true")


def traceable(*, name: str) -> Callable[[F], F]:
    """
    Wrap a function with LangSmith tracing when available.

    This decorator degrades gracefully when LangSmith is not installed or
    tracing is disabled; in that case it returns the original function.
    """
    if not is_langsmith_enabled():
        def _noop(func: F) -> F:
            return func
        return _noop
    _apply_runtime_defaults()
    try:
        from langsmith import traceable as langsmith_traceable
    except Exception:
        logger.warning("LangSmith is enabled but not installed; tracing disabled")
        def _noop(func: F) -> F:
            return func
        return _noop
    return langsmith_traceable(name=name)


def wrap_openai_client(client: object) -> object:
    """
    Wrap an OpenAI client with LangSmith hooks when available.

    This keeps instrumentation centralized and avoids leaking LangSmith
    imports into business logic.
    """
    if not is_langsmith_enabled():
        return client
    _apply_runtime_defaults()
    try:
        from langsmith.wrappers import wrap_openai
    except Exception:
        logger.warning("LangSmith is enabled but wrappers are unavailable")
        return client
    return wrap_openai(client)
