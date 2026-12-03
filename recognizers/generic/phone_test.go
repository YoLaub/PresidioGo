package generic_test

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/YoLaub/PresidioGo/pii"
	"github.com/YoLaub/PresidioGo/recognizers/generic"
)

func spans(t *testing.T, results []pii.Result) [][2]int {
	t.Helper()
	out := make([][2]int, 0, len(results))
	for _, r := range results {
		if r.EntityType != "PHONE_NUMBER" {
			t.Errorf("unexpected entity %q", r.EntityType)
		}
		if r.Score != 0.4 {
			t.Errorf("score = %v, want 0.4", r.Score)
		}
		out = append(out, [2]int{r.Start, r.End})
	}
	return out
}

// Cases from Presidio's test_phone_recognizer.py (test_when_all_phones_then_succeed),
// which uses the default regions plus JP and CN.
func TestPhone_PresidioCases(t *testing.T) {
	regions := append(generic.DefaultPhoneRegions(), "JP", "CN")
	rec := generic.NewPhone("en", generic.WithPhoneRegions(regions...))
	for _, tc := range []struct {
		text string
		want [][2]int
	}{
		{"My US number is (415) 555-0132, and my international one is +1 415 555 0132", [][2]int{{16, 30}, {60, 75}}},
		{"My Israeli number is 09-7625400", [][2]int{{21, 31}}},
		{"_: (415)555-0132", [][2]int{{3, 16}}},
		{"United States: (415)555-0132", [][2]int{{15, 28}}},
		{"US: 415-555-0132", [][2]int{{4, 16}}},
		{"_: +55 11 98456 5666", [][2]int{{3, 20}}},
		{"Brazil: +55 11 98456 5666", [][2]int{{8, 25}}},
		{"BR: +55 11 98456 5666", [][2]int{{4, 21}}},
		{"My Japanese number is 090-1234-5678", [][2]int{{22, 35}}},
		{"My CN number is 13812345678", [][2]int{{16, 27}}},
		{"My UK number is 020 7946 0958", [][2]int{{16, 29}}},
	} {
		results, err := rec.Analyze(context.Background(), tc.text, nil)
		if err != nil {
			t.Fatal(err)
		}
		if got := spans(t, results); !slices.Equal(got, tc.want) {
			t.Errorf("%q: got %v, want %v", tc.text, got, tc.want)
		}
	}
}

// Cases from test_when_phone_with_leniency_then_succeed (leniencies 0 and 1;
// 2 and 3 are not supported).
func TestPhone_Leniency(t *testing.T) {
	for _, tc := range []struct {
		text     string
		leniency generic.PhoneLeniency
		want     [][2]int
	}{
		{"My US number is (415) 555-0132, and my international one is415-555-0132", generic.PhoneValid, [][2]int{{16, 30}}},
		{"My US number is (415) 555-0132, and my international one is415-555-0132", generic.PhonePossible, [][2]int{{16, 30}, {59, 71}}},
		{"My US number is (415) 555-0132, and my international one is 91-415-555-0132", generic.PhoneValid, [][2]int{{16, 30}, {60, 75}}},
	} {
		rec := generic.NewPhone("en", generic.WithPhoneLeniency(tc.leniency))
		results, err := rec.Analyze(context.Background(), tc.text, nil)
		if err != nil {
			t.Fatal(err)
		}
		if got := spans(t, results); !slices.Equal(got, tc.want) {
			t.Errorf("leniency %d, %q: got %v, want %v", tc.leniency, tc.text, got, tc.want)
		}
	}
}

