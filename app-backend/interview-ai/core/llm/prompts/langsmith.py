from __future__ import annotations

import base64
import logging
import os
import pickle
from dataclasses import dataclass, field
from typing import Mapping, Sequence

from core.env_parser import EnvParser
from core.llm.prompts.base import PromptProvider, RenderedPrompt
from core.redis import AsyncRedisClient, get_shared_async_client

logger = logging.getLogger(__name__)
PROMPT_CACHE_TTL_SECONDS = EnvParser.int("AGENTV2_PROMPT_CACHE_TTL_SECONDS", 300)
PROMPT_CACHE_KEY_PREFIX = "prompts"


@dataclass(slots=True)
class LangSmithPromptProvider(PromptProvider):
    """
    Prompt provider backed by the LangSmith prompt registry.

    Role in the AgentV2 pipeline:
    - Fetches a named prompt from LangSmith.
    - Applies runtime variables to render that prompt.
    - Normalizes the rendered output into `RenderedPrompt(system, user)`.

    Why this provider exists:
    - Keeps prompt storage/versioning outside the codebase.
    - Gives a single integration point for all prompt rendering.
    - Prevents LangSmith-specific logic from leaking into interviewer code.

    Supported prompt shapes after render:
    - Raw string -> treated as user prompt with empty system prompt.
    - Mapping with keys `system` + `user` (or `prompt` as user fallback).
    - Mapping with `messages` list where each item contains `role` + `content`.

    Error behavior:
    - Raises `RuntimeError` when LangSmith package or API key is missing.
    - Raises `ValueError` when a prompt shape cannot be normalized.

    Cache behavior:
    - Uses Redis as a shared per-worker prompt cache.
    - Cache key format is `prompts:{prompt_name}`.
    - On cache miss, pulls from LangSmith, stores in Redis with TTL, then renders.
    - On cache failure, falls back to direct LangSmith pull (no hard failure).
    """
    # Lazily initialized LangSmith client. Kept as object to avoid importing
    # LangSmith types at module import time.
    _client: object = field(default=None, init=False, repr=False)

    async def render(self, *, prompt_name: str, variables: Mapping[str, str]) -> RenderedPrompt:
        """
        Pull and render a prompt from LangSmith.

        Args:
        - prompt_name: LangSmith prompt identifier (e.g. `agentv2-global`).
        - variables: runtime variables injected into the prompt template.

        Returns:
        - `RenderedPrompt` with normalized `system` and `user` text.

        Lifecycle:
        1. Pull prompt definition from registry.
        2. Render prompt with provided variables.
        3. Normalize output into `RenderedPrompt`.
        """
        prompt = await self._get_cached_prompt(prompt_name)
        if prompt is None:
            prompt = self._pull_prompt(prompt_name)
            await self._set_cached_prompt(prompt_name, prompt)
        try:
            return self._render_prompt(prompt, variables)
        except KeyError as exc:
            missing = exc.args[0] if exc.args else "unknown"
            raise ValueError(
                f"LangSmith prompt '{prompt_name}' requires missing variable "
                f"'{missing}'. Provided keys: {sorted(variables.keys())}"
            ) from exc

    async def read_cached_prompt(self, prompt_name: str) -> object | None:
        """
        Read cached prompt object from Redis without touching LangSmith.

        This is a reusable administrative/helper entrypoint used by commands
        and API handlers that need cache introspection behavior.
        """
        return await self._get_cached_prompt(prompt_name)

    def pull_prompt(self, prompt_name: str) -> object:
        """
        Pull prompt directly from LangSmith without writing to cache.

        This is intentionally separate from `render(...)` so operational flows
        can inspect prompt contents without mutating Redis state.
        """
        return self._pull_prompt(prompt_name)

    @staticmethod
    def cache_key(prompt_name: str) -> str:
        """
        Return the canonical Redis cache key for a prompt name.
        """
        return LangSmithPromptProvider._cache_key(prompt_name)

    @staticmethod
    async def list_cached_prompt_keys() -> list[str]:
        """
        List all prompt cache keys stored in Redis (`prompts:*`).
        """
        client = await LangSmithPromptProvider._get_prompt_cache_client()
        if client is None:
            return []

        keys: list[str] = []
        cursor = 0
        pattern = f"{PROMPT_CACHE_KEY_PREFIX}:*"
        while True:
            cursor, batch = await client.scan(cursor=cursor, match=pattern, count=500)
            for item in batch:
                if isinstance(item, bytes):
                    keys.append(item.decode("utf-8"))
                elif isinstance(item, str):
                    keys.append(item)
            if cursor == 0:
                break
        return keys

    @staticmethod
    async def delete_cached_prompt_keys(keys: Sequence[str]) -> int:
        """
        Delete provided prompt cache keys and return deleted count.
        """
        normalized = [key.strip() for key in keys if key.strip()]
        if not normalized:
            return 0
        client = await LangSmithPromptProvider._get_prompt_cache_client()
        if client is None:
            return 0
        deleted = await client.delete(*normalized)
        return int(deleted)

    def _pull_prompt(self, prompt_name: str) -> object:
        """
        Fetch a prompt definition from LangSmith registry.

        This method performs lazy setup of the LangSmith client and validates
        that an API key is present before any network call is attempted.
        """
        try:
            from langsmith import Client
        except Exception as exc:
            raise RuntimeError("LangSmith is not installed") from exc
            
        api_key = os.getenv("LANGCHAIN_API_KEY") or os.getenv("LANGSMITH_API_KEY")
        if not api_key:
            raise RuntimeError("LangSmith API key is missing")
        if self._client is None:
            self._client = Client()

        try:
            return self._client.pull_prompt(prompt_name)
        except Exception as exc:
            logger.exception("Failed to pull LangSmith prompt: %s", prompt_name)
            raise RuntimeError(f"Failed to pull LangSmith prompt: {prompt_name}") from exc

    async def _get_cached_prompt(self, prompt_name: str) -> object | None:
        """
        Load a cached prompt object from Redis.

        Cache payload format:
        - base64-encoded pickle bytes of the pulled prompt object.

        If cache lookup or deserialization fails, returns None so the caller
        can fetch directly from LangSmith.
        """
        client = await self._get_prompt_cache_client()
        if client is None:
            return None
        try:
            payload = await client.get(self._cache_key(prompt_name))
            if payload is None:
                return None
            if not isinstance(payload, str):
                return None
            return pickle.loads(base64.b64decode(payload.encode("ascii")))
        except Exception:
            logger.exception("Failed to read cached prompt: %s", prompt_name)
            return None

    async def _set_cached_prompt(self, prompt_name: str, prompt: object) -> None:
        """
        Store a pulled prompt object in Redis with TTL.

        Serialization uses pickle for broad compatibility with LangSmith
        prompt object types. Failures are logged but do not interrupt flow.
        """
        client = await self._get_prompt_cache_client()
        if client is None:
            return
        try:
            encoded = base64.b64encode(pickle.dumps(prompt)).decode("ascii")
            await client.set(
                self._cache_key(prompt_name),
                encoded,
                ex=PROMPT_CACHE_TTL_SECONDS,
            )
        except Exception:
            logger.exception("Failed to cache prompt: %s", prompt_name)

    @staticmethod
    def _cache_key(prompt_name: str) -> str:
        """Build namespaced Redis key for cached prompt objects (`prompts:{name}`)."""
        key = prompt_name.strip()
        if not key:
            raise ValueError("prompt_name cannot be empty")
        return f"{PROMPT_CACHE_KEY_PREFIX}:{key}"

    @staticmethod
    async def _get_prompt_cache_client() -> AsyncRedisClient | None:
        """
        Return a shared async Redis client for prompt caching.

        This is process-global and lazily initialized once so every session
        handled by the same worker process reuses the same Redis connection.
        """
        try:
            return await get_shared_async_client(decode_responses=True)
        except Exception:
            logger.exception("Failed to initialize Redis prompt cache client")
            return None

    def _render_prompt(self, prompt: object, variables: Mapping[str, str]) -> RenderedPrompt:
        """
        Render a pulled prompt object with runtime variables.

        Supported strategy:
        - If object has `format(...)`, call it with variables.
        - Else if object exposes `messages`, parse messages directly.
        - Otherwise raise `ValueError`.
        """
        if hasattr(prompt, "format"):
            rendered = prompt.format(**variables)
            return self._normalize_rendered(rendered)
        if hasattr(prompt, "messages"):
            messages = getattr(prompt, "messages")
            return self._from_messages(messages)
        raise ValueError("Unsupported LangSmith prompt format")

    def _normalize_rendered(self, rendered: object) -> RenderedPrompt:
        """
        Normalize rendered prompt output into `RenderedPrompt`.

        Accepted inputs:
        - `str`: interpreted as user text with empty system prompt.
        - `Mapping`: supports:
          - `system` + `user` keys, or
          - `system` + `prompt` keys, or
          - `messages` list for role/content extraction.
        """
        if isinstance(rendered, str):
            return RenderedPrompt(system="", user=rendered)
        if isinstance(rendered, Mapping):
            system = rendered.get("system")
            user = rendered.get("user") or rendered.get("prompt")
            if isinstance(system, str) and isinstance(user, str):
                return RenderedPrompt(system=system, user=user)
            messages = rendered.get("messages")
            return self._from_messages(messages)
        raise ValueError("Rendered prompt is not usable")

    def _from_messages(self, messages: object) -> RenderedPrompt:
        """
        Build `RenderedPrompt` from a message list.

        Expected list item shape:
        - Mapping with `role` and `content` string fields.

        Extraction rules:
        - Last seen `system` content becomes system prompt.
        - Last seen `user` content becomes user prompt.
        - Non-matching entries are ignored.
        - User content is required; system content is optional.
        """
        if not isinstance(messages, Sequence):
            raise ValueError("Prompt messages must be a list")
        system = ""
        user = ""
        for item in messages:
            if not isinstance(item, Mapping):
                continue
            role = item.get("role")
            content = item.get("content")
            if not isinstance(role, str) or not isinstance(content, str):
                continue
            if role == "system":
                system = content
            elif role == "user":
                user = content
        if not user:
            raise ValueError("Prompt messages missing user content")
        return RenderedPrompt(system=system, user=user)
