"""Time Presidio's AnalyzerEngine in-process on the text read from stdin.

Run inside the official presidio-analyzer image so the measure excludes HTTP:
    docker exec -i presidio-analyzer-e2e python - < scripts/bench_presidio.py ...
(see internal/benchharness, which drives this script).

Prints one JSON object per variant:
  - "default": the engine as the service runs it (spaCy NER included).
  - "no_ner_recognizer": SpacyRecognizer removed from the registry. The spaCy
    pipeline still runs (Presidio needs it for tokens/lemmas), so this is the
    closest Presidio gets to PresidioGo's default regex-only mode.
"""
import json
import statistics
import sys
import time

from presidio_analyzer import AnalyzerEngine

RUNS = int(sys.argv[1]) if len(sys.argv) > 1 else 20
TEXT = sys.stdin.read()


def measure(engine):
    engine.analyze(text=TEXT, language="en")  # warm-up
    durations = []
    for _ in range(RUNS):
        start = time.perf_counter()
        results = engine.analyze(text=TEXT, language="en")
        durations.append(time.perf_counter() - start)
    return statistics.median(durations) * 1000, len(results)


engine = AnalyzerEngine()
ms, n = measure(engine)
print(json.dumps({"variant": "default", "median_ms": ms, "results": n, "runs": RUNS}))

engine.registry.remove_recognizer("SpacyRecognizer")
ms, n = measure(engine)
print(json.dumps({"variant": "no_ner_recognizer", "median_ms": ms, "results": n, "runs": RUNS}))
