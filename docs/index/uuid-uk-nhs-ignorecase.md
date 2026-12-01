---
id: okf-018
feature: uuid-uk-nhs-ignorecase
branch: feature/uuid-uk-nhs, fix/presidio-ignorecase
status: done
files:
  - recognizers/generic/uuid.go (UUID, RFC 4122/9562 invalidation)
  - recognizers/uk/uk.go (UK_NHS, mod-11 checksum, loaded for "en")
  - recognizers/us/us.go, recognizers/generic/iban.go ((?i) like Presidio)
  - internal/oracleharness/main.go (compare every score > 0)
tests:
  - recognizers/generic/uuid_test.go (test_uuid_recognizer.py ported), recognizers/uk/uk_test.go
  - E2E vs presidio-analyzer 2.2.366: 78/78 spans at every score
decisions:
  - "2026-12-01: Presidio's engine passes IGNORECASE to all pattern recognizers → (?i) on every ported pattern (own FR patterns unchanged)"
  - "2026-12-01: lowercase valid IBAN keeps the pattern score (Presidio's per-country format check is case-sensitive → validate returns None)"
  - "2026-12-01: harness threshold 0.4 → any score: it was hiding low-score entities and the case bug"
---

**What**: UUID and UK_NHS close the coverage gap with Presidio's default
English service; every non-NER entity it supports is now ported.
