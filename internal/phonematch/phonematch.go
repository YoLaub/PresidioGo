// Package phonematch finds phone numbers in free text.
//
// It is a port of libphonenumber's PhoneNumberMatcher, as implemented by the
// Python "phonenumbers" package that Presidio's PhoneRecognizer relies on.
// github.com/nyaruka/phonenumbers provides parsing, validation and metadata,
// but its matcher is an unimplemented stub, so the candidate extraction logic
// lives here. Only the POSSIBLE and VALID leniencies are supported: they cover
// Presidio's default (VALID). STRICT_GROUPING and EXACT_GROUPING need the
// alternate-formats metadata, which nyaruka does not ship.
//
// Regexes are the Python ones, translated to RE2: Python's Unicode \d, \s and
// \w become explicit Unicode classes, since Go's are ASCII-only.
//
// All offsets returned are in runes (Unicode code points), like Python str
// indices.
package phonematch

import (
	"regexp"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/nyaruka/phonenumbers"
)

// Leniency is how strict the matcher is when accepting a candidate.
type Leniency int

const (
	// Possible accepts numbers that are possible but not necessarily valid.
	Possible Leniency = iota
	// Valid accepts valid numbers, with the national prefix present when the
	// region usually writes it. This is Presidio's default.
	Valid
)

// maxTries bounds the number of rejected candidates per text, like Python's
// default max_tries, to cover degenerate inputs.
const maxTries = 65535

// Match is a phone number found in a text. Start and End are rune offsets.
type Match struct {
	Start  int
	End    int
	Raw    string
	Number *phonenumbers.PhoneNumber
}

const (
	digit = `\p{Nd}`
	// Python's Unicode \s: ASCII whitespace, \v, \x1c-\x1f, \x85 and the
	// Unicode separators (Zs, Zl, Zp).
	space     = `\s\v\x{1c}-\x{1f}\x{85}\p{Z}`
	openPar   = `(\[\x{FF08}\x{FF3B}`
	closePar  = `)\]\x{FF09}\x{FF3D}`
	nonPar    = `[^` + openPar + closePar + `]`
	plus      = `+\x{FF0B}`
	validPun  = `\-x\x{2010}-\x{2015}\x{2212}\x{30FC}\x{FF0D}-\x{FF0F} \x{A0}\x{AD}\x{200B}\x{2060}\x{3000}()\x{FF08}\x{FF09}\x{FF3B}\x{FF3D}.\[\]/~\x{2053}\x{223C}\x{FF5E}`
	extnMatch = `;ext=(` + digit + `{1,20})` +
		`|[ \x{A0}\t,]*(?:e?xt(?:ensi(?:o\x{301}?|\x{F3}))?n?|\x{FF45}?\x{FF58}\x{FF54}\x{FF4E}?|\x{434}\x{43E}\x{431}|anexo)[:\.\x{FF0E}]?[ \x{A0}\t,\-]*(` + digit + `{1,20})#?` +
		`|[ \x{A0}\t,]*(?:[x\x{FF58}#\x{FF03}~\x{FF5E}]|int|\x{FF49}\x{FF4E}\x{FF54})[:\.\x{FF0E}]?[ \x{A0}\t,\-]*(` + digit + `{1,9})#?` +
		`|[\- ]+(` + digit + `{1,6})#`
	punctuation = `[` + validPun + `]{0,4}`
	digitSeq    = digit + `{1,20}`
	leadClass   = `[` + openPar + plus + `]`
)

var (
	// candidatePattern is Python's _PATTERN (IGNORECASE|UNICODE).
	candidatePattern = regexp.MustCompile(`(?i)(?:` + leadClass + punctuation + `){0,2}` +
		digitSeq + `(?:` + punctuation + digitSeq + `){0,20}` +
		`(?:` + extnMatch + `)?`)

	matchingBrackets = regexp.MustCompile(`^(?:[` + openPar + `])?(?:` + nonPar + `+[` + closePar + `])?` +
		nonPar + `+(?:[` + openPar + `]` + nonPar + `+[` + closePar + `]){0,3}` + nonPar + `*$`)
	leadPattern = regexp.MustCompile(`^` + leadClass)

	pubPages           = regexp.MustCompile(digit + `{1,5}-+` + digit + `{1,5}[` + space + `]{0,4}\(` + digit + `{1,4}`)
	slashSeparatedDate = regexp.MustCompile(`(?:(?:[0-3]?` + digit + `/[01]?` + digit + `)|(?:[01]?` + digit + `/[0-3]?` + digit + `))/(?:[12]` + digit + `)?` + digit + `{2}`)
	timeStamps         = regexp.MustCompile(`[12]` + digit + `{3}[\-/]?[01]` + digit + `[\-/]?[0-3]` + digit + ` +[0-2]` + digit + `$`)
	timeStampsSuffix   = regexp.MustCompile(`^:[0-5]` + digit)

	secondNumberStart = regexp.MustCompile(`[\\/] *x`)
	unwantedEndChars  = regexp.MustCompile(`(?:_|[^#\p{L}\p{N}_])+$`)

	// innerMatches split a candidate that is not a number as a whole, ordered
	// from the most to the least specific separator.
	innerMatches = []*regexp.Regexp{
		regexp.MustCompile(`/+(.*)`),
		regexp.MustCompile(`(\([^(]*)`),
		regexp.MustCompile(`(?:[` + space + `]-|-[` + space + `])[` + space + `]*(.+)`),
		regexp.MustCompile(`[\x{2012}-\x{2015}\x{FF0D}][` + space + `]*(.+)`),
		regexp.MustCompile(`\.+[` + space + `]*([^.]+)`),
		regexp.MustCompile(`[` + space + `]+([^` + space + `]+)`),
	}
)

