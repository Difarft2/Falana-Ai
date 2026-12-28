"""FastAPI application entry point for the FALA AI runtime foundation."""

from fastapi import FastAPI

from . import __version__
from .config import Settings, get_settings
from .logging import configure_logging


def create_app(settings: Settings | None = None) -> FastAPI:
    """Create the FastAPI application."""
    active_settings = settings or get_settings()
    configure_logging(active_settings.log_level)

    app = FastAPI(
        title="FALA AI Runtime",
        version=__version__,
        docs_url="/docs",
        redoc_url=None,
    )

    @app.get("/healthz", tags=["system"])
    def healthz() -> dict[str, str]:
        return {
            "status": "ok",
            "service": "fala-ai-runtime",
            "version": __version__,
        }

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
