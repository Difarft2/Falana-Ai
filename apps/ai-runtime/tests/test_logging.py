import json
import logging

from fala_ai_runtime.logging import JsonFormatter, redact_mapping, redact_text


def test_redact_text_masks_bearer_and_inline_secrets() -> None:
    text = redact_text("Authorization: Bearer abc123.def-456 token=supersecret")
    assert "abc123" not in text
    assert "supersecret" not in text
    assert "***REDACTED***" in text


def test_log_formatter_redacts_extra_fields_and_includes_request_id() -> None:
    formatter = JsonFormatter()
    record = logging.LogRecord(
        "fala", logging.INFO, __file__, 1, "request done %s", ("Bearer xyz",), None
    )
    record.request_id = "req-1"
    record.authorization = "Bearer abc"
    record.api_key = "sk-secret"
    record.nested = {"token": "t0k", "safe": "ok"}
    payload = json.loads(formatter.format(record))

    assert payload["request_id"] == "req-1"
    assert payload["authorization"] == "***REDACTED***"
    assert payload["api_key"] == "***REDACTED***"
    assert payload["nested"]["token"] == "***REDACTED***"
    assert payload["nested"]["safe"] == "ok"
    assert "xyz" not in payload["message"]


def test_redact_mapping_case_insensitive() -> None:
    out = redact_mapping({"API_KEY": "x", "Session_Token": "y", "path": "/healthz"})
    assert out == {
        "API_KEY": "***REDACTED***",
        "Session_Token": "***REDACTED***",
        "path": "/healthz",
    }


def test_sensitive_mapping_does_not_leak_nested_lists_or_objects() -> None:
    out = redact_mapping(
        {
            "headers": {"Authorization": "Bearer secret-value", "X-Internal-Service-Token": "t0k"},
            "items": [{"api_key": "sk-1", "label": "ok"}],
            "safe_count": 3,
        }
    )
    rendered = json.dumps(out)
    assert "secret-value" not in rendered
    assert "t0k" not in rendered
    assert "sk-1" not in rendered
    assert out["safe_count"] == 3
