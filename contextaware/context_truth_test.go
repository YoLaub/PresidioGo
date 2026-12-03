package contextaware_test

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"

	"github.com/YoLaub/PresidioGo/analyzer"
	"github.com/YoLaub/PresidioGo/registry"
)

// TestEnglishContext_AgreesWithPresidio replays testdata/en_context_truth.jsonl,
// produced by scripts/gen_en_context_truth.py against presidio-analyzer
// 2.2.366 (default English registry without spaCy NER). Go results whose
// entity type Presidio's English registry does not support are ignored.
func TestEnglishContext_AgreesWithPresidio(t *testing.T) {
	// Known divergences of the context window: the test fails if one starts
	// to agree, so the list stays true.
	known := map[string]string{}

	f, err := os.Open("testdata/en_context_truth.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()

	eng, err := analyzer.New(analyzer.WithRegistry(registry.Default("en")))
	if err != nil {
		t.Fatal(err)
	}
	sc := bufio.NewScanner(f)
	if !sc.Scan() {
		t.Fatal("empty truth file")
	}
	var header struct {
		Supported []string `json:"supported"`
	}
	if err := json.Unmarshal(sc.Bytes(), &header); err != nil || len(header.Supported) == 0 {
		t.Fatalf("bad header line: %v", err)
	}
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
			if slices.Contains(header.Supported, r.EntityType) {
				got = append(got, fmt.Sprintf("%s %d:%d %.4f", r.EntityType, r.Start, r.End, r.Score))
			}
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
	if n < 35 {
		t.Fatalf("only %d truth cases read", n)
	}
}
