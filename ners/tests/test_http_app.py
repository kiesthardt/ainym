from fastapi.testclient import TestClient

from ners.infrastructure.http_app import create_app
from ners.infrastructure.model_registry import LRUModelRegistry


def _fake_pipeline(text: str) -> list[dict]:
    if not text:
        return []
    return [
        {
            "entity_group": "PER",
            "score": 0.99,
            "word": text[:4],
            "start": 0,
            "end": min(4, len(text)),
        }
    ]


def test_anonymize_uses_registry_factory() -> None:
    reg = LRUModelRegistry(max_loaded=2, factory=lambda _mid: _fake_pipeline)
    app = create_app(registry=reg)
    client = TestClient(app)
    res = client.post(
        "/v1/anonymize",
        json={"text": "Alice works", "model": "dummy/model"},
    )
    assert res.status_code == 200
    data = res.json()
    assert "[PERSON_1]" in data["anonymized_text"]
    assert len(data["substitutions"]) == 1
    assert data["substitutions"][0]["entity_type"] == "PERSON"


def test_model_id_rejected() -> None:
    app = create_app(
        registry=LRUModelRegistry(max_loaded=2, factory=lambda _mid: _fake_pipeline)
    )
    client = TestClient(app)
    res = client.post(
        "/v1/anonymize",
        json={"text": "x", "model": "../evil"},
    )
    assert res.status_code == 400


def test_model_cache_config() -> None:
    reg = LRUModelRegistry(max_loaded=2, factory=lambda mid: mid)
    app = create_app(registry=reg)
    client = TestClient(app)
    res = client.put("/v1/config/model-cache", json={"max_loaded_models": 1})
    assert res.status_code == 200
    body = res.json()
    assert body["max_loaded_models"] == 1


def test_health() -> None:
    client = TestClient(create_app())
    assert client.get("/health").json() == {"status": "ok"}
