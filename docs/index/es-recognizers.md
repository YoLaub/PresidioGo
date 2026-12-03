---
id: okf-024
feature: es-recognizers
branch: feature/es-recognizers
status: done
files:
  - recognizers/es/es.go (NIF, NIE, passport; mod 23 control letter)
  - registry/default.go ("es" loads NIF + NIE, as Presidio's default config)
  - contextaware/stopwords.go, tokenize.go (Spanish stop words; Spanish never splits hyphens)
  - scripts/gen_es_truth.py, scripts/gen_es_context_truth.py
tests:
  - recognizers/es/es_test.go: 16/16 texts vs Presidio's recognizers (types, spans, scores)
  - recognizers/es/context_test.go: 16/16 vs AnalyzerEngine + es_core_news_sm
  - E2E unchanged: oracle 81/81, Unicode corpus 39/39; bench 101 ms (no cost)
decisions:
  - "2026-12-03: Default(\"es\") = NIF + NIE; ES_PASSPORT (0.05, disabled in Presidio) only via es.NewPassport"
  - "2026-12-03: [A-Z] lists the dotless ı (Python IGNORECASE folds it, Go does not); ſ and the Kelvin sign fold in both; uppercase with unicode.ToUpper like str.upper()"
  - "2026-12-03: [0-9] stays ASCII in both engines; Arabic and full-width digits never match"
---

**What**: Spain, wave 2 of the EU countries. NIF/NIE are validated (score 1.0
or dropped), so only the passport shows the context window in the truth.
