"""OpenAI-compatible HTTP provider (works with any compatible endpoint)."""

from __future__ import annotations

import os
from datetime import UTC, datetime
from email.utils import parsedate_to_datetime
from typing import Any

import httpx  # type: ignore[import-not-found]

from .base import BaseProvider, ChatMessage, ProviderCompletion, ProviderConfig, ProviderError


def _parse_retry_after(value: str | None) -> float | None:
    if not value:
        return None
    raw = value.strip()
    if not raw:
        return None
    try:
        seconds = float(raw)
    except ValueError:
        try:
            when = parsedate_to_datetime(raw)
        except (TypeError, ValueError):
            return None
        if when.tzinfo is None:
            when = when.replace(tzinfo=UTC)
        seconds = (when - datetime.now(UTC)).total_seconds()
    if seconds < 0:
        return 0.0
    return seconds


def _extract_content(data: Any) -> str:
    if not isinstance(data, dict):
        raise ValueError("response is not an object")
    choices = data.get("choices")
    if not isinstance(choices, list) or not choices or not isinstance(choices[0], dict):
        raise ValueError("response has no choices")
    message = choices[0].get("message")
    if not isinstance(message, dict):
        raise ValueError("response choice has no message")
    content = message.get("content")
    if isinstance(content, list):
        parts: list[str] = []
        for part in content:
            if isinstance(part, str):
                parts.append(part)
            elif isinstance(part, dict) and isinstance(part.get("text"), str):
                parts.append(part["text"])
        if not parts:
            raise ValueError("response content has no text parts")
        content = "".join(parts)
    if not isinstance(content, str):
        raise ValueError("response content is not text")
    return content


def _normalize_usage(raw: Any) -> dict[str, int]:
    if not isinstance(raw, dict):
        return {}
    out: dict[str, int] = {}
    for key in ("prompt_tokens", "completion_tokens", "total_tokens"):
        value = raw.get(key)
        if isinstance(value, int) and not isinstance(value, bool) and value >= 0:
            out[key] = value
    return out


class OpenAICompatibleProvider(BaseProvider):
    """Calls POST {base_url}/chat/completions with an env-provided API key."""

    def __init__(self, config: ProviderConfig, client: httpx.AsyncClient | None = None) -> None:
        self.config = config
        self._client = client

    def _api_key(self) -> str:
        if not self.config.api_key_env:
            raise ProviderError(
                "provider api_key_env is not configured",
                code="provider_not_configured",
                retryable=False,
            )
        key = os.environ.get(self.config.api_key_env, "").strip()
        if not key:
            raise ProviderError(
                "provider credentials are missing from the environment",
                code="provider_not_configured",
                retryable=False,
            )
        return key

    async def complete(
        self,
        messages: list[ChatMessage],
        model: str,
        timeout_seconds: float,
    ) -> ProviderCompletion:
        if not self.config.base_url:
            raise ProviderError(
                "provider base_url is not configured",
                code="provider_not_configured",
                retryable=False,
            )
        api_key = self._api_key()
        payload: dict[str, Any] = {
            "model": model,
            "messages": [{"role": m.role, "content": m.content} for m in messages],
        }
        headers = {
            "Authorization": f"Bearer {api_key}",
            "Content-Type": "application/json",
            "Accept": "application/json",
        }
        url = f"{self.config.base_url}/chat/completions"
        client = self._client or httpx.AsyncClient()
        try:
            response = await client.post(
                url, json=payload, headers=headers, timeout=timeout_seconds
            )
        except httpx.TimeoutException as exc:
            raise ProviderError(
                "provider request timed out",
                code="provider_timeout",
                retryable=True,
            ) from exc
        except httpx.HTTPError as exc:
            raise ProviderError(
                "provider transport error",
                code="provider_unreachable",
                retryable=True,
            ) from exc
        finally:
            if self._client is None:
                await client.aclose()

        if response.status_code < 200 or response.status_code >= 300:
            status = response.status_code
            retry_after = _parse_retry_after(response.headers.get("Retry-After"))
            if status in (401, 403):
                raise ProviderError(
                    "provider authentication failed",
                    code="provider_auth_failed",
                    status_code=status,
                    retryable=False,
                )
            if status == 429:
                raise ProviderError(
                    "provider rate limit reached",
                    code="provider_rate_limited",
                    status_code=status,
                    retryable=True,
                    retry_after=retry_after,
                )
            if status == 408:
                raise ProviderError(
                    "provider request timed out",
                    code="provider_timeout",
                    status_code=status,
                    retryable=True,
                    retry_after=retry_after,
                )
            if status >= 500:
                raise ProviderError(
                    "provider is unavailable",
                    code="provider_unavailable",
                    status_code=status,
                    retryable=True,
                    retry_after=retry_after,
                )
            raise ProviderError(
                "provider rejected the request",
                code="provider_invalid_request",
                status_code=status,
                retryable=False,
            )

        try:
            data = response.json()
            content = _extract_content(data)
        except (ValueError, KeyError, IndexError, TypeError) as exc:
            raise ProviderError(
                "provider returned an invalid response",
                code="provider_invalid_response",
                retryable=True,
            ) from exc
        if not content.strip():
            raise ProviderError(
                "provider returned an empty response",
                code="provider_empty_response",
                retryable=True,
            )
        usage = _normalize_usage(data.get("usage") if isinstance(data, dict) else None)
        return ProviderCompletion(
            content=content.strip(),
            provider=self.config.name,
            model=model,
            usage=usage,
        )
