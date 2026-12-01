---
id: okf-016
feature: date-time
branch: feature/date-time
status: done
files:
  - recognizers/generic/date.go (DateRecognizer, DATE_TIME — patterns extracted by AST)
  - internal/oracleharness/main.go (pattern vs NER source filtering)
tests:
  - recognizers/generic/date_test.go (test_date_recognizer.py ported, 41 cases) + 8 oracle cases
  - E2E harness vs official presidio-analyzer 2.2.366: 32/32 (100 %)
decisions:
  - "2026-12-01: (?i) on every pattern = Presidio's default IGNORECASE (month names)"
  - "2026-12-01: Presidio's recognizer-level tests run through an engine with only this recognizer and no enhancer (dedup lives in the Go analyzer)"
  - "2026-12-01: divergence kept: \\b and \\d are ASCII in Go, Unicode in Python"
  - "2026-12-01: harness compares by recognizer source, not entity type (DATE_TIME also comes from spaCy NER)"
---

**What**: the 13 DateRecognizer patterns (ISO 8601 with timezone, numeric
dates with / - ., month-name forms, low-score mm/yy and mm/yyyy).

**Cost**: BenchmarkAnalyze_RegistryComplet ~27 → ~31 ms wall.
