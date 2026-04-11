from __future__ import annotations

from typing import Any

from ners.domain.models import EntitySpan
from ners.domain.ports import EntityRecognizer
from ners.infrastructure.model_registry import LRUModelRegistry


class HuggingFaceRecognizer(EntityRecognizer):
    """NER via transformers pipeline + LRU registry."""

    def __init__(self, registry: LRUModelRegistry) -> None:
        self._registry = registry

    def recognize(self, text: str, model_id: str) -> list[EntitySpan]:
        if not text:
            return []
        pipe: Any = self._registry.acquire(model_id)
        raw = pipe(text)
        return _spans_from_hf_output(raw, text)


def _spans_from_hf_output(raw: list[dict[str, Any]], source: str) -> list[EntitySpan]:
    spans: list[EntitySpan] = []
    for item in raw:
        start = int(item.get("start", 0))
        end = int(item.get("end", 0))
        if end <= start or start < 0 or end > len(source):
            continue
        label = str(item.get("entity_group", item.get("label", "ENTITY")))
        surface = source[start:end]
        spans.append(EntitySpan(start=start, end=end, label=label, text=surface))
    return spans
