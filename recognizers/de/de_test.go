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

// TestGermany_AgreesWithPresidio replays testdata/de_truth.jsonl, produced by
// scripts/gen_de_truth.py from Presidio 2.2.366's 13 German recognizers
// (union, then remove_duplicates, before context enhancement): same entity
// types, spans (runes) and scores.
func TestGermany_AgreesWithPresidio(t *testing.T) {
	f, err := os.Open("testdata/de_truth.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()

	reg := registry.New()
	for _, rec := range de.All("de") {
		reg.Add(rec)
	}
	eng, err := analyzer.New(analyzer.WithRegistry(reg), analyzer.WithDefaultLanguage("de"),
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
	if n < 40 {
		t.Fatalf("only %d truth cases read", n)
	}
}

// Each recognizer declares Presidio's entity name and context words, so the
// context enhancer can boost it.
func TestGermany_EntitiesAndContext(t *testing.T) {
	want := map[string]string{
		"DE_TAX_ID": "steuer-id", "DE_TAX_NUMBER": "finanzamt", "DE_PASSPORT": "reisepass",
		"DE_ID_CARD": "personalausweis", "DE_SOCIAL_SECURITY": "rvnr",
		"DE_HEALTH_INSURANCE": "kvnr", "DE_KFZ": "kennzeichen", "DE_HANDELSREGISTER": "hrb",
		"DE_PLZ": "plz", "DE_LANR": "lanr", "DE_BSNR": "bsnr", "DE_VAT_ID": "ust-idnr",
		"DE_FUEHRERSCHEIN": "führerschein",
	}
	recs := de.All("de")
	if len(recs) != len(want) {
		t.Fatalf("got %d recognizers, want %d", len(recs), len(want))
	}
	for _, rec := range recs {
		entity := rec.SupportedEntities()[0]
		word, ok := want[entity]
		if !ok {
			t.Errorf("unexpected entity %s", entity)
			continue
		}
		cw, ok := rec.(interface{ ContextWords() []string })
		if !ok || !slices.Contains(cw.ContextWords(), word) {
			t.Errorf("%s: context words should include %q", entity, word)
		}
		if rec.Language() != "de" {
			t.Errorf("%s: language %q", entity, rec.Language())
		}
	}
}
