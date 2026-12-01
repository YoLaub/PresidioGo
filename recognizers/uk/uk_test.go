package uk_test

import (
	"testing"

	"github.com/YoLaub/PresidioGo/internal/oracletest"
	"github.com/YoLaub/PresidioGo/recognizers/uk"
)

func TestOracle(t *testing.T) {
	recs := uk.All("en")
	if len(recs) != 1 {
		t.Fatalf("uk.All must provide 1 recognizer, got %d", len(recs))
	}
	oracletest.Run(t, recs)
}

// Cases from Presidio's test_uk_nhs_recognizer.py.
func TestNhsChecksum(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want bool
	}{
		{"401-023-2137", true},
		{"221 395 1837", true},
		{"0032698674", true},
		{"401-023-2138", false},
	} {
		if got := uk.NhsChecksum(tc.in); got != tc.want {
			t.Errorf("NhsChecksum(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}
