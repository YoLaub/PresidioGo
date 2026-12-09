package generic

import (
	"regexp"
	"strings"

	"github.com/YoLaub/PresidioGo/internal/checksum"
	"github.com/YoLaub/PresidioGo/pii"
	"github.com/YoLaub/PresidioGo/recognizer"
)

// Presidio's regex starts with the negative lookahead (?!1\d{12}(?!\d))
// (no 13 digits starting with 1), which RE2 does not support: the
// exclusion is done in the validation below. Groups may also be separated by
// no-break spaces (U+00A0, U+202F), which Presidio misses.
var creditCardPattern = pii.Pattern{
	Name:  "All Credit Cards (weak)",
	Regex: regexp.MustCompile(`\b((4\d{3})|(5[0-5]\d{2})|(6\d{3})|(1\d{3})|(3\d{3}))[- \x{00A0}\x{202F}]?(\d{3,4})[- \x{00A0}\x{202F}]?(\d{3,4})[- \x{00A0}\x{202F}]?(\d{3,5})\b`),
	Score: 0.3,
}

// NewCreditCard detects credit card numbers (CREDIT_CARD), validated by the
// Luhn checksum.
func NewCreditCard(language string) *recognizer.PatternRecognizer {
	return mustPattern("CreditCardRecognizer", "CREDIT_CARD", language,
		[]pii.Pattern{creditCardPattern},
		recognizer.WithContextWords("credit", "card", "visa", "mastercard", "cc ", "amex", "discover", "jcb", "diners", "maestro", "instapayment"),
		recognizer.WithValidate(func(match string) recognizer.Verdict {
			sanitized := strings.NewReplacer("-", "", " ", "", "\u00a0", "", "\u202f", "").Replace(match)
			ok := (len(sanitized) != 13 || sanitized[0] != '1') && checksum.Luhn(sanitized)
			return recognizer.ValidIf(ok)
		}))
}
