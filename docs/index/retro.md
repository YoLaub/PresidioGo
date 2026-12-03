# Rétro continue — presidigo-go

## 2026-12-03 — api-freeze
- macOS sed has no \b: a rename with `sed 's/\bOld\b/New/'` silently changed
  nothing. Use `perl -pi -e` for word-bounded renames, and check with grep.
- `git mv nlp/bertner internal/nlp/bertner` plus a sed on import paths leaves
  imports out of order: gofmt -l flagged nlp/onnx only after the merge. Run
  gofmt -l (and `go build -tags onnx`) before committing a move.
- A golden list of exported names gives API refactors a real red test.

## 2026-12-03 — perf-phone-validation
- The phone "memory" cost was allocation churn, not resident memory: 90 % in
  nyaruka (string concatenation to look up cached regexes, Builders in Parse).
  Profile with -memprofile before guessing; "8 regions" was only a multiplier.
- A differential test against the library being replaced (example numbers of
  every region + random parses) plus one deliberate mutation proved the copy.
- benchharness timing moves ±5 % run to run with the Presidio container up:
  use benchstat on the micro-benchmark to claim a speedup.

## 2026-12-03 — it-recognizers
- Italian plurals change the last vowel (patente -> patenti): the substring
  match that covered Spanish and French plurals misses them, spaCy's lemma
  does not. First language where lemmas cost measured agreement (17/19).
- Presidio's fiscal code validator raises KeyError on a Kelvin sign or an
  Arabic digit: the truth generator runs each recognizer in try/except so a
  crash shows as "errors" instead of killing the script.
- First truth texts for Unicode folding were no-ops (replaced a letter the
  code did not contain): check the printed text, not only the results.
- README claimed Presidio ships Italy disabled; the YAML enables it (and
  Poland). Read default_recognizers.yaml before describing defaults.

## 2026-12-03 — es-recognizers
- Spanish spaCy keeps every hyphen ("12-34", "credit-card") and digit slashes:
  each new language needs its own tokenizer probe before its context truth.
- Adding a row to the PDF's evidence table pushed the footer to a 5th page:
  merged the German and Spanish rows.

## 2026-12-03 — context-window
- spaCy tokenizes differently per language: English splits "credit-card" but
  keeps "133/8150/8159"; German does the opposite. Probe the real models in the
  image before writing a rule.
- spaCy lists number words ("one".."six", "un".."six") and French "tel" as stop
  words: unit tests that used them as filler or context words changed meaning.
- Multi-word context words ("national health service") never match in Presidio
  (one token at a time); the old joined-window match was looser than Presidio.

## 2026-12-01 — de-recognizers
- The residual edge I had called "theoretical" (trailing \b after a non-ASCII
  char) was the only failing German case: a value ending in an Arabic-Indic
  digit. Don't label a known gap unobservable before a corpus hunts for it.
- Presidio's service answers "No matching recognizers" for "de": disabled
  recognizers need truth from the recognizer objects, and context truth needs
  `spacy download de_core_news_sm` inside the container.
- Context divergences came from spaCy's tokens, not from patterns: it keeps
  USt-IdNr whole, skips stop words in the 5-word window, and lemmatizes
  Lieferadresse to "lieferadres". Inspect nlp_artifacts before blaming a port.

## 2026-12-01 — unicode-word-boundary
- Presidio uses the `regex` module, not `re`: its \w includes combining marks
  (U+0301, U+FE0F). Probe the real engine char by char before porting rules.
- Dropping the trailing \b from RE2 broke the driver-license pattern: in an
  alternation, \b chooses the alternative. Only the leading one can go.
- Two of my first test cases passed before the fix: always watch the red
  bar fail for the reason you expect.

## 2026-12-01 — salted-hash / PDF
- `mdls -name kMDItemNumberOfPages` reads the Spotlight index, which lags:
  it reported 4 pages for a 5-page PDF shipped in v0.3.1. Count pages with
  PDFKit (scratchpad pagetext.swift) on the file itself.
- README limits must be checked against the code: "exact words" was wrong,
  contextaware already did substring matching.

## 2026-12-01 — iban
- Found by running a realistic example, not by the test suite: the corpus
  only had unspaced IBANs, so a v0.1 simplification (no separators, no
  country formats) passed every check. Write showcase-style inputs early.
- A fresh `IbanRecognizer()` is case-sensitive but the one the service loads
  is not: take ground truth from the registry's instance, not a new object.

