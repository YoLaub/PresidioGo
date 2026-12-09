package fr_test

import (
	"context"
	"testing"

	"github.com/YoLaub/PresidioGo/pii"
	"github.com/YoLaub/PresidioGo/recognizer"
	"github.com/YoLaub/PresidioGo/recognizers/fr"
)

// Numbers pasted from a word processor are grouped with no-break spaces
// (U+00A0 or the narrow U+202F): they are found as with ASCII spaces.
func TestNoBreakSpaceSeparators(t *testing.T) {
	for _, tc := range []struct {
		name  string
		rec   recognizer.Recognizer
		value string
	}{
		{"NIR", fr.NewNIR("fr"), "1\u00a085\u00a005\u00a078\u00a0006\u00a0084\u00a091"},
		{"SIREN", fr.NewSIREN("fr"), "123\u00a0456\u00a0782"},
		{"SIRET", fr.NewSIRET("fr"), "123\u202f456\u202f782\u202f00002"},
		{"phone", fr.NewPhone("fr"), "01\u00a099\u00a000\u00a012\u00a034"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			text := "n° " + tc.value + " merci"
			results, err := tc.rec.Analyze(context.Background(), text, nil)
			if err != nil {
				t.Fatal(err)
			}
			end := 3 + len([]rune(tc.value))
			if len(results) != 1 || results[0].Start != 3 || results[0].End != end {
				t.Fatalf("got %+v, want one result [3:%d]", results, end)
			}
			if tc.name != "phone" && results[0].Score != pii.MaxScore {
				t.Errorf("score %v, want %v (checksum validated)", results[0].Score, pii.MaxScore)
			}
		})
	}
}
