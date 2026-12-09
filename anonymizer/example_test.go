package anonymizer_test

import (
	"encoding/json"
	"fmt"

	"github.com/YoLaub/PresidioGo/anonymizer"
	"github.com/YoLaub/PresidioGo/pii"
)

// Encrypt is reversible: Deanonymize with Decrypt and the same key gives the
// original text back. The key is 16, 24 or 32 bytes (AES-128, 192 or 256).
func ExampleEngine_Deanonymize() {
	key := []byte("0123456789abcdef0123456789abcdef") // load it from a secret store
	enc, _ := anonymizer.Encrypt(key)
	dec, _ := anonymizer.Decrypt(key)

	text := "Call 202-555-0143 today"
	results := []pii.Result{{EntityType: "PHONE_NUMBER", Start: 5, End: 17, Score: 0.75}}

	eng := anonymizer.New()
	out, _ := eng.Anonymize(text, results, map[string]anonymizer.Operator{"DEFAULT": enc})
	back, _ := eng.Deanonymize(out.Text, out.Items, map[string]anonymizer.Operator{"DEFAULT": dec})
	fmt.Println(out.Text != text, back.Text)
	// Output:
	// true Call 202-555-0143 today
}

// Overlapping results are resolved before substitution: the higher score
// wins, so the phone number is replaced once, as FR_PHONE_NUMBER.
func ExampleEngine_Anonymize() {
	text := "Tél. 01 99 00 12 34"
	results := []pii.Result{
		{EntityType: "PHONE_NUMBER", Start: 5, End: 19, Score: 0.40},
		{EntityType: "FR_PHONE_NUMBER", Start: 5, End: 19, Score: 0.75},
	}
	out, _ := anonymizer.New().Anonymize(text, results, nil)
	fmt.Println(out.Text)
	// Output:
	// Tél. <FR_PHONE_NUMBER>
}

// Pseudonymize before sending a text to an LLM, then Restore its answer: the
// same person keeps the same pseudonym, and the LLM never sees the values.
// Keep one vault per conversation.
func ExampleEngine_Pseudonymize() {
	vault := anonymizer.NewVault()
	text := "Marie Dupont asks: can Paul Martin call Marie Dupont back?"
	results := []pii.Result{
		{EntityType: "PERSON", Start: 0, End: 12, Score: 0.85},
		{EntityType: "PERSON", Start: 23, End: 34, Score: 0.85},
		{EntityType: "PERSON", Start: 40, End: 52, Score: 0.85},
	}
	out, _ := anonymizer.New().Pseudonymize(text, results, vault)
	fmt.Println(out.Text)

	answer := "Yes: <PERSON_2> will call <PERSON_1> tomorrow."
	fmt.Println(vault.Restore(answer))
	// Output:
	// <PERSON_1> asks: can <PERSON_2> call <PERSON_1> back?
	// Yes: Paul Martin will call Marie Dupont tomorrow.
}

// Audit tells what was masked without carrying the values: safe to log.
func ExampleResult_Audit() {
	text := "Marie Dupont, NIR 2 84 05 76 451 089 46"
	out, _ := anonymizer.New().Anonymize(text, []pii.Result{
		{EntityType: "PERSON", Start: 0, End: 12, Score: 0.85},
		{EntityType: "FR_NIR", Start: 18, End: 39, Score: 1},
	}, nil)
	raw, _ := json.Marshal(out.Audit())
	fmt.Println(string(raw))
	// Output:
	// {"count":2,"by_entity":{"FR_NIR":1,"PERSON":1},"by_operator":{"replace":2}}
}
