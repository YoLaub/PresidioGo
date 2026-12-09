package fr_test

import (
	"context"
	"testing"

	"github.com/YoLaub/PresidioGo/recognizers/fr"
)

// Plates issued before 2009 (FNI: number, letters, department) are still on
// the road and are found alongside the current SIV format.
func TestLicensePlate_FNI(t *testing.T) {
	rec := fr.NewLicensePlate("fr")
	for _, tc := range []struct {
		value string
		found bool
	}{
		{"1234 AB 29", true},
		{"123 ABC 75", true},
		{"56-EK-13", true},
		{"9876 XY 2A", true},  // Corsica
		{"4521 BC 974", true}, // overseas department
		{"AB-123-CD", true},   // SIV, unchanged
		{"1234 AB 96", false}, // no department 96
		{"1234 IO 29", false}, // I and O were never issued
		{"1234 ab 29", false}, // plates are upper case
		{"12345 AB 29", false},
	} {
		text := "plaque " + tc.value + " merci"
		results, err := rec.Analyze(context.Background(), text, nil)
		if err != nil {
			t.Fatal(err)
		}
		end := 7 + len([]rune(tc.value))
		got := len(results) == 1 && results[0].Start == 7 && results[0].End == end
		if got != tc.found {
			t.Errorf("%q: got %+v, want found=%v", tc.value, results, tc.found)
		}
	}
}
