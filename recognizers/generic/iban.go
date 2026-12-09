package generic

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"github.com/YoLaub/PresidioGo/nlp"
	"github.com/YoLaub/PresidioGo/pii"
)

const (
	ibanEntity  = "IBAN_CODE"
	ibanName    = "IbanRecognizer"
	ibanPattern = "IBAN Generic"
	ibanScore   = 0.5
)

var ibanSeparators = strings.NewReplacer("-", "", " ", "", "\u00a0", "", "\u202f", "")

// isIbanSeparator accepts Presidio's space and dash, plus the no-break spaces
// (U+00A0, U+202F) word processors put between groups, which Presidio misses.
func isIbanSeparator(r rune) bool { return r == ' ' || r == '-' || r == '\u00a0' || r == '\u202f' }

var ibanContext = []string{"iban", "bank", "transaction"}

// IBANRecognizer detects IBANs (IBAN_CODE) like Presidio's IbanRecognizer:
// groups of four may be separated by spaces, no-break spaces or dashes, the check digits must
// pass ISO 7064 mod 97-10 and the country format must match. When a match
// ends with extra characters ("DE89… 2 days"), shorter variants are tried.
type IBANRecognizer struct{ language string }

// NewIBAN returns an IBAN_CODE recognizer for the given language.
func NewIBAN(language string) *IBANRecognizer { return &IBANRecognizer{language: language} }

// Name returns the recognizer name.
func (r *IBANRecognizer) Name() string { return ibanName }

// SupportedEntities returns IBAN_CODE.
func (r *IBANRecognizer) SupportedEntities() []string { return []string{ibanEntity} }

// Language returns the supported language.
func (r *IBANRecognizer) Language() string { return r.language }

// ContextWords returns Presidio's IBAN context words.
func (r *IBANRecognizer) ContextWords() []string { return slices.Clone(ibanContext) }

// Analyze ports Presidio's IbanRecognizer.__analyze_patterns. Presidio's
// pattern is
//
//	(?<![A-Z0-9])([A-Z]{2}[0-9]{2}(?:[ -]?[A-Z0-9]{4}){2,6})
//	((?:[ -]?[A-Z0-9]{4})?)((?:[ -]?[A-Z0-9]{1,3})?)(?![A-Z0-9])
//
// matched case-insensitively (the service's registry flags). RE2 has no
// lookaround, so ibanMatchAt reproduces Python's backtracking order by hand.
// For each match, the ends of groups 3, 2 then 1 are validated in turn and
// the first one that is not rejected is kept. Offsets are in runes.
func (r *IBANRecognizer) Analyze(_ context.Context, text string, _ *nlp.Artifacts) ([]pii.Result, error) {
	runes := []rune(text)
	var results []pii.Result
	for i := 0; i < len(runes); {
		if i > 0 && isASCIIAlnum(runes[i-1]) {
			i++
			continue
		}
		groupEnds, ok := ibanMatchAt(runes, i)
		if !ok {
			i++
			continue
		}
		for _, end := range groupEnds { // groups 3, 2, 1
			score, keep := ibanScoreFor(string(runes[i:end]))
			if keep {
				results = append(results, pii.Result{
					EntityType: ibanEntity, Start: i, End: end, Score: score,
					Explanation: &pii.Explanation{Recognizer: ibanName, Pattern: ibanPattern, OriginalScore: ibanScore},
				})
				break
			}
		}
		i = groupEnds[0] // finditer resumes after the whole match
	}
	return results, nil
}

// ibanMatchAt tries Presidio's IBAN pattern anchored at i and returns the
// ends of groups 3, 2 and 1 (group 3's end is the match end).
func ibanMatchAt(t []rune, i int) ([3]int, bool) {
	n := len(t)
	if i+4 > n || !isASCIILetter(t[i]) || !isASCIILetter(t[i+1]) || !isDigit(t[i+2]) || !isDigit(t[i+3]) {
		return [3]int{}, false
	}
	// (?:[ -]?[A-Z0-9]{4}){2,6}, greedy: collect every reachable group end.
	ends := []int{i + 4}
	for len(ends) <= 6 {
		next, ok := readIbanBlock(t, ends[len(ends)-1])
		if !ok {
			break
		}
		ends = append(ends, next)
	}
	for k := len(ends) - 1; k >= 2; k-- {
		e1 := ends[k]
		group2 := []int{e1} // optional group: present first, then absent
		if e2, ok := readIbanBlock(t, e1); ok {
			group2 = []int{e2, e1}
		}
		for _, e2 := range group2 {
			for _, e3 := range ibanTailEnds(t, e2) {
				if e3 == n || !isASCIIAlnum(t[e3]) { // (?![A-Z0-9])
					return [3]int{e3, e2, e1}, true
				}
			}
		}
	}
	return [3]int{}, false
}

// readIbanBlock reads [ -]?[A-Z0-9]{4} at p. The separator is greedy, and
// without it the block cannot start on a separator, so the read is unique.
func readIbanBlock(t []rune, p int) (int, bool) {
	if p < len(t) && isIbanSeparator(t[p]) {
		p++
	}
	if p+4 > len(t) {
		return 0, false
	}
	for _, c := range t[p : p+4] {
		if !isASCIIAlnum(c) {
			return 0, false
		}
	}
	return p + 4, true
}

// ibanTailEnds lists the ends of the optional ([ -]?[A-Z0-9]{1,3})? group at
// p in Python's order: 3, 2 then 1 characters, then absent.
func ibanTailEnds(t []rune, p int) []int {
	q := p
	if q < len(t) && isIbanSeparator(t[q]) {
		q++
	}
	run := 0
	for run < 3 && q+run < len(t) && isASCIIAlnum(t[q+run]) {
		run++
	}
	ends := make([]int, 0, run+1)
	for l := run; l >= 1; l-- {
		ends = append(ends, q+l)
	}
	return append(ends, p)
}

// ibanScoreFor ports validate_result: wrong check digits or an unknown
// country format reject the candidate; a valid IBAN scores 1.0 when its
// country format matches as written, and keeps the pattern score when it
// only matches in uppercase.
func ibanScoreFor(candidate string) (float64, bool) {
	iban := ibanSeparators.Replace(candidate)
	if len(iban) < 4 || ibanCheckDigits(iban) != iban[2:4] {
		return 0, false
	}
	switch {
	case ibanFormatOK(iban):
		return pii.MaxScore, true
	case ibanFormatOK(strings.ToUpper(iban)):
		return ibanScore, true
	default:
		return 0, false
	}
}

// ibanCheckDigits computes the two ISO 7064 check digits of an IBAN.
func ibanCheckDigits(iban string) string {
	s := strings.ToUpper(iban[4:] + iban[:2] + "00")
	mod := 0
	for _, c := range s {
		switch {
		case c >= '0' && c <= '9':
			mod = (mod*10 + int(c-'0')) % 97
		case c >= 'A' && c <= 'Z':
			mod = (mod*100 + int(c-'A') + 10) % 97
		default:
			return ""
		}
	}
	d := strconv.Itoa(98 - mod)
	if len(d) == 1 {
		d = "0" + d
	}
	return d
}

func ibanFormatOK(iban string) bool {
	re, ok := ibanCountryFormats[iban[:2]]
	return ok && re.MatchString(iban)
}

func isASCIILetter(r rune) bool { return (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') }
func isDigit(r rune) bool       { return r >= '0' && r <= '9' }
func isASCIIAlnum(r rune) bool  { return isASCIILetter(r) || isDigit(r) }
