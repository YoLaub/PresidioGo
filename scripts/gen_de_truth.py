"""Generate the German recognizers' ground truth from Presidio itself.

The official service does not serve "de" by default (its German recognizers are
disabled), so this script instantiates the 13 recognizers of
predefined_recognizers/country_specific/germany with their defaults (which
include the engine's IGNORECASE flag), runs them on each text and applies
EntityRecognizer.remove_duplicates to the union, as AnalyzerEngine does before
context enhancement.

    docker exec -i -e PYTHONPATH=/app presidio-analyzer-e2e python - < scripts/gen_de_truth.py \
        > recognizers/de/testdata/de_truth.jsonl

All identifiers are synthetic: check digits are computed below, never collected.
"""
import json
from collections import Counter

from presidio_analyzer import EntityRecognizer
from presidio_analyzer.predefined_recognizers.country_specific.germany import (
    de_bsnr_recognizer,
    de_fuehrerschein_recognizer,
    de_handelsregister_recognizer,
    de_health_insurance_recognizer,
    de_id_card_recognizer,
    de_kfz_recognizer,
    de_lanr_recognizer,
    de_passport_recognizer,
    de_plz_recognizer,
    de_social_security_recognizer,
    de_tax_id_recognizer,
    de_tax_number_recognizer,
    de_vat_id_recognizer,
)

RECOGNIZERS = [
    de_tax_id_recognizer.DeTaxIdRecognizer(),
    de_tax_number_recognizer.DeTaxNumberRecognizer(),
    de_passport_recognizer.DePassportRecognizer(),
    de_id_card_recognizer.DeIdCardRecognizer(),
    de_social_security_recognizer.DeSocialSecurityRecognizer(),
    de_health_insurance_recognizer.DeHealthInsuranceRecognizer(),
    de_kfz_recognizer.DeKfzRecognizer(),
    de_handelsregister_recognizer.DeHandelsregisterRecognizer(),
    de_plz_recognizer.DePlzRecognizer(),
    de_lanr_recognizer.DeLanrRecognizer(),
    de_bsnr_recognizer.DeBsnrRecognizer(),
    de_vat_id_recognizer.DeVatIdRecognizer(),
    de_fuehrerschein_recognizer.DeFuehrerscheinRecognizer(),
]


def mod11_10(digits):
    product = 10
    for d in digits:
        total = (int(d) + product) % 10 or 10
        product = (total * 2) % 11
    check = 11 - product
    return "0" if check == 10 else str(check)


def icao(body):
    w = [7, 3, 1]
    s = sum((int(c) if c.isdigit() else ord(c) - 55) * w[i % 3] for i, c in enumerate(body))
    return body + str(s % 10)


def rvnr(body11):  # 8 digits + letter + 2 digits
    eff = body11[:8] + str(ord(body11[8]) - 64).zfill(2) + body11[9:11]
    w = [2, 1, 2, 5, 7, 1, 2, 1, 2, 1, 2, 1]
    s = sum(sum(divmod(int(d) * wt, 10)) for d, wt in zip(eff, w))
    return body11 + str(s % 10)


def kvnr(body9):  # letter + 8 digits
    eff = str(ord(body9[0]) - 64).zfill(2) + body9[1:]
    s = 0
    for d, f in zip(eff, [1, 2] * 5):
        p = int(d) * f
        s += p // 10 + p % 10
    return body9 + str(s % 10)


def lanr(six, group="01"):
    s = sum(int(d) * w for d, w in zip(six, [4, 9, 4, 9, 4, 9]))
    return six + str((10 - s % 10) % 10) + group


def bump(s):  # same shape, last digit changed: breaks the checksum
    return s[:-1] + str((int(s[-1]) + 1) % 10)


TAX_ID = "8609574271" + mod11_10("8609574271")
assert max(Counter(TAX_ID[:10]).values()) <= 3
TAX_ID_REPEAT = "1111234567" + mod11_10("1111234567")  # 4x "1": rejected
VAT = "DE" + "13691201" + mod11_10("13691201")
PASS = icao("C01X00T4")
ID_NPA = icao("L01X00T4")
RV = rvnr("15070649C10")
RV_F = rvnr("65170882M52")
KV = kvnr("A00050001")
KV2 = kvnr("Z12345678")
LANR = lanr("123456")
LANR2 = lanr("234567", "70")

