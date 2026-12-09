---
id: okf-029
feature: detection-rates
branch: feature/detection-rates
status: done
files:
  - internal/detectrates/corpus.go (seeded French corpus: 24 templates, fictional values, realistic format variants, noise numbers)
  - internal/detectrates/score.go (fully / partly masked / missed / right type, false positives, Markdown)
  - docs/detection-rates.md (generated tables between markers + findings)
tests:
  - internal/detectrates/corpus_test.go (deterministic, rune spans, every type >= 20, checksums valid, fiction phone ranges, reserved domains/IPs)
  - internal/detectrates/score_test.go (union coverage, phone equivalence, overlap is not a false positive)
  - internal/detectrates/rates_test.go (golden: published tables must match the measure; -update)
decisions:
  - "2026-12-09: privacy-centred metric: a value is safe when every rune is masked, whatever the type; partial = leak"
  - "2026-12-09: first run gave 100 % everywhere (corpus = the recognizers' own formats); added NBSP, +33 (0), FNI plates, Amex, lower-case names"
  - "2026-12-09: phones from ARCEP fiction blocks, IPs from RFC 5737, example.* domains"
---

**Found**: IBAN with NBSP missed 100 %, FNI plates missed, `+33 (0)` leaks
its prefix, random 9/14-digit numbers passing Luhn reported as SIREN/SIRET
at 1.0. The first three are fixed in v1.1.0 (see okf-032); the Luhn false
positives are kept: lowering the score would miss bare SIRENs.
