---
id: okf-032
feature: detection-gaps-fixed
branch: fix/nbsp-separators, feat/fr-fni-plate, fix/fr-phone-trunk-prefix
status: done
files:
  - recognizers/generic/iban.go (isIbanSeparator: space, dash, U+00A0, U+202F)
  - recognizers/generic/creditcard.go (separator class with no-break spaces)
  - recognizers/fr/fr.go (sp/dsp separator constants, FNI plate pattern, (0) trunk prefix)
  - internal/oracleharness/main.go (deliberate: Go-only spans Presidio misses on purpose)
tests:
  - recognizers/generic/nbsp_test.go, recognizers/fr/nbsp_test.go
  - recognizers/fr/plate_test.go (FNI, Corsica, overseas, I/O excluded, dept 96 rejected)
  - recognizers/fr/phone_test.go (+33 (0), 0033 (0))
  - internal/detectrates (golden tables regenerated, with and without NER)
decisions:
  - "2026-12-09: no-break spaces accepted wherever a space is: deliberate superset of Presidio (#2438)"
  - "2026-12-09: unicode corpus nbsp-card/nnbsp-card/nbsp-iban marked deliberate in the harness, not counted"
  - "2026-12-09: FNI letters 2-3, no I/O; a capital date with 2-digit year (12 MAR 24) matches, documented"
  - "2026-12-09: Luhn false positives on SIREN/SIRET kept: lowering the score would miss bare SIRENs"
---

Measured on the French corpus (no NER): IBAN 72.4 → 100 %, cards 96.6 → 100 %,
plates 73.9 → 100 %, phones 99.3 → 100 % fully masked; no new false positive.
