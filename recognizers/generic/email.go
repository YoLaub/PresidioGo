package generic

import (
	"regexp"

	"github.com/YoLaub/PresidioGo/pii"
	"github.com/YoLaub/PresidioGo/recognizer"
)

// emailWord is \w as Python's regex module defines it (Presidio's engine):
// letters, marks, Nd/Nl digits, connector punctuation and zero-width joiners.
// Go's \w is ASCII-only, which missed accented local parts and IDN domains.
const emailWord = `\p{L}\p{M}\p{Nd}\p{Nl}\p{Pc}\x{200C}\x{200D}`

// emailSpecial are the local-part symbols allowed by Presidio's pattern.
const emailSpecial = "!#$%&'*+\\-/=?^_`{|}~"

// emailPattern is Presidio's EmailRecognizer pattern with \w spelled out:
// \b((([S\w])|([S\w][S\.\w]{0,}[S\w]))[@]\w+(?:-+\w+)*(?:\.\w+(?:-+\w+)*)+)\b
var emailPattern = pii.Pattern{
	Name: "Email (Medium)",
	Regex: regexp.MustCompile(`\b(((` + "[" + emailSpecial + emailWord + "]" + `)|(` +
		"[" + emailSpecial + emailWord + "][" + emailSpecial + `\.` + emailWord + "]{0,}[" + emailSpecial + emailWord + "]" +
		`))[@][` + emailWord + `]+(?:-+[` + emailWord + `]+)*(?:\.[` + emailWord + `]+(?:-+[` + emailWord + `]+)*)+)\b`),
	Score: 0.5,
}

// NewEmail détecte les adresses email (EMAIL_ADDRESS).
func NewEmail(language string) *recognizer.PatternRecognizer {
	return mustPattern("EmailRecognizer", "EMAIL_ADDRESS", language,
		[]pii.Pattern{emailPattern},
		recognizer.WithContextWords("email"))
}
