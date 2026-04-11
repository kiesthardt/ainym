from __future__ import annotations

from ners.domain.models import AnonymizationResult
from ners.domain.ports import EntityRecognizer, SubstitutionPolicy


class AnonymizeUseCase:
    """Orchestrates recognition then substitution (no HTTP / ML imports)."""

    def __init__(
        self,
        recognizer: EntityRecognizer,
        policy: SubstitutionPolicy,
    ) -> None:
        self._recognizer = recognizer
        self._policy = policy

    def execute(self, text: str, model_id: str) -> AnonymizationResult:
        spans = self._recognizer.recognize(text, model_id)
        return self._policy.apply(text, spans)
