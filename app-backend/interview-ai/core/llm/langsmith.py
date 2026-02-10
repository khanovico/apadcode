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
    Apply safe runtime defaults for LangSmith in worker processes.

    Why:
    - LangSmith creates background tracing threads.
    - In short-lived job worker processes, non-daemon tracing threads can emit
      noisy shutdown warnings during process teardown.
    - Setting `LANGSMITH_USE_DAEMON=true` makes those helper threads daemonized.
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


def shutdown_langsmith_tracing() -> None:
    """
    Flush and cleanup LangSmith tracing resources for graceful worker teardown.

    This is best-effort and intentionally tolerant of LangSmith internal API
    differences, because tracing cleanup must never crash worker shutdown.
    """

    if not is_langsmith_enabled():
        return
    try:
        from langsmith import run_helpers
    except Exception:
        logger.warning("LangSmith cleanup skipped: run_helpers unavailable")
        return

    client = getattr(run_helpers, "_CLIENT", None)
    if client is None:
        return

    get_fn = getattr(client, "get", None)
    if not callable(get_fn):
        return

    current = get_fn()
    if current is None:
        return

    try:
        flush = getattr(current, "flush", None)
        if callable(flush):
            flush()
    except Exception:
        logger.exception("LangSmith flush failed during shutdown")

    try:
        cleanup = getattr(current, "cleanup", None)
        if callable(cleanup):
            cleanup()
    except Exception:
        logger.exception("LangSmith cleanup failed during shutdown")
