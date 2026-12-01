package generic_test

import (
	"context"
	"testing"

	"github.com/YoLaub/PresidioGo/internal/oracletest"
	"github.com/YoLaub/PresidioGo/pii"
	"github.com/YoLaub/PresidioGo/recognizers/generic"
)

// TestOracle exécute les recognizers génériques sur le corpus oracle partagé.
func TestOracle(t *testing.T) {
	recognizers := generic.All("en")
	if len(recognizers) < 10 {
		t.Fatalf("generic.All doit fournir au moins 10 recognizers, obtenu %d", len(recognizers))
	}
	oracletest.Run(t, recognizers)
}

func TestLuhn(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want bool
	}{
		{"4012888888881881", true},
		{"5555555555554444", true},
		{"4012888888881882", false},
	} {
		if got := generic.Luhn(tc.in); got != tc.want {
			t.Errorf("Luhn(%q) = %v, attendu %v", tc.in, got, tc.want)
		}
	}
}

func TestIbanMod97(t *testing.T) {
	if !generic.IbanMod97("GB29NWBK60161331926819") {
		t.Error("GB29NWBK60161331926819 devrait être valide (mod 97)")
	}
	if generic.IbanMod97("GB29NWBK60161331926820") {
		t.Error("GB29NWBK60161331926820 devrait être invalide")
	}
}

func TestCreditCard_ExclusionTreizeChiffresCommencantPar1(t *testing.T) {
	// Le fork Python exclut « 1 suivi d'exactement 12 chiffres » par lookahead
	// négatif (non supporté par RE2) : porté en validation Go.
	rec := generic.NewCreditCard("en")
	results, err := rec.Analyze(context.Background(), "1000000000009", nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range results {
		t.Errorf("13 chiffres commençant par 1 ne doit pas matcher : %+v", r)
	}
}

func TestCrypto_Bech32Valide(t *testing.T) {
	rec := generic.NewCrypto("en")
	text := "bc1qar0srrr7xfkvy5l643lydnw9re59gtzzwf5mdq"
	results, err := rec.Analyze(context.Background(), text, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 1 || results[0].Score != pii.MaxScore {
		t.Errorf("adresse bech32 valide attendue au score max, obtenu %+v", results)
	}
}

// Presidio's IBAN validation promotes a valid IBAN to the maximum score only
// when its country format matches, which is case-sensitive: a valid IBAN
// written in lowercase keeps the pattern score.
func TestIban_LowercaseKeepsPatternScore(t *testing.T) {
	rec := generic.NewIban("en")
	for _, tc := range []struct {
		text  string
		score float64
	}{
		{"GB29NWBK60161331926819", pii.MaxScore},
		{"gb29nwbk60161331926819", 0.5},
	} {
		results, err := rec.Analyze(context.Background(), tc.text, nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(results) != 1 || results[0].Score != tc.score {
			t.Errorf("%q: got %+v, want one result at score %v", tc.text, results, tc.score)
		}
	}
	if results, _ := rec.Analyze(context.Background(), "gb29nwbk60161331926820", nil); len(results) != 0 {
		t.Errorf("invalid lowercase IBAN must be rejected, got %+v", results)
	}
}

// Presidio's email pattern uses \w, which is Unicode in Python's regex
// module: accented local parts and domains match. Spans are those returned by
// presidio-analyzer 2.2.366 (internal/testdata/unicode_corpus.jsonl).
func TestEmail_UnicodeWordCharacters(t *testing.T) {
	rec := generic.NewEmail("en")
	for _, tc := range []struct {
		text       string
		start, end int
	}{
		{"contact : josé@example.org", 10, 26},
		{"contact : jose@société.fr", 10, 25},
		{"écrireàjose@example.org", 0, 23},
		{"✉️josee@example.org", 1, 19}, // U+FE0F is a mark, hence a word character
	} {
		results, err := rec.Analyze(context.Background(), tc.text, nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(results) != 1 || results[0].Start != tc.start || results[0].End != tc.end {
			t.Errorf("%q: got %+v, want [%d:%d]", tc.text, results, tc.start, tc.end)
		}
	}
}
