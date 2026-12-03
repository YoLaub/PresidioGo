package generic

import (
	"regexp"
	"strings"

	"github.com/YoLaub/PresidioGo/pii"
	"github.com/YoLaub/PresidioGo/recognizer"
)

// uuidPattern is Presidio's uuid_recognizer.py pattern, unchanged.
var uuidPattern = pii.Pattern{
	Name:  "UUID (hyphenated)",
	Regex: regexp.MustCompile(`(?i)\b[0-9A-Fa-f]{8}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{12}\b`),
	Score: 0.5,
}

// uuidValidate ports Presidio's invalidate_result: the nil UUID, a version
// nibble outside 1-8 (RFC 4122/9562) or a non-RFC variant reject the match;
// otherwise the pattern score is kept.
func uuidValidate(match string) recognizer.Verdict {
	lower := strings.ToLower(match)
	groups := strings.Split(lower, "-")
	if lower == "00000000-0000-0000-0000-000000000000" || len(groups) != 5 ||
		!strings.ContainsRune("12345678", rune(groups[2][0])) ||
		!strings.ContainsRune("89ab", rune(groups[3][0])) {
		return recognizer.Invalid
	}
	return recognizer.Neutral
}

// NewUUID detects RFC 4122/9562 UUIDs (UUID).
func NewUUID(language string) *recognizer.PatternRecognizer {
	return mustPattern("UuidRecognizer", "UUID", language, []pii.Pattern{uuidPattern},
		recognizer.WithValidate(uuidValidate),
		recognizer.WithContextWords("uuid", "guid", "unique identifier"))
}
