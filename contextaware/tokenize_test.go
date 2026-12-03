package contextaware

import (
	"slices"
	"testing"
)

func tokenTexts(text, lang string) []string {
	runes := []rune(text)
	toks := tokenize(runes, lang)
	out := make([]string, 0, len(toks))
	for _, t := range toks {
		out = append(out, string(runes[t.start:t.end]))
	}
	return out
}

// Expected tokens were printed by spaCy (en_core_web_lg, de_core_news_sm,
// fr_core_news_sm, es_core_news_sm, it_core_news_sm) in presidio-analyzer
// 2.2.366; punctuation-only tokens are left out because they never count as context words.
func TestTokenize_LikeSpacy(t *testing.T) {
	cases := []struct {
		lang, text string
		want       []string
	}{
		{"en", "abc/def 12-34 ab-12 12-ab IdNr.DE136 a.b@example.org tel:0612 IBAN:FR76",
			[]string{"abc", "def", "12", "34", "ab-12", "12", "ab", "IdNr", "DE136", "a.b@example.org", "tel:0612", "IBAN", "FR76"}},
		{"de", "abc/def 12-34 ab-12 12-ab IdNr.DE136 a.b@example.org tel:0612 IBAN:FR76",
			[]string{"abc", "def", "12", "34", "ab-12", "12-ab", "IdNr", "DE136", "a.b@example.org", "tel:0612", "IBAN", "FR76"}},
		{"fr", "abc/def 12-34 ab-12 12-ab IdNr.DE136 a.b@example.org tel:0612 IBAN:FR76",
			[]string{"abc", "def", "12", "34", "ab-12", "12-ab", "IdNr", "DE136", "a.b@example.org", "tel:0612", "IBAN", "FR76"}},
		{"es", "abc/def 12-34 ab-12 12-ab IdNr.DE136 a.b@example.org tel:0612 IBAN:FR76",
			[]string{"abc", "def", "12-34", "ab-12", "12-ab", "IdNr", "DE136", "a.b@example.org", "tel:0612", "IBAN", "FR76"}},
		{"es", "Mi credit-card, ok-ko 12/31/2020. ssn's d'Artagnan ¿Cuál? ¡Hola!",
			[]string{"Mi", "credit-card", "ok-ko", "12/31/2020", "ssn's", "d'Artagnan", "Cuál", "Hola"}},
		{"en", "My credit-card, e-mail: (x) «y» \"z\" ok-ko 12/31/2020.",
			[]string{"My", "credit", "card", "e", "mail", "x", "y", "z", "ok", "ko", "12/31/2020"}},
		{"de", "USt-IdNr. DE136912011 und Steuer-ID ok-ko 133/8150/8159",
			[]string{"USt-IdNr", "DE136912011", "und", "Steuer-ID", "ok-ko", "133", "8150", "8159"}},
		{"fr", "c'est l'identifiant ok-ko 12/31/2020",
			[]string{"c'", "est", "l'", "identifiant", "ok", "ko", "12/31/2020"}},
		{"en", "ssn's it's U.S. SSN 078-05-1120",
			[]string{"ssn", "'s", "it", "'s", "U.S.", "SSN", "078", "05", "1120"}},
		{"it", "abc/def 12-34 ab-12 12-ab IdNr.DE136 a.b@example.org tel:0612 IBAN:FR76",
			[]string{"abc", "def", "12", "34", "ab-12", "12-ab", "IdNr", "DE136", "a.b@example.org", "tel:0612", "IBAN", "FR76"}},
		{"it", "Mio credit-card, ok-Ko dell'Artagnan l'85 all'1 c’è 12/31/2020 Partita-IVA P.IVA ab12-cd",
			[]string{"Mio", "credit", "card", "ok-Ko", "dell'", "Artagnan", "l'", "85", "all'", "1", "c’", "è", "12/31/2020", "Partita-IVA", "P.IVA", "ab12-cd"}},
		{"de", "ssn's Rufnummer +49 30 1234567",
			[]string{"ssn's", "Rufnummer", "49", "30", "1234567"}},
	}
	for _, tc := range cases {
		if got := tokenTexts(tc.text, tc.lang); !slices.Equal(got, tc.want) {
			t.Errorf("%s %q\n got: %q\nwant: %q", tc.lang, tc.text, got, tc.want)
		}
	}
}

func TestIsKeyword(t *testing.T) {
	cases := []struct {
		lang, word string
		want       bool
	}{
		{"en", "security", true},
		{"en", "the", false},
		{"en", "five", false}, // spaCy lists number words as stop words
		{"en", "'s", false},
		{"en", "ssn:536", false}, // Presidio splits keywords on ':' then looks the whole lemma up
		{"en", "536", true},
		{"de", "und", false},
		{"de", "Steuernummern", true},
		{"de", "be", false}, // excluded by Presidio in every language
		{"fr", "l'", false},
		{"fr", "numéro", true},
		{"es", "del", false},
		{"es", "dni", true},
		{"it", "dell'", false},
		{"it", "passaporto", true},
		{"xx", "the", true}, // no list: nothing is a stop word
	}
	for _, tc := range cases {
		if got := isKeyword(tc.word, tc.lang); got != tc.want {
			t.Errorf("isKeyword(%q, %s) = %v, want %v", tc.word, tc.lang, got, tc.want)
		}
	}
}
