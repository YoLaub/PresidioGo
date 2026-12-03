"""Generate the Italian recognizers' ground truth from Presidio itself.

The official service does not serve "it", so this script instantiates the 5
recognizers of predefined_recognizers/country_specific/italy with their
defaults (engine flags include IGNORECASE), runs them on each text and applies
EntityRecognizer.remove_duplicates to the union, as AnalyzerEngine does before
context enhancement.

    docker exec -i -e PYTHONPATH=/app presidio-analyzer-e2e python - < scripts/gen_it_truth.py \
        > recognizers/it/testdata/it_truth.jsonl

ItFiscalCodeRecognizer.validate_result raises KeyError on a character its
tables lack (the Kelvin sign, a non-ASCII digit), which aborts Presidio's
whole analysis. Here each recognizer runs on its own and an exception only
drops that recognizer's results: the line then lists it under "errors".

All identifiers are synthetic: check characters are computed below.
"""
import json

from presidio_analyzer import EntityRecognizer
from presidio_analyzer.predefined_recognizers.country_specific.italy import (
    it_driver_license_recognizer,
    it_fiscal_code_recognizer,
    it_identity_card_recognizer,
    it_passport_recognizer,
    it_vat_code,
)

RECOGNIZERS = [
    it_driver_license_recognizer.ItDriverLicenseRecognizer(),
    it_fiscal_code_recognizer.ItFiscalCodeRecognizer(),
    it_identity_card_recognizer.ItIdentityCardRecognizer(),
    it_passport_recognizer.ItPassportRecognizer(),
    it_vat_code.ItVatCodeRecognizer(),
]

ODD = dict(zip("0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ",
               [1, 0, 5, 7, 9, 13, 15, 17, 19, 21, 1, 0, 5, 7, 9, 13, 15, 17,
                19, 21, 2, 4, 18, 20, 11, 3, 6, 8, 12, 14, 16, 10, 22, 25, 24, 23]))


def even(c):
    return int(c) if c.isdigit() else ord(c) - ord("A")


def cf(body):  # body: the 15 characters before the check letter
    total = sum(ODD[c] for c in body[0::2]) + sum(even(c) for c in body[1::2])
    return body + chr(ord("A") + total % 26)


def piva(ten):
    x = sum(int(ten[2 * i]) for i in range(5))
    y = 0
    for i in range(5):
        d = int(ten[2 * i + 1]) * 2
        y += d - 9 if d > 9 else d
    return ten + str((10 - (x + y) % 10) % 10)


def wrong(s):  # same shape, last character changed
    last = s[-1]
    if last.isdigit():
        return s[:-1] + str((int(last) + 1) % 10)
    return s[:-1] + ("A" if last != "A" else "B")


CF = cf("BNCMRA85T10H501")
CF_F = cf("VRDLRA92E52F205")   # a woman: day + 40
CF_OMO = cf("BNCMRA85T10H5LM")  # omocodia: 0 -> L, 1 -> M
CF_S = cf("SNTGPP80A01H501")   # S in the body, for the long s
CF_I = cf("BNCLGI80A01H501")   # I in the body, for the dotless i
CF_K = cf("KLNMRA75C15L219")   # K in the body, for the Kelvin sign
PIVA = piva("0482917305")
PIVA2 = piva("1738261904")

TEXTS = [
    # Fiscal code
    f"Il mio codice fiscale è {CF}.",
    f"CF {CF_F} e {CF_OMO}",
    f"minuscolo {CF.lower()} e sbagliato {wrong(CF)}",
    f"incollato xx{CF}yy e {CF}9",
    f"s lunga: {CF_S.replace('S', '\u017f')} e dotless i: {CF_K[:3]}\u0131{CF_K[4:]} e {CF_I[:5]}\u0131{CF_I[6:]}",
    f"controllo Kelvin: {CF_K[:-1]}\u212a e {CF_K.lower()[:-1]}\u212a",
    f"Kelvin nel corpo: \u212a{CF_K[1:]}",
    f"cifra araba: {CF[:6]}\u0668\u0665{CF[8:]}",
    # VAT code
    f"Partita IVA {PIVA} e {PIVA2}",
    f"P.IVA {PIVA[:3]} {PIVA[3:6]} {PIVA[6:9]} {PIVA[9:]} e {PIVA[:5]}_{PIVA[5:]}",
    f"errata {wrong(PIVA)}, zeri 00000000000, dodici {PIVA}7",
    f"spazio finale {PIVA} fine e trattino {PIVA[:5]}-{PIVA[5:]}",
    f"arabo ٠٤٨٢٩١٧٣٠٥٤ e largo ０４８２９１７３０５４",
    # Driver license
    "Patente AB1234567C e U1BC12345Z e u1x9876543k",
    # Identity card and passport
    "Carta AB 1234567, CIE 1234567AB, CIE 3.0 AB12345CD",
    "Passaporto YA1234567 e ya7654321",
    "Spazi: AB 1234567 e AB 1234567 e AB\t1234567",
    "Cifre: AB١٢٣٤٥٦٧ e ٣٤٥٦٧٨٩CD",
    "Lettere: ſA1234567 e KA1234567 e ıA1234567 e İA1234567",
    # A realistic paragraph
    (
        f"Gentile cliente, il suo codice fiscale {CF} e la partita IVA {PIVA} "
        f"risultano registrati; allegare la carta d'identità CA12345AB e il "
        f"passaporto YA1234567."
    ),
]

for text in TEXTS:
    results, errors = [], []
    for rec in RECOGNIZERS:
        try:
            results += rec.analyze(text, rec.supported_entities)
        except Exception as e:  # noqa: BLE001
            errors.append(f"{rec.name}: {type(e).__name__}")
    results = EntityRecognizer.remove_duplicates(results)
    out = sorted((r.entity_type, r.start, r.end, round(r.score, 4)) for r in results)
    line = {"text": text, "results": out}
    if errors:
        line["errors"] = errors
    print(json.dumps(line, ensure_ascii=False))
