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
	"github.com/YoLaub/PresidioGo/recognizer"
	"github.com/YoLaub/PresidioGo/recognizers/es"
	"github.com/YoLaub/PresidioGo/registry"
)

// TestSpain_AgreesWithPresidio replays testdata/es_truth.jsonl, produced by
// scripts/gen_es_truth.py from Presidio 2.2.366's 3 Spanish recognizers
// (union, then remove_duplicates, before context enhancement): same entity
// types, spans (runes) and scores.
func TestSpain_AgreesWithPresidio(t *testing.T) {
	f, err := os.Open("testdata/es_truth.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()

	reg := registry.New()
	for _, rec := range []recognizer.Recognizer{es.NewNIF("es"), es.NewNIE("es"), es.NewPassport("es")} {
		reg.Add(rec)
	}
	eng, err := analyzer.New(analyzer.WithRegistry(reg), analyzer.WithDefaultLanguage("es"),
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
	if n < 15 {
		t.Fatalf("only %d truth cases read", n)
	}
}

// All follows Presidio's default configuration: NIF and NIE are enabled for
// "es", the passport recognizer is not (it stays available as NewPassport).
func TestSpain_AllAndContext(t *testing.T) {
	type ctx interface{ ContextWords() []string }
	want := map[string]string{"ES_NIF": "dni", "ES_NIE": "nie"}
	all := es.All("es")
	if len(all) != len(want) {
		t.Fatalf("All returned %d recognizers, want %d", len(all), len(want))
	}
	for _, rec := range all {
		if rec.Language() != "es" {
			t.Errorf("%s language %q", rec.Name(), rec.Language())
		}
		ents := rec.SupportedEntities()
		word, ok := want[ents[0]]
		if !ok {
			t.Errorf("unexpected entity %v", ents)
			continue
		}
		if !slices.ContainsFunc(rec.(ctx).ContextWords(), func(w string) bool { return w == word || w == "DNI" || w == "NIE" }) {
			t.Errorf("%s: context word %q missing", rec.Name(), word)
		}
	}
	if got := es.NewPassport("es").SupportedEntities(); !slices.Equal(got, []string{"ES_PASSPORT"}) {
		t.Errorf("passport entities %v", got)
	}
}
