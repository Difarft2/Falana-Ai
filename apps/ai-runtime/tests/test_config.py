import pytest
from pydantic import ValidationError

from fala_ai_runtime.config import Settings


def test_settings_defaults() -> None:
    settings = Settings(_env_file=None)

    assert settings.environment == "local"
    assert settings.host == "127.0.0.1"
    assert settings.port == 8001
    assert settings.log_level == "INFO"


def test_log_level_normalization() -> None:
    settings = Settings(_env_file=None, log_level="debug")

    assert settings.log_level == "DEBUG"


def test_settings_from_environment(monkeypatch: pytest.MonkeyPatch) -> None:
    monkeypatch.setenv("FALA_AI_RUNTIME_HOST", "127.0.0.2")
    monkeypatch.setenv("FALA_AI_RUNTIME_PORT", "9001")

    settings = Settings(_env_file=None)

    assert settings.host == "127.0.0.2"
    assert settings.port == 9001


def test_invalid_log_level() -> None:
    with pytest.raises(ValidationError):
        Settings(_env_file=None, log_level="verbose")
