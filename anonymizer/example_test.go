package anonymizer_test

import (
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
