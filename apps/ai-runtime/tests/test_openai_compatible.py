import asyncio
import json
from datetime import UTC, datetime, timedelta
from email.utils import format_datetime
from typing import Any

import httpx  # pyright: ignore[reportMissingImports]
import pytest

from fala_ai_runtime.providers import ChatMessage, ProviderConfig, ProviderError, ProviderRegistry
from fala_ai_runtime.providers import registry as registry_module
from fala_ai_runtime.providers.openai_compatible import (
    OpenAICompatibleProvider,
    _parse_retry_after,
)

KEY_ENV = "FALA_PROVIDER_TEST_KEY"
API_KEY = "sk-test-secret-value"


def _config(**overrides: Any) -> ProviderConfig:
    values: dict[str, Any] = {
        "name": "cloud",
        "kind": "openai_compatible",
        "models": ("model-a",),
        "base_url": "https://provider.example/v1",
        "api_key_env": KEY_ENV,
    }
    values.update(overrides)
    return ProviderConfig(**values)


def _run(handler: Any, *, monkeypatch: pytest.MonkeyPatch, config: ProviderConfig | None = None,
         messages: list[ChatMessage] | None = None, timeout: float = 5.0) -> Any:
    monkeypatch.setenv(KEY_ENV, API_KEY)
    cfg = config or _config()

    async def run() -> Any:
        async with httpx.AsyncClient(transport=httpx.MockTransport(handler)) as client:
            provider = OpenAICompatibleProvider(cfg, client=client)
            return await provider.complete(
                messages or [ChatMessage(role="user", content="halo")],
                "model-a",
                timeout,
            )

    return asyncio.run(run())


def _success_handler(captured: list[httpx.Request], content: Any = "  Halo dari model  ") -> Any:
    def handler(request: httpx.Request) -> httpx.Response:
        captured.append(request)
        return httpx.Response(
            200,
            json={
                "choices": [{"message": {"role": "assistant", "content": content}}],
                "usage": {
                    "prompt_tokens": 3,
                    "completion_tokens": 4,
                    "total_tokens": 7,
                    "ignored_token": 99,
                    "bool_token": True,
                    "negative_token": -1,
                },
            },
        )

    return handler


def test_success_sends_auth_header_payload_and_parses_response(
    monkeypatch: pytest.MonkeyPatch,
) -> None:
    captured: list[httpx.Request] = []
    completion = _run(_success_handler(captured), monkeypatch=monkeypatch)

    assert completion.content == "Halo dari model"
    assert completion.provider == "cloud"
    assert completion.model == "model-a"
    assert completion.usage == {"prompt_tokens": 3, "completion_tokens": 4, "total_tokens": 7}
    assert len(captured) == 1
    request = captured[0]
    assert request.method == "POST"
    assert str(request.url) == "https://provider.example/v1/chat/completions"
    assert request.headers["Authorization"] == f"Bearer {API_KEY}"
    assert request.headers["Content-Type"] == "application/json"
    assert request.headers["Accept"] == "application/json"
    payload = json.loads(request.content)
    assert payload == {
        "model": "model-a",
        "messages": [{"role": "user", "content": "halo"}],
    }
    timeout = request.extensions.get("timeout")
    assert timeout is not None
    assert float(timeout["read"]) == 5.0


def test_success_parses_content_part_list(monkeypatch: pytest.MonkeyPatch) -> None:
    content = [{"type": "text", "text": "Halo "}, "dunia"]
    completion = _run(_success_handler([], content=content), monkeypatch=monkeypatch)
    assert completion.content == "Halo dunia"


def test_missing_api_key_is_non_retryable_and_makes_no_request(
    monkeypatch: pytest.MonkeyPatch,
) -> None:
    monkeypatch.delenv(KEY_ENV, raising=False)
    calls = 0

    def handler(request: httpx.Request) -> httpx.Response:
        nonlocal calls
        calls += 1
        return httpx.Response(200, json={})

    async def run() -> None:
        async with httpx.AsyncClient(transport=httpx.MockTransport(handler)) as client:
            provider = OpenAICompatibleProvider(_config(), client=client)
            await provider.complete([ChatMessage(role="user", content="hi")], "model-a", 1.0)

    with pytest.raises(ProviderError) as excinfo:
        asyncio.run(run())
    err = excinfo.value
    assert err.code == "provider_not_configured"
    assert err.retryable is False
    assert calls == 0
    assert KEY_ENV not in err.message


