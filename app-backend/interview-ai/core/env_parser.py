from __future__ import annotations

import logging
import os

logger = logging.getLogger(__name__)


class EnvParser:
    """
    Typed environment variable parser used across interview-ai core modules.

    Why this exists:
    - Keeps env parsing behavior consistent across modules.
    - Provides a single place for defaulting + validation rules.
    - Avoids repeated helper functions in feature-specific files.

    Design choices:
    - All methods are static so callers can use this utility without
      instantiating state.
    - Invalid values fall back to the provided default and emit a warning.
      This keeps startup resilient while still making config issues visible.
    """

    @staticmethod
    def str(name: str, default: str) -> str:
        """
        Return a trimmed string value or the fallback default.

        Empty strings (after trim) are treated as missing and fall back.
        """
        value = os.getenv(name)
        return value.strip() if value and value.strip() else default

    @staticmethod
    def float(name: str, default: float) -> float:
        """
        Parse a float env var with fallback on missing/invalid values.
        """
        value = os.getenv(name)
        if not value:
            return default
        try:
            return float(value)
        except ValueError:
            logger.warning("%s is not a valid float, using default", name)
            return default

    @staticmethod
    def int(name: str, default: int) -> int:
        """
        Parse an integer env var with fallback on missing/invalid values.
        """
        value = os.getenv(name)
        if not value:
            return default
        try:
            return int(value)
        except ValueError:
            logger.warning("%s is not a valid int, using default", name)
            return default

    @staticmethod
    def bool(name: str, default: bool) -> bool:
        """
        Parse a boolean env var with fallback on missing/invalid values.

        Accepted truthy values: `1`, `true`, `yes`, `y`, `on`.
        Accepted falsy values: `0`, `false`, `no`, `n`, `off`.
        """
        value = os.getenv(name)
        if value is None:
            return default
        normalized = value.strip().lower()
        if normalized in {"1", "true", "yes", "y", "on"}:
            return True
        if normalized in {"0", "false", "no", "n", "off"}:
            return False
        logger.warning("%s is not a valid bool, using default", name)
        return default
