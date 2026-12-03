package generic

import (
	"regexp"

	"github.com/YoLaub/PresidioGo/pii"
	"github.com/YoLaub/PresidioGo/recognizer"
)

// Presidio's pattern uses a backreference \1 to forbid mixed separators
// (not supported by RE2): it is split into two patterns, one per
// separator, which keep the same meaning.
var macPatterns = []pii.Pattern{
	{
		Name:  "MAC_COLON",
		Regex: regexp.MustCompile(`\b[0-9A-Fa-f]{2}(?::[0-9A-Fa-f]{2}){5}\b`),
		Score: 0.6,
	},
	{
		Name:  "MAC_HYPHEN",
		Regex: regexp.MustCompile(`\b[0-9A-Fa-f]{2}(?:-[0-9A-Fa-f]{2}){5}\b`),
		Score: 0.6,
	},
	{
		Name:  "MAC_CISCO_DOT",
		Regex: regexp.MustCompile(`\b[0-9A-Fa-f]{4}\.[0-9A-Fa-f]{4}\.[0-9A-Fa-f]{4}\b`),
		Score: 0.6,
	},
}

// NewMAC detects MAC addresses (MAC_ADDRESS).
func NewMAC(language string) *recognizer.PatternRecognizer {
	return mustPattern("MacRecognizer", "MAC_ADDRESS", language, macPatterns,
		recognizer.WithContextWords("mac", "mac address", "hardware address", "physical address", "ethernet"))
}
