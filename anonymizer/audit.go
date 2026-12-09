package anonymizer

// Audit counts what an anonymization changed, per entity type and per
// operator. It holds no value, no pseudonym and no position, so it can go to
// logs or to a report for the data protection officer. Its JSON form has
// stable keys.
type Audit struct {
	Count      int            `json:"count"`
	ByEntity   map[string]int `json:"by_entity"`
	ByOperator map[string]int `json:"by_operator"`
}

// Audit summarizes the items of r.
func (r *Result) Audit() Audit {
	a := Audit{ByEntity: map[string]int{}, ByOperator: map[string]int{}}
	for _, it := range r.Items {
		a.Count++
		a.ByEntity[it.EntityType]++
		a.ByOperator[it.Operator]++
	}
	return a
}

// Add adds the counts of b to a, to total many calls.
func (a *Audit) Add(b Audit) {
	if a.ByEntity == nil {
		a.ByEntity = map[string]int{}
	}
	if a.ByOperator == nil {
		a.ByOperator = map[string]int{}
	}
	a.Count += b.Count
	for k, n := range b.ByEntity {
		a.ByEntity[k] += n
	}
	for k, n := range b.ByOperator {
		a.ByOperator[k] += n
	}
}
