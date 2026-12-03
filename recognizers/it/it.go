// Package it provides the Italian PII recognizers ported from Presidio's
// predefined_recognizers/country_specific/italy (driver license, fiscal
// code, identity card, passport, VAT code).
//
// Translation to RE2, checked against scripts/gen_it_truth.py:
//   - every pattern gets (?i): Presidio's engine passes IGNORECASE;
//   - Python's \d and \s are Unicode: \d becomes \p{Nd} and \s the exact set
//     of the regex module (pySpace);
//   - Python's IGNORECASE folds the dotless "ı" onto "I", Go's (?i) does
//     not: the classes holding "I" list it explicitly ("ſ" and the Kelvin
//     sign fold in both engines);
//   - \b is checked the Unicode way by the recognizer package.
//
// Presidio's fiscal code validator raises KeyError on a character missing
// from its tables (the Kelvin sign, a non-ASCII digit), which aborts the
// whole analysis; here that match is dropped instead.
package it

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/YoLaub/PresidioGo/pii"
	"github.com/YoLaub/PresidioGo/recognizer"
)

// All returns the 5 Italian recognizers, all enabled by Presidio for "it".
func All(language string) []recognizer.Recognizer {
	return []recognizer.Recognizer{
		NewDriverLicense(language),
		NewFiscalCode(language),
		NewIdentityCard(language),
		NewPassport(language),
		NewVATCode(language),
	}
}

// pySpace is \s of Python's regex module (V0), probed code point by code point.
const pySpace = `\t-\r \x{85}\x{a0}\x{1680}\x{2000}-\x{200a}\x{2028}\x{2029}\x{202f}\x{205f}\x{3000}`

// re compiles a Presidio pattern with the engine's IGNORECASE, Python's
// Unicode \d and \s, and "ı" in every class that holds "I".
func re(pattern string) *regexp.Regexp {
	pattern = strings.NewReplacer(
		`\d`, `\p{Nd}`,
		`\s`, `[`+pySpace+`]`,
		`[A-Z`, `[A-Zı`,
		`[A-M`, `[A-Mı`,
		`[AEIOU`, `[AEIOUı`,
	).Replace(pattern)
	return regexp.MustCompile(`(?i)` + pattern)
}

func pat(name, regex string, score float64) pii.Pattern {
	return pii.Pattern{Name: name, Regex: re(regex), Score: score}
}

func must(name, entity, language string, patterns []pii.Pattern, opts ...recognizer.Option) *recognizer.PatternRecognizer {
	r, err := recognizer.NewPattern(name, entity, language, patterns, opts...)
	if err != nil {
		panic(err)
	}
	return r
}

// NewDriverLicense detects Italian driver licenses (IT_DRIVER_LICENSE).
func NewDriverLicense(language string) *recognizer.PatternRecognizer {
	return must("ItDriverLicenseRecognizer", "IT_DRIVER_LICENSE", language,
		[]pii.Pattern{pat("Driver License",
			`\b(([A-Z]{2}\d{7}[A-Z])|(U1[BCDEFGHLJKMNPRSTUWYXZ0-9]{7}[A-Z]))\b`, 0.2)},
		recognizer.WithContextWords("patente", "patente di guida", "licenza", "licenza di guida"))
}

// fiscalCodePattern is Presidio's codice fiscale regex: surname, name, birth
// date (omocodia letters allowed in place of digits), place, check letter.
const fiscalCodePattern = `((?:[A-Z][AEIOU][AEIOUX]|[AEIOU]X{2}` +
	`|[B-DF-HJ-NP-TV-Z]{2}[A-Z]){2}` +
	`(?:[\dLMNP-V]{2}(?:[A-EHLMPR-T](?:[04LQ][1-9MNP-V]|[15MR][\dLMNP-V]` +
	`|[26NS][0-8LMNP-U])|[DHPS][37PT][0L]|[ACELMRT][37PT][01LM]` +
	`|[AC-EHLMPR-T][26NS][9V])|(?:[02468LNQSU][048LQU]` +
	`|[13579MPRTV][26NS])B[26NS][9V])(?:[A-MZ][1-9MNP-V][\dLMNP-V]{2}` +
	`|[A-M][0L](?:[1-9MNP-V][\dLMNP-V]|[0L][1-9MNP-V]))[A-Z])`

