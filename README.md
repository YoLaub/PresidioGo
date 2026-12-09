# PresidioGo

[![Go Reference](https://pkg.go.dev/badge/github.com/YoLaub/PresidioGo.svg)](https://pkg.go.dev/github.com/YoLaub/PresidioGo)
[![CI](https://github.com/YoLaub/PresidioGo/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/YoLaub/PresidioGo/actions/workflows/ci.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/YoLaub/PresidioGo)](https://goreportcard.com/report/github.com/YoLaub/PresidioGo)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

*[Version française](README.fr.md)*

A Go library that **detects** (analyzer) and **anonymizes** (anonymizer)
personal data (PII) in text. An idiomatic Go rewrite of the core of
[Presidio](https://github.com/data-privacy-stack/presidio) (MIT), meant to be
imported as a module in a Go project, not deployed as a microservice.

```go
eng, _ := analyzer.New(analyzer.WithRegistry(registry.Default("en")))
results, _ := eng.Analyze(ctx, "Contact: jane@example.com", analyzer.MinScore(0.4))

out, _ := anonymizer.New().Anonymize(text, results, map[string]anonymizer.Operator{
    "DEFAULT": anonymizer.Replace("<PII>"),
})
```

## What PresidioGo does

The whole pipeline fits in two engines:

1. **Analyzer**: scans the text with *recognizers* (regex + checksum
   validation, and optional NER) registered by language in a *registry*. Each
   result carries an entity type, a `[Start:End]` position **in runes** (safe
   with accents and emoji), a score and an explanation. A *context boost*
   raises the score when a context word ("iban", "card", "ssn"...) comes
   before the entity; a `MinScore` threshold filters out noise.
2. **Anonymizer**: replaces the detected spans with an operator chosen per
   entity: `Replace`, `Redact`, `Mask`, `Hash`, `Keep`, `Custom`, or
   `Encrypt`/`Decrypt` (AES-GCM, with `Deanonymize` for the round trip).
   Overlaps are resolved before substitution: the entity with the best score
   wins.

A regex match can be **validated** (checksum passes, maximum score),
**invalidated** (checksum fails, dropped) or left at the pattern score:
exactly Presidio's semantics.

![PresidioGo pipeline: the text goes through the registry, the recognizers in parallel, the context boost and filtering, then the anonymizer applies one operator per entity, all inside the Go process](docs/assets/pipeline.svg)

### Real output, checked on every build

This output is not edited: `go run ./examples/showcase` produces it, and the
`examples/showcase` test compares it byte for byte with
`examples/showcase/testdata/output.golden` in CI. If the library's behavior
changes, the build breaks. Every value is synthetic (computed checksums,
fictional phone number reserved by the French regulator ARCEP, documentation
IP address). The input is French, to show the French recognizers.

Input:

> Bonjour, je m'appelle Claire Dubois, née le 14/03/1990. Mon numéro de sécurité sociale : 2 90 03 75 056 412 54. Pour le remboursement, mon IBAN est FR76 3000 1000 6400 0123 4567 831 et ma carte 4012 8888 8888 1881. Vous pouvez me joindre au 01 99 00 12 34 ou à claire.dubois@example.org. Mon entreprise (SIREN 732 829 320) a immatriculé le véhicule AB-123-CD. Dernière connexion depuis 192.0.2.44.

Anonymized output (card masked except its last 4 digits, everything else
replaced by its type):

> Bonjour, je m'appelle Claire Dubois, née le <DATE_TIME>. Mon numéro de sécurité sociale : <FR_NIR>. Pour le remboursement, mon IBAN est <IBAN_CODE> et ma carte ***************1881. Vous pouvez me joindre au <FR_PHONE_NUMBER> ou à <EMAIL_ADDRESS>. Mon entreprise (SIREN <FR_SIREN>) a immatriculé le véhicule <FR_LICENSE_PLATE>. Dernière connexion depuis <IP_ADDRESS>.

Detections (type, position in runes, score, recognizer):

```text
DATE_TIME         [ 44: 54] 0.60  "14/03/1990"                         DateRecognizer
FR_NIR            [ 89:110] 1.00  "2 90 03 75 056 412 54"              FrNirRecognizer, context +0.35
IBAN_CODE         [148:181] 1.00  "FR76 3000 1000 6400 0123 4567 831"  IbanRecognizer, context +0.35
CREDIT_CARD       [194:213] 1.00  "4012 8888 8888 1881"                CreditCardRecognizer
FR_PHONE_NUMBER   [241:255] 0.75  "01 99 00 12 34"                     FrPhoneRecognizer, context +0.35
PHONE_NUMBER      [241:255] 0.40  "01 99 00 12 34"                     PhoneRecognizer
EMAIL_ADDRESS     [261:286] 0.50  "claire.dubois@example.org"          EmailRecognizer
URL               [275:286] 0.50  "example.org"                        UrlRecognizer
FR_SIREN          [310:321] 1.00  "732 829 320"                        FrSirenRecognizer, context +0.35
FR_LICENSE_PLATE  [349:358] 0.75  "AB-123-CD"                          FrLicensePlateRecognizer, context +0.35
IP_ADDRESS        [386:396] 0.60  "192.0.2.44"                         IpRecognizer
```

The name "Claire Dubois" is not detected: names need the optional NER (`onnx`
tag). Overlaps are settled by score: `FR_PHONE_NUMBER` (0.75) beats
`PHONE_NUMBER` (0.40), and the email swallows the URL `example.org`.

### Supported entities

| Group | Entities |
|---|---|
| Generic | `CREDIT_CARD` (Luhn), `EMAIL_ADDRESS`, `IBAN_CODE` (mod 97), `IP_ADDRESS` (v4/v6), `URL`, `MAC_ADDRESS`, `CRYPTO` (base58check, bech32), `PHONE_NUMBER` (libphonenumber rules, many countries), `DATE_TIME` (ISO 8601 included), `UUID` |
| United States | `US_SSN`, `US_ITIN`, `US_PASSPORT`, `US_DRIVER_LICENSE`, `US_BANK_NUMBER`, `ABA_ROUTING_NUMBER`, `US_NPI` (Luhn), `US_MBI`, `MEDICAL_LICENSE` (DEA) |
| United Kingdom | `UK_NHS` (mod 11) |
| France | `FR_NIR` (key 97, Corsica included), `FR_SIREN`, `FR_SIRET` (Luhn), `FR_LICENSE_PLATE` (SIV and pre-2009 FNI), `FR_PHONE_NUMBER` |
| Germany | `DE_TAX_ID` (MOD 11,10), `DE_TAX_NUMBER`, `DE_PASSPORT` and `DE_ID_CARD` (ICAO 9303), `DE_SOCIAL_SECURITY` (VKVV), `DE_HEALTH_INSURANCE` (SGB V), `DE_KFZ`, `DE_HANDELSREGISTER`, `DE_PLZ`, `DE_LANR`, `DE_BSNR`, `DE_VAT_ID`, `DE_FUEHRERSCHEIN` |
| Spain | `ES_NIF` and `ES_NIE` (mod 23 check letter), `ES_PASSPORT` (off by default, as in Presidio) |
| Italy | `IT_FISCAL_CODE` (check character), `IT_VAT_CODE` (check digit), `IT_DRIVER_LICENSE`, `IT_IDENTITY_CARD`, `IT_PASSPORT` |
| NER (opt-in) | `PERSON`, `LOCATION`, `ORGANIZATION`, `NRP` through BERT NER (ONNX) |

`registry.Default("en", "fr", "de", "es", "it")` puts together the generic
recognizers and those of each requested language. Presidio ships its German
recognizers disabled; here asking for `"de"` is enough. For `"es"`, NIF and
NIE as in Presidio; the passport is available through `es.NewPassport`.
A custom recognizer is a small interface to implement, or a
`recognizer.NewPattern` call, then `Add` to the registry (see the
[package examples](https://pkg.go.dev/github.com/YoLaub/PresidioGo/recognizer#example-NewPattern)).

## Why a Go port?

Presidio is an excellent reference, but it is a **Python service**: using it
from a Go backend means deploying a container, running Python and spaCy, and
paying an HTTP round trip per analysis. PresidioGo turns that around:

- **A library, not a service.** `go get`, one import, no infrastructure. The
  analysis runs in your process, with no network latency or serialization.
- **Pure Go by default.** Without the `onnx` tag there is no cgo and no
  external binary: the library cross-compiles and fits in a single static
  binary (CLI, Lambda, sidecar...).
- **Fast.** RE2 regexes run in guaranteed linear time, and the recognizers run
  in parallel (goroutines). On the same 26 KB text, compared with the official
  `presidio-analyzer` 2.2.366 image: **98 ms on a single core against
  ~655 ms for Presidio** (~6.5×; Python uses one core), and 28 ms on 10 cores.
  Method and full figures: [`docs/benchmark.md`](docs/benchmark.md).
- **Faithful to the original.** Patterns and validation rules are extracted
  from the Python code (through its syntax tree, not retyped by hand), and an
  oracle corpus (`internal/testdata/oracle.jsonl`) taken from Presidio's tests
  guards against regressions. The end-to-end harness compares span by span
  with the official Presidio service, at every score level: **81/81 identical
  spans**, plus 39/39 on a Unicode corpus (accented or Cyrillic letters glued
  to values, non-breaking spaces, non-ASCII digits, accented emails). One deliberate
  difference: PresidioGo also finds cards and IBANs grouped with non-breaking
  spaces, which Presidio misses. Every
  non-NER entity of the default English service is covered. The 13 German
  recognizers give the same types, positions and scores as Presidio's on 46/46
  texts, the 3 Spanish ones on 16/16, the 5 Italian ones on 20/20.
  Per-entity detail: [`docs/compatibility.md`](docs/compatibility.md).
- **NER under control.** Where Presidio ships spaCy, PresidioGo offers opt-in
  NER: WordPiece tokenizer and BIO aggregation in pure Go, BERT NER inference
  through ONNX Runtime only if you turn on the build tag.

## Limits (to know before adopting it)

- **API stable since v1.0.0**: a breaking change would need a v2 module (see
  [`CHANGELOG.md`](CHANGELOG.md)).
- **Countries**: generic, United States, United Kingdom (NHS), France,
  Germany, Spain and Italy. Presidio's other countries (Poland, Finland,
  Sweden...) are not ported yet.
- **Phone numbers**: POSSIBLE and VALID leniencies only (VALID is Presidio's
  default). Searching the 8 default regions costs memory;
  `generic.WithPhoneRegions("FR")` cuts that cost about 8×.
- **Context**: the same window as Presidio (+0.35 boost, 5 words before the
  entity not counting spaCy's stop words, substring match word by word), but
  on words as written, where Presidio looks at spaCy's lemmas (base forms). A
  substring covers regular plurals ("cards" contains "card"); an irregular form
  may miss the boost. The word splitting mimics spaCy's (hyphens, `/`,
  apostrophes depending on the language) without being identical. Measured
  against Presidio: 38/38 English, 30/31 German, 16/16 Spanish and 17/19
  Italian texts get the same boost (Italian plurals such as "patenti" or
  "passaporti" do not contain the context word, their lemma does).
- **NER**: a BERT model through ONNX instead of spaCy; the entities have the
  same names but are not compared span by span.

## Europe and the GDPR

PresidioGo helps protect personal data; it does not make processing compliant
on its own. What it brings, and what it does not:

- **The data stays with you.** The analysis runs in your process: nothing is
  sent to a third party for this step. That fits data protection by design
  (art. 25) and security of processing (art. 32).
- **Pseudonymizing is not anonymizing.** `Replace`, `Mask` and `Redact` remove
  the value from the text. `Encrypt` is reversible with the key. `Hash` adds a
  random 32-byte salt to each entity, as Presidio does: a phone number or a
  NIR cannot be found back by trying every possibility. `HashWithSalt` gives a
  stable result (useful to link the documents of one person); the salt must
  then stay secret. Pseudonymized data is still personal data under the GDPR
  (recital 26); only irreversible anonymization takes it out of the
  regulation's scope.
- **LLMs**: `Pseudonymize` hides direct identifiers from an LLM provider and
  `Restore` puts them back in its answer. The provider sees `<PERSON_1>`, not
  the name; you still hold personal data, in the vault.
- **Accountability** (art. 5(2), 30): `result.Audit()` counts what was masked, per
  entity type and operator, without values or positions: it can go to logs or
  to a periodic report (`Audit.Add` totals many calls).
- **Detection is not exhaustive.** Regexes and checksums only see what has a
  format. A name (without NER), a postal address or health data written in
  plain words slip through. For special categories of data (art. 9), plan
  other controls.
  Measured rates per entity on French text: [docs/detection-rates.md](docs/detection-rates.md).
- **France**: NIR, SIREN, SIRET, license plates and French phone numbers,
  which Presidio lacks. Use of the NIR is strictly regulated in France:
  detecting it helps find it where it should not be (logs, tickets, exports).
- **Germany**: Presidio's 13 recognizers (Steuer-ID, Personalausweis,
  Rentenversicherungsnummer, KVNR, license plates, USt-IdNr...), with their
  checksums.
- **Spain**: NIF (DNI) and NIE with their check letter, and the passport.
- **Italy**: codice fiscale and partita IVA with their checks, driver
  license, identity card (paper and CIE) and passport.
- **Rest of Europe**: covered only for IBAN (every country) and phone numbers
  (DE and FR regions by default, and any number in international `+CC`
  format). Presidio also covers Poland, Finland and Sweden: they are the next
  candidates for porting.

This section describes how the tool behaves; it is not legal advice.

## Installation

Go 1.26 or later.

```sh
go get github.com/YoLaub/PresidioGo
```

That is all for the default use (regex + checksums + context, pure Go).

### Quick start

```go
package main

import (
    "context"
    "fmt"

    "github.com/YoLaub/PresidioGo/analyzer"
    "github.com/YoLaub/PresidioGo/anonymizer"
    "github.com/YoLaub/PresidioGo/registry"
)

func main() {
    eng, err := analyzer.New(analyzer.WithRegistry(registry.Default("en")))
    if err != nil {
        panic(err)
    }

    text := "Email: info@presidio.site, card 4012-8888-8888-1881, IBAN GB29NWBK60161331926819"

    results, _ := eng.Analyze(context.Background(), text, analyzer.MinScore(0.4))

    out, _ := anonymizer.New().Anonymize(text, results, map[string]anonymizer.Operator{
        "CREDIT_CARD": anonymizer.Mask('*', 15, false),
        "DEFAULT":     anonymizer.Replace("<PII>"),
    })
    fmt.Println(out.Text)
}
```

More runnable examples: `go run ./examples/basic`, and the examples on
[pkg.go.dev](https://pkg.go.dev/github.com/YoLaub/PresidioGo).

### Pseudonymize before an LLM

To send a text to an LLM without the personal data, use `Pseudonymize` with a
`Vault`. The same value gets the same pseudonym (`<PERSON_1>`) for the whole
conversation, so the LLM can still reason about who is who, and `Restore`
puts the real values back in its answer, wherever they appear:

```go
vault := anonymizer.NewVault() // one per conversation
out, _ := anonymizer.New().Pseudonymize(text, results, vault)
// send out.Text to the LLM ... then:
fmt.Println(vault.Restore(answer))
```

The vault keeps the original values in memory. `vault.Seal(key)` and
`anonymizer.OpenVault(sealed, key)` store it encrypted (AES-GCM) between two
requests. The match is exact: `06 12 34 56 78` and `0612345678` get two
pseudonyms.

### NER (optional, `onnx` tag)

NER adds the detection of people, places and organizations through BERT NER
(int8 quantized model, ~110 MB). It needs cgo and ONNX Runtime:

```sh
# 1. Download the model and onnxruntime 1.26.x (Linux x64, macOS)
./scripts/download-model.sh               # English model, or scripts/download-model.ps1 on Windows
./scripts/download-model.sh multilingual  # French and 9 other languages (~180 MB)

# 2. Point to the ONNX Runtime library
export ONNXRUNTIME_LIB=/path/to/libonnxruntime.so

# 3. Build with the tag
go build -tags onnx ./...
go run -tags onnx ./examples/ner
```

For French text, use the multilingual model (`onnx.New("models/bert-ner-multilingual")`):
on the [French corpus](docs/detection-rates.md) it masks 89 % of names
instead of 82 %, and wrongly tags 8 ordinary words as organizations instead
of 257. Like the English model, it relies on capital letters: names written
in lower case are mostly missed.

Without the tag, these packages are simply left out of the build: nothing to
install, nothing to configure.

## Development

```sh
go test ./...          # tests (TDD, oracle corpus)
golangci-lint run      # lint

# Comparison with the official Presidio service
docker run -d --name presidio-analyzer-e2e -p 127.0.0.1:5002:3000 \
    ghcr.io/data-privacy-stack/presidio-analyzer:2.2.366
go run ./internal/oracleharness -report docs/compatibility.md   # span-by-span E2E
go run ./internal/benchharness > docs/benchmark.md               # side-by-side benchmark
```

Status: v1.0. Full pipeline (analyzer, anonymizer, 46 generic/US/UK/FR/DE/ES/IT
recognizers, optional ONNX NER, E2E harness and benchmark against Presidio).
Changes: [`CHANGELOG.md`](CHANGELOG.md). Per-feature notes: `docs/index/`.

## License

MIT. Derived from the architecture of Presidio (MIT).
