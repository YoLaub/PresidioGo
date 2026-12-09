---
id: okf-030
feature: ner-multilingual
branch: feature/ner-multilingual
status: done
files:
  - scripts/download-model.sh (english|multilingual, macOS arm64/x64 onnxruntime, skip .dSYM)
  - scripts/download-model.ps1 (-Model english|multilingual)
  - internal/detectrates/rates_ner_test.go (onnx tag: both models on the French corpus, golden section)
tests:
  - go test -tags onnx ./internal/detectrates (skips when models/ is empty)
decisions:
  - "2026-12-09: Davlan/bert-base-multilingual-cased-ner-hrl (AFL-3.0) via Xenova ONNX: same BERT/WordPiece, no engine change; CamemBERT needs SentencePiece"
  - "2026-12-09: English stays the default download (no behaviour change for English users); README recommends multilingual for French"
  - "2026-12-09: B-DATE/I-DATE labels of the model are ignored by the ner mapping (unknown label)"
---

**Measured** (score >= 0.4): PERSON fully masked 81.8 -> 89.0 %, LOCATION
89.8 -> 100 %, ORGANIZATION false positives 257 -> 8. Misses: lower-case
names (26/32). CI does not run the onnx test (no model): rerun by hand.