// Values of a character at an odd (1st, 3rd...) or even position.
var (
	fiscalOdd = map[rune]int{
		'0': 1, '1': 0, '2': 5, '3': 7, '4': 9, '5': 13, '6': 15, '7': 17, '8': 19, '9': 21,
		'A': 1, 'B': 0, 'C': 5, 'D': 7, 'E': 9, 'F': 13, 'G': 15, 'H': 17, 'I': 19, 'J': 21,
		'K': 2, 'L': 4, 'M': 18, 'N': 20, 'O': 11, 'P': 3, 'Q': 6, 'R': 8, 'S': 12, 'T': 14,
		'U': 16, 'V': 10, 'W': 22, 'X': 25, 'Y': 24, 'Z': 23,
	}
	fiscalEven = func() map[rune]int {
		m := make(map[rune]int, 36)
		for i := range 10 {
			m['0'+rune(i)] = i
		}
		for i := range 26 {
			m['A'+rune(i)] = i
		}
		return m
	}()
)

// NewFiscalCode detects the codice fiscale (IT_FISCAL_CODE). A right check
// letter raises the score to 1.0, a wrong one keeps the pattern score:
// Presidio's validator answers None, not False.
func NewFiscalCode(language string) *recognizer.PatternRecognizer {
	return must("ItFiscalCodeRecognizer", "IT_FISCAL_CODE", language,
		[]pii.Pattern{pat("Fiscal Code", fiscalCodePattern, 0.3)},
		recognizer.WithValidate(func(m string) recognizer.Verdict {
			rs := []rune(m)
			for i, r := range rs {
				rs[i] = unicode.ToUpper(r)
			}
			sum := 0
			for i, r := range rs[:len(rs)-1] {
				table := fiscalOdd
				if i%2 == 1 {
					table = fiscalEven
				}
				v, ok := table[r]
				if !ok {
					return recognizer.Invalid // Presidio raises KeyError
				}
				sum += v
			}
			if rune('A'+sum%26) == rs[len(rs)-1] {
				return recognizer.Valid
			}
			return recognizer.Neutral
		}),
		recognizer.WithContextWords("codice fiscale", "cf"))
}

// NewIdentityCard detects Italian identity card numbers (IT_IDENTITY_CARD):
// paper card, CIE 2.0 and CIE 3.0, all very weak.
func NewIdentityCard(language string) *recognizer.PatternRecognizer {
	return must("ItIdentityCardRecognizer", "IT_IDENTITY_CARD", language,
		[]pii.Pattern{
			pat("Paper-based Identity Card (very weak)", `\b[A-Z]{2}\s?\d{7}\b`, 0.01),
			pat("Electronic Identity Card (CIE) 2.0 (very weak)", `\b\d{7}[A-Z]{2}\b`, 0.01),
			pat("Electronic Identity Card (CIE) 3.0 (very weak)", `\b[A-Z]{2}\d{5}[A-Z]{2}\b`, 0.01),
		},
		recognizer.WithContextWords("carta", "identità", "elettronica", "cie", "documento",
			"riconoscimento", "espatrio"))
}

// NewPassport detects Italian passport numbers (IT_PASSPORT), very weak.
func NewPassport(language string) *recognizer.PatternRecognizer {
	return must("ItPassportRecognizer", "IT_PASSPORT", language,
		[]pii.Pattern{pat("Passport (very weak)", `\b[A-Z]{2}\d{7}\b`, 0.01)},
		recognizer.WithContextWords("passaporto", "elettronico", "italiano", "viaggio",
			"viaggiare", "estero", "documento", "dogana"))
}

// NewVATCode detects the partita IVA (IT_VAT_CODE): 11 digits, optionally
// separated by single spaces or underscores, with a Luhn-like check digit.
func NewVATCode(language string) *recognizer.PatternRecognizer {
	return must("ItVatCodeRecognizer", "IT_VAT_CODE", language,
		[]pii.Pattern{{Name: "IT Vat code (piva)", Regex: regexp.MustCompile(`(?i)\b([0-9][ _]?){11}\b`), Score: 0.1}},
		recognizer.WithValidate(func(m string) recognizer.Verdict {
			s := strings.NewReplacer("-", "", " ", "", "_", "").Replace(m)
			if s == "00000000000" || len(s) != 11 {
				return recognizer.Invalid
			}
			x, y := 0, 0
			for i := range 5 {
				x += int(s[2*i] - '0')
				d := int(s[2*i+1]-'0') * 2
				if d > 9 {
					d -= 9
				}
				y += d
			}
			return recognizer.ValidIf((10-(x+y)%10)%10 == int(s[10]-'0'))
		}),
		recognizer.WithContextWords("piva", "partita iva", "pi"))
}
