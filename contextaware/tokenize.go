package contextaware

import (
	"strings"
	"unicode"
)

// token is a word of the text, as rune offsets [start, end).
type token struct{ start, end int }

// tokenize approximates spaCy's tokenizer for the context window: the text
// is split on whitespace, leading and trailing punctuation is cut off, and
// a few infix rules split the rest. The infix rules differ by language, as
// in spaCy:
//   - a hyphen between digits splits, except in Spanish; English also splits
//     a hyphen followed by a letter, French one between two letters, Italian
//     one between a letter and a lowercase letter;
//   - '/' and ':' followed by a letter split; German also splits '/' between
//     digits;
//   - '.' between a lowercase and an uppercase letter splits;
//   - English cuts a trailing "'s" (and similar) off, French and Italian
//     keep an elided "l'" or "dell'" as its own token (Italian also before
//     a digit: "l'85").
//
// Punctuation-only tokens are dropped: they never count as context words.
func tokenize(runes []rune, lang string) []token {
	var out []token
	for i := 0; i < len(runes); {
		for i < len(runes) && unicode.IsSpace(runes[i]) {
			i++
		}
		start := i
		for i < len(runes) && !unicode.IsSpace(runes[i]) {
			i++
		}
		if i > start {
			out = splitChunk(out, runes, start, i, lang)
		}
	}
	return out
}

func isAlnum(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }

func isApostrophe(r rune) bool { return r == '\'' || r == '’' }

func isHyphen(r rune) bool { return r == '-' || r == '–' || r == '—' }

// splitChunk appends the tokens of runes[s:e], a run without whitespace.
func splitChunk(out []token, runes []rune, s, e int, lang string) []token {
	for s < e && !isAlnum(runes[s]) {
		s++
	}
	for e > s && trimmable(runes, s, e, false) {
		e--
	}
	if s >= e {
		return out
	}
	tokStart := s
	for i := s + 1; i < e-1; i++ {
		p, c, n := runes[i-1], runes[i], runes[i+1]
		switch {
		case isApostrophe(c) && lang == "en" && unicode.IsLetter(n) && isAlnum(p):
			out = appendToken(out, runes, tokStart, i)
			tokStart = i // the apostrophe stays with the suffix: "'s"
		case isApostrophe(c) && unicode.IsLetter(p) &&
			((lang == "fr" && unicode.IsLetter(n)) || (lang == "it" && isAlnum(n))):
			out = appendToken(out, runes, tokStart, i+1) // "l'" keeps its apostrophe
			tokStart = i + 1
		case splitsAt(p, c, n, lang):
			out = appendToken(out, runes, tokStart, i)
			tokStart = i + 1
		}
	}
	return appendToken(out, runes, tokStart, e)
}

// splitsAt reports whether the infix separator c, between p and n, splits.
func splitsAt(p, c, n rune, lang string) bool {
	switch {
	case isHyphen(c):
		switch {
		case lang == "es":
			return false
		case unicode.IsDigit(p) && unicode.IsDigit(n):
			return true
		case lang == "en":
			return isAlnum(p) && unicode.IsLetter(n)
		case lang == "fr":
			return unicode.IsLetter(p) && unicode.IsLetter(n)
		case lang == "it":
			return unicode.IsLetter(p) && unicode.IsLower(n)
		}
	case c == '/':
		return (isAlnum(p) && unicode.IsLetter(n)) ||
			(lang == "de" && unicode.IsDigit(p) && unicode.IsDigit(n))
	case c == ':':
		return isAlnum(p) && unicode.IsLetter(n)
	case c == '.':
		return unicode.IsLower(p) && unicode.IsUpper(n)
	case c == ',':
		return unicode.IsLetter(p) && unicode.IsLetter(n)
	}
	return false
}

// isAbbreviation reports whether w looks like "U.S." or "z.B.": single
// letters separated by dots, whose trailing dot spaCy keeps.
func isAbbreviation(w []rune) bool {
	if len(w) < 4 {
		return false
	}
	for i, r := range w {
		if (i%2 == 0) != unicode.IsLetter(r) || (i%2 == 1 && r != '.') {
			return false
		}
	}
	return true
}

// trimmable reports whether the last rune of runes[s:e] is punctuation to
// cut off: not a letter or digit, not the dot of an abbreviation and, when
// keepApostrophe is set, not an apostrophe.
func trimmable(runes []rune, s, e int, keepApostrophe bool) bool {
	r := runes[e-1]
	switch {
	case isAlnum(r), keepApostrophe && isApostrophe(r):
		return false
	case r == '.':
		return !isAbbreviation(runes[s:e])
	}
	return true
}

func appendToken(out []token, runes []rune, s, e int) []token {
	for s < e && !isAlnum(runes[s]) && !isApostrophe(runes[s]) {
		s++
	}
	for e > s && trimmable(runes, s, e, true) {
		e--
	}
	for i := s; i < e; i++ {
		if isAlnum(runes[i]) {
			return append(out, token{s, e})
		}
	}
	return out
}

// isKeyword reports whether Presidio would keep word in the context window:
// not one of spaCy's stop words, not "be", and without ':' (Presidio splits
// its keywords on ':' and then looks the whole lemma up, so it never finds
// one that contains it).
func isKeyword(word, lang string) bool {
	w := strings.ToLower(word)
	if w == "be" || strings.ContainsRune(w, ':') {
		return false
	}
	_, stop := stopWords[lang][w]
	return !stop
}
