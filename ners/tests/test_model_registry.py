from ners.infrastructure.model_registry import LRUModelRegistry


def test_lru_evicts_oldest() -> None:
    created: list[str] = []

    def factory(mid: str) -> str:
        created.append(mid)
        return f"pipe:{mid}"

    r = LRUModelRegistry(max_loaded=2, factory=factory)
    assert r.acquire("a") == "pipe:a"
    assert r.acquire("b") == "pipe:b"
    assert set(r.loaded_model_ids()) == {"a", "b"}
    assert r.acquire("c") == "pipe:c"
    assert set(r.loaded_model_ids()) == {"b", "c"}
    assert created == ["a", "b", "c"]


def test_set_max_loaded_evicts() -> None:
    def factory(mid: str) -> str:
        return mid

    r = LRUModelRegistry(max_loaded=10, factory=factory)
    r.acquire("x")
    r.acquire("y")
    loaded = r.set_max_loaded(1)
    assert len(loaded) == 1
    assert loaded == ["y"]


def test_unlimited_when_max_zero() -> None:
    def factory(mid: str) -> str:
        return mid

    r = LRUModelRegistry(max_loaded=0, factory=factory)
    for k in ("a", "b", "c"):
        r.acquire(k)
    assert len(r.loaded_model_ids()) == 3
