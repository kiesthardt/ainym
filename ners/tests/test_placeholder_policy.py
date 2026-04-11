from ners.domain.models import EntitySpan
from ners.infrastructure.substitution.placeholder import PlaceholderSubstitutionPolicy


def test_placeholder_replaces_in_order() -> None:
    policy = PlaceholderSubstitutionPolicy()
    text = "Jane met John"
    spans = [
        EntitySpan(0, 4, "PER", "Jane"),
        EntitySpan(9, 13, "PER", "John"),
    ]
    r = policy.apply(text, spans)
    assert r.anonymized_text == "[PERSON_1] met [PERSON_2]"
    assert len(r.substitutions) == 2
    assert r.substitutions[0].replacement == "[PERSON_1]"
    assert r.substitutions[1].replacement == "[PERSON_2]"


def test_merge_overlapping() -> None:
    policy = PlaceholderSubstitutionPolicy()
    text = "New York"
    spans = [
        EntitySpan(0, 3, "LOC", "New"),
        EntitySpan(0, 8, "LOC", "New York"),
    ]
    r = policy.apply(text, spans)
    assert r.anonymized_text == "[LOC_1]"
    assert len(r.substitutions) == 1
