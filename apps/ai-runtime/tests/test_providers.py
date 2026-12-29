import asyncio

import pytest

from fala_ai_runtime.providers import (
    BaseProvider,
    ChatMessage,
    ProviderCompletion,
    ProviderConfig,
    ProviderError,
    ProviderRegistry,
    ProviderRegistryError,
)


class StubProvider(BaseProvider):
    def __init__(self, config: ProviderConfig, failures: list[ProviderError | None]) -> None:
        self.config = config
        self.failures = failures
        self.calls = 0

    async def complete(
        self, messages: list[ChatMessage], model: str, timeout_seconds: float
    ) -> ProviderCompletion:
        self.calls += 1
        failure = self.failures.pop(0) if self.failures else None
        if failure:
            raise failure
        return ProviderCompletion(content="ok", provider=self.config.name, model=model)


def _echo_config() -> ProviderConfig:
    return ProviderConfig(name="echo", kind="echo", models=("echo-1",), priority=100)


def test_routing_preference_order_and_fallback() -> None:
    cloud = ProviderConfig(
        name="cloud",
        kind="openai_compatible",
        models=("model-a", "model-b"),
        base_url="https://example.invalid/v1",
        api_key_env="FALA_PROVIDER_MISSING_KEY_ENV",
        priority=10,
    )
    registry = ProviderRegistry([cloud, _echo_config()])
    # Explicit preference tries cloud first (api key missing -> non-retryable),
    # then falls back to echo.
    completion, fallbacks, attempts = asyncio.run(
        registry.complete(
            messages=[ChatMessage(role="user", content="halo")],
            routing_preferences=[{"provider": "cloud", "model": "model-a"}],
        )
    )
    assert completion.provider == "echo"
    assert completion.model == "echo-1"
    assert fallbacks == ["cloud/model-a", "cloud/model-b"]
    assert attempts == 3

    candidates = registry.resolve_candidates(
        "chat", [{"provider": "cloud", "model": "model-a"}]
    )
    assert [c.label() for c in candidates] == [
        "cloud/model-a",
        "cloud/model-b",
        "echo/echo-1",
    ]


def test_retryable_error_retries_bounded_then_succeeds() -> None:
    config = ProviderConfig(name="primary", kind="echo", models=("m1",), priority=1)
    registry = ProviderRegistry([config], max_attempts_per_target=2, retry_backoff_seconds=0)
    stub = StubProvider(
        config,
        [ProviderError("temp", code="provider_unavailable", retryable=True), None],
    )
    registry._providers["primary"] = stub
    completion, fallbacks, attempts = asyncio.run(
        registry.complete(messages=[ChatMessage(role="user", content="hi")])
    )
    assert completion.provider == "primary"
    assert fallbacks == []
    assert attempts == 2
    assert stub.calls == 2


def test_non_retryable_error_does_not_retry() -> None:
    config = ProviderConfig(name="primary", kind="echo", models=("m1",), priority=1)
    registry = ProviderRegistry([config], max_attempts_per_target=3, retry_backoff_seconds=0)
    stub = StubProvider(
        config, [ProviderError("bad", code="provider_auth_failed", retryable=False)]
    )
    registry._providers["primary"] = stub
    with pytest.raises(ProviderRegistryError):
        asyncio.run(registry.complete(messages=[ChatMessage(role="user", content="hi")]))
    assert stub.calls == 1


def test_routing_policy_task_specific() -> None:
    echo = _echo_config()
    registry = ProviderRegistry(
        [echo], routing_policy={"chat": ["echo/echo-1"]}
    )
    candidates = registry.resolve_candidates("chat", None)
    assert candidates[0].label() == "echo/echo-1"
    assert registry.describe()[0]["api_key_env"] == ""


def test_disabled_provider_excluded_from_policy_and_fallback() -> None:
    enabled = ProviderConfig(name="enabled", kind="echo", models=("m1",), priority=20)
    disabled = ProviderConfig(
        name="disabled", kind="echo", models=("m1",), enabled=False, priority=1
    )
    registry = ProviderRegistry(
        [disabled, enabled],
        routing_policy={"chat": ["disabled/m1", "enabled/m1"]},
    )
    candidates = registry.resolve_candidates(
        "chat", [{"provider": "disabled", "model": "m1"}]
    )
    assert [c.label() for c in candidates] == ["enabled/m1"]


def test_routing_policy_skips_unknown_provider_and_model() -> None:
    echo = _echo_config()
    registry = ProviderRegistry(
        [echo],
        routing_policy={"chat": ["missing/m1", "echo/unknown", "echo/echo-1"]},
    )
    assert [c.label() for c in registry.resolve_candidates("chat")] == ["echo/echo-1"]
