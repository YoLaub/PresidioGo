package it_test

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"

	"github.com/YoLaub/PresidioGo/analyzer"
	"github.com/YoLaub/PresidioGo/recognizers/it"
	"github.com/YoLaub/PresidioGo/registry"
)

// TestItaly_ContextAgreesWithPresidio replays testdata/it_context_truth.jsonl,
// produced by scripts/gen_it_context_truth.py: Presidio's AnalyzerEngine with
// the 5 Italian recognizers, it_core_news_sm and its default context enhancer.
// The listed texts are known divergences of the context window (not of the
// recognizers): the test fails if one starts to agree, so the list stays true.
func TestItaly_ContextAgreesWithPresidio(t *testing.T) {
	known := map[string]string{
		"Le mie patenti: AB1234567C e CD7654321E":     "spaCy lemmatizes patenti to patente; the written word does not contain it",
		"I passaporti italiani YA1234567 e YB7654321": "spaCy lemmatizes passaporti to passaporto; the written word does not contain it",
	}
	f, err := os.Open("testdata/it_context_truth.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()

	reg := registry.New()
	for _, rec := range it.All("it") {
		reg.Add(rec)
	}
	eng, err := analyzer.New(analyzer.WithRegistry(reg), analyzer.WithDefaultLanguage("it"))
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
	if n < 19 {
		t.Fatalf("only %d truth cases read", n)
	}
}
