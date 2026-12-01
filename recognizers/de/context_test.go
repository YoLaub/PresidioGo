package de_test

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"

	"github.com/YoLaub/PresidioGo/analyzer"
	"github.com/YoLaub/PresidioGo/recognizers/de"
	"github.com/YoLaub/PresidioGo/registry"
)

// TestGermany_ContextAgreesWithPresidio replays testdata/de_context_truth.jsonl,
// produced by scripts/gen_de_context_truth.py: Presidio's AnalyzerEngine with
// the German recognizers, de_core_news_sm and its default context enhancer.
// The listed texts are known divergences of the context window (not of the
// recognizers): the test fails if one starts to agree, so the list stays true.
func TestGermany_ContextAgreesWithPresidio(t *testing.T) {
	known := map[string]string{
		"Die Steuernummern sind 133/8150/8159 und 21/815/08150.":                                            "stop words are not counted in Presidio's 5-word window",
		"Ein langer Satz mit vielen Wörtern vor der Zahl Postleitzahl eins zwei drei vier fünf sechs 10115": "stop words are not counted in Presidio's 5-word window",
		"USt-IdNr. DE136912011 und falsch DE136912012":                                                      "spaCy keeps USt-IdNr as one token; Go splits on the hyphen",
		"Lieferadresse: Gartenweg 3, 22085 Hamburg":                                                         "spaCy lemmatizes Lieferadresse to lieferadres, so Presidio misses 'adresse'",
	}
	f, err := os.Open("testdata/de_context_truth.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()

	reg := registry.New()
	for _, rec := range de.All("de") {
		reg.Add(rec)
	}
	eng, err := analyzer.New(analyzer.WithRegistry(reg), analyzer.WithDefaultLanguage("de"))
	if err != nil {
		t.Fatal(err)
	}
	sc := bufio.NewScanner(f)
	n := 0
	for sc.Scan() {
		var tc struct {
			Text    string  `json:"text"`
			Results [][]any `json:"results"`
		}
		if err := json.Unmarshal(sc.Bytes(), &tc); err != nil {
			t.Fatal(err)
		}
		n++
		want := make([]string, 0, len(tc.Results))
		for _, r := range tc.Results {
			want = append(want, fmt.Sprintf("%s %v:%v %.4f", r[0], r[1], r[2], r[3]))
		}
		results, err := eng.Analyze(context.Background(), tc.Text)
		if err != nil {
			t.Fatal(err)
		}
		got := make([]string, 0, len(results))
		for _, r := range results {
			got = append(got, fmt.Sprintf("%s %d:%d %.4f", r.EntityType, r.Start, r.End, r.Score))
		}
		slices.Sort(want)
		slices.Sort(got)
		agree := slices.Equal(got, want)
		if reason, isKnown := known[tc.Text]; isKnown {
			if agree {
				t.Errorf("%q now agrees: remove it from the known divergences (%s)", tc.Text, reason)
			}
			continue
		}
		if !agree {
			t.Errorf("%q\n got: %v\nwant: %v", tc.Text, got, want)
		}
	}
	if n < 30 {
		t.Fatalf("only %d truth cases read", n)
	}
}