## 2026-12-01 — uuid-uk-nhs-ignorecase
- The harness' score >= 0.4 filter hid a v0.1 porting bug for months: Presidio's
  AnalyzerEngine passes IGNORECASE to every recognizer (overriding the
  recognizer's own flags), so `[A-Z]` matches lowercase. Compare at every score.
- Check behavior on the running service, not by reading one recognizer:
  IbanRecognizer sets its own flags without IGNORECASE, yet the engine wins.

## 2026-12-01 — benchmark-vs-presidio
- The official container sees 2 CPUs and Python is single-threaded: comparing
  it to Go on 10 cores flatters Go ×4. Report GOMAXPROCS=1 as the fair row.
- `docker exec python /tmp/script.py` puts /tmp, not the cwd, on sys.path:
  set `PYTHONPATH=/app` to import presidio_analyzer in the official image.
- Wrote a report note ("counts differ by design") before measuring; the data
  said the opposite (1300 = 1300). Write interpretation after the numbers.

## 2026-12-01 — date-time
- Harness dropped to 68 %: every gap was SpacyRecognizer emitting DATE_TIME.
  Excluding by entity type breaks once an entity has a pattern AND a NER
  source; filter by `analysis_explanation.recognizer` (return_decision_process).
- Then 2 "Go only" spans: Presidio's final dedup had dropped DateRecognizer's
  span under spaCy's identical, higher-scored one. Compare asymmetrically
  (Go span vs any Python source; Python-only spans from patterns only).
- The analyzer's context enhancer is on by default: recognizer-level ports of
  Presidio tests must use `analyzer.WithEnhancer(nil)`.

## 2026-12-01 — phone-number
- nyaruka/phonenumbers: `NewPhoneNumberMatcher` and `CheckNumberGroupingIsValid`
  are empty stubs; `AllNumberGroupsRemainGrouped`, `AllNumberGroupsAreExactlyPresent`,
  `ContainsMoreThanOneSlashInNationalNumber` and `UNWANTED_END_CHAR_PATTERN`
  (Java `&&` class syntax, meaningless in RE2) are wrong. Only parse/validate/
  metadata are trustworthy — read a Go port's source before assuming parity.
- Ground truth generated from the reference Python lib (scripts/gen_phone_truth.py)
  made the port pass 368/368 first try; a mutated truth line confirmed the test bites.
- Python Unicode `\d \s \w` ≠ Go ASCII ones: translate to `\p{Nd}`, explicit
  space class, `[\p{L}\p{N}_]`. Python `search(s, pos+1)` advances one code
  point: advance by the rune's size in Go, never by 1 byte.
- Benchmark caught a ×10 regression (7.8 → 79 ms): nyaruka Parse allocates
  heavily and runs ×8 regions. Concurrent regions → ~27 ms wall, CPU/alloc unchanged.
- `go build ./internal/oracleharness` drops a binary at the repo root: use `go vet`
  or `go build -o /dev/null` to check that it compiles.

## 2026-07-17 — Rétro v0.2.0 (performance)
**Leçon majeure** : le benchmark baseline a invalidé l'intuition — le goulot
n'était pas la séquentialité des recognizers mais la fenêtre contextuelle
(O(résultats × texte)) : 550 ms et 534 Mo alloués sur 30 Ko. Toujours mesurer
AVANT d'optimiser. Gains livrés : recognizer ×10,6 (offsets runes en une
passe), pipeline ×41 (fenêtre bornée + fan-out), NER fenêtré 256/64 en
parallèle (textes longs enfin couverts, labels meilleurs qu'en 512).
Harness Go/Python : toujours 100 %.

## 2026-07-17 — Rétro finale v0.1.0
**Ce qui a marché** : le corpus oracle (tests Python → jsonl partagé) a porté
tout le TDD ; l'extraction AST/sed des patterns Python a évité les typos ; le
harness Go-vs-Python a immédiatement attrapé la seule vraie lacune de portage
(invalidation SSN) → 100 % d'accord final ; les 3 pièges RE2 prévus au plan
sont exactement ceux rencontrés.
**Ce qui a coûté** : versions onnxruntime ↔ binding (2 essais), modèle cased
lowercasé (zéro entité sans erreur), encodage cp1252 des .ps1.
**À faire ensuite** : locales UE (portage AST déjà outillé), lemmatisation
dans contextaware quand le NLP fournira les lemmes, PHONE_NUMBER via
nyaruka/phonenumbers, publier le module sur GitHub.

Noter ici ce qui a fonctionné ou non, AU MOMENT où ça mord. Dater chaque entrée.

## 2026-07-16 — bootstrap
- Go absent de la machine : installé via `winget install GoLang.Go` (go1.26.5).
  Penser à rafraîchir le PATH de la session PowerShell après winget.

## 2026-07-16 — core-types
- `go test -race` sous Windows exige cgo (gcc) : non installé → lancer les tests
  locaux sans -race, la CI ubuntu s'en charge.
- Offsets runes : `FindAllStringIndex` retourne des bytes ; conversion au point de
  match avec `utf8.RuneCountInString` — testé avec « Prénom/José » (multi-bytes).

## 2026-07-16 — generic-recognizers
- Comme prévu au plan : 3 regex Python non-RE2 (lookahead carte, lookbehind IP,
  backreference MAC). Parades : validation Go, netip, patterns scindés.
- Grosse regex (URL, ~6 Ko de TLD) : extraite par script depuis le source Python
  plutôt que recopiée — zéro risque de typo, régénérable.
- gopls dans l'IDE pointe sur le workspace presidigo (Python) : erreurs fantômes
  sur presidigo-go → ouvrir presidigo-go comme projet séparé ou ajouter un go.work.
