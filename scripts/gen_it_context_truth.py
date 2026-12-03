"""Generate Italian end-to-end truth, context enhancement included.

Presidio's official image ships only an English spaCy model, so first install
the Italian one in the container (it goes away with the container):

    docker exec presidio-analyzer-e2e python -m spacy download it_core_news_sm
    docker exec -i -e PYTHONPATH=/app presidio-analyzer-e2e python - < scripts/gen_it_context_truth.py \
        > recognizers/it/testdata/it_context_truth.jsonl

The engine holds the 5 Italian recognizers (no spaCy NER recognizer), with
the default LemmaContextAwareEnhancer and no score threshold. The weak
patterns (driver license 0.2, identity card and passport 0.01, fiscal code
with a wrong check letter 0.3) show the window. All values are synthetic
(see gen_it_truth.py).
"""
import json

from presidio_analyzer import AnalyzerEngine, RecognizerRegistry
from presidio_analyzer.nlp_engine import NlpEngineProvider
from presidio_analyzer.predefined_recognizers.country_specific.italy import (
    it_driver_license_recognizer,
    it_fiscal_code_recognizer,
    it_identity_card_recognizer,
    it_passport_recognizer,
    it_vat_code,
)

nlp = NlpEngineProvider(nlp_configuration={
    "nlp_engine_name": "spacy",
    "models": [{"lang_code": "it", "model_name": "it_core_news_sm"}],
}).create_engine()
registry = RecognizerRegistry(supported_languages=["it"])
for rec in [
    it_driver_license_recognizer.ItDriverLicenseRecognizer(),
    it_fiscal_code_recognizer.ItFiscalCodeRecognizer(),
    it_identity_card_recognizer.ItIdentityCardRecognizer(),
    it_passport_recognizer.ItPassportRecognizer(),
    it_vat_code.ItVatCodeRecognizer(),
]:
    registry.add_recognizer(rec)
engine = AnalyzerEngine(registry=registry, nlp_engine=nlp, supported_languages=["it"])

TEXTS = [
    "Il mio passaporto è YA1234567.",
    "Patente AB1234567C",
    "AB1234567C è la mia patente",
    "La patente che mi hanno rilasciato in prefettura a Roma è AB1234567C.",
    "Patente uno due tre quattro cinque sei AB1234567C",
    "Patente alfa beta gamma delta epsilon AB1234567C",
    "Patente alfa beta gamma delta epsilon zeta AB1234567C",
    "Numero della carta d'identità: CA12345AB",
    "carta:CA12345AB e cie:1234567AB",
    "Codice fiscale BNCMRA85T10H501A, il cf BNCMRA85T10H501A",
    "Documento di riconoscimento per l'espatrio AB 1234567",
    "Viaggio all'estero, dogana: YA1234567",
    "Passaporto-nuovo YA1234567 e patente-vecchia AB1234567C",
    "Le mie patenti: AB1234567C e CD7654321E",
    "I passaporti italiani YA1234567 e YB7654321",
    "Documenti e carte d'identità elettroniche: CA12345AB",
    "Viaggiando con il passaporto elettronico YA1234567",
    "Partita IVA 04829173055, piva 17382619041, P.IVA 04829173056",
    (
        "Gentile cliente, il suo codice fiscale BNCMRA85T10H501U e la partita IVA "
        "04829173055 risultano registrati; allegare la carta d'identità CA12345AB "
        "e il passaporto YA1234567."
    ),
]

for text in TEXTS:
    results = engine.analyze(text, language="it")
    out = sorted((r.entity_type, r.start, r.end, round(r.score, 4)) for r in results)
    print(json.dumps({"text": text, "results": out}, ensure_ascii=False))
