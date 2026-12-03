// Package registry holds the active recognizers and filters them by
// language and entity.
package registry

import (
	"slices"
	"sync"

	"github.com/YoLaub/PresidioGo/recognizer"
)

// Registry holds the registered recognizers. Safe for concurrent use.
type Registry struct {
	mu          sync.RWMutex
	recognizers []recognizer.Recognizer
}

// New creates an empty registry.
func New() *Registry {
	return &Registry{}
}

// Add registers a recognizer.
func (r *Registry) Add(rec recognizer.Recognizer) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.recognizers = append(r.recognizers, rec)
}

// Remove removes the recognizer with this name.
func (r *Registry) Remove(name string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.recognizers = slices.DeleteFunc(r.recognizers, func(rec recognizer.Recognizer) bool {
		return rec.Name() == name
	})
}

// Get returns the recognizers of the given language. When entities are
// given, only the recognizers supporting at least one of them are returned.
func (r *Registry) Get(language string, entities ...string) []recognizer.Recognizer {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var out []recognizer.Recognizer
	for _, rec := range r.recognizers {
		if rec.Language() != language {
			continue
		}
		if len(entities) > 0 && !supportsAny(rec, entities) {
			continue
		}
		out = append(out, rec)
	}
	return out
}

// SupportedEntities returns the distinct entities supported for a language.
func (r *Registry) SupportedEntities(language string) []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var out []string
	for _, rec := range r.recognizers {
		if rec.Language() != language {
			continue
		}
		for _, e := range rec.SupportedEntities() {
			if !slices.Contains(out, e) {
				out = append(out, e)
			}
		}
	}
	return out
}

func supportsAny(rec recognizer.Recognizer, entities []string) bool {
	for _, e := range rec.SupportedEntities() {
		if slices.Contains(entities, e) {
			return true
		}
	}
	return false
}
