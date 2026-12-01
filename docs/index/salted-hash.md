---
id: okf-020
feature: salted-hash
branch: fix/salted-hash
status: done
files:
  - anonymizer/operators.go (Hash with random salt, HashWithSalt)
tests:
  - anonymizer/anonymizer_test.go (random salt, Presidio formula with a fixed salt, short salt rejected)
decisions:
  - "2026-12-01: Hash = sha256(value + 32 random bytes), Presidio's default; output no longer deterministic"
  - "2026-12-01: HashWithSalt for referential integrity; >= 16-byte salt like Presidio"
  - "2026-12-01: SHA-512 option not ported (no request yet)"
---

**What**: closes the README's GDPR caveat about brute-forcing hashed
identifiers; README context line corrected (Go already matched substrings
with Presidio's settings; only lemmas differ).
