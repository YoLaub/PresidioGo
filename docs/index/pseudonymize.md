---
id: okf-028
feature: pseudonymize
branch: feature/pseudonymize
status: done
files:
  - anonymizer/pseudonymize.go (Vault, Engine.Pseudonymize, Vault.Restore, Seal/OpenVault)
tests:
  - anonymizer/pseudonymize_test.go (same value same token, per-type counters, stable across calls, restore anywhere, unknown tokens kept, seal round trip, wrong key and tampering rejected, concurrent use under -race)
  - anonymizer/example_test.go (ExampleEngine_Pseudonymize)
decisions:
  - "2026-12-09: token format <TYPE_N>, as Presidio/LiteLLM; key = (entity type, exact value), no normalization"
  - "2026-12-09: Restore searches tokens in the text, not offsets: an LLM answer moves and repeats them"
  - "2026-12-09: Seal = magic PGVAULT1 + AES-GCM(nonce, JSON entries), magic as additional data"
  - "2026-12-09: additive API (v1.1); Pseudonymize reuses Anonymize with one operator per entity type"
---

**Why**: compliance review (GDPR art. 4(5), 25, 32): reversible
pseudonymization for an LLM proxy was missing in PresidioGo and Presidio.
**Not done**: streaming restore (a token split across two chunks), value
normalization (phone formats), vault expiry.
