"""FastAPI application entry point for the FALA AI runtime."""

from __future__ import annotations

import hmac
import logging
import re
import time
import uuid
from collections.abc import AsyncIterator
from contextlib import asynccontextmanager
from typing import Any

from fastapi import Depends, FastAPI, Header, HTTPException, Request
from fastapi.responses import JSONResponse
from pydantic import BaseModel, ConfigDict

from . import __version__
from .behavior import evaluate_behavior
from .chat_service import ChatRequest, ChatService, ProviderConfigurationError
from .config import Settings, get_settings, parse_providers, parse_routing_policy
from .logging import configure_logging
from .memory_extractor import extract_memory_candidates
from .personality import fixed_core_identity, resolve_effective_personality
from .providers import ProviderRegistry, ProviderRegistryError

logger = logging.getLogger("fala_ai_runtime.http")
_REQUEST_ID_RE = re.compile(r"^[A-Za-z0-9_.:-]{1,128}$")


class MemoryExtractRequest(BaseModel):
    model_config = ConfigDict(extra="ignore")
    text: str


def _build_registry(settings: Settings) -> ProviderRegistry:
    providers = parse_providers(settings)
    routing = parse_routing_policy(settings)
    return ProviderRegistry.from_raw(
        providers,
        routing,
        max_attempts_per_target=settings.provider_max_attempts,
        retry_backoff_seconds=settings.provider_retry_backoff_seconds,
        max_retry_after_seconds=settings.provider_max_retry_after_seconds,
    )


