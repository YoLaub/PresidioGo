package recognizer

import (
	"regexp"
	"regexp/syntax"
	"strings"
	"unicode"
	"unicode/utf8"
)

// isPresidioWordRune reports whether r is a word character for Python's
// "regex" module (V0), which Presidio uses: letters, marks, Nd and Nl digits,
// connector punctuation and the zero-width joiners. Checked against the
// module character by character (²,½ and emoji are not word characters).
func isPresidioWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsMark(r) ||
		unicode.In(r, unicode.Nd, unicode.Nl, unicode.Pc) ||
		r == '‌' || r == '‍'
}

// atWordBoundary reports whether byte offset i of text is a \b position under
// the Unicode word definition: one side is a word character, the other not.
func atWordBoundary(text string, i int) bool {
	before, after := false, false
	if i > 0 {
		r, _ := utf8.DecodeLastRuneInString(text[:i])
		before = isPresidioWordRune(r)
	}
	if i < len(text) {
		r, _ := utf8.DecodeRuneInString(text[i:])
		after = isPresidioWordRune(r)
	}
	return before != after
}

// boundedPattern is a pattern whose leading and/or trailing \b are checked
// with the Unicode definition instead of RE2's ASCII one: relaxed is the
// pattern without its leading \b, and every match of it is re-checked.
type boundedPattern struct {
	relaxed              *regexp.Regexp
	checkStart, checkEnd bool
	notAfter             string // a match right after one of these runes is rejected
}

// newBoundedPattern returns nil when every path through re does not start or
// end with \b and notAfter is empty (the pattern is then used as is).
func newBoundedPattern(re *regexp.Regexp, notAfter string) *boundedPattern {
	tree, err := syntax.Parse(re.String(), syntax.Perl)
	if err != nil {
		return nil
	}
	start, end := edgeIsWordBoundary(tree, true), edgeIsWordBoundary(tree, false)
	if !start && !end {
		if notAfter == "" {
			return nil
		}
		return &boundedPattern{relaxed: re, notAfter: notAfter}
	}
	// Only the leading \b is removed from what RE2 runs: RE2 then also tries
	// starts that follow a non-ASCII letter, and the Unicode check decides.
	// The trailing \b stays, because it steers which alternative RE2 picks
	// (e.g. the driver-license pattern); its Unicode re-check is stricter.
	if start {
		dropEdgeWordBoundary(tree, true)
	}
	relaxed, err := regexp.Compile(tree.String())
	if err != nil {
		return nil
	}
	return &boundedPattern{relaxed: relaxed, checkStart: start, checkEnd: end, notAfter: notAfter}
}

func edgeIsWordBoundary(re *syntax.Regexp, first bool) bool {
	switch re.Op {
	case syntax.OpWordBoundary:
		return true
	case syntax.OpCapture:
		return edgeIsWordBoundary(re.Sub[0], first)
	case syntax.OpConcat:
		if len(re.Sub) == 0 {
			return false
		}
		return edgeIsWordBoundary(edgeSub(re, first), first)
	case syntax.OpAlternate:
		for _, sub := range re.Sub {
			if !edgeIsWordBoundary(sub, first) {
				return false
			}
		}
		return len(re.Sub) > 0
	default:
		return false
	}
}

// dropEdgeWordBoundary replaces the edge \b found by edgeIsWordBoundary
// with an empty match.
func dropEdgeWordBoundary(re *syntax.Regexp, first bool) {
	switch re.Op {
	case syntax.OpWordBoundary:
		re.Op = syntax.OpEmptyMatch
	case syntax.OpCapture:
		dropEdgeWordBoundary(re.Sub[0], first)
	case syntax.OpConcat:
		dropEdgeWordBoundary(edgeSub(re, first), first)
	case syntax.OpAlternate:
		for _, sub := range re.Sub {
			dropEdgeWordBoundary(sub, first)
		}
	}
}

func edgeSub(re *syntax.Regexp, first bool) *syntax.Regexp {
	if first {
		return re.Sub[0]
	}
	return re.Sub[len(re.Sub)-1]
}

// precededByForbidden reports whether the rune before byte offset s is one
// of notAfter.
func (b *boundedPattern) precededByForbidden(text string, s int) bool {
	if b.notAfter == "" || s == 0 {
		return false
	}
	r, _ := utf8.DecodeLastRuneInString(text[:s])
	return strings.ContainsRune(b.notAfter, r)
}

// findAll returns the byte spans of the pattern's matches, keeping only
// those whose \b edges hold under the Unicode definition. After a rejected
// match the search resumes one character later, as Python's finditer does.
func (b *boundedPattern) findAll(text string) [][]int {
	var out [][]int
	for pos := 0; pos <= len(text); {
		loc := b.relaxed.FindStringIndex(text[pos:])
		if loc == nil {
			break
		}
		s, e := pos+loc[0], pos+loc[1]
		if (!b.checkStart || atWordBoundary(text, s)) && (!b.checkEnd || atWordBoundary(text, e)) &&
			!b.precededByForbidden(text, s) {
			out = append(out, []int{s, e})
			if e > s {
				pos = e
				continue
			}
		}
		if s >= len(text) {
			break
		}
		_, size := utf8.DecodeRuneInString(text[s:])
		pos = s + size
	}
	return out
}
