// Package generic provides the country-independent PII recognizers, ported
// from Presidio's predefined_recognizers/generic: credit card, email, IBAN,
// IP, URL, MAC, crypto, phone, date, UUID.
//
// Python regexes that use lookahead, lookbehind or backreferences (which
// RE2 does not support) are rewritten: the constraint moves into the Go
// validation function (see each file).
package generic

import (
	"github.com/YoLaub/PresidioGo/pii"
	"github.com/YoLaub/PresidioGo/recognizer"
)

// All returns the generic recognizers for the given language.
func All(language string) []recognizer.Recognizer {
	return []recognizer.Recognizer{
		NewCreditCard(language),
		NewEmail(language),
		NewIBAN(language),
		NewIP(language),
		NewURL(language),
		NewMAC(language),
		NewCrypto(language),
		NewPhone(language),
		NewDate(language),
		NewUUID(language),
	}
}

// mustPattern builds a PatternRecognizer whose patterns are known at
// compile time: an error is a programming bug.
func mustPattern(name, entity, language string, patterns []pii.Pattern, opts ...recognizer.Option) *recognizer.PatternRecognizer {
	r, err := recognizer.NewPattern(name, entity, language, patterns, opts...)
	if err != nil {
		panic(err)
	}
	return r
}
