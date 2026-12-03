// Package contextaware augmente le score des entités détectées quand des
// mots de contexte du recognizer apparaissent près de l'entité — portage du
// LemmaContextAwareEnhancer du fork (mode « substring », sans lemmatisation
// tant que le moteur NLP n'est pas branché).
package contextaware

import (
	"strings"

	"github.com/YoLaub/PresidioGo/pii"
	"github.com/YoLaub/PresidioGo/recognizer"
)

// ContextAware est implémenté par les recognizers qui déclarent des mots de
// contexte (PatternRecognizer via WithContextWords).
type ContextAware interface {
	ContextWords() []string
}

// Enhancer applique le boost contextuel. Valeurs par défaut du fork :
// facteur 0.35, score minimum avec contexte 0.4, fenêtre de 5 mots avant
// l'entité et 0 après. Les mots vides de spaCy (langue du recognizer) ne
// comptent pas dans la fenêtre, comme dans Presidio.
type Enhancer struct {
	similarityFactor    float64
	minScoreWithContext float64
	prefixCount         int
	suffixCount         int
}

// Option configure l'Enhancer.
type Option func(*Enhancer)

// WithSimilarityFactor change le boost appliqué (défaut 0.35).
func WithSimilarityFactor(f float64) Option {
	return func(e *Enhancer) { e.similarityFactor = f }
}

// WithWindow change la fenêtre de recherche en mots (défaut 5 avant, 0 après).
func WithWindow(before, after int) Option {
	return func(e *Enhancer) { e.prefixCount = before; e.suffixCount = after }
}

// New crée un Enhancer avec les valeurs par défaut du fork.
func New(opts ...Option) *Enhancer {
	e := &Enhancer{
		similarityFactor:    0.35,
		minScoreWithContext: 0.4,
		prefixCount:         5,
		suffixCount:         0,
	}
	for _, opt := range opts {
		opt(e)
	}
	return e
}

// Enhance retourne les résultats avec score éventuellement augmenté. Le
// recognizer d'origine est retrouvé via Explanation.Recognizer ; sans mots
// de contexte déclarés, le résultat est inchangé.
func (e *Enhancer) Enhance(text string, results []pii.Result, recognizers []recognizer.Recognizer) []pii.Result {
	type ctxInfo struct {
		words    []string
		language string
	}
	infos := make(map[string]ctxInfo, len(recognizers))
	for _, rec := range recognizers {
		if ca, ok := rec.(ContextAware); ok {
			infos[rec.Name()] = ctxInfo{ca.ContextWords(), rec.Language()}
		}
	}

	runes := []rune(text)
	tokens := map[string][]token{} // per language, built on first use
	out := make([]pii.Result, len(results))
	for i, r := range results {
		out[i] = r
		if r.Explanation == nil {
			continue
		}
		info := infos[r.Explanation.Recognizer]
		if len(info.words) == 0 {
			continue
		}
		toks, ok := tokens[info.language]
		if !ok {
			toks = tokenize(runes, info.language)
			tokens[info.language] = toks
		}
		window := e.window(runes, toks, info.language, r.Start)
		if !containsAny(window, info.words) {
			continue
		}
		boosted := r.Score + e.similarityFactor
		boosted = max(boosted, e.minScoreWithContext)
		boosted = min(boosted, pii.MaxScore)
		out[i].Score = boosted
		expl := *r.Explanation
		expl.ContextBoost = e.similarityFactor
		out[i].Explanation = &expl
	}
	return out
}

// window returns, lowercased, the context words around the entity starting
// at rune offset start, like Presidio's LemmaContextAwareEnhancer: from the
// entity's first token, walk back (then forward) and keep prefixCount+1
// (suffixCount+1) keywords, skipping stop words. The entity's own token is
// included, for a context word glued to it.
func (e *Enhancer) window(runes []rune, toks []token, lang string, start int) []string {
	idx := -1
	for i, t := range toks {
		if start < t.end {
			idx = i
			break
		}
	}
	if idx < 0 {
		return nil
	}
	var words []string
	collect := func(n, step int) {
		for i := idx; i >= 0 && i < len(toks) && n > 0; i += step {
			w := string(runes[toks[i].start:toks[i].end])
			if isKeyword(w, lang) {
				words = append(words, strings.ToLower(w))
				n--
			}
		}
	}
	collect(e.prefixCount+1, -1)
	collect(e.suffixCount+1, +1)
	return words
}

// containsAny reports whether a context word is a substring of one of the
// window's words (Presidio's "substring" mode, one word at a time).
func containsAny(window, words []string) bool {
	for _, w := range words {
		if w == "" {
			continue
		}
		lw := strings.ToLower(w)
		for _, k := range window {
			if strings.Contains(k, lw) {
				return true
			}
		}
	}
	return false
}
