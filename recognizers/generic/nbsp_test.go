package generic_test

import (
	"context"
	"testing"

	"github.com/YoLaub/PresidioGo/pii"
	"github.com/YoLaub/PresidioGo/recognizer"
	"github.com/YoLaub/PresidioGo/recognizers/generic"
)

// Word processors group digits with a no-break space (U+00A0) or a narrow
// no-break space (U+202F). Presidio only accepts ASCII spaces and dashes and
// misses these values (data-privacy-stack/presidio#2438); PresidioGo accepts
// them, the rest of the behavior is unchanged.
func TestNoBreakSpaceSeparators(t *testing.T) {
	for _, tc := range []struct {
		name  string
		rec   recognizer.Recognizer
		text  string
		start int
	}{
		{"IBAN nbsp", generic.NewIBAN("fr"), "IBAN FR76\u00a03000\u00a06000\u00a00112\u00a03456\u00a07890\u00a0189 merci", 5},
		{"IBAN narrow nbsp", generic.NewIBAN("fr"), "IBAN FR76\u202f3000\u202f6000\u202f0112\u202f3456\u202f7890\u202f189 merci", 5},
		{"card nbsp", generic.NewCreditCard("fr"), "carte 4970\u00a01012\u00a03456\u00a07893 merci", 6},
		{"card narrow nbsp", generic.NewCreditCard("fr"), "carte 4970\u202f1012\u202f3456\u202f7893 merci", 6},
	} {
		t.Run(tc.name, func(t *testing.T) {
			results, err := tc.rec.Analyze(context.Background(), tc.text, nil)
			if err != nil {
				t.Fatal(err)
			}
			start, end := tc.start, len([]rune(tc.text))-len(" merci")
			if len(results) != 1 || results[0].Start != start || results[0].End != end || results[0].Score != pii.MaxScore {
				t.Errorf("got %+v, want one result [%d:%d] at %v", results, start, end, pii.MaxScore)
			}
		})
	}
}
