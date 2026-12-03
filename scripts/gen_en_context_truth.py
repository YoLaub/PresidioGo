"""Generate English end-to-end truth for the context window.

Runs Presidio's default English registry without the spaCy NER recognizer,
with the default LemmaContextAwareEnhancer and no score threshold.
The first line lists the entity types the engine supports. Each text
puts a context word at a different distance from an entity, behind stop
words, hyphens or multi-word phrases. All values are synthetic.

    docker exec -i -e PYTHONPATH=/app presidio-analyzer-e2e python - < scripts/gen_en_context_truth.py \
        > contextaware/testdata/en_context_truth.jsonl
"""
import json

from presidio_analyzer import AnalyzerEngine

engine = AnalyzerEngine(supported_languages=["en"])
engine.registry.remove_recognizer("SpacyRecognizer")

TEXTS = [
    # Stop words between the context word and the entity.
    "My social security number, which I gave to you and to them, is 536-90-4399.",
    "Security: it is the one that was given to me by them, 536-90-4399",
    "Security alpha beta gamma delta epsilon 536-90-4399",
    "Security alpha beta gamma delta 536-90-4399",
    "Security alpha beta gamma delta epsilon zeta 536-90-4399",
    "The account that we had all been using for years is 912345678901.",
    "Account alpha beta gamma delta epsilon 912345678901",
    "Account alpha beta gamma delta epsilon zeta 912345678901",
    "He said that his passport was in the car and it is A12345678.",
    "Passport one two three four five A12345678",
    "Passport one two three four five six A12345678",
    # Context after the entity (suffix window 0: only the entity's own token).
    "536-90-4399 is my social security number",
    "A12345678 passport",
    # Context attached to the entity.
    "ssn:536-90-4399",
    "SSN 536-90-4399",
    "passport#A12345678",
    # Multi-word context words: Presidio compares one token at a time.
    "The patient's national health service number is 401 023 2137.",
    "Ask the health authority about 401 023 2137",
    "Their national provider number is 1234567893.",
    "npi 1234567893",
    # Hyphens: English spaCy splits them, so each part counts as a word.
    "My driver-license is D1234567 now",
    "Long-standing, well-known, never-ending, self-evident license-free D1234567",
    "Check the bank-account details: 912345678901",
    "Account up-to-date as of today, state-of-the-art 912345678901",
    # Digits and punctuation in the window.
    "Account 1111 2222 3333 4444 5555 912345678901",
    "Account 1111-2222-3333 912345678901",
    "Account 1/2/3/4/5/6 912345678901",
    "Account (see: below), [ref] 912345678901",
    "Account, a, b, c, d, e 912345678901",
    # Phones and dates with and without context.
    "You can call me on the phone at 212-555-0100 tomorrow",
    "Phone alpha beta gamma delta epsilon zeta 212-555-0100",
    "Date of birth: it was on the 01/02/1990",
    "Born alpha beta gamma delta epsilon zeta 01/02/1990",
    # Several entities in one sentence.
    "SSN 536-90-4399 and then the other one, 536-90-4401, and passport A12345678.",
    "My ITIN is 912-70-1234 and my tax id is 912-80-1234",
    "Contractions: it's what I've got and what we'd use, ssn's 536-90-4399",
    "Medicare beneficiary id 1EG4-TE5-MK73 for the patient",
    "The cms said that it was 1EG4-TE5-MK73",
]

print(json.dumps({"supported": sorted(engine.get_supported_entities("en"))}))
for text in TEXTS:
    results = engine.analyze(text, language="en")
    out = sorted((r.entity_type, r.start, r.end, round(r.score, 4)) for r in results)
    print(json.dumps({"text": text, "results": out}, ensure_ascii=False))
