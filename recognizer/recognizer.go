// Package recognizer définit l'interface Recognizer et l'implémentation
// générique PatternRecognizer (regex + validation par checksum).
package recognizer

import (
	"context"

	"github.com/YoLaub/PresidioGo/nlp"
	"github.com/YoLaub/PresidioGo/pii"
)

// Recognizer détecte des entités PII dans un texte.
type Recognizer interface {
	Name() string
	SupportedEntities() []string
	Language() string
	Analyze(ctx context.Context, text string, artifacts *nlp.Artifacts) ([]pii.Result, error)
}

// Verdict is what a ValidateFunc says about a match.
type Verdict int8

const (
	// Neutral keeps the match at its pattern score. It is the zero value.
	Neutral Verdict = iota
	// Valid raises the match to pii.MaxScore (a checksum passed, say).
	Valid
	// Invalid drops the match.
	Invalid
)

// ValidIf returns Valid when ok is true and Invalid otherwise: the usual
// answer of a checksum.
func ValidIf(ok bool) Verdict {
	if ok {
		return Valid
	}
	return Invalid
}

// ValidateFunc checks the text of a match and returns its Verdict.
type ValidateFunc func(match string) Verdict
