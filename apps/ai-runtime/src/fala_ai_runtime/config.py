"""Environment-driven configuration for the FALA AI runtime."""

from functools import lru_cache

from pydantic import field_validator
from pydantic_settings import BaseSettings, SettingsConfigDict

_ALLOWED_LOG_LEVELS = {"CRITICAL", "ERROR", "WARNING", "INFO", "DEBUG"}


class Settings(BaseSettings):
    """Runtime settings loaded from FALA_AI_RUNTIME_* environment variables."""

    model_config = SettingsConfigDict(
        env_prefix="FALA_AI_RUNTIME_",
        env_file=".env",
        env_file_encoding="utf-8",
        extra="ignore",
    )

    environment: str = "local"
    host: str = "127.0.0.1"
    port: int = 8001
    log_level: str = "INFO"

    @field_validator("log_level")
    @classmethod
    def normalize_log_level(cls, value: str) -> str:
        level = value.strip().upper()
        if level not in _ALLOWED_LOG_LEVELS:
            allowed = ", ".join(sorted(_ALLOWED_LOG_LEVELS))
            raise ValueError(f"log_level must be one of: {allowed}")
        return level


@lru_cache
def get_settings() -> Settings:
    """Return cached runtime settings."""
    return Settings()
