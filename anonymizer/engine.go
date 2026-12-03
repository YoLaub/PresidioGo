package anonymizer

import (
	"fmt"
	"slices"
	"sort"

	"github.com/YoLaub/PresidioGo/pii"
)

// Item describes one substitution: offsets (in runes) IN THE OUTPUT TEXT,
// original entity and operator applied.
type Item struct {
	EntityType string
	Start      int
	End        int
	Operator   string
}

// Result is the output of an anonymization.
type Result struct {
	Text  string
	Items []Item
}

// Engine applies operators to detected entities.
type Engine struct{}

// New creates an anonymization engine.
func New() *Engine {
	return &Engine{}
}

// Anonymize replaces each entity of results in text with the output of its
// operator. The operator is picked by entity type, else "DEFAULT", else
// Replace("<ENTITY_TYPE>"). Overlaps are resolved before substitution:
// highest score first, then longest span.
func (e *Engine) Anonymize(text string, results []pii.Result, operators map[string]Operator) (*Result, error) {
	kept := resolveConflicts(results)

	runes := []rune(text)
	out := make([]rune, 0, len(runes))
	var items []Item
	cursor := 0

	for _, r := range kept {
		if r.Start < 0 || r.End > len(runes) || r.Start > r.End {
			return nil, fmt.Errorf("anonymizer: offsets hors bornes [%d:%d] pour un texte de %d runes",
				r.Start, r.End, len(runes))
		}
		op := pickOperator(operators, r.EntityType)
		replaced, err := op.Operate(string(runes[r.Start:r.End]))
		if err != nil {
			return nil, fmt.Errorf("anonymizer: opérateur %s sur %s : %w", op.Name(), r.EntityType, err)
		}
		out = append(out, runes[cursor:r.Start]...)
		newStart := len(out)
		out = append(out, []rune(replaced)...)
		items = append(items, Item{
			EntityType: r.EntityType,
			Start:      newStart,
			End:        len(out),
			Operator:   op.Name(),
		})
		cursor = r.End
	}
	out = append(out, runes[cursor:]...)

	return &Result{Text: string(out), Items: items}, nil
}

// Deanonymize applies operators (typically Decrypt) to the items of a
// previous anonymization, with offsets in text.
func (e *Engine) Deanonymize(text string, items []Item, operators map[string]Operator) (*Result, error) {
	results := make([]pii.Result, len(items))
	for i, it := range items {
		results[i] = pii.Result{
			EntityType: it.EntityType,
			Start:      it.Start,
			End:        it.End,
			Score:      pii.MaxScore,
		}
	}
	return e.Anonymize(text, results, operators)
}

func pickOperator(operators map[string]Operator, entityType string) Operator {
	if op, ok := operators[entityType]; ok {
		return op
	}
	if op, ok := operators["DEFAULT"]; ok {
		return op
	}
	return Replace("<" + entityType + ">")
}

// resolveConflicts keeps, among overlapping results, the one with the
// highest score (then the longest, then the leftmost), and returns the kept
// results sorted by position.
func resolveConflicts(results []pii.Result) []pii.Result {
	// Custom operators may modify the caller's slice during a
	// substitution. Keep a snapshot of the spans.
	byPriority := slices.Clone(results)
	if sortedDisjoint(byPriority) {
		return byPriority
	}
	sort.SliceStable(byPriority, func(i, j int) bool {
		a, b := byPriority[i], byPriority[j]
		if a.Score != b.Score {
			return a.Score > b.Score
		}
		if la, lb := a.End-a.Start, b.End-b.Start; la != lb {
			return la > lb
		}
		return a.Start < b.Start
	})

	var kept []pii.Result
	for _, cand := range byPriority {
		conflict := false
		for _, k := range kept {
			if cand.Start < k.End && k.Start < cand.End {
				conflict = true
				break
			}
		}
		if !conflict {
			kept = append(kept, cand)
		}
	}
	sort.Slice(kept, func(i, j int) bool { return kept[i].Start < kept[j].Start })
	return kept
}

// Only non-empty, disjoint spans have an unambiguous order.
func sortedDisjoint(results []pii.Result) bool {
	end := 0
	for _, r := range results {
		if r.Start < end || r.End <= r.Start {
			return false
		}
		end = r.End
	}
	return true
}
