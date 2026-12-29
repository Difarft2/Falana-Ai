"""Opt-in live smoke test for an OpenAI-compatible provider.

Run only when real external credentials are explicitly provided by the operator:

    FALA_LIVE_PROVIDER_BASE_URL=https://.../v1 \\
    FALA_LIVE_PROVIDER_MODEL=... \\
    FALA_LIVE_PROVIDER_API_KEY_ENV=FALA_PROVIDER_LIVE_KEY \\
    FALA_PROVIDER_LIVE_KEY=... \\
    uv run pytest tests/test_live_smoke.py -v

The test never prints, logs, or asserts the credential value.
"""

import asyncio
import os

import pytest

from fala_ai_runtime.providers import ChatMessage, ProviderConfig
from fala_ai_runtime.providers.base import validate_api_key_env
from fala_ai_runtime.providers.openai_compatible import OpenAICompatibleProvider


def test_openai_compatible_live_smoke() -> None:
    base_url = os.environ.get("FALA_LIVE_PROVIDER_BASE_URL", "").strip()
    model = os.environ.get("FALA_LIVE_PROVIDER_MODEL", "").strip()
    key_env = os.environ.get("FALA_LIVE_PROVIDER_API_KEY_ENV", "FALA_PROVIDER_LIVE_KEY").strip()
    if not base_url or not model:
        pytest.skip(
            "live provider smoke test not configured "
            "(set FALA_LIVE_PROVIDER_BASE_URL and FALA_LIVE_PROVIDER_MODEL)"
        )
    validate_api_key_env(key_env)
    if not os.environ.get(key_env, "").strip():
        pytest.skip(f"live provider credential environment variable {key_env} is not set")

    config = ProviderConfig(
        name="live",
        kind="openai_compatible",
        models=(model,),
        base_url=base_url,
        api_key_env=key_env,
    )
    provider = OpenAICompatibleProvider(config)
    completion = asyncio.run(
        provider.complete(
            [ChatMessage(role="user", content="Reply with the single word: ok")],
            model,
            timeout_seconds=30.0,
        )
    )
    assert completion.content.strip()
    assert completion.provider == "live"
    assert completion.model == model
