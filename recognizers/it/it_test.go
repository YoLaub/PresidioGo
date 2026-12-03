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

// TestItaly_AgreesWithPresidio replays testdata/it_truth.jsonl, produced by
// scripts/gen_it_truth.py from Presidio 2.2.366's 5 Italian recognizers
// (union, then remove_duplicates, before context enhancement): same entity
// types, spans (runes) and scores. Where Presidio's fiscal code validator
// raises (line "errors"), the truth holds the other recognizers' results and
// PresidioGo drops the fiscal code match.
func TestItaly_AgreesWithPresidio(t *testing.T) {
	f, err := os.Open("testdata/it_truth.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()

	reg := registry.New()
	for _, rec := range it.All("it") {
		reg.Add(rec)
	}
	eng, err := analyzer.New(analyzer.WithRegistry(reg), analyzer.WithDefaultLanguage("it"),
		analyzer.WithEnhancer(nil))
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
	if n < 19 {
		t.Fatalf("only %d truth cases read", n)
	}
}

// All follows Presidio's default configuration: the 5 Italian recognizers
// are enabled for "it".
func TestItaly_AllAndContext(t *testing.T) {
	type ctx interface{ ContextWords() []string }
	want := map[string]string{
		"IT_DRIVER_LICENSE": "patente",
		"IT_FISCAL_CODE":    "codice fiscale",
		"IT_IDENTITY_CARD":  "carta",
		"IT_PASSPORT":       "passaporto",
		"IT_VAT_CODE":       "piva",
	}
	all := it.All("it")
	if len(all) != len(want) {
		t.Fatalf("All returned %d recognizers, want %d", len(all), len(want))
	}
	for _, rec := range all {
		if rec.Language() != "it" {
			t.Errorf("%s language %q", rec.Name(), rec.Language())
		}
		word, ok := want[rec.SupportedEntities()[0]]
		if !ok {
			t.Errorf("unexpected entity %v", rec.SupportedEntities())
			continue
		}
		if !slices.Contains(rec.(ctx).ContextWords(), word) {
			t.Errorf("%s: context word %q missing", rec.Name(), word)
		}
	}
}
