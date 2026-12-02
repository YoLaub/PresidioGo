package phonematch_test

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"

	"github.com/YoLaub/PresidioGo/internal/phonematch"
)

type truthCase struct {
	Text     string   `json:"text"`
	Region   string   `json:"region"`
	Leniency int      `json:"leniency"`
	Matches  [][2]int `json:"matches"`
}

// TestFind_AgreesWithPythonPhonenumbers replays the ground truth produced by
// scripts/gen_phone_truth.py: same text, region and leniency must yield the
// exact same match spans (in runes) as Python's PhoneNumberMatcher.
func TestFind_AgreesWithPythonPhonenumbers(t *testing.T) {
	f, err := os.Open("testdata/matcher_truth.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		var tc truthCase
		if err := json.Unmarshal(sc.Bytes(), &tc); err != nil {
			t.Fatal(err)
		}
		name := fmt.Sprintf("%s/L%d/%q", tc.Region, tc.Leniency, tc.Text)
		t.Run(name, func(t *testing.T) {
			leniency := phonematch.Leniency(tc.Leniency)
			ms := phonematch.FindRegions(tc.Text, []string{"US", tc.Region, "FR"}, leniency)[1]
			single := phonematch.Find(tc.Text, tc.Region, leniency)
			if !slices.EqualFunc(ms, single, func(a, b phonematch.Match) bool {
				return a.Start == b.Start && a.End == b.End && a.Raw == b.Raw
			}) {
				t.Fatal("shared and single-region searches differ")
			}
			got := make([][2]int, 0, len(ms))
			for _, m := range ms {
				got = append(got, [2]int{m.Start, m.End})
				if raw := string([]rune(tc.Text)[m.Start:m.End]); raw != m.Raw {
					t.Errorf("Raw %q does not match text[%d:%d] = %q", m.Raw, m.Start, m.End, raw)
				}
			}
			if !slices.Equal(got, tc.Matches) {
				t.Errorf("got %v, want %v", got, tc.Matches)
			}
		})
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
}

func TestFind_ReturnsParsedNumber(t *testing.T) {
	ms := phonematch.Find("tél. +33 1 42 68 53 00", "US", phonematch.Valid)
	if len(ms) != 1 {
		t.Fatalf("want 1 match, got %d", len(ms))
	}
	if ms[0].Number == nil || ms[0].Number.GetCountryCode() != 33 {
		t.Errorf("want parsed number with country code 33, got %v", ms[0].Number)
	}
}
