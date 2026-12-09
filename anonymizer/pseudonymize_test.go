package anonymizer_test

import (
	"bytes"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/YoLaub/PresidioGo/anonymizer"
	"github.com/YoLaub/PresidioGo/pii"
)

// find returns the rune span of the first occurrence of sub in text.
func find(t *testing.T, text, sub, entity string) pii.Result {
	t.Helper()
	i := strings.Index(text, sub)
	if i < 0 {
		t.Fatalf("%q not in %q", sub, text)
	}
	start := len([]rune(text[:i]))
	return res(entity, start, start+len([]rune(sub)), 0.85)
}

// findAll returns the rune spans of every occurrence of sub in text.
func findAll(text, sub, entity string) []pii.Result {
	var out []pii.Result
	off := 0
	for {
		i := strings.Index(text[off:], sub)
		if i < 0 {
			return out
		}
		start := len([]rune(text[:off+i]))
		out = append(out, res(entity, start, start+len([]rune(sub)), 0.85))
		off += i + len(sub)
	}
}

func TestPseudonymize_SameValueSameToken(t *testing.T) {
	text := "Marie Dupont a écrit à Paul Martin, puis Marie Dupont a rappelé."
	results := append(findAll(text, "Marie Dupont", "PERSON"), findAll(text, "Paul Martin", "PERSON")...)

	out, err := anonymizer.New().Pseudonymize(text, results, anonymizer.NewVault())
	if err != nil {
		t.Fatal(err)
	}
	want := "<PERSON_1> a écrit à <PERSON_2>, puis <PERSON_1> a rappelé."
	if out.Text != want {
		t.Errorf("Text = %q, want %q", out.Text, want)
	}
	if len(out.Items) != 3 || out.Items[0].Operator != "pseudonymize" {
		t.Errorf("Items = %+v", out.Items)
	}
}

func TestPseudonymize_CountersPerEntityType(t *testing.T) {
	text := "Paul Martin, paul@example.com"
	results := []pii.Result{
		find(t, text, "Paul Martin", "PERSON"),
		find(t, text, "paul@example.com", "EMAIL_ADDRESS"),
	}
	out, err := anonymizer.New().Pseudonymize(text, results, anonymizer.NewVault())
	if err != nil {
		t.Fatal(err)
	}
	if out.Text != "<PERSON_1>, <EMAIL_ADDRESS_1>" {
		t.Errorf("Text = %q", out.Text)
	}
}

func TestPseudonymize_SameValueDifferentTypes(t *testing.T) {
	// The type is part of the key: one string detected as two entity types
	// gets two tokens, so restoring never mixes types up.
	v := anonymizer.NewVault()
	eng := anonymizer.New()
	a, err := eng.Pseudonymize("Rose", []pii.Result{res("PERSON", 0, 4, 0.8)}, v)
	if err != nil {
		t.Fatal(err)
	}
	b, err := eng.Pseudonymize("Rose", []pii.Result{res("LOCATION", 0, 4, 0.8)}, v)
	if err != nil {
		t.Fatal(err)
	}
	if a.Text != "<PERSON_1>" || b.Text != "<LOCATION_1>" {
		t.Errorf("got %q and %q", a.Text, b.Text)
	}
}

func TestPseudonymize_StableAcrossCalls(t *testing.T) {
	// One vault per conversation: a name keeps its token from turn to turn.
	v := anonymizer.NewVault()
	eng := anonymizer.New()
	turn1 := "Bonjour, je suis Paul Martin."
	turn2 := "Paul Martin encore, avec Léa Petit."

	o1, err := eng.Pseudonymize(turn1, []pii.Result{find(t, turn1, "Paul Martin", "PERSON")}, v)
	if err != nil {
		t.Fatal(err)
	}
	o2, err := eng.Pseudonymize(turn2, []pii.Result{
		find(t, turn2, "Paul Martin", "PERSON"),
		find(t, turn2, "Léa Petit", "PERSON"),
	}, v)
	if err != nil {
		t.Fatal(err)
	}
	if o1.Text != "Bonjour, je suis <PERSON_1>." {
		t.Errorf("turn 1 = %q", o1.Text)
	}
	if o2.Text != "<PERSON_1> encore, avec <PERSON_2>." {
		t.Errorf("turn 2 = %q", o2.Text)
	}
	if v.Len() != 2 {
		t.Errorf("Len = %d, want 2", v.Len())
	}
}

func TestPseudonymize_OverlapsResolvedLikeAnonymize(t *testing.T) {
	text := "Tél. 01 99 00 12 34"
	results := []pii.Result{
		res("PHONE_NUMBER", 5, 19, 0.40),
		res("FR_PHONE_NUMBER", 5, 19, 0.75),
	}
	out, err := anonymizer.New().Pseudonymize(text, results, anonymizer.NewVault())
	if err != nil {
		t.Fatal(err)
	}
	if out.Text != "Tél. <FR_PHONE_NUMBER_1>" {
		t.Errorf("Text = %q", out.Text)
	}
}

func TestPseudonymize_NilVault(t *testing.T) {
	_, err := anonymizer.New().Pseudonymize("x", nil, nil)
	if err == nil {
		t.Fatal("want an error for a nil vault")
	}
}