// Cases from test_when_phone_with_textual_explanation_then_succeed: the
// explanation names the region of the number, not the region it was found with.
func TestPhone_ExplanationNamesRegion(t *testing.T) {
	rec := generic.NewPhone("en")
	for _, tc := range []struct {
		intl   string
		region string
	}{
		{"+44 (20) 7123 4567", "GB"},
		{"+91 4155550132", "IN"},
		{"+55 11 98456 5666", "BR"},
		{"+49 30 1234567", "DE"},
		{"+39 06 678 4343", "IT"},
		{"+30 21 0 1234567", "GR"},
		{"+33 1 42 68 53 00", "FR"},
	} {
		text := "My US number is (415) 555-0132, and my international one is " + tc.intl
		results, err := rec.Analyze(context.Background(), text, nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(results) != 2 {
			t.Fatalf("%q: want 2 results, got %+v", text, results)
		}
		for i, region := range []string{"US", tc.region} {
			want := "Recognized as " + region + " region phone number, using PhoneRecognizer"
			if e := results[i].Explanation; e == nil || e.Pattern != want || e.Recognizer != "PhoneRecognizer" {
				t.Errorf("%q result %d: explanation %+v, want %q", text, i, e, want)
			}
		}
	}
}

func TestPhone_RuneOffsets(t *testing.T) {
	text := "Prénom : Zoé 🙂, tél. +33 1 42 68 53 00."
	results, err := generic.NewPhone("fr").Analyze(context.Background(), text, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := spans(t, results); !slices.Equal(got, [][2]int{{21, 38}}) {
		t.Fatalf("got %v", got)
	}
	if s := string([]rune(text)[21:38]); s != "+33 1 42 68 53 00" {
		t.Errorf("extracted %q", s)
	}
}

func TestPhone_Metadata(t *testing.T) {
	rec := generic.NewPhone("fr")
	if rec.Name() != "PhoneRecognizer" || rec.Language() != "fr" {
		t.Errorf("name/language = %q/%q", rec.Name(), rec.Language())
	}
	if !slices.Equal(rec.SupportedEntities(), []string{"PHONE_NUMBER"}) {
		t.Errorf("entities = %v", rec.SupportedEntities())
	}
	want := []string{"phone", "number", "telephone", "cell", "cellphone", "mobile", "call"}
	if !slices.Equal(rec.ContextWords(), want) {
		t.Errorf("context words = %v", rec.ContextWords())
	}
	regions := generic.DefaultPhoneRegions()
	if got := strings.Join(regions, ","); got != "US,GB,DE,FR,IL,IN,CA,BR" {
		t.Errorf("default regions = %s", got)
	}
	regions[0] = "JP"
	if generic.DefaultPhoneRegions()[0] != "US" {
		t.Error("changing the returned slice must not change the default")
	}
}

func BenchmarkPhoneRegions(b *testing.B) {
	repeated := strings.Repeat("Renée 🙂 06 01 02 03 04, +1 415 555 0132. Réf. 12345. ", 100)
	var varied strings.Builder
	for i := range 100 {
		fmt.Fprintf(&varied, "Dossier %04d, lot %d. ", i, (i+1)*731)
		switch i % 4 {
		case 0:
			fmt.Fprintf(&varied, "Tél. +1 202 555 01%02d. ", i)
		case 1:
			varied.WriteString("🙂 Aucun contact communiqué. ")
		case 2:
			varied.WriteString("Postes 123/456, rappel au 020 7946 0958. ")
		case 3:
			fmt.Fprintf(&varied, "Visite le %02d/12/2026. ", i%28+1)
		}
	}
	rec := generic.NewPhone("en")
	for _, tc := range []struct{ name, text string }{
		{"court", "Tél. +1 202 555 0100."},
		{"repete", repeated},
		{"varie", varied.String()},
	} {
		b.Run(tc.name, func(b *testing.B) {
			for b.Loop() {
				results, err := rec.Analyze(context.Background(), tc.text, nil)
				if err != nil || len(results) == 0 {
					b.Fatalf("results = %d, err = %v", len(results), err)
				}
			}
		})
	}
}

func TestPhone_RegionOrderBreaksTies(t *testing.T) {
	const text = "Call 650-234-2345/332-445-1234 now"
	for _, regions := range [][]string{{"US", "CA"}, {"CA", "US"}, {"US"}} {
		rec := generic.NewPhone("en", generic.WithPhoneRegions(regions...))
		results, err := rec.Analyze(context.Background(), text, nil)
		if err != nil {
			t.Fatal(err)
		}
		if got := spans(t, results); !slices.Equal(got, [][2]int{{5, 17}, {18, 30}}) {
			t.Fatalf("regions %v: got spans %v", regions, got)
		}
		for _, r := range results {
			want := "Recognized as " + regions[0] + " region phone number, using PhoneRecognizer"
			if r.Explanation.Pattern != want {
				t.Errorf("regions %v: got %q, want %q", regions, r.Explanation.Pattern, want)
			}
		}
	}
}