TEXTS = [
    # tax id
    f"Meine Steuer-ID lautet {TAX_ID}.",
    f"steueridentifikationsnummer {bump(TAX_ID)}",
    f"IdNr {TAX_ID_REPEAT} wurde abgelehnt",
    f"0{TAX_ID[1:]} beginnt mit Null",
    f"x{TAX_ID} und {TAX_ID}y und é{TAX_ID} und {TAX_ID}ß",
    f"Steuer-ID {TAX_ID} bitte",
    # tax number
    "Steuernummer 181/815/08155 beim Finanzamt",
    "St.-Nr. 133/8150/8159 (NRW)",
    "Berlin: 21/815/08150, Hamburg 02/123/45678",
    "ELSTER 2181508150815 und 0218150815081 und 1781508150815",
    "Datum 1/2/3 ist keine 1234/567/8901 Nummer",
    "a181/815/08155 und 181/815/08155b",
    # passport / id card
    f"Reisepass Nr. {PASS} gültig",
    f"Ausweis {ID_NPA} und alter Ausweis T22000124",
    f"pass {PASS.lower()} klein",
    f"falsch {bump(PASS)} und {bump(ID_NPA)}",
    "Verbotene Buchstaben: CA1X00T41 und C01X0OT41",
    # social security (RVNR)
    f"Rentenversicherungsnummer {RV}",
    f"SV-Nummer {RV_F} und kleingeschrieben {RV.lower()}",
    f"falsch {bump(RV)} und Tag 40: 15400649C103 und Monat 13: 15071349C103",
    # health insurance (KVNR)
    f"Krankenversichertennummer {KV} bei der AOK",
    f"KVNR {KV2}, {KV2.lower()}, falsch {bump(KV)}",
    # KFZ
    "Kennzeichen B AB 1234 und M-XY-999 und HH-AB 1234",
    "KA EF 1H, MIL E 1234E und S AB 12",
    "Köln: K-AB 123, München MÜ AB 12, ÖHR XY 7",
    "Bindestrich davor: -B AB 1234 und x-M AB 12",
    "kleingeschrieben: b ab 1234 und auf der a b 3 strasse",
    "Wort davor: XB AB 1234, éB AB 1234",
    "Kennzeichen B AB 1234 mit NBSP",
    # Handelsregister
    "Amtsgericht Köln HRB 12345, HRA12345, hrb 1234567",
    "HRB 999 und HRBX 12",
    # PLZ
    "PLZ 10115 Berlin, 80331 München, 01000 und 99999 nicht, 01001 ja",
    "Postleitzahl 00999 und 123456",
    # LANR / BSNR
    f"LANR {LANR}, Arzt {LANR2}, falsch {bump(LANR[:7]) + LANR[7:]}",
    "BSNR 021234568 und 000000000",
    # VAT
    f"USt-IdNr. {VAT}, {VAT[:2]} {VAT[2:]}, {VAT[:2]}-{VAT[2:5]}-{VAT[5:8]}-{VAT[8:]}",
    f"{VAT.lower()} und DE.{VAT[2:5]}.{VAT[5:8]}.{VAT[8:]} und falsch {bump(VAT)}",
    # Führerschein
    "Führerscheinnummer BO12345678A und mu12345678b",
    "Feld 5: HH98765432C, B012345678X",
    # Unicode neighbours and non-ASCII digits
    f"Nr.{TAX_ID}€ und ²{TAX_ID}",
    "Arabisch-indische Ziffern: ٨٦٠٩٥٧٤٢٧١٩",
    "Vollbreite: １０１１５",
    "Emoji 🙂B AB 1234 und 🙂10115",
    # ASCII first digit, then non-ASCII digits (Python's \d is Unicode)
    "PLZ 1٢٣٤٥ und Steuer-ID 8٦٠٩٥٧٤٢٧١٩",
    # dotless i: Python's IGNORECASE folds it onto [A-Z]
    "Kennzeichen ı AB 12 und HRı 1",
    # A realistic paragraph
    (
        f"Sehr geehrte Damen und Herren, meine Steuer-ID ist {TAX_ID}, "
        f"meine Rentenversicherungsnummer {RV}, Versichertennummer {KV}. "
        f"Wohnhaft in 10115 Berlin, Fahrzeug B XY 2024E. Firma: HRB 98765, "
        f"USt-IdNr. {VAT}. Personalausweis {ID_NPA}."
    ),
]

for text in TEXTS:
    results = []
    for rec in RECOGNIZERS:
        results += rec.analyze(text, rec.supported_entities)
    results = EntityRecognizer.remove_duplicates(results)
    out = sorted((r.entity_type, r.start, r.end, round(r.score, 4)) for r in results)
    print(json.dumps({"text": text, "results": out}, ensure_ascii=False))
