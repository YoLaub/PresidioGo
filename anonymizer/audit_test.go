package anonymizer_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/YoLaub/PresidioGo/anonymizer"
	"github.com/YoLaub/PresidioGo/pii"
)

func TestAudit_CountsPerEntityAndOperator(t *testing.T) {
	text := "Marie Dupont, marie@example.com, Paul Martin"
	out, err := anonymizer.New().Anonymize(text, []pii.Result{
		res("PERSON", 0, 12, 0.85),
		res("EMAIL_ADDRESS", 14, 31, 1),
		res("PERSON", 33, 44, 0.85),
	}, map[string]anonymizer.Operator{"EMAIL_ADDRESS": anonymizer.Redact()})
	if err != nil {
		t.Fatal(err)
	}
	a := out.Audit()
	if a.Count != 3 || a.ByEntity["PERSON"] != 2 || a.ByEntity["EMAIL_ADDRESS"] != 1 {
		t.Errorf("Audit = %+v", a)
	}
	if a.ByOperator["replace"] != 2 || a.ByOperator["redact"] != 1 {
		t.Errorf("ByOperator = %v", a.ByOperator)
	}
}

func TestAudit_HoldsNoValueNorPosition(t *testing.T) {
	// The audit is meant for logs: it must not carry what it hides.
	text := "Marie Dupont <marie@example.com>"
	out, err := anonymizer.New().Pseudonymize(text, []pii.Result{
		res("PERSON", 0, 12, 0.85),
		res("EMAIL_ADDRESS", 14, 31, 1),
	}, anonymizer.NewVault())
	if err != nil {
		t.Fatal(err)
	}
	raw, err := json.Marshal(out.Audit())
	if err != nil {
		t.Fatal(err)
	}
	for _, leak := range []string{"Marie", "Dupont", "example.com", "PERSON_1", `"start"`, `"end"`} {
		if strings.Contains(string(raw), leak) {
			t.Errorf("audit %s contains %q", raw, leak)
		}
	}
	want := `{"count":2,"by_entity":{"EMAIL_ADDRESS":1,"PERSON":1},"by_operator":{"pseudonymize":2}}`
	if string(raw) != want {
		t.Errorf("audit = %s, want %s", raw, want)
	}
}

func TestAudit_EmptyResult(t *testing.T) {
	out, err := anonymizer.New().Anonymize("nothing here", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(out.Audit())
	if string(raw) != `{"count":0,"by_entity":{},"by_operator":{}}` {
		t.Errorf("audit = %s", raw)
	}
}

func TestAudit_Add(t *testing.T) {
	// Totals over many calls, for a periodic report.
	var total anonymizer.Audit
	for _, typ := range []string{"PERSON", "PERSON", "FR_NIR"} {
		out, err := anonymizer.New().Anonymize("abc", []pii.Result{res(typ, 0, 3, 1)}, nil)
		if err != nil {
			t.Fatal(err)
		}
		total.Add(out.Audit())
	}
	if total.Count != 3 || total.ByEntity["PERSON"] != 2 || total.ByEntity["FR_NIR"] != 1 || total.ByOperator["replace"] != 3 {
		t.Errorf("total = %+v", total)
	}
}
