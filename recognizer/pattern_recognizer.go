package recognizer

import (
	"context"
	"errors"
	"sort"

	"github.com/YoLaub/PresidioGo/nlp"
	"github.com/YoLaub/PresidioGo/pii"
)

// PatternRecognizer detects one entity with a list of regex patterns and an
// optional validation of each match (a checksum).
type PatternRecognizer struct {
	name         string
	entity       string
	language     string
	patterns     []pii.Pattern
	bounded      []*boundedPattern // per pattern; nil when it has no edge \b
	validate     ValidateFunc
	contextWords []string
	notAfter     string
}

// Option configures a PatternRecognizer.
type Option func(*PatternRecognizer)

// WithValidate sets the function that validates each match.
func WithValidate(f ValidateFunc) Option {
	return func(r *PatternRecognizer) { r.validate = f }
}

// WithContextWords declares the context words that raise the confidence
// when they appear near the entity (used by contextaware).
func WithContextWords(words ...string) Option {
	return func(r *PatternRecognizer) { r.contextWords = words }
}

// WithNotPrecededBy rejects any match that directly follows one of chars,
// the RE2 stand-in for a negative lookbehind such as Presidio's (?<![\w-]):
// put the \w part as a leading \b in the pattern and the rest here.
func WithNotPrecededBy(chars string) Option {
	return func(r *PatternRecognizer) { r.notAfter = chars }
}

// NewPattern builds a PatternRecognizer. At least one pattern is required.
func NewPattern(name, entity, language string, patterns []pii.Pattern, opts ...Option) (*PatternRecognizer, error) {
	if len(patterns) == 0 {
		return nil, errors.New("recognizer: at least one pattern is required")
	}
	r := &PatternRecognizer{
		name:     name,
		entity:   entity,
		language: language,
		patterns: patterns,
		bounded:  make([]*boundedPattern, len(patterns)),
	}
	for _, opt := range opts {
		opt(r)
	}
	for i, p := range patterns {
		r.bounded[i] = newBoundedPattern(p.Regex, r.notAfter)
	}
	return r, nil
}

// Name returns the recognizer's name.
func (r *PatternRecognizer) Name() string { return r.name }

// SupportedEntities returns the entity this recognizer detects.
func (r *PatternRecognizer) SupportedEntities() []string { return []string{r.entity} }

// Language returns the supported language.
func (r *PatternRecognizer) Language() string { return r.language }

// ContextWords returns the declared context words (empty if none).
func (r *PatternRecognizer) ContextWords() []string { return r.contextWords }

// Analyze runs each pattern on the text and returns the detected entities,
// with offsets in runes. Bytes are converted to runes in a single pass over
// the text, whatever the number of matches.
func (r *PatternRecognizer) Analyze(_ context.Context, text string, _ *nlp.Artifacts) ([]pii.Result, error) {
	if text == "" {
		return nil, nil
	}
	type rawMatch struct {
		pattern *pii.Pattern
		score   float64
		b0, b1  int // offsets en bytes
	}
	var raws []rawMatch
	var offsets []int
	for i := range r.patterns {
		p := &r.patterns[i]
		var locs [][]int
		if b := r.bounded[i]; b != nil {
			locs = b.findAll(text)
		} else {
			locs = p.Regex.FindAllStringIndex(text, -1)
		}
		for _, loc := range locs {
			score := p.Score
			if r.validate != nil {
				switch r.validate(text[loc[0]:loc[1]]) {
				case Valid:
					score = pii.MaxScore
				case Invalid:
					continue
				}
			}
			raws = append(raws, rawMatch{p, score, loc[0], loc[1]})
			offsets = append(offsets, loc[0], loc[1])
		}
	}
	if len(raws) == 0 {
		return nil, nil
	}

	runeOf := runeOffsets(text, offsets)
	results := make([]pii.Result, 0, len(raws))
	for _, m := range raws {
		results = append(results, pii.Result{
			EntityType: r.entity,
			Start:      runeOf[m.b0],
			End:        runeOf[m.b1],
			Score:      m.score,
			Explanation: &pii.Explanation{
				Recognizer:    r.name,
				Pattern:       m.pattern.Name,
				OriginalScore: m.pattern.Score,
			},
		})
	}
	return results, nil
}

// runeOffsets converts byte offsets (on rune boundaries, as the regex engine
// guarantees) into rune offsets, in one pass over the text.
func runeOffsets(text string, offsets []int) map[int]int {
	sorted := make([]int, len(offsets))
	copy(sorted, offsets)
	sort.Ints(sorted)

	out := make(map[int]int, len(sorted))
	j, runeCount := 0, 0
	for byteIdx := range text {
		for j < len(sorted) && sorted[j] <= byteIdx {
			out[sorted[j]] = runeCount
			j++
		}
		if j == len(sorted) {
			return out
		}
		runeCount++
	}
	for j < len(sorted) { // offsets at the end of the text (== len(text))
		out[sorted[j]] = runeCount
		j++
	}
	return out
}