func TestPseudonymize_BadOffsets(t *testing.T) {
	_, err := anonymizer.New().Pseudonymize("abc", []pii.Result{res("PERSON", 1, 9, 0.8)}, anonymizer.NewVault())
	if err == nil {
		t.Fatal("want an error for offsets out of range")
	}
}

// pseudonymized returns a vault holding Marie Dupont as <PERSON_1> and
// marie@example.com as <EMAIL_ADDRESS_1>.
func pseudonymized(t *testing.T) *anonymizer.Vault {
	t.Helper()
	text := "Marie Dupont <marie@example.com>"
	v := anonymizer.NewVault()
	_, err := anonymizer.New().Pseudonymize(text, []pii.Result{
		find(t, text, "Marie Dupont", "PERSON"),
		find(t, text, "marie@example.com", "EMAIL_ADDRESS"),
	}, v)
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestRestore_TokensAnywhere(t *testing.T) {
	// An LLM rewrites the text: tokens come back in any order, repeated,
	// glued to punctuation. Restore finds them by value, not by offset.
	v := pseudonymized(t)
	got := v.Restore("Écrire à <EMAIL_ADDRESS_1> (<PERSON_1>). Signé : <PERSON_1>!")
	want := "Écrire à marie@example.com (Marie Dupont). Signé : Marie Dupont!"
	if got != want {
		t.Errorf("Restore = %q, want %q", got, want)
	}
}

func TestRestore_UnknownTokensKept(t *testing.T) {
	v := pseudonymized(t)
	in := "<PERSON_2>, <PERSON_10>, <PERSON_1 >, <IBAN_CODE_1>, <PERSON_1"
	if got := v.Restore(in); got != in {
		t.Errorf("Restore = %q, want it unchanged", got)
	}
}

func TestRestore_NoTokenNoChange(t *testing.T) {
	v := pseudonymized(t)
	in := "a < b > c, <>, <<PERSON_1>>"
	want := "a < b > c, <>, <Marie Dupont>"
	if got := v.Restore(in); got != want {
		t.Errorf("Restore = %q, want %q", got, want)
	}
}

func TestVault_SealOpenRoundTrip(t *testing.T) {
	key := bytes.Repeat([]byte{7}, 32)
	v := pseudonymized(t)

	sealed, err := v.Seal(key)
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{"Marie Dupont", "marie@example.com", "PERSON_1"} {
		if bytes.Contains(sealed, []byte(secret)) {
			t.Errorf("sealed vault leaks %q", secret)
		}
	}

	opened, err := anonymizer.OpenVault(sealed, key)
	if err != nil {
		t.Fatal(err)
	}
	if got := opened.Restore("<PERSON_1>"); got != "Marie Dupont" {
		t.Errorf("Restore after Open = %q", got)
	}
	// Numbering goes on where it stopped; known values keep their token.
	text := "Paul Martin et Marie Dupont"
	out, err := anonymizer.New().Pseudonymize(text, []pii.Result{
		find(t, text, "Paul Martin", "PERSON"),
		find(t, text, "Marie Dupont", "PERSON"),
	}, opened)
	if err != nil {
		t.Fatal(err)
	}
	if out.Text != "<PERSON_2> et <PERSON_1>" {
		t.Errorf("Text = %q", out.Text)
	}
}

func TestVault_OpenRejectsWrongKeyAndTampering(t *testing.T) {
	key := bytes.Repeat([]byte{7}, 32)
	sealed, err := pseudonymized(t).Seal(key)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := anonymizer.OpenVault(sealed, bytes.Repeat([]byte{8}, 32)); err == nil {
		t.Error("want an error with the wrong key")
	}
	tampered := bytes.Clone(sealed)
	tampered[len(tampered)-1] ^= 1
	if _, err := anonymizer.OpenVault(tampered, key); err == nil {
		t.Error("want an error for a tampered vault")
	}
	if _, err := anonymizer.OpenVault(sealed[:5], key); err == nil {
		t.Error("want an error for a truncated vault")
	}
}

func TestVault_SealRejectsBadKey(t *testing.T) {
	if _, err := pseudonymized(t).Seal([]byte("short")); err == nil {
		t.Error("want an error for a 5-byte key")
	}
}

func TestVault_ConcurrentUse(t *testing.T) {
	// Run with -race. Concurrent requests of one conversation share a vault:
	// the same value must end up with a single token.
	v := anonymizer.NewVault()
	eng := anonymizer.New()
	var wg sync.WaitGroup
	for i := range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			text := fmt.Sprintf("Marie Dupont et user%d@example.com", i%5)
			_, err := eng.Pseudonymize(text, []pii.Result{
				res("PERSON", 0, 12, 0.8),
				res("EMAIL_ADDRESS", 16, len([]rune(text)), 0.8),
			}, v)
			if err != nil {
				t.Error(err)
			}
			_ = v.Restore("<PERSON_1>")
		}()
	}
	wg.Wait()
	if v.Len() != 6 {
		t.Errorf("Len = %d, want 6 (1 person + 5 emails)", v.Len())
	}
	if got := v.Restore("<PERSON_1>"); got != "Marie Dupont" {
		t.Errorf("Restore = %q", got)
	}
}
