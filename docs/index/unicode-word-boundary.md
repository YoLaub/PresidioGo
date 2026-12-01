---
id: okf-021
feature: unicode-word-boundary
branch: test/unicode-measure, fix/unicode-word-boundary
status: done
files:
  - recognizer/word_boundary.go (Unicode \b re-check, relaxed leading \b, rescan)
  - recognizers/generic/email.go (\w spelled out as the Unicode word class)
  - internal/testdata/unicode_corpus.jsonl (38 cases), oracleharness -corpus
tests:
  - recognizer/word_boundary_test.go (expected spans checked with Python regex V0)
  - E2E vs presidio-analyzer 2.2.366: Unicode corpus 33/63 -> 39/39; oracle 81/81
decisions:
  - "2026-12-01: measured first (user choice): prose, NBSP, non-ASCII digits already agreed; only \\b and email \\w diverged"
  - "2026-12-01: word = L, M, Nd, Nl, Pc, U+200C/D — probed char by char in the image (regex module, not re)"
  - "2026-12-01: leading \\b dropped from the RE2 pattern + Unicode re-check + rescan +1 rune; trailing \\b kept in RE2 (it selects alternatives) and re-checked"
  - "2026-12-01: stayed on RE2 (linear time); cost +13% on one core"
---

**What**: removes the README's Unicode limit. The residual edge (trailing
\b after a non-ASCII letter) was closed in okf-022.
