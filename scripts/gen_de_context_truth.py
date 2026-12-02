"""Generate German end-to-end truth, context enhancement included.

Presidio's official image ships only an English spaCy model, so first install
the German one in the container (it goes away with the container):

    docker exec presidio-analyzer-e2e python -m spacy download de_core_news_sm
    docker exec -i -e PYTHONPATH=/app presidio-analyzer-e2e python - < scripts/gen_de_context_truth.py \
        > recognizers/de/testdata/de_context_truth.jsonl

The engine holds only the 13 German recognizers (no spaCy NER recognizer),
with the default LemmaContextAwareEnhancer and no score threshold. All values
are synthetic (see gen_de_truth.py).
"""
import json

from presidio_analyzer import AnalyzerEngine, RecognizerRegistry
from presidio_analyzer.nlp_engine import NlpEngineProvider
from presidio_analyzer.predefined_recognizers.country_specific import germany  # noqa: F401
from presidio_analyzer.predefined_recognizers.country_specific.germany import (
    de_bsnr_recognizer as bsnr,
    de_fuehrerschein_recognizer as fs,
    de_handelsregister_recognizer as hr,
    de_health_insurance_recognizer as kv,
    de_id_card_recognizer as idc,
    de_kfz_recognizer as kfz,
    de_lanr_recognizer as lanr,
    de_passport_recognizer as pp,
    de_plz_recognizer as plz,
    de_social_security_recognizer as rv,
    de_tax_id_recognizer as tid,
    de_tax_number_recognizer as tnr,
    de_vat_id_recognizer as vat,
)

nlp = NlpEngineProvider(nlp_configuration={
    "nlp_engine_name": "spacy",
    "models": [{"lang_code": "de", "model_name": "de_core_news_sm"}],
}).create_engine()
registry = RecognizerRegistry(supported_languages=["de"])
for rec in [
    tid.DeTaxIdRecognizer(), tnr.DeTaxNumberRecognizer(), pp.DePassportRecognizer(),
    idc.DeIdCardRecognizer(), rv.DeSocialSecurityRecognizer(), kv.DeHealthInsuranceRecognizer(),
    kfz.DeKfzRecognizer(), hr.DeHandelsregisterRecognizer(), plz.DePlzRecognizer(),
    lanr.DeLanrRecognizer(), bsnr.DeBsnrRecognizer(), vat.DeVatIdRecognizer(),
    fs.DeFuehrerscheinRecognizer(),
]:
    registry.add_recognizer(rec)
engine = AnalyzerEngine(registry=registry, nlp_engine=nlp, supported_languages=["de"])

TEXTS = [
    "Meine Steuer-ID lautet 86095742719.",
    "Steuernummer 181/815/08155 beim Finanzamt",
    "Die Steuernummern sind 133/8150/8159 und 21/815/08150.",
    "Mein Finanzamt hat mir 133/8150/8159 zugeteilt.",
    "133/8150/8159 ist meine Steuernummer.",
    "Wohnhaft in der Hauptstraße 5, 10115 Berlin.",
    "PLZ: 80331 München",
    "Die Postleitzahl lautet 01001.",
    "Lieferadresse: Gartenweg 3, 22085 Hamburg",
    "10115 Berlin ohne Kontext",
    "Kennzeichen B AB 1234",
    "Mein Auto hat das Kennzeichen M-XY-999.",
    "Das Fahrzeug S AB 12 parkt hier.",
    "Die Fahrzeuge HH-AB 1234 und KA EF 1H.",
    "Amtsgericht Köln HRB 12345",
    "Die GmbH ist unter HRB 98765 eingetragen.",
    "Betriebsstättennummer 021234568",
    "Die Praxis hat die BSNR 381789045.",
    "Meine Arztnummer ist 123456601.",
    "Das Rezept vom Hausarzt: 234567770.",
    "Krankenversichertennummer A000500015 bei der AOK",
    "Versichertennummer Z123456783",
    "Rentenversicherungsnummer 15070649C103",
    "Der Reisepass C01X00T41 ist gültig.",
    "Personalausweis T22000124",
    "USt-IdNr. DE136912011 und falsch DE136912012",
    "Rechnung mit der Mehrwertsteuer DE 136 912 012",
    "Führerscheinnummer BO12345678A",
    "Mein Führerschein hat die Nummer HH98765432C.",
    "Ein langer Satz mit vielen Wörtern vor der Zahl Postleitzahl eins zwei drei vier fünf sechs 10115",
    (
        "Sehr geehrte Damen und Herren, meine Steuer-ID ist 86095742719, "
        "meine Rentenversicherungsnummer 15070649C103, Versichertennummer A000500015. "
        "Wohnhaft in 10115 Berlin, Fahrzeug B XY 2024E. Firma: HRB 98765, "
        "USt-IdNr. DE136912011. Personalausweis L01X00T44."
    ),
]

for text in TEXTS:
    results = engine.analyze(text, language="de", return_decision_process=True)
    out = sorted((r.entity_type, r.start, r.end, round(r.score, 4)) for r in results)
    print(json.dumps({"text": text, "results": out}, ensure_ascii=False))
