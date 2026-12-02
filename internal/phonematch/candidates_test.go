package phonematch

import "testing"

func TestFindRegionContinuesBeyondSharedCandidates(t *testing.T) {
	const text = "🙂 650-234-2345/332-445-1234, then +44 20 7946 0958."
	// The first candidate contains two national numbers. The final number
	// is beyond the shared prefix, as on a document that fills the index.
	prefix := scanCandidates(text)[:1]
	ms := findRegion(text, "US", Valid, prefix)
	want := []string{"650-234-2345", "332-445-1234", "+44 20 7946 0958"}
	if len(ms) != len(want) {
		t.Fatalf("got %d matches, want %d", len(ms), len(want))
	}
	for i, m := range ms {
		if m.Raw != want[i] || string([]rune(text)[m.Start:m.End]) != want[i] {
			t.Errorf("match %d = %q [%d:%d], want %q", i, m.Raw, m.Start, m.End, want[i])
		}
	}
}
