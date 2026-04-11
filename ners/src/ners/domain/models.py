from __future__ import annotations

from dataclasses import dataclass


@dataclass(frozen=True, slots=True)
class EntitySpan:
    """Character offsets in the original text (half-open [start, end))."""

    start: int
    end: int
    label: str
    text: str


@dataclass(frozen=True, slots=True)
class Substitution:
    entity_type: str
    start: int
    end: int
    original: str
    replacement: str
    label: str = ""


@dataclass(frozen=True, slots=True)
class AnonymizationResult:
    anonymized_text: str
    substitutions: tuple[Substitution, ...]
