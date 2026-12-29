"""Environment-driven configuration for the FALA AI runtime."""

import json
from functools import lru_cache
from typing import Any

from pydantic import AliasChoices, Field, field_validator
from pydantic_settings import BaseSettings, SettingsConfigDict

_ALLOWED_LOG_LEVELS = {"CRITICAL", "ERROR", "WARNING", "INFO", "DEBUG"}


class Settings(BaseSettings):
    """Runtime settings loaded from FALA_AI_RUNTIME_* environment variables."""

    model_config = SettingsConfigDict(
        env_prefix="FALA_AI_RUNTIME_",
        env_file=".env",
        env_file_encoding="utf-8",
        extra="ignore",
        populate_by_name=True,
    )

    environment: str = "local"
    host: str = "127.0.0.1"
    port: int = 8001
    log_level: str = "INFO"
    docs_enabled: bool = False
    internal_service_token: str = Field(
        default="",
        validation_alias=AliasChoices(
            "FALA_INTERNAL_SERVICE_TOKEN",
            "FALA_AI_RUNTIME_INTERNAL_SERVICE_TOKEN",
        ),
    )
    provider_timeout_seconds: float = 30.0
    provider_max_attempts: int = 2
    provider_retry_backoff_seconds: float = 0.05
    provider_max_retry_after_seconds: float = 30.0
    max_history_messages: int = 40
    providers: str = ""
    routing_policy: str = ""

    @field_validator("log_level")
    @classmethod
    def normalize_log_level(cls, value: str) -> str:
        level = value.strip().upper()
        if level not in _ALLOWED_LOG_LEVELS:
            allowed = ", ".join(sorted(_ALLOWED_LOG_LEVELS))
            raise ValueError(f"log_level must be one of: {allowed}")
        return level

    @field_validator("provider_timeout_seconds")
    @classmethod
    def validate_timeout(cls, value: float) -> float:
        if value <= 0 or value > 120:
            raise ValueError("provider_timeout_seconds must be between 0 and 120")
        return value

    @field_validator("provider_max_attempts")
    @classmethod
    def validate_attempts(cls, value: int) -> int:
        if value < 1 or value > 4:
            raise ValueError("provider_max_attempts must be between 1 and 4")
        return value

    @field_validator("provider_max_retry_after_seconds")
    @classmethod
    def validate_max_retry_after(cls, value: float) -> float:
        if value < 0 or value > 300:
            raise ValueError("provider_max_retry_after_seconds must be between 0 and 300")
        return value

    @field_validator("max_history_messages")
    @classmethod
    def validate_history(cls, value: int) -> int:
        if value < 1 or value > 200:
            raise ValueError("max_history_messages must be between 1 and 200")
        return value


@lru_cache
def get_settings() -> Settings:
    """Return cached runtime settings."""
    return Settings()


def parse_providers(settings: Settings) -> list[dict[str, Any]]:
    """Parse provider definitions from the JSON settings string.

    When no providers are configured, the local deterministic ``echo`` provider
    is used so the system stays provider-agnostic and works without API keys.
    """
    raw = settings.providers.strip()
    if not raw:
        return [
            {
                "name": "echo",
                "kind": "echo",
                "models": ["echo-1"],
                "enabled": True,
                "priority": 100,
            }
        ]
    try:
        parsed = json.loads(raw)
    except json.JSONDecodeError as exc:
        raise ValueError("providers must be valid JSON") from exc
    if not isinstance(parsed, list):
        raise ValueError("providers must be a JSON array")
    providers: list[dict[str, Any]] = []
    for item in parsed:
        if not isinstance(item, dict):
            raise ValueError("each provider must be a JSON object")
        providers.append(item)
    return providers


def parse_routing_policy(settings: Settings) -> dict[str, list[str]]:
    """Parse task -> ordered provider/model list routing policy."""
    raw = settings.routing_policy.strip()
    if not raw:
        return {}
    try:
        parsed = json.loads(raw)
    except json.JSONDecodeError as exc:
        raise ValueError("routing_policy must be valid JSON") from exc
    if not isinstance(parsed, dict):
        raise ValueError("routing_policy must be a JSON object")
    policy: dict[str, list[str]] = {}
    for task, targets in parsed.items():
        if not isinstance(task, str) or not isinstance(targets, list):
            raise ValueError("routing_policy entries must map task names to arrays")
        entries: list[str] = []
        for target in targets:
            if not isinstance(target, str) or "/" not in target:
                raise ValueError("routing_policy targets must be 'provider/model' strings")
            entries.append(target)
        policy[task] = entries
    return policy
