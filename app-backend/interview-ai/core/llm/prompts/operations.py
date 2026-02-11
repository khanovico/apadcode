from __future__ import annotations

from dataclasses import dataclass
from typing import Sequence

from core.llm.prompts.langsmith import LangSmithPromptProvider


@dataclass(frozen=True, slots=True)
class PromptFetchResult:
    """
    Shared fetch result used by both command-line and API layers.

    Attributes:
    - prompt_name: logical prompt identifier requested by caller.
    - source: prompt source (`redis` or `langsmith`).
    - cache_key: canonical Redis key (`prompts:{name}`).
    - prompt: decoded prompt object.
    """

    prompt_name: str
    source: str
    cache_key: str
    prompt: object


@dataclass(frozen=True, slots=True)
class PromptRefreshResult:
    """
    Shared cache-refresh result used by both command-line and API layers.

    Attributes:
    - mode: `targeted` when specific names were provided, `all` otherwise.
    - requested_keys: number of cache keys requested for deletion.
    - deleted_keys: number of keys Redis reports as deleted.
    """

    mode: str
    requested_keys: int
    deleted_keys: int


async def fetch_prompt_for_inspection(
    prompt_name: str,
    *,
    provider: LangSmithPromptProvider | None = None,
) -> PromptFetchResult:
    """
    Fetch one prompt for inspection with Redis-first behavior.

    Behavior:
    - Read from Redis cache first.
    - On cache miss, pull from LangSmith.
    - Do not write cache on miss.
    """

    prompt_provider = provider or LangSmithPromptProvider()
    cache_key = prompt_provider.cache_key(prompt_name)
    prompt = await prompt_provider.read_cached_prompt(prompt_name)
    if prompt is not None:
        return PromptFetchResult(
            prompt_name=prompt_name,
            source="redis",
            cache_key=cache_key,
            prompt=prompt,
        )

    pulled = prompt_provider.pull_prompt(prompt_name)
    return PromptFetchResult(
        prompt_name=prompt_name,
        source="langsmith",
        cache_key=cache_key,
        prompt=pulled,
    )


async def refresh_prompt_cache(
    prompt_names: Sequence[str] | None = None,
    *,
    provider: LangSmithPromptProvider | None = None,
) -> PromptRefreshResult:
    """
    Refresh prompt cache by deleting cached keys.

    Behavior:
    - If names provided: delete only `prompts:{name}` keys.
    - If omitted: delete all keys matching `prompts:*`.
    """

    prompt_provider = provider or LangSmithPromptProvider()
    if prompt_names:
        keys = [prompt_provider.cache_key(name) for name in prompt_names if name.strip()]
        deleted = await prompt_provider.delete_cached_prompt_keys(keys)
        return PromptRefreshResult(
            mode="targeted",
            requested_keys=len(keys),
            deleted_keys=deleted,
        )

    keys = await prompt_provider.list_cached_prompt_keys()
    deleted = await prompt_provider.delete_cached_prompt_keys(keys)
    return PromptRefreshResult(
        mode="all",
        requested_keys=len(keys),
        deleted_keys=deleted,
    )

