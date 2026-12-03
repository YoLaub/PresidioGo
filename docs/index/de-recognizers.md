---
id: okf-022
feature: de-recognizers
branch: feature/de-recognizers
status: done
files:
  - recognizers/de/de.go (13 recognizers, checksums, RE2 translation helpers)
  - recognizer/word_boundary.go (WithNotPrecededBy; exact Unicode trailing \b)
  - registry/default.go ("de" loads them; Presidio ships them disabled)
  - scripts/gen_de_truth.py, scripts/gen_de_context_truth.py
tests:
  - recognizers/de/de_test.go: 46/46 texts vs Presidio's recognizers (types, spans, scores)
  - recognizers/de/context_test.go: 27/31 vs AnalyzerEngine + de_core_news_sm, 4 pinned divergences (30/31 since context-enhancer 2026-12-03)
  - E2E unchanged: oracle 81/81, Unicode corpus 39/39; bench 125.8 ms (no cost)
decisions:
  - "2026-12-01: truth from the recognizers themselves: the service does not serve \"de\""
  - "2026-12-01: Python \\d and \\s are Unicode: \\p{Nd} and the probed regex-module \\s set; validators read any Nd digit (8٦٠٩... is a valid Steuer-ID for Presidio)"
  - "2026-12-01: IGNORECASE folds ı onto [A-Z] in Python, not in Go: listed explicitly"
  - "2026-12-01: trailing \\b rewritten in RE2 as (non-word rune | \\z) when every match ends with a word rune; removes okf-021's residual edge"
  - "2026-12-01: context-window gaps (stop words, hyphenated tokens) left for a separate step; spaCy's Lieferadres lemma bug not copied"
---

**What**: Germany, wave 1 of the EU countries. Presidio's quirks are kept
(DE136912011 is also a DE_FUEHRERSCHEIN, 000000000 a valid LANR).
