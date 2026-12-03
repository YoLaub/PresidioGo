// Package nlp defines the NLP engine interface and the artifacts it
// produces for a text, shared by all recognizers.
package nlp

import "context"

// NerEntity is a named entity produced by the NLP engine, offsets in
// runes.
type NerEntity struct {
	Label string // "PER", "LOC", "ORG", "MISC", …
	Start int
	End   int
	Score float64
}

// Artifacts holds the results of the NLP processing of a text (tokens,
// lemmas, NER entities). Nil when no engine is configured.
type Artifacts struct {
	Tokens      []string
	Lemmas      []string
	NerEntities []NerEntity
}

// Engine is the pluggable NLP engine (Presidio's NlpEngine). The ONNX
// implementation (BERT NER) sits behind the `onnx` build tag; NoOp is the
// pure Go default.
type Engine interface {
	Load() error
	Process(ctx context.Context, text, language string) (*Artifacts, error)
}

// NoOp is an empty NLP engine: no tokens, no NER entities.
type NoOp struct{}

// Load does nothing.
func (NoOp) Load() error { return nil }

// Process returns empty artifacts.
func (NoOp) Process(_ context.Context, _, _ string) (*Artifacts, error) {
	return &Artifacts{}, nil
}
