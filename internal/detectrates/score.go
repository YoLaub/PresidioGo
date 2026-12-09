package detectrates

import (
	"fmt"
	"slices"
	"strings"

	"github.com/YoLaub/PresidioGo/pii"
)

// Tally counts the values of one entity type. Covered: every rune masked by
// some detection. Partial: some runes masked, the rest leaks. Typed: one
// detection of the right type covers the whole value.
type Tally struct {
	N, Covered, Partial, Typed int
}

// Report gathers the tallies of a corpus.
type Report struct {
	Cases          int
	ByType         map[string]*Tally
	FalsePositives map[string]int // detections overlapping no expected value
}

// equivalent lists the detected types that count as the expected one.
var equivalent = map[string][]string{
	"FR_PHONE_NUMBER": {"FR_PHONE_NUMBER", "PHONE_NUMBER"},
}

func accepts(expected, detected string) bool {
	if alts, ok := equivalent[expected]; ok {
		return slices.Contains(alts, detected)
	}
	return expected == detected
}

// Score compares the detections of each case with its expected spans.
func Score(cases []Case, detected [][]pii.Result) Report {
	r := Report{Cases: len(cases), ByType: map[string]*Tally{}, FalsePositives: map[string]int{}}
	for i, c := range cases {
		found := detected[i]
		for _, s := range c.Spans {
			t := r.ByType[s.Type]
			if t == nil {
				t = &Tally{}
				r.ByType[s.Type] = t
			}
			t.N++
			switch masked := maskedRunes(s, found); {
			case masked == s.End-s.Start:
				t.Covered++
			case masked > 0:
				t.Partial++
			}
			if slices.ContainsFunc(found, func(d pii.Result) bool {
				return accepts(s.Type, d.EntityType) && d.Start <= s.Start && d.End >= s.End
			}) {
				t.Typed++
			}
		}
		for _, d := range found {
			if !slices.ContainsFunc(c.Spans, func(s Span) bool { return d.Start < s.End && s.Start < d.End }) {
				r.FalsePositives[d.EntityType]++
			}
		}
	}
	return r
}

// maskedRunes counts the runes of s inside at least one detection.
func maskedRunes(s Span, found []pii.Result) int {
	n := 0
	for p := s.Start; p < s.End; p++ {
		if slices.ContainsFunc(found, func(d pii.Result) bool { return d.Start <= p && p < d.End }) {
			n++
		}
	}
	return n
}

func pct(n, total int) string {
	if total == 0 {
		return "–"
	}
	return fmt.Sprintf("%.1f %%", 100*float64(n)/float64(total))
}

// Markdown renders the report as two tables.
func (r Report) Markdown() string {
	var b strings.Builder
	b.WriteString("| Entity | Values | Fully masked | Partly masked (leak) | Missed | Right type |\n")
	b.WriteString("|---|---:|---:|---:|---:|---:|\n")
	order := slices.Clone(Types)
	for typ := range r.ByType {
		if !slices.Contains(order, typ) {
			order = append(order, typ)
		}
	}
	for _, typ := range order {
		t := r.ByType[typ]
		if t == nil {
			continue
		}
		missed := t.N - t.Covered - t.Partial
		fmt.Fprintf(&b, "| `%s` | %d | %s | %s | %s | %s |\n",
			typ, t.N, pct(t.Covered, t.N), pct(t.Partial, t.N), pct(missed, t.N), pct(t.Typed, t.N))
	}

	fmt.Fprintf(&b, "\nFalse positives (detections on text that holds no personal data), over %d texts:\n\n", r.Cases)
	if len(r.FalsePositives) == 0 {
		b.WriteString("none.\n")
		return b.String()
	}
	b.WriteString("| Detected as | Count |\n|---|---:|\n")
	fps := make([]string, 0, len(r.FalsePositives))
	for typ := range r.FalsePositives {
		fps = append(fps, typ)
	}
	slices.Sort(fps)
	for _, typ := range fps {
		fmt.Fprintf(&b, "| `%s` | %d |\n", typ, r.FalsePositives[typ])
	}
	return b.String()
}
