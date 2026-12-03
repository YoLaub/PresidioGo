// Package ner turns the named entities of the NLP engine (nlp.Artifacts)
// into PII results, like Presidio's NER recognizers. It runs no inference
// itself: it reads what the engine (ONNX or other) produced, and maps the
// CoNLL labels to Presidio entities.
package ner

import (
	"context"
	"maps"
	"slices"

	"github.com/YoLaub/PresidioGo/nlp"
	"github.com/YoLaub/PresidioGo/pii"
)

// DefaultMapping returns a copy of the default mapping from the model's
// CoNLL labels to Presidio entities (the one of Presidio's transformers
// configuration).
func DefaultMapping() map[string]string { return maps.Clone(defaultMapping) }

var defaultMapping = map[string]string{
	"PER":  "PERSON",
	"LOC":  "LOCATION",
	"ORG":  "ORGANIZATION",
	"MISC": "NRP",
}

// Recognizer reads the NerEntities of the NLP artifacts.
type Recognizer struct {
	language string
	mapping  map[string]string
	entities []string
}

// New creates the NER recognizer for a language, with the default mapping.
func New(language string) *Recognizer {
	return NewWithMapping(language, defaultMapping)
}

// NewWithMapping creates the recognizer with a custom label to entity
// mapping. The mapping is copied: changing it afterwards has no effect.
func NewWithMapping(language string, mapping map[string]string) *Recognizer {
	entities := slices.Sorted(maps.Values(mapping))
	return &Recognizer{language: language, mapping: maps.Clone(mapping), entities: slices.Compact(entities)}
}

// Name returns the recognizer's name.
func (r *Recognizer) Name() string { return "NerRecognizer" }

// SupportedEntities returns the entities of the mapping.
func (r *Recognizer) SupportedEntities() []string { return r.entities }

// Language returns the supported language.
func (r *Recognizer) Language() string { return r.language }

// Analyze turns the NER entities of the artifacts into PII results.
// Labels missing from the mapping are ignored.
func (r *Recognizer) Analyze(_ context.Context, _ string, artifacts *nlp.Artifacts) ([]pii.Result, error) {
	if artifacts == nil {
		return nil, nil
	}
	var results []pii.Result
	for _, e := range artifacts.NerEntities {
		entity, ok := r.mapping[e.Label]
		if !ok {
			continue
		}
		results = append(results, pii.Result{
			EntityType: entity,
			Start:      e.Start,
			End:        e.End,
			Score:      e.Score,
			Explanation: &pii.Explanation{
				Recognizer:    r.Name(),
				Pattern:       "ner:" + e.Label,
				OriginalScore: e.Score,
			},
		})
	}
	return results, nil
}
