package generic_test

import (
	"context"
	"slices"
	"testing"

	"github.com/YoLaub/PresidioGo/analyzer"
	"github.com/YoLaub/PresidioGo/recognizers/generic"
	"github.com/YoLaub/PresidioGo/registry"
)

// Cases from Presidio's test_date_recognizer.py. Presidio deduplicates
// contained matches inside PatternRecognizer; here the analyzer does it, so
// the cases run through an engine holding only the date recognizer, without
// context enhancement (Presidio tests the recognizer alone).
func TestDate_PresidioCases(t *testing.T) {
	reg := registry.New()
	reg.Add(generic.NewDate("en"))
	eng, err := analyzer.New(analyzer.WithRegistry(reg), analyzer.WithEnhancer(nil))
	if err != nil {
		t.Fatal(err)
	}

	type want struct {
		start, end int
		lo, hi     float64
	}
	date := func(s, e int) want { return want{s, e, 0.6, 0.81} }
	for _, tc := range []struct {
		text string
		want []want
	}{
		// Date tests
		{"Today is 5-20-2021", []want{date(9, 18)}},
		{"Today is 5/20/2021", []want{date(9, 18)}},
		{"Today is 2021-05-21", []want{date(9, 19)}},
		{"Today is 21.5.2021", []want{date(9, 18)}},
		{"Today is 21.5.21", []want{date(9, 16)}},
		{"Today is 5-MAY-2021", []want{date(9, 19)}},
		{"Today is 5-May-2021", []want{date(9, 19)}},
		{"Today is 05/21/21", []want{date(9, 17)}},
		{"Today is 5/21/21", []want{date(9, 16)}},
		{"Today is 21/05/21", []want{date(9, 17)}},
		{"Today is 21/5/21", []want{date(9, 16)}},
		{"Today is May-21", []want{date(9, 15)}},
		{"Today is 21-May", []want{date(9, 15)}},
		{"Today is 05-May", []want{date(9, 15)}},
		{"Today is May-2021", []want{date(9, 17)}},
		{"Today is 05/21", []want{{9, 14, 0.05, 0.15}}},
		{"Today is 5/21", []want{{9, 13, 0.05, 0.15}}},
		{"Today is 5/2021", []want{{9, 15, 0.15, 0.25}}},
		{"Today is 05/2021", []want{{9, 16, 0.15, 0.25}}},
		// ISO 8601 tests
		{"Today is 2024-06-05T09:15:30.500-07:00 or not?", []want{date(9, 38)}},
		{"Today is,2024-03-15T14:30:00.123456Z or not?", []want{date(9, 36)}},
		{"Today is\r2024-12-31T23:59:59+00:00 or not?", []want{date(9, 34)}},
		{"Today is\n2024-03-15T14:30:00+02:00 or not?", []want{date(9, 34)}},
		{"Today is 2024-03-15T14:30:00-05:00 or not?", []want{date(9, 34)}},
		{"Today is 2024-03-15T14:30:00.123Z, or not?", []want{date(9, 33)}},
		{"Today is 2024-03-15T14:30:00Z\r or not?", []want{date(9, 29)}},
		{"Today is 2024-03-15T14:30Z\n or not?", []want{date(9, 26)}},
		{"2024-03-15T14:30Z", []want{{0, 17, 0.6, 1}}},
		// Invalid ISO 8601 month/day values
		{"2024-13-15T14:30:00Z", nil},
		{"2024-00-15T14:30:00Z", nil},
		{"2024-12-32T14:30Z", nil},
		{"2024-12-00T14:30Z", nil},
		{"Today is2024-06-05T09:15:30.500-07:00", nil},
		{"Today is2024-03-15T14:30:00+02:00", nil},
		{"Today is2024-03-15T14:30Z", nil},
		// Word boundary tests
		{"Today is5/21", nil},
		{"Today is5/21and it's sunny", nil},
		{"Today is,5/21,and it's sunny", []want{{9, 13, 0.05, 0.15}}},
		{"5-20-2021 is today.", []want{date(0, 9)}},
		{"5-20-2021", []want{date(0, 9)}},
		// Rune offsets with multi-byte characters.
		{"Né le 21/05/1990 à Zoé 🙂 — date 2024-03-15", []want{date(6, 16), date(32, 42)}},
	} {
		results, err := eng.Analyze(context.Background(), tc.text, analyzer.Language("en"))
		if err != nil {
			t.Fatal(err)
		}
		if len(results) != len(tc.want) {
			t.Errorf("%q: got %d results %+v, want %d", tc.text, len(results), results, len(tc.want))
			continue
		}
		for i, w := range tc.want {
			r := results[i]
			if r.EntityType != "DATE_TIME" || r.Start != w.start || r.End != w.end || r.Score < w.lo || r.Score > w.hi {
				t.Errorf("%q: got %s [%d:%d] %.2f, want DATE_TIME [%d:%d] in [%.2f, %.2f]",
					tc.text, r.EntityType, r.Start, r.End, r.Score, w.start, w.end, w.lo, w.hi)
			}
		}
	}
}

func TestDate_Metadata(t *testing.T) {
	rec := generic.NewDate("fr")
	if rec.Name() != "DateRecognizer" || rec.Language() != "fr" {
		t.Errorf("name/language = %q/%q", rec.Name(), rec.Language())
	}
	if !slices.Equal(rec.SupportedEntities(), []string{"DATE_TIME"}) {
		t.Errorf("entities = %v", rec.SupportedEntities())
	}
	if !slices.Equal(rec.ContextWords(), []string{"date", "birthday"}) {
		t.Errorf("context words = %v", rec.ContextWords())
	}
}
