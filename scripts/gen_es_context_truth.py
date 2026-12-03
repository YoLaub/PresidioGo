"""Generate Spanish end-to-end truth, context enhancement included.

Presidio's official image ships only an English spaCy model, so first install
the Spanish one in the container (it goes away with the container):

    docker exec presidio-analyzer-e2e python -m spacy download es_core_news_sm
    docker exec -i -e PYTHONPATH=/app presidio-analyzer-e2e python - < scripts/gen_es_context_truth.py \
        > recognizers/es/testdata/es_context_truth.jsonl

The engine holds the 3 Spanish recognizers (no spaCy NER recognizer), with
the default LemmaContextAwareEnhancer and no score threshold. NIF and NIE are
validated (score 1.0 either way), so the passport (0.05) shows the window.
All values are synthetic (see gen_es_truth.py).
"""
import json

from presidio_analyzer import AnalyzerEngine, RecognizerRegistry
from presidio_analyzer.nlp_engine import NlpEngineProvider
from presidio_analyzer.predefined_recognizers.country_specific.spain import (
    es_nie_recognizer,
    es_nif_recognizer,
    es_passport_recognizer,
)

nlp = NlpEngineProvider(nlp_configuration={
    "nlp_engine_name": "spacy",
    "models": [{"lang_code": "es", "model_name": "es_core_news_sm"}],
}).create_engine()
registry = RecognizerRegistry(supported_languages=["es"])
for rec in [
    es_nif_recognizer.EsNifRecognizer(),
    es_nie_recognizer.EsNieRecognizer(),
    es_passport_recognizer.EsPassportRecognizer(),
]:
    registry.add_recognizer(rec)
engine = AnalyzerEngine(registry=registry, nlp_engine=nlp, supported_languages=["es"])

TEXTS = [
    "Mi pasaporte es AAA123456.",
    "Pasaporte AAA123456",
    "AAA123456 es mi pasaporte",
    "El pasaporte que me dieron en la oficina de la policía es AAA123456.",
    "Pasaporte uno dos tres cuatro cinco seis AAA123456",
    "Pasaporte alfa beta gamma delta épsilon AAA123456",
    "Pasaporte alfa beta gamma delta épsilon zeta AAA123456",
    "Número de pasaporte: PAS482917",
    "pasaporte:AAA123456",
    "Su passport number es XYZ654321",
    "Pasaporte-nuevo AAA123456 y pasaportes viejos BBB654321",
    "Pasaporte 12-34-56 78/90/12 AAA123456",
    "¿Pasaporte? ¡Sí! AAA123456",
    "Pasaportes: AAA123456, BBB654321 y CCC111222.",
    "El DNI 48291736Q, el NIE X4829173R y el pasaporte AAA123456.",
    (
        "Estimado cliente: su DNI 48291736Q y el NIE de su cónyuge X4829173R "
        "constan en el expediente, junto al pasaporte PAS482917."
    ),
]

for text in TEXTS:
    results = engine.analyze(text, language="es")
    out = sorted((r.entity_type, r.start, r.end, round(r.score, 4)) for r in results)
    print(json.dumps({"text": text, "results": out}, ensure_ascii=False))
