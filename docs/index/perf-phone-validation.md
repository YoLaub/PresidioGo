---
id: okf-026
feature: perf-phone-validation
branch: perf/phone-memory
status: done
files:
  - internal/phonematch/valid.go (isValidNumber: nyaruka's IsValidNumber with patterns compiled once)
  - internal/phonematch/phonematch.go (verify uses isValidNumber)
tests:
  - internal/phonematch/valid_test.go: agrees with phonenumbers.IsValidNumber on 1,141 example numbers and 19,665 random parses (10 regions)
  - phone truth 368/368 unchanged; E2E oracle 81/81, Unicode corpus 39/39
decisions:
  - "2026-12-03: nyaruka v1.8.1 builds \"^(?:\" + pattern + \")$\" per number type per call and matches twice; replaced on the hot path, logic copied, metadata read from phonenumbers.MetadataCollection()"
  - "2026-12-03: remaining cost is nyaruka's parser (dozens of 128-byte Builders per Parse); not fixable without forking or an upstream change"
  - "2026-12-03: published benchmark (98 ms) kept: benchharness gave 104 ms, inside its noise; allocated memory 19.5 -> 16.2 MB"
---

BenchmarkAnalyze_RegistryComplet (1 core, n=6): 106.6 -> 97.3 ms (-9 %),
19.1 -> 15.4 MiB/op (-19 %), 457k -> 351k allocs (-23 %).
BenchmarkPhoneRegions (8 regions): repeated 13.4 -> 7.7 MB/op, varied 6.2 -> 4.0 MB/op.