@pytest.mark.parametrize("status", [401, 403])
def test_auth_errors_are_non_retryable_and_sanitized(
    monkeypatch: pytest.MonkeyPatch, status: int
) -> None:
    def handler(request: httpx.Request) -> httpx.Response:
        return httpx.Response(status, text=f"upstream secret body {API_KEY}")

    with pytest.raises(ProviderError) as excinfo:
        _run(handler, monkeypatch=monkeypatch)
    err = excinfo.value
    assert err.code == "provider_auth_failed"
    assert err.status_code == status
    assert err.retryable is False
    assert API_KEY not in err.message
    assert "upstream secret body" not in err.message


def test_rate_limit_parses_retry_after_seconds(monkeypatch: pytest.MonkeyPatch) -> None:
    def handler(request: httpx.Request) -> httpx.Response:
        return httpx.Response(429, headers={"Retry-After": "7"}, json={"error": "slow down"})

    with pytest.raises(ProviderError) as excinfo:
        _run(handler, monkeypatch=monkeypatch)
    err = excinfo.value
    assert err.code == "provider_rate_limited"
    assert err.status_code == 429
    assert err.retryable is True
    assert err.retry_after == 7.0


def test_rate_limit_parses_retry_after_http_date() -> None:
    future = datetime.now(UTC) + timedelta(seconds=30)
    header = format_datetime(future, usegmt=True)
    parsed = _parse_retry_after(header)
    assert parsed is not None
    assert 25.0 <= parsed <= 35.0
    assert _parse_retry_after("not-a-date") is None
    assert _parse_retry_after("-4") == 0.0


@pytest.mark.parametrize(
    ("status", "code", "retryable"),
    [
        (408, "provider_timeout", True),
        (500, "provider_unavailable", True),
        (503, "provider_unavailable", True),
        (400, "provider_invalid_request", False),
        (404, "provider_invalid_request", False),
    ],
)
def test_http_status_errors_are_normalized(
    monkeypatch: pytest.MonkeyPatch, status: int, code: str, retryable: bool
) -> None:
    def handler(request: httpx.Request) -> httpx.Response:
        return httpx.Response(status, text="upstream-detail-should-not-leak")

    with pytest.raises(ProviderError) as excinfo:
        _run(handler, monkeypatch=monkeypatch)
    err = excinfo.value
    assert err.code == code
    assert err.status_code == status
    assert err.retryable is retryable
    assert "upstream-detail-should-not-leak" not in err.message


@pytest.mark.parametrize(
    "body",
    [
        b"not json",
        json.dumps({"choices": []}).encode(),
        json.dumps({"choices": [{}]}).encode(),
        json.dumps({"choices": [{"message": {"content": None}}]}).encode(),
        json.dumps({"choices": [{"message": {"content": [{"image": "x"}]}}]}).encode(),
        json.dumps({"choices": ["nope"]}).encode(),
    ],
)
def test_malformed_responses_are_normalized(monkeypatch: pytest.MonkeyPatch, body: bytes) -> None:
    def handler(request: httpx.Request) -> httpx.Response:
        return httpx.Response(200, content=body, headers={"Content-Type": "application/json"})

    with pytest.raises(ProviderError) as excinfo:
        _run(handler, monkeypatch=monkeypatch)
    err = excinfo.value
    assert err.code == "provider_invalid_response"
    assert err.retryable is True


def test_empty_response_is_retryable(monkeypatch: pytest.MonkeyPatch) -> None:
    def handler(request: httpx.Request) -> httpx.Response:
        return httpx.Response(200, json={"choices": [{"message": {"content": "   "}}]})

    with pytest.raises(ProviderError) as excinfo:
        _run(handler, monkeypatch=monkeypatch)
    err = excinfo.value
    assert err.code == "provider_empty_response"
    assert err.retryable is True


