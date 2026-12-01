---
id: okf-019
feature: iban
branch: fix/iban-presidio-port
status: done
files:
  - recognizers/generic/iban.go (IbanRecognizer, hand-written matcher)
  - recognizers/generic/iban_countries.go (GENERATED: 76 country formats from 2.2.366)
  - scripts/gen_iban_truth.py (ground truth from the service's IbanRecognizer)
tests:
  - recognizers/generic/iban_test.go (342 cases vs the service, spans + scores)
  - E2E vs presidio-analyzer 2.2.366: 81/81 spans
decisions:
  - "2026-12-01: truth taken from the IbanRecognizer instance the service loads: its registry makes matching case-insensitive, unlike a fresh IbanRecognizer()"
  - "2026-12-01: lookbehind/lookahead + backtracking emulated by enumerating group counts 6→2, group 2 present→absent, tail 3→1→absent"
  - "2026-12-01: country format anchored at start only (re.match, exact_match=False), case-sensitive; uppercase-only match keeps score 0.5"
  - "2026-12-01: regenerate iban_countries.go by dumping regex_per_country from the image"
---

**What**: spaced and dashed IBANs (the usual way to write them) are now
detected, with Presidio's exact spans and scores.
