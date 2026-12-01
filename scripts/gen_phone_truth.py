"""Generate the ground truth for internal/phonematch from Python phonenumbers.

Runs the reference PhoneNumberMatcher (the one Presidio's PhoneRecognizer uses)
on a set of synthetic texts, for each default Presidio region and for leniency
POSSIBLE (0) and VALID (1), and writes one JSON line per (text, region, leniency).
Offsets are Python str indices, i.e. Unicode code points (= Go runes).

Usage (needs `pip install phonenumbers`):
    python scripts/gen_phone_truth.py > internal/phonematch/testdata/matcher_truth.jsonl

All numbers are synthetic (fictional 555-01xx ranges, documentation examples).
"""
import json

import phonenumbers
from phonenumbers import PhoneNumberMatcher

TEXTS = [
    "My US number is (415) 555-0132, and my international one is +1 415 555 0132",
    "My Israeli number is 09-7625400",
    "_: (415)555-0132",
    "United States: (415)555-0132",
    "US: 415-555-0132",
    "_: +55 11 98456 5666",
    "My UK number is 020 7946 0958",
    "My US number is (415) 555-0132, and my international one is415-555-0132",
    "My US number is (415) 555-0132, and my international one is 91-415-555-0132",
    "Appelez le 01 42 68 53 00 ou le +33 6 12 34 56 78 — merci José",
    "Prénom : Zoé 🙂, tél. +33 1 42 68 53 00.",
    "abc4155550132 et 4155550132def",
    "prix 4155550132€ ou 100% 4155550132",
    "Pages 211-227 (2003).",
    "Le 3/10/2011 et 31/10/96",
    "2012-01-02 08:00 rendez-vous",
    "Call 650-234-2345/332-445-1234 now",
    "ext: +1 650 253 0000 ext. 1234",
    "Numbers 3324451234 8002341234",
    "",
    "aucun numero ici",
    "+49 30 1234567 et +39 06 678 4343 et +30 21 0 1234567",
    "１２３ (415) ５５５-０１３２",
]
REGIONS = ["US", "FR", "GB", "DE", "IL", "IN", "CA", "BR"]

if __name__ == "__main__":
    for text in TEXTS:
        for region in REGIONS:
            for leniency in (0, 1):
                matches = [
                    (m.start, m.end)
                    for m in PhoneNumberMatcher(text, region, leniency=leniency)
                ]
                print(json.dumps(
                    {"text": text, "region": region, "leniency": leniency,
                     "matches": matches, "phonenumbers": phonenumbers.__version__},
                    ensure_ascii=False,
                ))
