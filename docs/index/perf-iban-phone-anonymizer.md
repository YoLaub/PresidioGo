---
id: okf-023
feature: perf-iban-phone-anonymizer
branch: codex/perf-pii-pipeline, perf/integrate-codex
status: done
files:
  - recognizers/generic/iban.go (separator replacer built once)
  - internal/phonematch/phonematch.go (FindRegions, shared candidate scan)
  - recognizers/generic/phone.go (single-pass containment dedup)
  - anonymizer/engine.go (fast path for sorted, disjoint spans)
tests:
  - "Truth corpora unchanged: 368 phone cases, 342 IBAN cases, 46 German cases"
  - "Before/after on 819 inputs (oracle, Unicode, phone, IBAN), explanations and anonymized text included"
  - "E2E vs presidio-analyzer 2.2.366: oracle 81/81, Unicode corpus 39/39"
decisions:
  - "Phone: regions share candidate positions but keep their own retry budget and cursor; explanations built after dedup"
  - "Anonymizer: snapshot the spans before any custom operator runs"
  - "2026-12-02: integrated on top of dev (Germany) before tagging v0.4.0"
---

benchharness, full registry, 26 KB text, median of 20 runs (dev 3f02911 -> after):
1 core 126.6 -> 98.0 ms, 2 cores 68.7 -> 56.4 ms, 10 cores 30.2 -> 28.1 ms.
Micro-benchmarks: phone 8 regions 23.9 -> 15.4 ms; IBAN check 1.55 µs -> 0.36 µs,
0 alloc; anonymizing 1,000 disjoint spans 344 -> 48 µs. Reproduce with
`go test -p 1 ./analyzer ./recognizers/generic ./anonymizer -run '^$' -bench 'RegistryComplet|PhoneRegions|IbanScore|AnonymizeDisjoint' -benchmem`.
