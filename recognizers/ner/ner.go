// Package ner expose les entités nommées du moteur NLP (nlp.Artifacts)
// comme résultats PII — équivalent des ner recognizers du fork. Il ne fait
// aucune inférence lui-même : il lit ce que le moteur (ONNX ou autre) a
// produit, et mappe les labels CoNLL vers les entités Presidio.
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

// Recognizer lit les NerEntities des artifacts NLP.
type Recognizer struct {
	language string
	mapping  map[string]string
	entities []string
}

// New crée le recognizer NER pour une langue, avec le mapping par défaut.
func New(language string) *Recognizer {
	return NewWithMapping(language, defaultMapping)
}

// NewWithMapping creates the recognizer with a custom label to entity
// mapping. The mapping is copied: changing it afterwards has no effect.
func NewWithMapping(language string, mapping map[string]string) *Recognizer {
	entities := slices.Sorted(maps.Values(mapping))
	return &Recognizer{language: language, mapping: maps.Clone(mapping), entities: slices.Compact(entities)}
}

// Name retourne le nom du recognizer.
func (r *Recognizer) Name() string { return "NerRecognizer" }

// SupportedEntities retourne les entités du mapping.
func (r *Recognizer) SupportedEntities() []string { return r.entities }

// Language retourne la langue supportée.
func (r *Recognizer) Language() string { return r.language }

// Analyze convertit les entités NER des artifacts en résultats PII.
// Les labels absents du mapping sont ignorés.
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
