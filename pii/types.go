package pii

import "regexp"

// MaxScore is the score given to a result confirmed by validation (a valid
// Luhn checksum, say).
const MaxScore = 1.0

// Pattern pairs a regular expression with a base confidence score.
type Pattern struct {
	Name  string
	Regex *regexp.Regexp
	Score float64
}

// Explanation records where a result comes from: which recognizer, which
// pattern, and the score adjustments applied.
type Explanation struct {
	Recognizer    string
	Pattern       string
	OriginalScore float64
	ContextBoost  float64
}

// Result is a detected PII entity. Start and End are offsets in runes.
type Result struct {
	EntityType  string
	Start       int
	End         int
	Score       float64
	Explanation *Explanation
}
