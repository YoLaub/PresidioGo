"""Generate the Spanish recognizers' ground truth from Presidio itself.

The official service does not serve "es", so this script instantiates the 3
recognizers of predefined_recognizers/country_specific/spain with their
defaults (engine flags include IGNORECASE), runs them on each text and applies
EntityRecognizer.remove_duplicates to the union, as AnalyzerEngine does before
context enhancement.

    docker exec -i -e PYTHONPATH=/app presidio-analyzer-e2e python - < scripts/gen_es_truth.py \
        > recognizers/es/testdata/es_truth.jsonl

All identifiers are synthetic: control letters are computed below.
"""
import json

from presidio_analyzer import EntityRecognizer
from presidio_analyzer.predefined_recognizers.country_specific.spain import (
    es_nie_recognizer,
    es_nif_recognizer,
    es_passport_recognizer,
)

RECOGNIZERS = [
    es_nif_recognizer.EsNifRecognizer(),
    es_nie_recognizer.EsNieRecognizer(),
    es_passport_recognizer.EsPassportRecognizer(),
]

LETTERS = "TRWAGMYFPDXBNJZSQVHLCKE"


def nif(number):
    return number + LETTERS[int(number) % 23]


def nie(prefix, digits):
    return prefix + digits + LETTERS[int(str("XYZ".index(prefix)) + digits) % 23]


def wrong(s):  # same shape, control letter changed
    return s[:-1] + ("A" if s[-1] != "A" else "B")


def with_letter(letter, start=10000000):  # first 8-digit number whose letter is given
    n = start
    while LETTERS[n % 23] != letter:
        n += 1
    return str(n)


NIF8 = nif("48291736")
NIF7 = nif("4829173")
NIE_X = nie("X", "4829173")
NIE_Y = nie("Y", "0738261")
NIE_Z = nie("Z", "5519034")
NIF_S = with_letter("S")
NIF_K = with_letter("K")

TEXTS = [
    # NIF
    f"Mi DNI es {NIF8}.",
    f"NIF {NIF7} y {NIF8[:-1]}-{NIF8[-1]}",
    f"minúsculas {NIF8.lower()} y letra mala {wrong(NIF8)}",
    f"con espacio {NIF8[:-1]} {NIF8[-1]} no vale",
    f"0{NIF8} tiene nueve cifras y 123456Z tiene seis",
    # NIE
    f"NIE {NIE_X}, {NIE_Y} y {NIE_Z}",
    f"{NIE_X.lower()} y {NIE_Y[:-1]}-{NIE_Y[-1]} y mala {wrong(NIE_Z)}",
    f"X{NIF8} tiene ocho cifras",
    f"W{NIF7} no es un NIE",
    # Passport
    "Pasaporte AAA123456 y xyz654321",
    "ABC12345 es corto y ABCD123456 es largo",
    # Unicode neighbours and folding
    f"é{NIF8} y {NIF8}€ y {NIF8}ñ",
    f"Arábigos: ١٢٣٤٥٦٧٨Z y ancho completo １２３４５６７８Z",
    f"s larga: {NIF_S}ſ y signo Kelvin: {NIF_K}K y ı: {NIF8[:-1]}ı",
    f"Pasaporte ſAA123456 y KAA123456 y ıAA123456",
    # A realistic paragraph
    (
        f"Estimado cliente: su DNI {NIF8} y el NIE de su cónyuge {NIE_X} "
        f"constan en el expediente, junto al pasaporte PAS482917."
    ),
]

for text in TEXTS:
    results = []
    for rec in RECOGNIZERS:
        results += rec.analyze(text, rec.supported_entities)
    results = EntityRecognizer.remove_duplicates(results)
    out = sorted((r.entity_type, r.start, r.end, round(r.score, 4)) for r in results)
    print(json.dumps({"text": text, "results": out}, ensure_ascii=False))
