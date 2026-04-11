from __future__ import annotations

import gc
import threading
from collections import OrderedDict
from typing import Any, Callable

# transformers pipeline type is dynamic
PipelineFactory = Callable[[str], Any]


class LRUModelRegistry:
    """Thread-safe LRU cache of HF pipelines keyed by model id."""

    def __init__(self, max_loaded: int = 2, factory: PipelineFactory | None = None) -> None:
        self._max_loaded = max(0, max_loaded)
        self._factory = factory or self._default_factory
        self._lock = threading.Lock()
        self._cache: OrderedDict[str, Any] = OrderedDict()

    @staticmethod
    def _default_factory(model_id: str) -> Any:
        from transformers import pipeline

        return pipeline(
            "ner",
            model=model_id,
            tokenizer=model_id,
            aggregation_strategy="simple",
        )

    @property
    def max_loaded(self) -> int:
        return self._max_loaded

    def set_max_loaded(self, n: int) -> list[str]:
        """Update cap; evict LRU until within cap. Returns model ids still loaded."""
        with self._lock:
            self._max_loaded = max(0, int(n))
            self._evict_unlocked()
            return list(self._cache.keys())

    def _evict_unlocked(self) -> None:
        if self._max_loaded <= 0:
            return
        while len(self._cache) > self._max_loaded:
            self._cache.popitem(last=False)
        gc.collect()

    def acquire(self, model_id: str) -> Any:
        """Return pipeline for model_id, loading and evicting as needed."""
        with self._lock:
            if model_id in self._cache:
                self._cache.move_to_end(model_id)
                return self._cache[model_id]

            pipe = self._factory(model_id)
            self._cache[model_id] = pipe
            self._cache.move_to_end(model_id)
            self._evict_unlocked()
            return pipe

    def loaded_model_ids(self) -> list[str]:
        with self._lock:
            return list(self._cache.keys())
