package generic_test

import (
	"bufio"
	"context"
	"encoding/json"
	"os"
	"slices"
	"testing"

	"github.com/YoLaub/PresidioGo/recognizers/generic"
)

// TestIban_AgreesWithPresidioService replays testdata/iban_truth.jsonl,
// produced by scripts/gen_iban_truth.py from the IbanRecognizer that
// presidio-analyzer 2.2.366 loads: same spans (runes) and same scores.
func TestIban_AgreesWithPresidioService(t *testing.T) {
	f, err := os.Open("testdata/iban_truth.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()

	rec := generic.NewIBAN("en")
	sc := bufio.NewScanner(f)
	n := 0
	for sc.Scan() {
		var tc struct {
			Text    string       `json:"text"`
			Results [][3]float64 `json:"results"`
		}
		if err := json.Unmarshal(sc.Bytes(), &tc); err != nil {
			t.Fatal(err)
		}
		n++
		results, err := rec.Analyze(context.Background(), tc.Text, nil)
		if err != nil {
			t.Fatal(err)
		}
		got := make([][3]float64, 0, len(results))
		for _, r := range results {
			got = append(got, [3]float64{float64(r.Start), float64(r.End), r.Score})
		}
		slices.SortFunc(got, func(a, b [3]float64) int { return int(a[0] - b[0]) })
		if !slices.Equal(got, tc.Results) {
			t.Errorf("%q: got %v, want %v", tc.Text, got, tc.Results)
		}
	}
	if n < 300 {
		t.Fatalf("truth file too small: %d cases", n)
	}
}
