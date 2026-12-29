"""Deterministic local echo provider used for tests and keyless local runs."""

from __future__ import annotations

from typing import Any

from .base import BaseProvider, ChatMessage, ProviderCompletion, ProviderConfig


class EchoProvider(BaseProvider):
    """Produces a deterministic companion-style reply without external calls."""

    def __init__(self, config: ProviderConfig) -> None:
        self.config = config

    async def complete(
        self,
        messages: list[ChatMessage],
        model: str,
        timeout_seconds: float,
    ) -> ProviderCompletion:
        del timeout_seconds
        system = next((m.content for m in messages if m.role == "system"), "")
        user = next((m.content for m in reversed(messages) if m.role == "user"), "")
        style = "hangat" if "tone: warm" in system else "santai"
        reply = (
            f'Halo! Aku Fala. Aku dengar: "{user[:280]}". '
            f"Cerita lagi kalau mau, aku {style} nemenin."
        )
        memory_header = "Memori jangka panjang tentang owner"
        if memory_header in system:
            tail = system.split(memory_header, 1)[1]
            memory_line = next(
                (line.strip() for line in tail.splitlines() if line.strip().startswith("- ")),
                "",
            )
            if memory_line:
                reply += f" Aku masih ingat {memory_line[2:]}."
        usage: dict[str, Any] = {
            "prompt_messages": len(messages),
            "total_tokens": max(1, len(user.split()) + len(reply.split())),
        }
        return ProviderCompletion(
            content=reply,
            provider=self.config.name,
            model=model,
            usage=usage,
        )
