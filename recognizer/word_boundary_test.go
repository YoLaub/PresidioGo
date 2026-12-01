package recognizer_test

import (
	"context"
	"regexp"
	"slices"
	"testing"

	"github.com/YoLaub/PresidioGo/pii"
	"github.com/YoLaub/PresidioGo/recognizer"
)

// Presidio matches with Python's "regex" module, whose \b uses the Unicode
// word definition (letters, marks, Nd/Nl digits, _ and joiners). RE2's \b is
// ASCII-only, so a value glued to "é" or "Ж" matched in Go but not in Presidio.
// Expected spans below were checked against the regex module (V0).
func TestPatternRecognizer_UnicodeWordBoundary(t *testing.T) {
	spansOf := func(t *testing.T, regex, text string) [][2]int {
		t.Helper()
		r, err := recognizer.NewPattern("Test", "TEST", "en",
			[]pii.Pattern{{Name: "p", Regex: regexp.MustCompile(regex), Score: 0.5}})
		if err != nil {
			t.Fatal(err)
		}
		results, err := r.Analyze(context.Background(), text, nil)
		if err != nil {
			t.Fatal(err)
		}
		out := make([][2]int, 0, len(results))
		for _, res := range results {
			out = append(out, [2]int{res.Start, res.End})
		}
		return out
	}
	for _, tc := range []struct {
		regex, text string
		want        [][2]int
	}{
		{`\b\d{4}\b`, "é1234", nil},
		{`\b\d{4}\b`, "1234é", nil},
		{`\b\d{4}\b`, "Ж1234", nil},
		{`\b\d{4}\b`, "卡1234", nil},
		{`\b\d{4}\b`, "e\u03011234", nil},        // combining acute is a word char
		{`\b\d{4}\b`, "\u200d1234", nil},         // zero-width joiner too
		{`\b\d{4}\b`, "½1234", [][2]int{{1, 5}}}, // No is not a word char
		{`\b\d{4}\b`, "€1234", [][2]int{{1, 5}}},
		{`\b\d{4}\b`, "🙂1234", [][2]int{{1, 5}}},
		{`\b\d{4}\b`, "é 1234", [][2]int{{2, 6}}},
		{`\b\d{4}\b`, "é1234 5678", [][2]int{{6, 10}}},
		// "12/34" is rejected (glued to é); Python keeps scanning one character
		// further and finds "34/56", which RE2's FindAll would have skipped.
		{`\b\d{2}/\d{2}\b`, "é12/34/56", [][2]int{{4, 9}}},
		{`(?i)\b[A-Z][0-9]{8}\b`, "éA12803456", nil},
		{`(\b[0-9]{9}\b)`, "n°912803456", [][2]int{{2, 11}}},
		{`\b9\d{2}-\d{4}\b|\b9\d{6}\b`, "é9123456", nil},
		// Trailing \b right after a non-ASCII word character: RE2's ASCII \b
		// sees no boundary there, Python's Unicode one does.
		{`\bcafé\b`, "un café. et cafés", [][2]int{{3, 7}}},
		{`\b\p{Nd}{4}\b`, "1٢٣٤ x 5٦٧٨é", [][2]int{{0, 4}}},
		{`(?i)\b[A-Z]{2}\p{Nd}{2}\b`, "éé ab1٢, xy34", [][2]int{{3, 7}, {9, 13}}},
		{`\b\p{Nd}{2,3}/\p{Nd}{2}\b`, "12/3٤5 99/88", [][2]int{{7, 12}}},
		// No \b in the pattern: nothing changes.
		{`\d{4}`, "é1234", [][2]int{{1, 5}}},
	} {
		if got := spansOf(t, tc.regex, tc.text); !slices.Equal(got, tc.want) {
			t.Errorf("%s on %q: got %v, want %v", tc.regex, tc.text, got, tc.want)
		}
	}
}

// WithNotPrecededBy stands in for a lookbehind such as Presidio's KFZ
// (?<![\w-]): a match right after one of the listed characters is rejected
// and the search resumes one character later. Spans checked with the regex
// module against the Python lookbehind form of each pattern.
func TestPatternRecognizer_NotPrecededBy(t *testing.T) {
	for _, tc := range []struct {
		regex, text string
		want        [][2]int
	}{
		{`\b[A-Z]{1,3}\s[A-Z]{1,2}\s\d{1,4}\b`, "-B AB 1234", nil},
		{`\b[A-Z]{1,3}\s[A-Z]{1,2}\s\d{1,4}\b`, "x-M AB 12", nil},
		{`\b[A-Z]{1,3}\s[A-Z]{1,2}\s\d{1,4}\b`, "B AB 1234", [][2]int{{0, 9}}},
		{`\b[A-Z]{1,3}\s[A-Z]{1,2}\s\d{1,4}\b`, "-AB CD 12", nil},
		{`\b[A-Z]{1,3}\s[A-Z]{1,2}\s\d{1,4}\b`, "a -B AB 1 C DE 2", [][2]int{{10, 16}}},
		{`\d{2}`, "-12 34", [][2]int{{4, 6}}}, // works without any \b too
	} {
		r, err := recognizer.NewPattern("Test", "TEST", "de",
			[]pii.Pattern{{Name: "p", Regex: regexp.MustCompile(tc.regex), Score: 0.5}},
			recognizer.WithNotPrecededBy("-"))
		if err != nil {
			t.Fatal(err)
		}
		results, err := r.Analyze(context.Background(), tc.text, nil)
		if err != nil {
			t.Fatal(err)
		}
		got := make([][2]int, 0, len(results))
		for _, res := range results {
			got = append(got, [2]int{res.Start, res.End})
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("%s on %q: got %v, want %v", tc.regex, tc.text, got, tc.want)
		}
	}
}
