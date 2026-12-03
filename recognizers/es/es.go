// Package es provides the Spanish PII recognizers ported from Presidio's
// predefined_recognizers/country_specific/spain (NIF, NIE, passport).
//
// Translation to RE2, checked against scripts/gen_es_truth.py:
//   - every pattern gets (?i): Presidio's engine passes IGNORECASE;
//   - Python's IGNORECASE folds the dotless "ı" onto [A-Z], Go's (?i) does
//     not: [A-Z] lists it explicitly ("ſ" and the Kelvin sign fold in both);
//   - [0-9] stays ASCII in both engines; \b is checked the Unicode way by
//     the recognizer package.
package es

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/YoLaub/PresidioGo/pii"
	"github.com/YoLaub/PresidioGo/recognizer"
)

// All returns the Spanish recognizers Presidio enables by default for the
// given language: NIF and NIE. The passport recognizer, disabled in
// Presidio's default configuration, is available through NewPassport.
func All(language string) []recognizer.Recognizer {
	return []recognizer.Recognizer{NewNIF(language), NewNIE(language)}
}

// re compiles a Presidio pattern with the engine's IGNORECASE.
func re(pattern string) *regexp.Regexp {
	return regexp.MustCompile(`(?i)` + strings.ReplaceAll(pattern, `[A-Z]`, `[A-Zı]`))
}

func must(name, entity, language string, patterns []pii.Pattern, opts ...recognizer.Option) *recognizer.PatternRecognizer {
	r, err := recognizer.NewPattern(name, entity, language, patterns, opts...)
	if err != nil {
		panic(err)
	}
	return r
}

// controlLetters maps a number modulo 23 to its control letter.
const controlLetters = "TRWAGMYFPDXBNJZSQVHLCKE"

// sanitize removes "-" and " " and uppercases, like Presidio's
// sanitize_value(..., [("-", ""), (" ", "")]).upper().
func sanitize(s string) []rune {
	s = strings.NewReplacer("-", "", " ", "").Replace(s)
	out := []rune(s)
	for i, r := range out {
		out[i] = unicode.ToUpper(r)
	}
	return out
}

// mod23 returns the number written by ASCII digits ds modulo 23.
func mod23(ds []rune) int {
	n := 0
	for _, d := range ds {
		n = (n*10 + int(d-'0')) % 23
	}
	return n
}

func isASCIIDigits(rs []rune) bool {
	for _, r := range rs {
		if r < '0' || r > '9' {
			return false
		}
	}
	return len(rs) > 0
}

// NewNIF detects the Número de Identificación Fiscal (ES_NIF): 7 or 8
// digits and a control letter (number mod 23).
func NewNIF(language string) *recognizer.PatternRecognizer {
	return must("EsNifRecognizer", "ES_NIF", language,
		[]pii.Pattern{{Name: "NIF", Regex: re(`\b[0-9]?[0-9]{7}[-]?[A-Z]\b`), Score: 0.5}},
		recognizer.WithValidate(func(m string) recognizer.Verdict {
			s := sanitize(m)
			var ds []rune
			for _, r := range s {
				if r >= '0' && r <= '9' {
					ds = append(ds, r)
				}
			}
			return recognizer.ValidIf(rune(controlLetters[mod23(ds)]) == s[len(s)-1])
		}),
		recognizer.WithContextWords("documento nacional de identidad", "DNI", "NIF", "identificación"))
}

// NewNIE detects the Número de Identidad de Extranjero (ES_NIE): X, Y or Z
// (standing for 0, 1, 2), 7 digits and a control letter (number mod 23).
func NewNIE(language string) *recognizer.PatternRecognizer {
	return must("EsNieRecognizer", "ES_NIE", language,
		[]pii.Pattern{{Name: "NIE", Regex: re(`\b[X-Z]?[0-9]?[0-9]{7}[-]?[A-Z]\b`), Score: 0.5}},
		recognizer.WithValidate(func(m string) recognizer.Verdict {
			s := sanitize(m)
			if len(s) < 8 || len(s) > 9 || !isASCIIDigits(s[1:len(s)-1]) {
				return recognizer.Invalid
			}
			prefix := strings.IndexRune("XYZ", s[0])
			if prefix < 0 {
				return recognizer.Invalid
			}
			number := append([]rune{rune('0' + prefix)}, s[1:len(s)-1]...)
			return recognizer.ValidIf(rune(controlLetters[mod23(number)]) == s[len(s)-1])
		}),
		recognizer.WithContextWords("número de identificación de extranjero", "NIE"))
}

// NewPassport detects Spanish passport numbers (ES_PASSPORT): 3 letters and
// 6 digits, no checksum, very low score. Presidio ships it disabled.
func NewPassport(language string) *recognizer.PatternRecognizer {
	return must("EsPassportRecognizer", "ES_PASSPORT", language,
		[]pii.Pattern{{Name: "ES_PASSPORT", Regex: re(`\b[A-Z]{3}[0-9]{6}\b`), Score: 0.05}},
		recognizer.WithContextWords("pasaporte", "passport", "número de pasaporte", "passport number"))
}
