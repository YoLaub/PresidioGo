# Changelog

All notable changes to PresidioGo. Versions follow [Semantic Versioning](https://semver.org/);
from 1.0.0 on, a breaking change to the public API needs a new major version.
`internal/apicheck` lists every exported name and fails when that list changes.

## [Unreleased]

## [1.1.0] - 2026-12-09

### Added

- `Engine.Pseudonymize` and `Vault`: consistent pseudonyms (`<PERSON_1>`) for a whole
  conversation, `Vault.Restore` to put the values back in any text (an LLM answer),
  `Vault.Seal` and `OpenVault` to store the vault encrypted with AES-GCM.
- `docs/detection-rates.md`: measured masking rates per entity on a synthetic French corpus,
  regenerated and checked by `go test`.
- `Result.Audit` and `Audit.Add`: what an anonymization masked, per entity type and operator,
  without values or positions, for logs and reports.
- `scripts/download-model.sh multilingual` (and `.ps1 multilingual`): a NER model for French and 9
  other languages, measured against the English one on the French corpus. The `.sh` script
  now also fetches onnxruntime for macOS.
- `FR_LICENSE_PLATE` also finds plates issued before 2009 (FNI, `1234 AB 29`).

### Fixed

- Numbers grouped with no-break spaces (U+00A0, U+202F), as pasted from a word processor, are
  found: IBANs, cards, NIR, SIREN, SIRET and French phone numbers. Presidio misses them
  (data-privacy-stack/presidio#2438), so this is a deliberate difference from Presidio.
- `FR_PHONE_NUMBER` covers the whole of `+33 (0)6 ...`; the prefix used to stay in clear.

## [1.0.1] - 2026-12-04

### Changed

- The README is in English (French version in `README.fr.md`), with badges.
- Error messages are in English.

### Added

- Runnable examples on pkg.go.dev: the quick start, `Engine.Analyze`, `Engine.Anonymize`,
  `Engine.Deanonymize` with `Encrypt`/`Decrypt`, and a custom recognizer with a `Verdict`.

## [1.0.0] - 2026-12-03

First stable release: the public API is frozen. Coming from 0.5, every item
below is a breaking change.

### Changed

- `fr.All` and the `fr.New*` constructors take the language, like the other countries:
  `fr.All()` becomes `fr.All("fr")`.
- `recognizer.ValidateFunc` returns a `recognizer.Verdict` (`Neutral`, `Valid`, `Invalid`)
  instead of a `*bool`. `recognizer.ValidIf(ok)` turns a checksum result into `Valid` or
  `Invalid`.
- Acronyms are written in capitals: `de.NewVATID`, `de.NewBSNR`, `de.NewLANR`, `de.NewPLZ`,
  `generic.NewIBAN`, `generic.IBANRecognizer`, `us.NewABARouting`. The recognizer names
  reported in results keep Presidio's spelling (`IbanRecognizer`...).
- `generic.DefaultPhoneRegions` and `ner.DefaultMapping` are functions returning a copy,
  so no importer can change them for the whole program. `ner.NewWithMapping` copies its
  mapping and lists its entities in sorted order.

### Removed

- The checksum helpers are no longer exported: `generic.Luhn`, `generic.IbanMod97`,
  `fr.NirKey`, `uk.NhsChecksum`, `us.AbaChecksum`, `us.DeaChecksum`, `us.NpiChecksum`.
- `nlp/bertner` moves to `internal/nlp/bertner`: it was a detail of the ONNX engine.

### Performance

- Phone number validation compiles each metadata pattern once instead of rebuilding it for
  every number.

## [0.5.0] - 2026-12-03

### Added

- Spain: NIF, NIE and passport recognizers (16/16 against Presidio, context 16/16).
- Italy: fiscal code, VAT code, driver license, identity card and passport recognizers
  (20/20 against Presidio, context 17/19).
- Spanish and Italian stop words and tokenizer rules for the context window.

## [0.4.1] - 2026-12-03

### Fixed

- Context window like Presidio's: spaCy stop words are skipped, only keywords count, and
  each token is matched on its own (English 38/38, German 30/31).

## [0.4.0] - 2026-12-03

### Added

- Germany: Presidio's 13 German recognizers, loaded for `"de"`.
- `recognizer.WithNotPrecededBy`, an RE2 stand-in for a negative lookbehind.

### Fixed

- Exact Unicode trailing `\b` when a pattern always ends with a word character.

### Performance

- Cheaper IBAN, phone matching and anonymization (98 ms on one core for the benchmark).

## [0.3.2] - 2026-12-01

### Fixed

- Unicode word boundaries and `\w` like Python's `regex` module.
- `Hash` is salted like Presidio's; `HashWithSalt` added.

## [0.3.1] - 2026-12-01

### Fixed

- Faithful port of Presidio's IBAN recognizer (spaced and dashed IBANs, 76 country formats).

### Added

- Showcase example, its output pinned by a golden test; pipeline diagram and GDPR notes.

## [0.3.0] - 2026-12-01

First tagged preview.

### Added

- Analyzer pipeline (`analyzer.Engine`), recognizer registry, context boost and anonymizer
  (replace, redact, keep, mask, hash, encrypt/decrypt, custom).
- Generic recognizers: credit card, email, IBAN, IP, URL, MAC, crypto, phone number
  (a Go port of libphonenumber's matcher), date, UUID.
- United States, United Kingdom (NHS) and France recognizers.
- Optional BERT NER through ONNX (`onnx` build tag), windowed on long texts.
- Side-by-side benchmark and per-entity compatibility report against
  presidio-analyzer 2.2.366.

### Fixed

- Case-insensitive pattern matching like Presidio's.

[Unreleased]: https://github.com/YoLaub/PresidioGo/compare/v1.1.0...HEAD
[1.1.0]: https://github.com/YoLaub/PresidioGo/compare/v1.0.1...v1.1.0
[1.0.1]: https://github.com/YoLaub/PresidioGo/compare/v1.0.0...v1.0.1
[1.0.0]: https://github.com/YoLaub/PresidioGo/compare/v0.5.0...v1.0.0
[0.5.0]: https://github.com/YoLaub/PresidioGo/compare/v0.4.1...v0.5.0
[0.4.1]: https://github.com/YoLaub/PresidioGo/compare/v0.4.0...v0.4.1
[0.4.0]: https://github.com/YoLaub/PresidioGo/compare/v0.3.2...v0.4.0
[0.3.2]: https://github.com/YoLaub/PresidioGo/compare/v0.3.1...v0.3.2
[0.3.1]: https://github.com/YoLaub/PresidioGo/compare/v0.3.0...v0.3.1
[0.3.0]: https://github.com/YoLaub/PresidioGo/releases/tag/v0.3.0
