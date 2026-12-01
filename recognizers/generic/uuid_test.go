package generic_test

import (
	"context"
	"slices"
	"testing"

	"github.com/YoLaub/PresidioGo/analyzer"
	"github.com/YoLaub/PresidioGo/recognizers/generic"
	"github.com/YoLaub/PresidioGo/registry"
)

// Cases from Presidio's test_uuid_recognizer.py, run through an engine holding
// only the UUID recognizer, without context enhancement.
func TestUUID_PresidioCases(t *testing.T) {
	reg := registry.New()
	reg.Add(generic.NewUUID("en"))
	eng, err := analyzer.New(analyzer.WithRegistry(reg), analyzer.WithEnhancer(nil))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		text string
		want [][2]int
	}{
		{"Request ID: 550e8400-e29b-41d4-a716-446655440000", [][2]int{{12, 48}}},
		{"User UUID: 6fa459ea-ee8a-3ca4-894e-db77e160355e", [][2]int{{11, 47}}},
		{"Trace: f47ac10b-58cc-1372-8567-0e02b2c3d479", [][2]int{{7, 43}}},
		{"DCE UUID: 550e8400-e29b-21d4-a716-446655440000", [][2]int{{10, 46}}},
		{"6ba7b810-9dad-31d1-80b4-00c04fd430c8", [][2]int{{0, 36}}},
		{"Object id 74738ff5-5367-5958-9aee-98fffdcd1876 created", [][2]int{{10, 46}}},
		{"Sortable ID: 1ec9414c-232a-6b00-b3c8-9e6bdeced846", [][2]int{{13, 49}}},
		{"New record: 018f4f8e-9a3b-7c3d-8e9f-1a2b3c4d5e6f", [][2]int{{12, 48}}},
		{"Custom UUID: 550e8400-e29b-81d4-a716-446655440000", [][2]int{{13, 49}}},
		{"GUID: 550E8400-E29B-41D4-A716-446655440000", [][2]int{{6, 42}}},
		{"unique identifier: 550e8400-e29b-41d4-a716-446655440000", [][2]int{{19, 55}}},
		{"The guid is 6fa459ea-ee8a-3ca4-894e-db77e160355e", [][2]int{{12, 48}}},
		{"IDs: 550e8400-e29b-41d4-a716-446655440000 and f47ac10b-58cc-1372-8567-0e02b2c3d479", [][2]int{{5, 41}, {46, 82}}},
		{"Not a UUID: 550e8400-e29b-41d4-a716", nil},
		{"Invalid: zzzzzzzz-zzzz-zzzz-zzzz-zzzzzzzzzzzz", nil},
		{"Nil UUID: 00000000-0000-0000-0000-000000000000", nil},
		{"Bad version: 550e8400-e29b-01d4-a716-446655440000", nil},
		{"Bad version: 550e8400-e29b-91d4-a716-446655440000", nil},
		{"Bad variant: 550e8400-e29b-41d4-1716-446655440000", nil},
		// Rune offsets with multi-byte characters.
		{"Clé 🙂 : 550e8400-e29b-41d4-a716-446655440000", [][2]int{{8, 44}}},
	} {
		results, err := eng.Analyze(context.Background(), tc.text, analyzer.Language("en"))
		if err != nil {
			t.Fatal(err)
		}
		got := make([][2]int, 0, len(results))
		for _, r := range results {
			if r.EntityType != "UUID" || r.Score != 0.5 {
				t.Errorf("%q: unexpected %s score %.2f", tc.text, r.EntityType, r.Score)
			}
			got = append(got, [2]int{r.Start, r.End})
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("%q: got %v, want %v", tc.text, got, tc.want)
		}
	}
}

func TestUUID_Metadata(t *testing.T) {
	rec := generic.NewUUID("en")
	if rec.Name() != "UuidRecognizer" || !slices.Equal(rec.SupportedEntities(), []string{"UUID"}) {
		t.Errorf("name/entities = %q/%v", rec.Name(), rec.SupportedEntities())
	}
	if !slices.Equal(rec.ContextWords(), []string{"uuid", "guid", "unique identifier"}) {
		t.Errorf("context words = %v", rec.ContextWords())
	}
}
