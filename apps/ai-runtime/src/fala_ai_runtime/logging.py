"""Structured JSON logging with secret redaction for the FALA AI runtime."""

import json
import logging
import re
from datetime import UTC, datetime
from typing import Any

REDACTED = "***REDACTED***"

_SENSITIVE_KEY = re.compile(
    r"(authorization|token|secret|password|passwd|pin|api[_-]?key|cookie|credential)",
    re.IGNORECASE,
)
_BEARER = re.compile(r"(?i)(bearer\s+)[A-Za-z0-9._~+/=-]+")
_SECRET_VALUE = re.compile(r"(?i)((?:api[_-]?key|token|secret|password)\s*[=:]\s*)\S+")

_EXTRA_SKIP = {
    "name", "msg", "args", "levelname", "levelno", "pathname", "filename", "module",
    "exc_info", "exc_text", "stack_info", "lineno", "funcName", "created", "msecs",
    "relativeCreated", "thread", "threadName", "processName", "process", "message",
    "taskName",
}


def redact_text(value: str) -> str:
    """Redact bearer tokens and inline secret values from free-form text."""
    redacted = _BEARER.sub(r"\1" + REDACTED, value)
    return _SECRET_VALUE.sub(r"\1" + REDACTED, redacted)


def _redact_value(value: Any) -> Any:
    if isinstance(value, dict):
        return redact_mapping(value)
    if isinstance(value, list):
        return [_redact_value(item) for item in value]
    if isinstance(value, tuple):
        return tuple(_redact_value(item) for item in value)
    if isinstance(value, str):
        return redact_text(value)
    return value


def redact_mapping(data: dict[str, Any]) -> dict[str, Any]:
    """Recursively redact sensitive keys and values in a mapping."""
    out: dict[str, Any] = {}
    for key, value in data.items():
        if _SENSITIVE_KEY.search(str(key)):
            out[key] = REDACTED
        else:
            out[key] = _redact_value(value)
    return out


class JsonFormatter(logging.Formatter):
    """Format log records as single-line JSON objects."""

    def format(self, record: logging.LogRecord) -> str:
        payload: dict[str, Any] = {
            "timestamp": datetime.fromtimestamp(record.created, tz=UTC).isoformat(),
            "level": record.levelname,
            "logger": record.name,
            "message": redact_text(record.getMessage()),
            "service": "fala-ai-runtime",
        }
        request_id = getattr(record, "request_id", None)
        if request_id:
            payload["request_id"] = request_id
        extras: dict[str, Any] = {}
        for key, value in record.__dict__.items():
            if key in _EXTRA_SKIP or key.startswith("_") or key == "request_id":
                continue
            extras[key] = value
        if extras:
            payload.update(redact_mapping(extras))
        if record.exc_info:
            payload["exception"] = redact_text(self.formatException(record.exc_info))
        return json.dumps(payload, ensure_ascii=False, default=str)


def configure_logging(level: str = "INFO") -> None:
    """Configure root logging with a JSON handler."""
    handler = logging.StreamHandler()
    handler.setFormatter(JsonFormatter())

    root = logging.getLogger()
    root.handlers.clear()
    root.addHandler(handler)
    root.setLevel(level.upper())
