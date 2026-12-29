"""Chat orchestration service for the FALA AI runtime."""

from __future__ import annotations

import time
import uuid
from collections.abc import Callable
from typing import Any, Literal

from pydantic import BaseModel, ConfigDict, Field, field_validator, model_validator

from .behavior import evaluate_behavior, render_behavior_instruction
from .memory_extractor import extract_memory_candidates
from .personality import build_system_prompt, resolve_effective_personality
from .providers import ChatMessage, ProviderRegistry
from .providers.base import (
    validate_api_key_env,
    validate_base_url,
    validate_provider_name,
)


class ProviderPolicy(BaseModel):
    """Non-secret provider policy pushed by the core (policy authority)."""

    model_config = ConfigDict(extra="forbid")
    name: str
    kind: Literal["echo", "openai_compatible"]
    models: list[str] = Field(default_factory=lambda: ["default"], min_length=1, max_length=32)
    base_url: str = ""
    api_key_env: str = ""
    enabled: bool = True
    priority: int = Field(default=100, ge=0, le=1000)

    @field_validator("name")
    @classmethod
    def check_name(cls, value: str) -> str:
        return validate_provider_name(value)

    @field_validator("models")
    @classmethod
    def validate_models(cls, value: list[str]) -> list[str]:
        cleaned = [item.strip() for item in value]
        if any(not item or len(item) > 120 for item in cleaned):
            raise ValueError("model names must be non-empty and at most 120 characters")
        return cleaned

    @field_validator("base_url")
    @classmethod
    def check_base_url(cls, value: str) -> str:
        return validate_base_url(value)

    @field_validator("api_key_env")
    @classmethod
    def check_api_key_env(cls, value: str) -> str:
        return validate_api_key_env(value)

    @model_validator(mode="after")
    def validate_openai_fields(self) -> ProviderPolicy:
        if self.kind == "openai_compatible" and not self.base_url:
            raise ValueError("openai_compatible provider requires base_url")
        if self.kind == "openai_compatible" and not self.api_key_env:
            raise ValueError("openai_compatible provider requires api_key_env")
        return self


class ProviderConfigurationError(Exception):
    """Raised when core-supplied provider policy cannot build a registry."""


class RuntimeMessage(BaseModel):
    model_config = ConfigDict(extra="forbid")
    role: Literal["user", "assistant", "system"]
    content: str

    @field_validator("content")
    @classmethod
    def content_not_empty(cls, value: str) -> str:
        if not value.strip():
            raise ValueError("message content must not be empty")
        return value


class RoutingPreference(BaseModel):
    model_config = ConfigDict(extra="ignore")
    provider: str
    model: str


class RuntimeMemoryContext(BaseModel):
    model_config = ConfigDict(extra="ignore")
    id: str = ""
    content: str
    category: str = ""
    confidence: float = 0.0


class ChatRequest(BaseModel):
    model_config = ConfigDict(extra="ignore")
    conversation_id: str | None = None
    messages: list[RuntimeMessage] = Field(default_factory=list)
    user_message: str
    personality: dict[str, Any] = Field(default_factory=dict)
    behavior: dict[str, Any] = Field(default_factory=dict)
    memories: list[RuntimeMemoryContext] = Field(default_factory=list)
    routing_preferences: list[RoutingPreference] = Field(default_factory=list)
    providers: list[ProviderPolicy] = Field(default_factory=list, max_length=64)
    metadata: dict[str, Any] = Field(default_factory=dict)

    @field_validator("user_message")
    @classmethod
    def user_message_not_empty(cls, value: str) -> str:
        if not value.strip():
            raise ValueError("user_message must not be empty")
        if len(value) > 32000:
            raise ValueError("user_message is too long")
        return value


class ChatService:
    """Coordinates personality, behavior, memory extraction and provider routing."""

    def __init__(
        self,
        registry: ProviderRegistry,
        *,
        max_history_messages: int = 40,
        timeout_seconds: float = 30.0,
        registry_factory: Callable[[list[dict[str, Any]]], ProviderRegistry] | None = None,
    ) -> None:
        self.registry = registry
        self.max_history_messages = max(1, max_history_messages)
        self.timeout_seconds = timeout_seconds
        self.registry_factory = registry_factory

    async def chat(self, request: ChatRequest, request_id: str | None = None) -> dict[str, Any]:
        started = time.perf_counter()
        effective_personality = resolve_effective_personality(request.personality)
        guidance = evaluate_behavior(request.behavior)
        behavior_instruction = render_behavior_instruction(guidance)
        memories = [m.model_dump() for m in request.memories]

        system_prompt = build_system_prompt(
            effective_personality["adaptive"], behavior_instruction, memories
        )
        messages: list[ChatMessage] = [ChatMessage(role="system", content=system_prompt)]

        history = list(request.messages)[-self.max_history_messages :]
        for item in history:
            if item.role == "system":
                continue
            messages.append(ChatMessage(role=item.role, content=item.content))
        # Avoid duplicating the current user turn when the caller includes it.
        if (
            not history
            or history[-1].role != "user"
            or history[-1].content.strip() != request.user_message.strip()
        ):
            messages.append(ChatMessage(role="user", content=request.user_message))

        routing = [
            {"provider": pref.provider, "model": pref.model}
            for pref in request.routing_preferences
        ]
        active_registry = self.registry
        if request.providers and self.registry_factory is not None:
            raw_providers = [provider.model_dump() for provider in request.providers]
            try:
                active_registry = self.registry_factory(raw_providers)
            except ValueError as exc:
                raise ProviderConfigurationError("invalid provider policy") from exc
        completion, fallbacks, attempts = await active_registry.complete(
            messages=messages,
            task="chat",
            routing_preferences=routing,
            timeout_seconds=self.timeout_seconds,
        )

        latency_ms = max(1, int((time.perf_counter() - started) * 1000))
        memory_candidates = extract_memory_candidates(request.user_message)
        behavior_hint = {
            "profile_name": guidance["profile_name"],
            "profile_version": guidance["profile_version"],
            "returning": guidance["returning"],
            "quiet_hours_active": guidance["quiet_hours_active"],
            "greeting_hint": guidance["greeting_hint"],
            "provider_attempts": attempts,
            "fallback_count": len(fallbacks),
        }
        return {
            "content": completion.content,
            "provider": completion.provider,
            "model": completion.model,
            "latency_ms": latency_ms,
            "usage": completion.usage,
            "fallbacks": fallbacks,
            "memory_candidates": memory_candidates,
            "behavior_hint": behavior_hint,
            "request_id": request_id or str(uuid.uuid4()),
            "personality_version": effective_personality["version"],
        }

