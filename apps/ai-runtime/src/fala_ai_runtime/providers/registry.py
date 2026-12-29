"""Provider registry and explicit routing with bounded retry/fallback."""

from __future__ import annotations

import asyncio
import logging
from dataclasses import dataclass
from typing import Any

from .base import (
    SUPPORTED_KINDS,
    BaseProvider,
    ChatMessage,
    ProviderCompletion,
    ProviderConfig,
    ProviderError,
)
from .echo import EchoProvider
from .openai_compatible import OpenAICompatibleProvider

logger = logging.getLogger(__name__)


@dataclass(frozen=True)
class RouteTarget:
    provider: str
    model: str

    def label(self) -> str:
        return f"{self.provider}/{self.model}"


class ProviderRegistryError(Exception):
    """Raised when no provider can serve a request."""

    def __init__(self, message: str, attempts: list[dict[str, Any]]) -> None:
        super().__init__(message)
        self.message = message
        self.attempts = attempts


class ProviderRegistry:
    """Holds configured provider instances and resolves explicit routes."""

    def __init__(
        self,
        configs: list[ProviderConfig],
        routing_policy: dict[str, list[str]] | None = None,
        *,
        max_attempts_per_target: int = 2,
        retry_backoff_seconds: float = 0.05,
        max_retry_after_seconds: float = 30.0,
    ) -> None:
        if not configs:
            raise ValueError("at least one provider must be configured")
        self._configs: dict[str, ProviderConfig] = {}
        self._providers: dict[str, BaseProvider] = {}
        for config in configs:
            if config.name in self._configs:
                raise ValueError(f"duplicate provider name: {config.name}")
            if config.kind not in SUPPORTED_KINDS:
                raise ValueError(f"unsupported provider kind for {config.name}: {config.kind}")
            self._configs[config.name] = config
            self._providers[config.name] = self._build(config)
        self._routing_policy = routing_policy or {}
        self._max_attempts = max(1, min(4, max_attempts_per_target))
        self._backoff = max(0.0, retry_backoff_seconds)
        self._max_retry_after = max(0.0, max_retry_after_seconds)

    @staticmethod
    def _build(config: ProviderConfig) -> BaseProvider:
        if config.kind == "echo":
            return EchoProvider(config)
        if config.kind == "openai_compatible":
            return OpenAICompatibleProvider(config)
        raise ValueError(f"unsupported provider kind: {config.kind}")

    @classmethod
    def from_raw(
        cls,
        raw_providers: list[dict[str, Any]],
        routing_policy: dict[str, list[str]] | None = None,
        *,
        max_attempts_per_target: int = 2,
        retry_backoff_seconds: float = 0.05,
        max_retry_after_seconds: float = 30.0,
    ) -> ProviderRegistry:
        configs = [ProviderConfig.from_dict(item) for item in raw_providers]
        return cls(
            configs,
            routing_policy,
            max_attempts_per_target=max_attempts_per_target,
            retry_backoff_seconds=retry_backoff_seconds,
            max_retry_after_seconds=max_retry_after_seconds,
        )

    def provider_names(self) -> list[str]:
        return list(self._configs)

    def describe(self) -> list[dict[str, Any]]:
        """Public non-secret provider description."""
        out: list[dict[str, Any]] = []
        for name, config in self._configs.items():
            out.append(
                {
                    "name": name,
                    "kind": config.kind,
                    "models": list(config.models),
                    "base_url": config.base_url,
                    "api_key_env": config.api_key_env,
                    "enabled": config.enabled,
                    "priority": config.priority,
                }
            )
        return out

    def _enabled_targets(self) -> list[RouteTarget]:
        configs = sorted(
            (c for c in self._configs.values() if c.enabled),
            key=lambda c: (c.priority, c.name),
        )
        return [RouteTarget(c.name, model) for c in configs for model in c.models]

    def _policy_targets(self, task: str) -> list[RouteTarget]:
        targets: list[RouteTarget] = []
        for entry in self._routing_policy.get(task, []):
            provider_name, _, model = entry.partition("/")
            config = self._configs.get(provider_name)
            if not config or not config.enabled:
                continue
            model = model or config.models[0]
            if config.models and model not in config.models:
                continue
            targets.append(RouteTarget(provider_name, model))
        return targets

    def resolve_candidates(
        self,
        task: str,
        requested: list[dict[str, str]] | None = None,
    ) -> list[RouteTarget]:
        """Build the ordered candidate list: explicit request -> policy -> fallback."""
        candidates: list[RouteTarget] = []
        seen: set[str] = set()

        def add(provider_name: str, model: str) -> None:
            config = self._configs.get(provider_name)
            if not config or not config.enabled:
                return
            if config.models and model not in config.models:
                return
            target = RouteTarget(provider_name, model)
            if target.label() not in seen:
                seen.add(target.label())
                candidates.append(target)

        for pref in requested or []:
            provider_name = str(pref.get("provider", "")).strip()
            model = str(pref.get("model", "")).strip()
            if not provider_name:
                continue
            config = self._configs.get(provider_name)
            if config and model:
                add(provider_name, model)
            elif config:
                add(provider_name, config.models[0])
        for target in self._policy_targets(task):
            add(target.provider, target.model)
        for target in self._enabled_targets():
            add(target.provider, target.model)
        return candidates

    async def complete(
        self,
        *,
        messages: list[ChatMessage],
        task: str = "chat",
        routing_preferences: list[dict[str, str]] | None = None,
        timeout_seconds: float = 30.0,
    ) -> tuple[ProviderCompletion, list[str], int]:
        """Run a completion through ordered candidates with bounded retries.

        Returns (completion, fallbacks, attempts_count).
        """
        candidates = self.resolve_candidates(task, routing_preferences)
        if not candidates:
            raise ProviderRegistryError("no enabled AI providers are available", [])
        fallbacks: list[str] = []
        attempts: list[dict[str, Any]] = []
        total_attempts = 0
        for target in candidates:
            provider = self._providers[target.provider]
            for attempt_no in range(1, self._max_attempts + 1):
                total_attempts += 1
                try:
                    completion = await provider.complete(
                        messages, target.model, timeout_seconds
                    )
                    return completion, fallbacks, total_attempts
                except ProviderError as exc:
                    attempts.append(
                        {
                            "target": target.label(),
                            "attempt": attempt_no,
                            "code": exc.code,
                            "retryable": exc.retryable,
                        }
                    )
                    logger.warning(
                        "provider attempt failed",
                        extra={
                            "event": "provider_attempt_failed",
                            "target": target.label(),
                            "attempt": attempt_no,
                            "error_code": exc.code,
                            "retryable": exc.retryable,
                        },
                    )
                    if not exc.retryable or attempt_no >= self._max_attempts:
                        break
                    delay = self._backoff * attempt_no if self._backoff > 0 else 0.0
                    if exc.retry_after is not None:
                        capped = min(max(0.0, exc.retry_after), self._max_retry_after)
                        delay = max(delay, capped)
                    if delay > 0:
                        await asyncio.sleep(delay)
            fallbacks.append(target.label())
        raise ProviderRegistryError("all configured AI providers failed", attempts)
