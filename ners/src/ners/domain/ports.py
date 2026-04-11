from __future__ import annotations

from typing import Protocol

from ners.domain.models import AnonymizationResult, EntitySpan


class EntityRecognizer(Protocol):
    def recognize(self, text: str, model_id: str) -> list[EntitySpan]:
        """Return non-empty entity spans with valid offsets into text."""
        ...


class SubstitutionPolicy(Protocol):
    def apply(self, text: str, spans: list[EntitySpan]) -> AnonymizationResult:
        ...