// Find returns the phone numbers of text, assuming region for numbers not
// written in international format.
func Find(text, region string, leniency Leniency) []Match {
	return findRegion(text, region, leniency, nil)
}

// FindRegions searches the same text concurrently and returns matches in
// region order. Validation, search positions and retry budgets are regional.
func FindRegions(text string, regions []string, leniency Leniency) [][]Match {
	if len(regions) == 0 {
		return nil
	}
	if len(regions) == 1 {
		return [][]Match{Find(text, regions[0], leniency)}
	}
	results := make([][]Match, len(regions))
	candidates := scanCandidates(text)
	var wg sync.WaitGroup
	for i, region := range regions {
		wg.Go(func() { results[i] = findRegion(text, region, leniency, candidates) })
	}
	wg.Wait()
	return results
}

func findRegion(text, region string, leniency Leniency, candidates []candidate) []Match {
	m := &matcher{text: text, region: region, leniency: leniency, tries: maxTries, candidates: candidates}
	var out []Match
	for index := 0; ; {
		b0, b1, num, ok := m.find(index)
		if !ok {
			break
		}
		out = append(out, Match{Start: b0, End: b1, Raw: text[b0:b1], Number: num})
		index = b1
	}
	return toRunes(text, out)
}

type matcher struct {
	text       string
	region     string
	leniency   Leniency
	tries      int
	candidates []candidate
}

type candidate struct{ start, end int }

// The regions share an immutable list of byte spans. Limit read-ahead on
// very dense inputs; a region that passes the list continues its own scan.
func scanCandidates(text string) []candidate {
	var spans []candidate
	for from := 0; len(spans) < maxTries; {
		start, end := scanCandidate(text, from)
		spans = append(spans, candidate{start, end})
		if start < 0 {
			break
		}
		from = end
	}
	return spans
}

func scanCandidate(text string, from int) (start, end int) {
	loc := candidatePattern.FindStringIndex(text[from:])
	if loc == nil {
		return -1, -1
	}
	start = from + loc[0]
	candidate := trimAfterFirstMatch(secondNumberStart, text[start:from+loc[1]])
	return start, start + len(candidate)
}

func (m *matcher) nextCandidate(index int) (int, int) {
	for len(m.candidates) > 0 {
		c := m.candidates[0]
		if c.start < 0 || index <= c.start {
			return c.start, c.end
		}
		if index < c.end {
			// A regional inner match ended inside this candidate. Search
			// from its exact end, then rejoin the shared scan when possible.
			break
		}
		m.candidates = m.candidates[1:]
	}
	return scanCandidate(m.text, index)
}

// find returns the byte span of the next number at or after index.
func (m *matcher) find(index int) (int, int, *phonenumbers.PhoneNumber, bool) {
	for m.tries > 0 && index <= len(m.text) {
		start, end := m.nextCandidate(index)
		if start < 0 {
			return 0, 0, nil, false
		}
		if b0, b1, num, ok := m.extractMatch(m.text[start:end], start); ok {
			return b0, b1, num, true
		}
		m.tries--
		index = end
	}
	return 0, 0, nil, false
}

func trimAfterFirstMatch(re *regexp.Regexp, candidate string) string {
	if loc := re.FindStringIndex(candidate); loc != nil {
		return candidate[:loc[0]]
	}
	return candidate
}

