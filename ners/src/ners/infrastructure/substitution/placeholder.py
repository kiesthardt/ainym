from __future__ import annotations

from ners.domain.models import AnonymizationResult, EntitySpan, Substitution
from ners.domain.ports import SubstitutionPolicy

# Map common NER label tails to stable entity_type buckets for placeholders.
_LABEL_TO_TYPE: dict[str, str] = {
    "PER": "PERSON",
    "PERSON": "PERSON",
    "ORG": "ORG",
    "ORGANIZATION": "ORG",
    "LOC": "LOC",
    "LOCATION": "LOC",
    "GPE": "GPE",
    "MISC": "MISC",
    "DATE": "DATE",
    "TIME": "TIME",
    "MONEY": "MONEY",
    "CARDINAL": "CARDINAL",
    "ORDINAL": "ORDINAL",
    "QUANTITY": "QUANTITY",
    "FAC": "FAC",
    "EVENT": "EVENT",
    "PRODUCT": "PRODUCT",
    "WORK_OF_ART": "WORK_OF_ART",
    "LAW": "LAW",
    "LANGUAGE": "LANGUAGE",
    "NORP": "NORP",
}


def _normalize_entity_type(label: str) -> str:
    raw = label.strip().upper()
    if "-" in raw:
        raw = raw.split("-", 1)[-1]
    return _LABEL_TO_TYPE.get(raw, raw or "ENTITY")


def _merge_overlapping(spans: list[EntitySpan], source: str) -> list[EntitySpan]:
    if not spans:
        return []
    ordered = sorted(spans, key=lambda s: (s.start, s.end))
    out: list[EntitySpan] = []
    for sp in ordered:
        if out and sp.start < out[-1].end:
            prev = out[-1]
            start = prev.start
            end = max(prev.end, sp.end)
            out[-1] = EntitySpan(
                start=start,
                end=end,
                label=prev.label,
                text=source[start:end],
            )
        else:
            out.append(sp)
    return out


class PlaceholderSubstitutionPolicy(SubstitutionPolicy):
    """Replaces entities with [TYPE_n] placeholders; substitution list is stable for clients."""

    def apply(self, text: str, spans: list[EntitySpan]) -> AnonymizationResult:
        merged = _merge_overlapping(spans, text)
        if not merged:
            return AnonymizationResult(anonymized_text=text, substitutions=())

        per_type_counter: dict[str, int] = {}
        substitutions: list[Substitution] = []

        anonymized = text
        for sp in sorted(merged, key=lambda s: s.start, reverse=True):
            et = _normalize_entity_type(sp.label)
            per_type_counter[et] = per_type_counter.get(et, 0) + 1
            n = per_type_counter[et]
            replacement = f"[{et}_{n}]"
            substitutions.append(
                Substitution(
                    entity_type=et,
                    start=sp.start,
                    end=sp.end,
                    original=sp.text,
                    replacement=replacement,
                    label=sp.label,
                )
            )
            anonymized = anonymized[: sp.start] + replacement + anonymized[sp.end :]

        substitutions.sort(key=lambda s: s.start)
        return AnonymizationResult(
            anonymized_text=anonymized,
            substitutions=tuple(substitutions),
        )
