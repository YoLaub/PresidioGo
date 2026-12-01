---
id: okf-015
feature: phone-number
branch: feature/phone-number
status: done
files:
  - internal/phonematch/phonematch.go (port of libphonenumber PhoneNumberMatcher)
  - recognizers/generic/phone.go (PhoneRecognizer, PHONE_NUMBER)
  - scripts/gen_phone_truth.py (ground truth from Python phonenumbers)
tests:
  - internal/phonematch/phonematch_test.go (368 cases vs Python phonenumbers 9.0.37, 100 %)
  - recognizers/generic/phone_test.go (test_phone_recognizer.py ported) + 8 oracle cases
  - E2E harness vs official presidio-analyzer 2.2.366: 27/27 (100 %)
decisions:
  - "2026-12-01: nyaruka/phonenumbers used for parse/validate only; its matcher is a stub and several helpers are buggy → matcher ported from Python"
  - "2026-12-01: leniency POSSIBLE and VALID only (STRICT/EXACT_GROUPING need alternate formats nyaruka lacks)"
  - "2026-12-01: in generic.All for every language (region-based, like Presidio); overlaps FR_PHONE_NUMBER in fr"
  - "2026-12-01: explanation region on parse failure = searched region (Presidio leaks the previous match's region; not reproduced)"
  - "2026-12-01: regions searched concurrently; CPU cost unchanged"
---

**What**: PHONE_NUMBER detection faithful to Presidio's PhoneRecognizer —
same default regions (US, GB, DE, FR, IL, IN, CA, BR), score 0.4, context
words, containment dedup. Offsets in runes.

**Cost** (BenchmarkAnalyze_RegistryComplet, 30 KB, en+fr): 7.8 ms → ~27 ms
wall, 3.6 MB → 21.6 MB allocated. Dominated by nyaruka Parse allocations,
×8 regions; defaults kept for Presidio parity, `WithPhoneRegions("FR")` cuts
it ~8×. E2E run against the official image (the fork is absent on this machine).
