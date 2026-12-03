package es_test

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"

	"github.com/YoLaub/PresidioGo/analyzer"
	"github.com/YoLaub/PresidioGo/recognizers/es"
	"github.com/YoLaub/PresidioGo/registry"
)

// TestSpain_ContextAgreesWithPresidio replays testdata/es_context_truth.jsonl,
// produced by scripts/gen_es_context_truth.py: Presidio's AnalyzerEngine with
// the 3 Spanish recognizers, es_core_news_sm and its default context enhancer.
func TestSpain_ContextAgreesWithPresidio(t *testing.T) {
	f, err := os.Open("testdata/es_context_truth.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()

	reg := registry.New()
	reg.Add(es.NewNIF("es"))
	reg.Add(es.NewNIE("es"))
	reg.Add(es.NewPassport("es"))
	eng, err := analyzer.New(analyzer.WithRegistry(reg), analyzer.WithDefaultLanguage("es"))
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
		if !slices.Equal(got, want) {
			t.Errorf("%q\n got: %v\nwant: %v", tc.Text, got, want)
		}
	}
	if n < 15 {
		t.Fatalf("only %d truth cases read", n)
	}
}
