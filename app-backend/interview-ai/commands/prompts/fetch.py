from __future__ import annotations

import argparse
import asyncio
import json
from collections.abc import Mapping, Sequence

from core.llm.prompts import fetch_prompt_for_inspection


def _to_pretty_text(value: object) -> str:
    """
    Convert prompt object into operator-readable text.

    Rendering priority:
    1. `pretty_repr()` if the object provides it.
    2. JSON pretty print for basic Mapping/Sequence payloads.
    3. fallback `repr(obj)` for opaque classes.
    """

    pretty = getattr(value, "pretty_repr", None)
    if callable(pretty):
        try:
            rendered = pretty()
            if isinstance(rendered, str) and rendered.strip():
                return rendered
        except Exception:
            pass

    if isinstance(value, Mapping):
        try:
            return json.dumps(_to_jsonable(value), indent=2, ensure_ascii=False)
        except Exception:
            return repr(value)

    if isinstance(value, Sequence) and not isinstance(value, (str, bytes, bytearray)):
        try:
            return json.dumps(_to_jsonable(value), indent=2, ensure_ascii=False)
        except Exception:
            return repr(value)

    return repr(value)


def _to_jsonable(value: object) -> object:
    if isinstance(value, Mapping):
        data: dict[str, object] = {}
        for key, item in value.items():
            data[str(key)] = _to_jsonable(item)
        return data
    if isinstance(value, Sequence) and not isinstance(value, (str, bytes, bytearray)):
        return [_to_jsonable(item) for item in value]
    if isinstance(value, (str, int, float, bool)) or value is None:
        return value
    return repr(value)


def _build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(
        prog="python -m commands.prompts.fetch",
        description=(
            "Fetch one prompt for inspection. Reads Redis cache first; on miss "
            "pulls from LangSmith without writing to Redis."
        ),
    )
    parser.add_argument("name", type=str, help="Prompt name (e.g. agentv2-opening)")
    return parser


async def _run(name: str) -> int:
    result = await fetch_prompt_for_inspection(name)
    text = _to_pretty_text(result.prompt)
    print(f"prompt_name: {result.prompt_name}")
    print(f"source: {result.source}")
    print(f"redis_cache_key: {result.cache_key}")
    print("decoded_prompt:")
    print(text)
    return 0


def main() -> int:
    parser = _build_parser()
    args = parser.parse_args()
    return asyncio.run(_run(args.name))


if __name__ == "__main__":
    raise SystemExit(main())