func (m *matcher) extractMatch(candidate string, offset int) (int, int, *phonenumbers.PhoneNumber, bool) {
	// Skip publication page references and dates.
	if slashSeparatedDate.MatchString(candidate) {
		return 0, 0, nil, false
	}
	// Skip time stamps.
	if timeStamps.MatchString(candidate) && timeStampsSuffix.MatchString(m.text[offset+len(candidate):]) {
		return 0, 0, nil, false
	}
	if num, ok := m.parseAndVerify(candidate, offset); ok {
		return offset, offset + len(candidate), num, true
	}
	return m.extractInnerMatch(candidate, offset)
}

func (m *matcher) extractInnerMatch(candidate string, offset int) (int, int, *phonenumbers.PhoneNumber, bool) {
	for _, re := range innerMatches {
		pos := 0
		first := true
		for m.tries > 0 && pos <= len(candidate) {
			loc := re.FindStringSubmatchIndex(candidate[pos:])
			if loc == nil {
				break
			}
			mStart, gStart, gEnd := pos+loc[0], pos+loc[2], pos+loc[3]
			if first {
				// Handle the group before the first separator too.
				group := trimAfterFirstMatch(unwantedEndChars, candidate[:mStart])
				if num, ok := m.parseAndVerify(group, offset); ok {
					return offset, offset + len(group), num, true
				}
				m.tries--
				first = false
			}
			group := trimAfterFirstMatch(unwantedEndChars, candidate[gStart:gEnd])
			if num, ok := m.parseAndVerify(group, offset+gStart); ok {
				return offset + gStart, offset + gStart + len(group), num, true
			}
			m.tries--
			// Python searches again from match start + 1 code point.
			_, size := utf8.DecodeRuneInString(candidate[mStart:])
			pos = mStart + max(size, 1)
		}
	}
	return 0, 0, nil, false
}

func (m *matcher) parseAndVerify(candidate string, offset int) (*phonenumbers.PhoneNumber, bool) {
	// Formatting that indicates it really is not a phone number.
	if !matchingBrackets.MatchString(candidate) || pubPages.MatchString(candidate) {
		return nil, false
	}
	if m.leniency >= Valid {
		// Skip numbers glued to Latin letters, like abc8005001234 or 8005001234def.
		if offset > 0 && !leadPattern.MatchString(candidate) {
			prev, _ := utf8.DecodeLastRuneInString(m.text[:offset])
			if isInvalidPunctuationSymbol(prev) || isLatinLetter(prev) {
				return nil, false
			}
		}
		if end := offset + len(candidate); end < len(m.text) {
			next, _ := utf8.DecodeRuneInString(m.text[end:])
			if isInvalidPunctuationSymbol(next) || isLatinLetter(next) {
				return nil, false
			}
		}
	}
	num, err := phonenumbers.ParseAndKeepRawInput(candidate, m.region)
	if err != nil {
		return nil, false
	}
	if !verify(m.leniency, num, candidate) {
		return nil, false
	}
	return num, true
}

func verify(leniency Leniency, num *phonenumbers.PhoneNumber, candidate string) bool {
	if leniency == Possible {
		return phonenumbers.IsPossibleNumber(num)
	}
	return phonenumbers.IsValidNumber(num) &&
		phonenumbers.ContainsOnlyValidXChars(num, candidate) &&
		phonenumbers.IsNationalPrefixPresentIfRequired(num)
}

func isInvalidPunctuationSymbol(r rune) bool {
	return r == '%' || unicode.Is(unicode.Sc, r)
}

// isLatinLetter reports whether r is a Latin-script letter or a combining
// mark (assumed to belong to a preceding Latin letter).
func isLatinLetter(r rune) bool {
	if !unicode.IsLetter(r) && !unicode.Is(unicode.Mn, r) {
		return false
	}
	return r <= 0x024F || // Basic Latin, Latin-1 Supplement, Latin Extended-A and -B
		(r >= 0x0300 && r <= 0x036F) || // Combining Diacritical Marks
		(r >= 0x1E00 && r <= 0x1EFF) // Latin Extended Additional
}

// toRunes converts the byte offsets of matches into rune offsets in one pass.
func toRunes(text string, ms []Match) []Match {
	if len(ms) == 0 {
		return nil
	}
	runeAt := make(map[int]int, 2*len(ms))
	for _, m := range ms {
		runeAt[m.Start], runeAt[m.End] = 0, 0
	}
	n := 0
	for b := range text {
		if _, ok := runeAt[b]; ok {
			runeAt[b] = n
		}
		n++
	}
	if _, ok := runeAt[len(text)]; ok {
		runeAt[len(text)] = n
	}
	for i := range ms {
		ms[i].Start, ms[i].End = runeAt[ms[i].Start], runeAt[ms[i].End]
	}
	return ms
}