def test_transport_timeout_and_network_errors_are_normalized(
    monkeypatch: pytest.MonkeyPatch,
) -> None:
    def timeout_handler(request: httpx.Request) -> httpx.Response:
        raise httpx.ReadTimeout("timed out", request=request)

    with pytest.raises(ProviderError) as excinfo:
        _run(timeout_handler, monkeypatch=monkeypatch)
    assert excinfo.value.code == "provider_timeout"
    assert excinfo.value.retryable is True

    def network_handler(request: httpx.Request) -> httpx.Response:
        raise httpx.ConnectError("connection refused", request=request)

    with pytest.raises(ProviderError) as excinfo:
        _run(network_handler, monkeypatch=monkeypatch)
    assert excinfo.value.code == "provider_unreachable"
    assert excinfo.value.retryable is True


def test_registry_retries_rate_limit_with_bounded_retry_after(
    monkeypatch: pytest.MonkeyPatch,
) -> None:
    calls = 0

    def handler(request: httpx.Request) -> httpx.Response:
        nonlocal calls
        calls += 1
        if calls == 1:
            return httpx.Response(429, headers={"Retry-After": "100"})
        return httpx.Response(200, json={"choices": [{"message": {"content": "ok"}}]})

    monkeypatch.setenv(KEY_ENV, API_KEY)
    config = _config()
    registry = ProviderRegistry(
        [config],
        max_attempts_per_target=2,
        retry_backoff_seconds=0,
        max_retry_after_seconds=3,
    )
    delays: list[float] = []

    async def fake_sleep(seconds: float) -> None:
        delays.append(seconds)

    monkeypatch.setattr(registry_module.asyncio, "sleep", fake_sleep)

    async def run() -> Any:
        async with httpx.AsyncClient(transport=httpx.MockTransport(handler)) as client:
            registry._providers[config.name] = OpenAICompatibleProvider(config, client=client)
            return await registry.complete(messages=[ChatMessage(role="user", content="hi")])

    completion, fallbacks, attempts = asyncio.run(run())
    assert completion.content == "ok"
    assert fallbacks == []
    assert attempts == 2
    assert calls == 2
    assert delays == [3.0]


def test_registry_falls_back_after_exhausted_openai_provider(
    monkeypatch: pytest.MonkeyPatch,
) -> None:
    monkeypatch.setenv(KEY_ENV, API_KEY)
    cloud = _config(name="cloud", models=("model-a",), priority=1)
    echo = ProviderConfig(name="echo", kind="echo", models=("echo-1",), priority=10)
    registry = ProviderRegistry([cloud, echo], max_attempts_per_target=2, retry_backoff_seconds=0)
    calls = 0

    def handler(request: httpx.Request) -> httpx.Response:
        nonlocal calls
        calls += 1
        return httpx.Response(503)

    async def run() -> Any:
        async with httpx.AsyncClient(transport=httpx.MockTransport(handler)) as client:
            registry._providers[cloud.name] = OpenAICompatibleProvider(cloud, client=client)
            return await registry.complete(messages=[ChatMessage(role="user", content="hi")])

    completion, fallbacks, attempts = asyncio.run(run())
    assert completion.provider == "echo"
    assert completion.model == "echo-1"
    assert fallbacks == ["cloud/model-a"]
    assert attempts == 3
    assert calls == 2


def test_provider_config_dict_rejects_secrets_and_invalid_fields() -> None:
    with pytest.raises(ValueError, match="unsupported field"):
        ProviderConfig.from_dict(
            {
                "name": "cloud",
                "kind": "openai_compatible",
                "models": ["model-a"],
                "base_url": "https://provider.example/v1",
                "api_key_env": KEY_ENV,
                "api_key": "plaintext-secret",
            }
        )
    for env_name in ("INTERNAL_SERVICE_TOKEN", "DATABASE_URL", "FALA_INTERNAL_SERVICE_TOKEN", ""):
        with pytest.raises(ValueError):
            ProviderConfig.from_dict(
                {
                    "name": "cloud",
                    "kind": "openai_compatible",
                    "models": ["model-a"],
                    "base_url": "https://provider.example/v1",
                    "api_key_env": env_name,
                }
            )
    for bad_url in (
        "http://user:pass@provider.example/v1",
        "https://provider.example/v1?key=secret",
        "https://provider.example/v1#frag",
        "ftp://provider.example/v1",
        "not-a-url",
    ):
        with pytest.raises(ValueError):
            ProviderConfig.from_dict(
                {
                    "name": "cloud",
                    "kind": "openai_compatible",
                    "models": ["model-a"],
                    "base_url": bad_url,
                    "api_key_env": KEY_ENV,
                }
            )
