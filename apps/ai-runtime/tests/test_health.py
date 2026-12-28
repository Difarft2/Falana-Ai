from fastapi.testclient import TestClient

from fala_ai_runtime import __version__
from fala_ai_runtime.main import create_app


def test_healthz() -> None:
    client = TestClient(create_app())

    response = client.get("/healthz")

    assert response.status_code == 200
    assert response.json() == {
        "status": "ok",
        "service": "fala-ai-runtime",
        "version": __version__,
    }
