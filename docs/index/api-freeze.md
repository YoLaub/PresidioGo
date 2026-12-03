---
id: okf-027
feature: api-freeze
branch: feature/v1-fr-language, feature/v1-private-checksums, feature/v1-internal-bertner, feature/v1-verdict, feature/v1-acronyms, feature/v1-default-copies, docs/v1-english-comments, docs/v1-changelog
status: done
files:
  - internal/apicheck/api_test.go + testdata/api.txt (every exported name, golden list)
  - recognizer/recognizer.go (Verdict, ValidIf)
  - internal/checksum/checksum.go (Luhn, shared by generic, fr, us)
  - internal/nlp/bertner (moved from nlp/bertner)
  - CHANGELOG.md
tests:
  - internal/apicheck: red before each API change, green after; go test ./internal/apicheck -update rewrites the list
  - export_test.go in fr, generic, uk, us keeps the checksum tests on the private functions
  - E2E oracle 81/81, Unicode corpus 39/39 after each merge
decisions:
  - "2026-12-03: 6 breaking changes before v1.0, one branch each: fr takes the language, checksums private, bertner internal, Verdict replaces *bool, acronyms in capitals, defaults returned as copies"
  - "2026-12-03: recognizer names in results keep Presidio's spelling (IbanRecognizer); only Go identifiers changed"
  - "2026-12-03: comments translated in public packages only; internal/ and examples/ still hold French comments"
---

The API list makes any later change to an exported name a deliberate,
reviewed edit of testdata/api.txt. After v1.0.0, a removal or rename there
means a v2 module path.
