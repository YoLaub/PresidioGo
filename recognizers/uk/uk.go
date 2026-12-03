// Package uk provides the United Kingdom PII recognizers ported from
// Presidio's predefined_recognizers/country_specific/uk.
package uk

import (
	"regexp"
	"strings"

	"github.com/YoLaub/PresidioGo/pii"
	"github.com/YoLaub/PresidioGo/recognizer"
)

// All returns the UK recognizers loaded by Presidio's default service.
func All(language string) []recognizer.Recognizer {
	return []recognizer.Recognizer{NewNHS(language)}
}

var nhsPattern = pii.Pattern{
	Name:  "NHS (medium)",
	Regex: regexp.MustCompile(`(?i)\b([0-9]{3})[- ]?([0-9]{3})[- ]?([0-9]{4})\b`),
	Score: 0.5,
}

// nhsChecksum reports whether an NHS number (digits, optionally separated by
// "-" or " ") passes the mod-11 check: digits weighted 10 down to 1 sum to a
// multiple of 11.
func nhsChecksum(number string) bool {
	digits := strings.NewReplacer("-", "", " ", "").Replace(number)
	sum := 0
	for i, c := range digits {
		if c < '0' || c > '9' || i >= 10 {
			return false
		}
		sum += int(c-'0') * (10 - i)
	}
	return sum%11 == 0
}

// NewNHS detects UK National Health Service numbers (UK_NHS). A valid
// checksum raises the score to the maximum; an invalid one rejects the match.
func NewNHS(language string) *recognizer.PatternRecognizer {
	r, err := recognizer.NewPattern("NhsRecognizer", "UK_NHS", language, []pii.Pattern{nhsPattern},
		recognizer.WithValidate(func(match string) recognizer.Verdict {
			ok := nhsChecksum(match)
			return recognizer.ValidIf(ok)
		}),
		recognizer.WithContextWords("national health service", "nhs", "health services authority", "health authority"))
	if err != nil {
		panic(err)
	}
	return r
}
