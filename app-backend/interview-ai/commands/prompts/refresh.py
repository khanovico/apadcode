from __future__ import annotations

import argparse
import asyncio

from core.llm.prompts import refresh_prompt_cache


def _build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(
        prog="python -m commands.prompts.refresh",
        description=(
            "Refresh prompt cache in Redis by deleting cache keys. "
            "If names are given, only those prompts are removed. "
            "If omitted, all cached prompt keys are removed."
        ),
    )
    parser.add_argument(
        "names",
        nargs="*",
        help="Optional prompt names (e.g. agentv2-global agentv2-user-template)",
    )
    return parser


async def _run(names: list[str]) -> int:
    result = await refresh_prompt_cache(names)
    print(f"mode: {result.mode}")
    print(f"requested_keys: {result.requested_keys}")
    print(f"deleted_keys: {result.deleted_keys}")
    return 0


def main() -> int:
    parser = _build_parser()
    args = parser.parse_args()
    return asyncio.run(_run(args.names))


if __name__ == "__main__":
    raise SystemExit(main())
