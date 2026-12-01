package generic

import (
	"regexp"
	"strings"

	"github.com/YoLaub/PresidioGo/pii"
	"github.com/YoLaub/PresidioGo/recognizer"
)

// Le fork Python porte un pattern par pays (iban_patterns.py) ; v1 Go :
// pattern générique + validation mod 97, qui porte l'essentiel de la
// fiabilité. Les longueurs par pays pourront s'ajouter ensuite.
var ibanPattern = pii.Pattern{
	Name:  "IBAN (generic)",
	Regex: regexp.MustCompile(`(?i)\b[A-Z]{2}\d{2}[A-Z0-9]{11,30}\b`),
	Score: 0.5,
}

// NewIban détecte les IBAN (IBAN_CODE), validés par ISO 7064 mod 97-10.
// Like Presidio (whose engine applies IGNORECASE), lowercase IBANs match;
// a valid one is promoted to the maximum score only when written in
// uppercase, since Presidio's per-country format check is case-sensitive.
func NewIban(language string) *recognizer.PatternRecognizer {
	return mustPattern("IbanRecognizer", "IBAN_CODE", language,
		[]pii.Pattern{ibanPattern},
		recognizer.WithContextWords("iban", "bank", "transaction"),
		recognizer.WithValidate(func(match string) *bool {
			upper := strings.ToUpper(match)
			if !IbanMod97(upper) {
				invalid := false
				return &invalid
			}
			if match != upper {
				return nil
			}
			valid := true
			return &valid
		}))
}
