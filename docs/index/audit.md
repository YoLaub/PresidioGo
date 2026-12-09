---
id: okf-031
feature: audit
branch: feature/audit
status: done
files:
  - anonymizer/audit.go (Audit, Result.Audit, Audit.Add)
tests:
  - anonymizer/audit_test.go (counts, no value/pseudonym/position in JSON, empty result, totals)
  - anonymizer/example_test.go (ExampleResult_Audit)
decisions:
  - "2026-12-09: counts only (entity type, operator); offsets left out: with the output text they point at the pseudonyms"
  - "2026-12-09: empty maps, never null, so the JSON shape is stable for log pipelines"
  - "2026-12-09: no logging inside the library (no I/O rule): the caller decides where the audit goes"
---

**Why**: compliance review gap 4, accountability (GDPR art. 5(2), 30)
without writing personal data to logs.
