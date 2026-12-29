from fastapi.testclient import TestClient

from fala_ai_runtime.config import Settings
from fala_ai_runtime.main import create_app

TOKEN = "test-internal-token"


def _client() -> TestClient:
    settings = Settings(
        _env_file=None,
        internal_service_token=TOKEN,
        docs_enabled=False,
    )
    return TestClient(create_app(settings))


def test_health_is_public_and_docs_disabled_by_default() -> None:
    client = _client()
    assert client.get("/healthz").status_code == 200
    assert client.get("/docs").status_code == 404
    assert client.get("/openapi.json").status_code == 404


def test_v1_requires_internal_token_fail_closed() -> None:
    client = _client()
    assert client.get("/v1/providers").status_code == 401
    wrong = client.get("/v1/providers", headers={"X-Internal-Service-Token": "wrong"})
    assert wrong.status_code == 401
    ok = client.get("/v1/providers", headers={"X-Internal-Service-Token": TOKEN})
    assert ok.status_code == 200
    assert ok.json()["providers"][0]["name"] == "echo"
    assert "api_key" not in str(ok.json()).replace("api_key_env", "")

    # Unconfigured token must reject everything (fail-closed).
    unconfigured = TestClient(create_app(Settings(_env_file=None, internal_service_token="")))
    assert unconfigured.get("/v1/providers").status_code == 401
    unconfigured_status = unconfigured.get(
        "/internal/status", headers={"X-Internal-Service-Token": ""}
    )
    assert unconfigured_status.status_code == 401


def test_request_id_is_propagated() -> None:
    client = _client()
    headers = {"X-Internal-Service-Token": TOKEN, "X-Request-ID": "req-abc-123"}
    response = client.get("/internal/status", headers=headers)
    assert response.status_code == 200
    assert response.headers["X-Request-ID"] == "req-abc-123"
    generated = client.get("/healthz")
    assert generated.headers.get("X-Request-ID")
