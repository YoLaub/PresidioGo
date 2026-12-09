package fr_test

import (
	"context"
	"testing"

	"github.com/YoLaub/PresidioGo/recognizers/fr"
)

// International numbers are often written with the trunk prefix in
// brackets: +33 (0)6 ... The whole number is found, prefix included.
func TestPhone_TrunkPrefixInBrackets(t *testing.T) {
	rec := fr.NewPhone("fr")
	for _, value := range []string{
		"+33 (0)1 99 00 12 34",
		"+33(0)199001234",
		"0033 (0) 1 99 00 12 34",
	} {
		text := "tél. " + value + " merci"
		results, err := rec.Analyze(context.Background(), text, nil)
		if err != nil {
			t.Fatal(err)
		}
		end := 5 + len([]rune(value))
		if len(results) != 1 || results[0].Start != 5 || results[0].End != end {
			t.Errorf("%q: got %+v, want one result [5:%d]", value, results, end)
		}
	}
}
