// Package fr provides French PII recognizers. Presidio has none; these were
// written for PresidioGo: NIR (social security, key 97), SIREN/SIRET (Luhn),
// SIV license plate, phone number.
package fr

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/YoLaub/PresidioGo/internal/checksum"
	"github.com/YoLaub/PresidioGo/pii"
	"github.com/YoLaub/PresidioGo/recognizer"
)

// All returns the French recognizers for the given language.
func All(language string) []recognizer.Recognizer {
	return []recognizer.Recognizer{
		NewNIR(language),
		NewSIREN(language),
		NewSIRET(language),
		NewLicensePlate(language),
		NewPhone(language),
	}
}

func must(name, entity, language string, patterns []pii.Pattern, opts ...recognizer.Option) *recognizer.PatternRecognizer {
	r, err := recognizer.NewPattern(name, entity, language, patterns, opts...)
	if err != nil {
		panic(err)
	}
	return r
}

// Word processors group digits with no-break spaces: every separator below
// also accepts them.
const (
	nbsp       = "\u00a0"
	narrowNbsp = "\u202f"
	// sp is an optional digit-group separator, dsp the same with dots and
	// dashes (phone numbers).
	sp  = `[ \x{00A0}\x{202F}]?`
	dsp = `[ .\x{00A0}\x{202F}-]?`
)

func stripSpaces(s string) string {
	return strings.NewReplacer(" ", "", ".", "", "-", "", nbsp, "", narrowNbsp, "").Replace(s)
}

// NewNIR detects the French social security number (FR_NIR), validated by
// its check key (97 - n mod 97, Corsica 2A→19 / 2B→18).
func NewNIR(language string) *recognizer.PatternRecognizer {
	return must("FrNirRecognizer", "FR_NIR", language, []pii.Pattern{{
		Name:  "NIR (weak)",
		Regex: regexp.MustCompile(`\b[12]` + sp + `\d{2}` + sp + `\d{2}` + sp + `(\d{2}|2[AB])` + sp + `\d{3}` + sp + `\d{3}` + sp + `\d{2}\b`),
		Score: 0.3,
	}},
		recognizer.WithContextWords("sécurité sociale", "sécu", "nir", "insee", "assuré"),
		recognizer.WithValidate(func(match string) recognizer.Verdict {
			ok := nirKey(stripSpaces(match))
			return recognizer.ValidIf(ok)
		}))
}

// nirKey checks the key of a 15-character NIR (no spaces):
// key = 97 - (first 13 characters mod 97), with 2A→19 and 2B→18.
func nirKey(nir string) bool {
	if len(nir) != 15 {
		return false
	}
	body := strings.ToUpper(nir[:13])
	body = strings.Replace(body, "2A", "19", 1)
	body = strings.Replace(body, "2B", "18", 1)
	n, err := strconv.ParseInt(body, 10, 64)
	if err != nil {
		return false
	}
	key, err := strconv.Atoi(nir[13:])
	if err != nil {
		return false
	}
	return key == int(97-n%97)
}

// NewSIREN detects SIREN numbers (FR_SIREN), validated by Luhn.
// Known limit: La Poste's SIREN (356000000) does not pass Luhn.
func NewSIREN(language string) *recognizer.PatternRecognizer {
	return must("FrSirenRecognizer", "FR_SIREN", language, []pii.Pattern{{
		Name:  "SIREN (weak)",
		Regex: regexp.MustCompile(`\b\d{3}` + sp + `\d{3}` + sp + `\d{3}\b`),
		Score: 0.3,
	}},
		recognizer.WithContextWords("siren", "entreprise", "société", "rcs"),
		recognizer.WithValidate(func(match string) recognizer.Verdict {
			ok := checksum.Luhn(stripSpaces(match))
			return recognizer.ValidIf(ok)
		}))
}

// NewSIRET detects SIRET numbers (FR_SIRET), validated by Luhn on 14 digits.
func NewSIRET(language string) *recognizer.PatternRecognizer {
	return must("FrSiretRecognizer", "FR_SIRET", language, []pii.Pattern{{
		Name:  "SIRET (weak)",
		Regex: regexp.MustCompile(`\b\d{3}` + sp + `\d{3}` + sp + `\d{3}` + sp + `\d{5}\b`),
		Score: 0.3,
	}},
		recognizer.WithContextWords("siret", "établissement", "facture"),
		recognizer.WithValidate(func(match string) recognizer.Verdict {
			ok := checksum.Luhn(stripSpaces(match))
			return recognizer.ValidIf(ok)
		}))
}

// NewLicensePlate detects French license plates (FR_LICENSE_PLATE): SIV,
// format AA-123-AA with letters I, O and U excluded, and FNI, issued before
// 2009 and still on the road: 1 to 4 digits, 2 or 3 letters (no I or O) and
// a department (01-95, 2A, 2B, 971-976), as in 1234 AB 29.
func NewLicensePlate(language string) *recognizer.PatternRecognizer {
	return must("FrLicensePlateRecognizer", "FR_LICENSE_PLATE", language, []pii.Pattern{{
		Name:  "Plaque SIV",
		Regex: regexp.MustCompile(`\b[A-HJ-NP-TV-Z]{2}-\d{3}-[A-HJ-NP-TV-Z]{2}\b`),
		Score: 0.4,
	}, {
		Name:  "Plaque FNI",
		Regex: regexp.MustCompile(`\b\d{1,4}[ -]?[A-HJ-NP-Z]{2,3}[ -]?(?:0[1-9]|[1-8]\d|9[0-5]|2[AB]|97[1-6])\b`),
		Score: 0.4,
	}},
		recognizer.WithContextWords("immatriculation", "plaque", "véhicule", "voiture"))
}

// NewPhone detects French phone numbers (FR_PHONE_NUMBER), national
// (06 01 02 03 04) and international (+33 6 ..., +33 (0)6 ...) formats.
func NewPhone(language string) *recognizer.PatternRecognizer {
	return must("FrPhoneRecognizer", "FR_PHONE_NUMBER", language, []pii.Pattern{
		{
			Name:  "Téléphone national",
			Regex: regexp.MustCompile(`\b0[1-9](?:` + dsp + `\d{2}){4}\b`),
			Score: 0.4,
		},
		{
			Name: "Téléphone international",
			// The trunk prefix is often kept in brackets: +33 (0)6 ...
			Regex: regexp.MustCompile(`(?:\+33|0033)` + dsp + `(?:\(0\)` + dsp + `)?[1-9](?:` + dsp + `\d{2}){4}\b`),
			Score: 0.5,
		},
	},
		recognizer.WithContextWords("téléphone", "tél", "portable", "mobile", "appelle", "joindre"))
}
