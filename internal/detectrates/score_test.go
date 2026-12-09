package detectrates

import (
	"strings"
	"testing"

	"github.com/YoLaub/PresidioGo/pii"
)

func TestScore_CoveredPartialMissed(t *testing.T) {
	cases := []Case{
		{Text: "a", Spans: []Span{{"FR_NIR", 0, 10}, {"EMAIL_ADDRESS", 20, 30}, {"PERSON", 40, 50}}},
	}
	detected := [][]pii.Result{{
		{EntityType: "FR_NIR", Start: 0, End: 10},    // covered, right type
		{EntityType: "URL", Start: 25, End: 30},      // half of the email: partial
		{EntityType: "FR_SIREN", Start: 60, End: 69}, // overlaps nothing: false positive
	}}
	r := Score(cases, detected)

	if got := *r.ByType["FR_NIR"]; got != (Tally{N: 1, Covered: 1, Typed: 1}) {
		t.Errorf("FR_NIR = %+v", got)
	}
	if got := *r.ByType["EMAIL_ADDRESS"]; got != (Tally{N: 1, Partial: 1}) {
		t.Errorf("EMAIL_ADDRESS = %+v", got)
	}
	if got := *r.ByType["PERSON"]; got != (Tally{N: 1}) {
		t.Errorf("PERSON = %+v", got)
	}
	if r.FalsePositives["FR_SIREN"] != 1 || len(r.FalsePositives) != 1 {
		t.Errorf("FalsePositives = %v", r.FalsePositives)
	}
}

func TestScore_UnionOfDetectionsCovers(t *testing.T) {
	// Two adjacent detections that together mask the whole value: no leak.
	cases := []Case{{Spans: []Span{{"IBAN_CODE", 0, 10}}}}
	detected := [][]pii.Result{{
		{EntityType: "PHONE_NUMBER", Start: 0, End: 6},
		{EntityType: "PHONE_NUMBER", Start: 6, End: 10},
	}}
	if got := *Score(cases, detected).ByType["IBAN_CODE"]; got != (Tally{N: 1, Covered: 1}) {
		t.Errorf("IBAN_CODE = %+v", got)
	}
}

func TestScore_PhoneTypesAreEquivalent(t *testing.T) {
	cases := []Case{{Spans: []Span{{"FR_PHONE_NUMBER", 0, 14}}}}
	detected := [][]pii.Result{{{EntityType: "PHONE_NUMBER", Start: 0, End: 14}}}
	if got := *Score(cases, detected).ByType["FR_PHONE_NUMBER"]; got.Typed != 1 {
		t.Errorf("FR_PHONE_NUMBER = %+v, want Typed 1", got)
	}
}

func TestScore_OverlappingWrongTypeIsNotAFalsePositive(t *testing.T) {
	// A SIREN found inside a SIRET masks part of a real value: it counts in
	// the SIRET's coverage, not as over-masking.
	cases := []Case{{Spans: []Span{{"FR_SIRET", 0, 17}}}}
	detected := [][]pii.Result{{{EntityType: "FR_SIREN", Start: 0, End: 11}}}
	r := Score(cases, detected)
	if len(r.FalsePositives) != 0 {
		t.Errorf("FalsePositives = %v", r.FalsePositives)
	}
	if got := *r.ByType["FR_SIRET"]; got.Partial != 1 {
		t.Errorf("FR_SIRET = %+v", got)
	}
}

func TestMarkdown_Table(t *testing.T) {
	r := Score(
		[]Case{{Spans: []Span{{"FR_NIR", 0, 10}, {"FR_NIR", 20, 30}}}},
		[][]pii.Result{{{EntityType: "FR_NIR", Start: 0, End: 10}}},
	)
	md := r.Markdown()
	for _, want := range []string{"| `FR_NIR` | 2 | 50.0 % | 0.0 % | 50.0 % |", "False positives"} {
		if !strings.Contains(md, want) {
			t.Errorf("Markdown lacks %q:\n%s", want, md)
		}
	}
}
