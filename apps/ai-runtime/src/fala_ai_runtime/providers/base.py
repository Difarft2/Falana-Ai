"""Provider-agnostic contract and configuration for AI runtime providers."""

from __future__ import annotations

import re
from abc import ABC, abstractmethod
from dataclasses import dataclass, field
from typing import Any
from urllib.parse import urlsplit

PROVIDER_NAME_RE = re.compile(r"^[a-z][a-z0-9_-]{1,47}$")
# Provider policy may only reference dedicated provider key variables. It must
# never be able to resolve unrelated runtime secrets such as the internal
# service token or database URL.
PROVIDER_API_KEY_ENV_RE = re.compile(r"^FALA_PROVIDER_[A-Z0-9_]{1,48}$")
SUPPORTED_KINDS = {"echo", "openai_compatible"}
_PROVIDER_FIELDS = {
    "name",
    "kind",
    "models",
    "base_url",
    "api_key_env",
    "enabled",
    "priority",
}


def validate_provider_name(value: str) -> str:
    if not isinstance(value, str) or not PROVIDER_NAME_RE.match(value.strip()):
        raise ValueError("provider name must be lowercase letters, digits, _ or -")
    return value.strip()


def validate_api_key_env(value: str) -> str:
    value = value.strip()
    if value and not PROVIDER_API_KEY_ENV_RE.match(value):
        raise ValueError(
            "api_key_env must start with FALA_PROVIDER_ and contain only "
            "uppercase letters, digits, or underscores"
        )
    return value


def validate_base_url(value: str) -> str:
    value = value.strip().rstrip("/")
    if not value:
        return ""
    if len(value) > 500:
        raise ValueError("base_url must be at most 500 characters")
    parsed = urlsplit(value)
    if parsed.scheme.lower() not in {"http", "https"} or not parsed.hostname:
        raise ValueError("base_url must be a valid http(s) URL")
    if parsed.username is not None or parsed.password is not None:
        raise ValueError("base_url must not contain embedded credentials")
    if parsed.query or parsed.fragment:
        raise ValueError("base_url must not contain a query string or fragment")
    return value


class ProviderError(Exception):
    """Sanitized provider failure that is safe to expose to the core."""

    def __init__(
        self,
        message: str,
        *,
        code: str = "provider_error",
        status_code: int | None = None,
        retryable: bool = False,
        retry_after: float | None = None,
    ) -> None:
        super().__init__(message)
        self.message = message
        self.code = code
        self.status_code = status_code
        self.retryable = retryable
        self.retry_after = retry_after


@dataclass(frozen=True)
class ProviderConfig:
    """Non-secret provider configuration. Secrets are read from the environment."""

    name: str
    kind: str
    models: tuple[str, ...] = ("default",)
    base_url: str = ""
    api_key_env: str = ""
    enabled: bool = True
    priority: int = 100

    @classmethod
    def from_dict(cls, raw: dict[str, Any]) -> ProviderConfig:
        if not isinstance(raw, dict):
            raise ValueError("provider definition must be a JSON object")
        unknown = sorted(set(raw) - _PROVIDER_FIELDS)
        if unknown:
            raise ValueError(
                "provider definition contains unsupported field(s): " + ", ".join(unknown)
            )
        name = validate_provider_name(raw.get("name", ""))
        kind = str(raw.get("kind", "")).strip()
        if kind not in SUPPORTED_KINDS:
            raise ValueError(f"unsupported provider kind for {name}: {kind}")
        models_raw = raw.get("models") or ["default"]
        if (
            not isinstance(models_raw, list)
            or not models_raw
            or len(models_raw) > 32
            or not all(isinstance(m, str) and m.strip() and len(m) <= 120 for m in models_raw)
        ):
            raise ValueError(f"provider {name} models must be a non-empty list of strings")
        priority = raw.get("priority", 100)
        if (
            isinstance(priority, bool)
            or not isinstance(priority, int)
            or priority < 0
            or priority > 1000
        ):
            raise ValueError(f"provider {name} priority must be 0-1000")
        enabled = raw.get("enabled", True)
        if not isinstance(enabled, bool):
            raise ValueError(f"provider {name} enabled must be a boolean")
        base_url = validate_base_url(str(raw.get("base_url", "")))
        api_key_env = validate_api_key_env(str(raw.get("api_key_env", "")))
        if kind == "openai_compatible" and (not base_url or not api_key_env):
            raise ValueError(
                f"provider {name} requires base_url and api_key_env for openai_compatible"
            )
        return cls(
            name=name,
            kind=kind,
            models=tuple(m.strip() for m in models_raw),
            base_url=base_url,
            api_key_env=api_key_env,
            enabled=enabled,
            priority=priority,
        )


@dataclass
class ProviderCompletion:
    """Result of a single provider completion."""

    content: str
    provider: str
    model: str
    usage: dict[str, Any] = field(default_factory=dict)


@dataclass(frozen=True)
class ChatMessage:
    """A normalized chat message."""

    role: str
    content: str


class BaseProvider(ABC):
    """Contract implemented by each provider integration."""

    config: ProviderConfig

    @abstractmethod
    async def complete(
        self,
        messages: list[ChatMessage],
        model: str,
        timeout_seconds: float,
    ) -> ProviderCompletion:
        """Run a chat completion for the given normalized messages."""
