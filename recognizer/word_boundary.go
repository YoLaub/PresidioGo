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
	// endConsumed: the trailing \b was rewritten as "one non-word rune or the
	// end of text", consumed by the match and trimmed off afterwards.
	endConsumed bool
}

// nonWordOrEnd is a Unicode trailing \b for a pattern that always ends with
// a word character: the next rune is not a word character, or there is none.
const nonWordOrEnd = `(?:[^\p{L}\p{M}\p{Nd}\p{Nl}\p{Pc}\x{200C}\x{200D}]|\z)`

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
	// The leading \b is removed from what RE2 runs: RE2 then also tries
	// starts that follow a non-ASCII letter, and the Unicode check decides.
	// The trailing \b must stay inside RE2, because it steers which
	// alternative and which repetition count RE2 picks (e.g. the
	// driver-license pattern). When every match ends with a word character it
	// is rewritten exactly, as nonWordOrEnd; otherwise RE2's ASCII \b stays
	// and the Unicode re-check can only reject.
	if start {
		dropEdgeWordBoundary(tree, true)
	}
	consumed := false
	if end {
		if word, _ := endsWithWordRune(tree); word {
			dropEdgeWordBoundary(tree, false)
			consumed = true
		}
	}
	expr := tree.String()
	if consumed {
		expr = "(?:" + expr + ")" + nonWordOrEnd
	}
	relaxed, err := regexp.Compile(expr)
	if err != nil {
		return nil
	}
	return &boundedPattern{relaxed: relaxed, checkStart: start, checkEnd: end && !consumed,
		notAfter: notAfter, endConsumed: consumed}
}

// endsWithWordRune reports whether every non-empty match of re ends with a
// Presidio word character (word), and whether re can match the empty string
// (empty), in which case the caller looks further left.
func endsWithWordRune(re *syntax.Regexp) (word, empty bool) {
	switch re.Op {
	case syntax.OpEmptyMatch, syntax.OpWordBoundary, syntax.OpNoWordBoundary,
		syntax.OpBeginLine, syntax.OpEndLine, syntax.OpBeginText, syntax.OpEndText:
		return true, true
	case syntax.OpLiteral:
		if len(re.Rune) == 0 {
			return true, true
		}
		last := re.Rune[len(re.Rune)-1]
		if !isPresidioWordRune(last) {
			return false, false
		}
		if re.Flags&syntax.FoldCase != 0 {
			for f := unicode.SimpleFold(last); f != last; f = unicode.SimpleFold(f) {
				if !isPresidioWordRune(f) {
					return false, false
				}
			}
		}
		return true, false
	case syntax.OpCharClass:
		return classIsWord(re.Rune), false
	case syntax.OpCapture:
		return endsWithWordRune(re.Sub[0])
	case syntax.OpStar, syntax.OpQuest:
		w, _ := endsWithWordRune(re.Sub[0])
		return w, true
	case syntax.OpPlus:
		return endsWithWordRune(re.Sub[0])
	case syntax.OpRepeat:
		w, e := endsWithWordRune(re.Sub[0])
		return w, e || re.Min == 0
	case syntax.OpConcat:
		for i := len(re.Sub) - 1; i >= 0; i-- {
			w, e := endsWithWordRune(re.Sub[i])
			if !w {
				return false, false
			}
			if !e {
				return true, false
			}
		}
		return true, true
	case syntax.OpAlternate:
		word, empty := true, false
		for _, sub := range re.Sub {
			w, e := endsWithWordRune(sub)
			word, empty = word && w, empty || e
		}
		return word, empty
	default:
		return false, false
	}
}

// classIsWord reports whether every rune of a character class (sorted
// ranges, already case-folded by the parser) is a Presidio word character.
// Large classes, such as negated ones, are reported as not all-word.
func classIsWord(ranges []rune) bool {
	const limit = 1 << 16
	n := 0
	for i := 0; i+1 < len(ranges); i += 2 {
		for r := ranges[i]; r <= ranges[i+1]; r++ {
			if n++; n > limit || !isPresidioWordRune(r) {
				return false
			}
		}
	}
	return n > 0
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
		if b.endConsumed && e > s {
			// Trim the non-word rune nonWordOrEnd consumed, if any: the
			// match proper ends with a word rune.
			if r, size := utf8.DecodeLastRuneInString(text[s:e]); !isPresidioWordRune(r) {
				e -= size
			}
		}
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
