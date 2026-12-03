---
id: okf-025
feature: it-recognizers
branch: feature/it-recognizers
status: done
files:
  - recognizers/it/it.go (fiscal code, VAT code, driver license, identity card, passport)
  - registry/default.go ("it" loads the 5, all enabled in Presidio's default config)
  - contextaware/stopwords.go, tokenize.go (Italian stop words; elision "dell'" and letter-hyphen-lowercase splits)
  - scripts/gen_it_truth.py, scripts/gen_it_context_truth.py
tests:
  - recognizers/it/it_test.go: 20/20 texts vs Presidio's recognizers (types, spans, scores)
  - recognizers/it/context_test.go: 17/19 vs AnalyzerEngine + it_core_news_sm (2 lemma divergences pinned)
  - E2E unchanged: oracle 81/81, Unicode corpus 39/39
decisions:
  - "2026-12-03: fiscal code validator returns nil (keep 0.3) on a wrong check letter, like Presidio's None"
  - "2026-12-03: a character missing from the fiscal code tables (Kelvin sign, non-ASCII digit) drops the match; Presidio raises KeyError and aborts the whole analysis"
  - "2026-12-03: classes holding I list the dotless ı ([A-Z], [A-M], [AEIOU]); \\d is \\p{Nd}, \\s is pySpace; the VAT pattern keeps ASCII [0-9]"
  - "2026-12-03: no lemmatizer: plurals like patenti/passaporti miss the boost Presidio gives; pinned, not hacked"
---

**What**: Italy, wave 3 of the EU countries. Fiscal code (unanchored pattern,
odd/even tables, mod 26) and VAT code (Luhn-like) are validated; driver
license (0.2), identity card and passport (0.01) show the context window.
