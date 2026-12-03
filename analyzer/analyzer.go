// Package analyzer runs the detection pipeline: NLP engine, then the
// registry's recognizers, then the context boost, duplicate removal and the
// score threshold. It is the Go counterpart of Presidio's AnalyzerEngine.
package analyzer

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sort"
	"sync"

	"github.com/YoLaub/PresidioGo/contextaware"
	"github.com/YoLaub/PresidioGo/nlp"
	"github.com/YoLaub/PresidioGo/pii"
	"github.com/YoLaub/PresidioGo/recognizer"
	"github.com/YoLaub/PresidioGo/registry"
)

// Engine is the analysis engine.
type Engine struct {
	registry        *registry.Registry
	nlpEngine       nlp.Engine
	enhancer        *contextaware.Enhancer
	defaultLanguage string
}

// Option configures the engine when it is built.
type Option func(*Engine)

// WithRegistry sets the recognizer registry (required).
func WithRegistry(r *registry.Registry) Option {
	return func(e *Engine) { e.registry = r }
}

// WithNlpEngine plugs in an NLP engine (nlp.NoOp{}, or ONNX behind its tag).
func WithNlpEngine(n nlp.Engine) Option {
	return func(e *Engine) { e.nlpEngine = n }
}

// WithEnhancer replaces the context enhancer (nil disables it).
func WithEnhancer(en *contextaware.Enhancer) Option {
	return func(e *Engine) { e.enhancer = en }
}

// WithDefaultLanguage changes the default language ("en").
func WithDefaultLanguage(lang string) Option {
	return func(e *Engine) { e.defaultLanguage = lang }
}

// New builds the engine. A registry is required; the context enhancer is
// on by default, with Presidio's settings.
func New(opts ...Option) (*Engine, error) {
	e := &Engine{
		enhancer:        contextaware.New(),
		defaultLanguage: "en",
	}
	for _, opt := range opts {
		opt(e)
	}
	if e.registry == nil {
		return nil, errors.New("analyzer: un registry est requis (WithRegistry)")
	}
	if e.nlpEngine != nil {
		if err := e.nlpEngine.Load(); err != nil {
			return nil, fmt.Errorf("analyzer: chargement du moteur NLP : %w", err)
		}
	}
	return e, nil
}

type callConfig struct {
	language string
	entities []string
	minScore float64
}

// CallOption configures one call to Analyze.
type CallOption func(*callConfig)

// Language sets the language of the analysis (default: the engine's).
func Language(lang string) CallOption {
	return func(c *callConfig) { c.language = lang }
}

// Entities limits the analysis to these entity types.
func Entities(entities ...string) CallOption {
	return func(c *callConfig) { c.entities = entities }
}

// MinScore drops the results below this score.
func MinScore(score float64) CallOption {
	return func(c *callConfig) { c.minScore = score }
}

// Analyze detects the PII entities in text and returns the results sorted by
// position (offsets in runes).
func (e *Engine) Analyze(ctx context.Context, text string, opts ...CallOption) ([]pii.Result, error) {
	cfg := callConfig{language: e.defaultLanguage}
	for _, opt := range opts {
		opt(&cfg)
	}

	var artifacts *nlp.Artifacts
	if e.nlpEngine != nil {
		var err error
		if artifacts, err = e.nlpEngine.Process(ctx, text, cfg.language); err != nil {
			return nil, fmt.Errorf("analyzer: moteur NLP : %w", err)
		}
	}

	// Recognizers are independent and safe for concurrent use: they run in
	// goroutines, and their results are put back in registry order (the
	// output stays deterministic).
	recognizers := e.registry.Get(cfg.language, cfg.entities...)
	perRec := make([][]pii.Result, len(recognizers))
	errs := make([]error, len(recognizers))
	var wg sync.WaitGroup
	for i, rec := range recognizers {
		wg.Add(1)
		go func(i int, rec recognizer.Recognizer) {
			defer wg.Done()
			perRec[i], errs[i] = rec.Analyze(ctx, text, artifacts)
		}(i, rec)
	}
	wg.Wait()
	var results []pii.Result
	for i, rec := range recognizers {
		if errs[i] != nil {
			return nil, fmt.Errorf("analyzer: %s : %w", rec.Name(), errs[i])
		}
		results = append(results, perRec[i]...)
	}

	if len(cfg.entities) > 0 {
		results = slices.DeleteFunc(results, func(r pii.Result) bool {
			return !slices.Contains(cfg.entities, r.EntityType)
		})
	}

	if e.enhancer != nil {
		results = e.enhancer.Enhance(text, results, recognizers)
	}

	results = removeContainedDuplicates(results)

	if cfg.minScore > 0 {
		results = slices.DeleteFunc(results, func(r pii.Result) bool {
			return r.Score < cfg.minScore
		})
	}

	sort.Slice(results, func(i, j int) bool {
		if results[i].Start != results[j].Start {
			return results[i].Start < results[j].Start
		}
		return results[i].End > results[j].End
	})
	return results, nil
}

// removeContainedDuplicates drops any result contained in a result of the
// SAME entity type with a score at least as high (Presidio's semantics:
// overlaps between different entities are kept, the anonymizer settles
// them).
func removeContainedDuplicates(results []pii.Result) []pii.Result {
	byPriority := make([]pii.Result, len(results))
	copy(byPriority, results)
	sort.SliceStable(byPriority, func(i, j int) bool {
		a, b := byPriority[i], byPriority[j]
		if a.Score != b.Score {
			return a.Score > b.Score
		}
		return a.End-a.Start > b.End-b.Start
	})

	var kept []pii.Result
	for _, cand := range byPriority {
		contained := false
		for _, k := range kept {
			if k.EntityType == cand.EntityType &&
				k.Start <= cand.Start && cand.End <= k.End {
				contained = true
				break
			}
		}
		if !contained {
			kept = append(kept, cand)
		}
	}
	return kept
}