def create_app(settings: Settings | None = None) -> FastAPI:
    """Create the FastAPI application with provider, chat and companion services."""
    active_settings = settings or get_settings()
    configure_logging(active_settings.log_level)

    registry = _build_registry(active_settings)
    runtime_routing = parse_routing_policy(active_settings)

    def registry_factory(raw_providers: list[dict[str, Any]]) -> ProviderRegistry:
        return ProviderRegistry.from_raw(
            raw_providers,
            runtime_routing,
            max_attempts_per_target=active_settings.provider_max_attempts,
            retry_backoff_seconds=active_settings.provider_retry_backoff_seconds,
            max_retry_after_seconds=active_settings.provider_max_retry_after_seconds,
        )

    chat_service = ChatService(
        registry,
        max_history_messages=active_settings.max_history_messages,
        timeout_seconds=active_settings.provider_timeout_seconds,
        registry_factory=registry_factory,
    )

    @asynccontextmanager
    async def lifespan(_app: FastAPI) -> AsyncIterator[None]:
        logger.info(
            "AI runtime started",
            extra={
                "event": "runtime_started",
                "environment": active_settings.environment,
                "provider_count": len(registry.provider_names()),
            },
        )
        yield
        logger.info("AI runtime stopped", extra={"event": "runtime_stopped"})

    docs_enabled = active_settings.docs_enabled
    app = FastAPI(
        title="FALA AI Runtime",
        version=__version__,
        docs_url="/docs" if docs_enabled else None,
        redoc_url=None,
        openapi_url="/openapi.json" if docs_enabled else None,
        lifespan=lifespan,
    )
    app.state.settings = active_settings
    app.state.registry = registry
    app.state.chat_service = chat_service

    @app.middleware("http")
    async def request_context(request: Request, call_next: Any) -> Any:
        incoming = request.headers.get("X-Request-ID", "").strip()
        request_id = incoming if _REQUEST_ID_RE.match(incoming) else str(uuid.uuid4())
        request.state.request_id = request_id
        started = time.perf_counter()
        response = await call_next(request)
        duration_ms = int((time.perf_counter() - started) * 1000)
        response.headers["X-Request-ID"] = request_id
        logger.info(
            "http request",
            extra={
                "event": "http_request",
                "request_id": request_id,
                "method": request.method,
                "path": request.url.path,
                "status": response.status_code,
                "duration_ms": duration_ms,
            },
        )
        return response

    def require_internal_token(
        x_internal_service_token: str | None = Header(
            default=None, alias="X-Internal-Service-Token"
        ),
    ) -> None:
        configured = active_settings.internal_service_token.strip()
        presented = (x_internal_service_token or "").strip()
        if not configured:
            raise HTTPException(
                status_code=401,
                detail={
                    "code": "internal_token_not_configured",
                    "message": "internal auth is not configured",
                },
            )
        if not presented or not hmac.compare_digest(presented, configured):
            raise HTTPException(
                status_code=401,
                detail={
                    "code": "invalid_internal_token",
                    "message": "invalid internal service token",
                },
            )

    @app.get("/healthz", tags=["system"])
    def healthz() -> dict[str, str]:
        return {
            "status": "ok",
            "service": "fala-ai-runtime",
            "version": __version__,
        }

    @app.get("/internal/status", tags=["system"], dependencies=[Depends(require_internal_token)])
    def internal_status() -> dict[str, Any]:
        return {
            "status": "ok",
            "service": "fala-ai-runtime",
            "version": __version__,
            "environment": active_settings.environment,
            "providers": registry.describe(),
            "docs_enabled": active_settings.docs_enabled,
        }

    @app.get("/v1/providers", tags=["providers"], dependencies=[Depends(require_internal_token)])
    def list_providers() -> dict[str, Any]:
        return {
            "providers": registry.describe(),
            "routing_policy": parse_routing_policy(active_settings),
        }

    @app.get(
        "/v1/personality/identity",
        tags=["personality"],
        dependencies=[Depends(require_internal_token)],
    )
    def personality_identity() -> dict[str, Any]:
        return {
            "fixed_core": fixed_core_identity(),
            "default_adaptive": resolve_effective_personality({})["adaptive"],
        }

    @app.post("/v1/memory/extract", tags=["memory"], dependencies=[Depends(require_internal_token)])
    def memory_extract(body: MemoryExtractRequest) -> dict[str, Any]:
        return {"candidates": extract_memory_candidates(body.text)}

    @app.post(
        "/v1/behavior/evaluate",
        tags=["behavior"],
        dependencies=[Depends(require_internal_token)],
    )
    def behavior_evaluate(body: dict[str, Any]) -> dict[str, Any]:
        return evaluate_behavior(body)

    @app.post("/v1/chat", tags=["chat"], dependencies=[Depends(require_internal_token)])
    async def chat(body: ChatRequest, request: Request) -> Any:
        request_id = getattr(request.state, "request_id", None)
        try:
            result = await chat_service.chat(body, request_id=request_id)
        except ProviderConfigurationError:
            logger.warning(
                "chat failed: invalid provider policy",
                extra={"event": "chat_invalid_provider_policy", "request_id": request_id},
            )
            return JSONResponse(
                status_code=422,
                content={
                    "error": {
                        "code": "invalid_provider_policy",
                        "message": "core provider policy is invalid",
                    }
                },
            )
        except ProviderRegistryError as exc:
            logger.warning(
                "chat failed: providers unavailable",
                extra={
                    "event": "chat_providers_unavailable",
                    "request_id": request_id,
                    "attempt_count": len(exc.attempts),
                    "attempts": exc.attempts,
                },
            )
            return JSONResponse(
                status_code=503,
                content={
                    "error": {
                        "code": "providers_unavailable",
                        "message": "all configured AI providers failed",
                        "attempts": [
                            {"target": a.get("target"), "code": a.get("code")}
                            for a in exc.attempts
                        ],
                    }
                },
            )
        return result

    return app


app = create_app()


def run() -> None:
    """Run the AI runtime with Uvicorn using environment configuration."""
    import uvicorn

    settings = get_settings()
    uvicorn.run(
        "fala_ai_runtime.main:app",
        host=settings.host,
        port=settings.port,
        log_level=settings.log_level.lower(),
    )
