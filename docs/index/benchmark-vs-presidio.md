---
id: okf-017
feature: benchmark-vs-presidio
branch: feature/benchmark-vs-presidio
status: done
files:
  - internal/benchharness/main.go (side-by-side timing, Markdown report)
  - scripts/bench_presidio.py (Presidio timed in-process inside its container)
  - internal/testdata/bench_doc.txt (shared 26 KB text)
  - internal/oracleharness/report.go (-report: per-entity agreement + coverage)
  - docs/benchmark.md, docs/compatibility.md (generated)
tests:
  - tooling only (like oracleharness); reports regenerated against presidio-analyzer 2.2.366
decisions:
  - "2026-12-01: fair comparison = PresidioGo GOMAXPROCS=1 vs Presidio in-process (Python is single-threaded, container has 2 CPUs)"
  - "2026-12-01: Presidio also timed without SpacyRecognizer; no gain since the spaCy pipeline still runs"
  - "2026-12-01: report lists ported entities with no corpus span instead of hiding them"
---

**Results** (26 KB, en): PresidioGo 113 ms (1 core), 64 ms (2), 28 ms (10)
vs Presidio ~700 ms in-process, ~750 ms via REST. Same 1300 results once
Presidio's NER results are removed. Agreement 32/32 spans.

**Gaps surfaced**: UUID and UK_NHS not ported; US_PASSPORT, US_DRIVER_LICENSE,
US_BANK_NUMBER have no oracle case yet.
