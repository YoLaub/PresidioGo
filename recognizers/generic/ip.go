package generic

import (
	"net/netip"
	"regexp"

	"github.com/YoLaub/PresidioGo/pii"
	"github.com/YoLaub/PresidioGo/recognizer"
)

// Presidio's IPv6 patterns rely on lookbehind/lookahead (not RE2). The Go
// approach: broad candidate regexes, then validation by net/netip, more
// reliable than an exhaustive regex. An address that parses gets a Neutral
// verdict, so the pattern score is kept, as in Presidio, which does not
// validate IPs.
var ipPatterns = []pii.Pattern{
	{
		Name:  "IPv4",
		Regex: regexp.MustCompile(`\b(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\.(?:25[0-5]|2[0-4][0-9]|[01]?[0-9][0-9]?)\b`),
		Score: 0.6,
	},
	{
		Name:  "IPv6 (candidate)",
		Regex: regexp.MustCompile(`(?:[0-9A-Fa-f]{1,4}:){2,7}[0-9A-Fa-f]{0,4}(?::[0-9A-Fa-f]{1,4})*`),
		Score: 0.6,
	},
}

// NewIP detects IPv4/IPv6 addresses (IP_ADDRESS), validated by netip.
func NewIP(language string) *recognizer.PatternRecognizer {
	return mustPattern("IpRecognizer", "IP_ADDRESS", language, ipPatterns,
		recognizer.WithContextWords("ip", "ipv4", "ipv6"),
		recognizer.WithValidate(func(match string) recognizer.Verdict {
			if _, err := netip.ParseAddr(match); err != nil {
				return recognizer.Invalid
			}
			return recognizer.Neutral // valid: the pattern score is kept
		}))
}
