package anonymizer_test

import (
	"strings"
	"testing"

	"github.com/YoLaub/PresidioGo/anonymizer"
	"github.com/YoLaub/PresidioGo/pii"
)

func res(entity string, start, end int, score float64) pii.Result {
	return pii.Result{EntityType: entity, Start: start, End: end, Score: score}
}

func TestAnonymize_ReplaceParDefaut(t *testing.T) {
	// Sans opérateur configuré : replace par <ENTITY_TYPE> (comportement Presidio).
	eng := anonymizer.New()
	out, err := eng.Anonymize("call 0601020304 now",
		[]pii.Result{res("PHONE_NUMBER", 5, 15, 0.7)}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if out.Text != "call <PHONE_NUMBER> now" {
		t.Errorf("Text = %q", out.Text)
	}
	if len(out.Items) != 1 || out.Items[0].Operator != "replace" {
		t.Errorf("Items = %+v", out.Items)
	}
}

func TestAnonymize_OperateurParEntiteEtDefault(t *testing.T) {
	eng := anonymizer.New()
	out, err := eng.Anonymize("mail info@presidio.site tel 0601020304",
		[]pii.Result{
			res("EMAIL_ADDRESS", 5, 23, 0.5),
			res("PHONE_NUMBER", 28, 38, 0.7),
		},
		map[string]anonymizer.Operator{
			"EMAIL_ADDRESS": anonymizer.Replace("<MAIL>"),
			"DEFAULT":       anonymizer.Redact(),
		})
	if err != nil {
		t.Fatal(err)
	}
	if out.Text != "mail <MAIL> tel " {
		t.Errorf("Text = %q", out.Text)
	}
}

func TestAnonymize_OffsetsRunes(t *testing.T) {
	// Les offsets d'entrée sont en runes ; les accents ne décalent rien.
	eng := anonymizer.New()
	text := "Prénom : José — email : info@presidio.site"
	out, err := eng.Anonymize(text,
		[]pii.Result{res("EMAIL_ADDRESS", 24, 42, 0.5)},
		map[string]anonymizer.Operator{"DEFAULT": anonymizer.Replace("<MAIL>")})
	if err != nil {
		t.Fatal(err)
	}
	if out.Text != "Prénom : José — email : <MAIL>" {
		t.Errorf("Text = %q", out.Text)
	}
	// Les items exposent les NOUVEAUX offsets (en runes) dans le texte de sortie.
	if len(out.Items) != 1 || out.Items[0].Start != 24 || out.Items[0].End != 30 {
		t.Errorf("Items = %+v", out.Items)
	}
}

func TestAnonymize_ChevauchementScoreLePlusHautGagne(t *testing.T) {
	eng := anonymizer.New()
	// URL contenue dans l'email : l'email (score plus haut) doit gagner,
	// une seule substitution.
	out, err := eng.Anonymize("contact: info@presidio.site",
		[]pii.Result{
			res("EMAIL_ADDRESS", 9, 27, 0.7),
			res("URL", 14, 27, 0.5),
		},
		map[string]anonymizer.Operator{"DEFAULT": anonymizer.Replace("<X>")})
	if err != nil {
		t.Fatal(err)
	}
	if out.Text != "contact: <X>" {
		t.Errorf("Text = %q", out.Text)
	}
	if len(out.Items) != 1 || out.Items[0].EntityType != "EMAIL_ADDRESS" {
		t.Errorf("Items = %+v", out.Items)
	}
}

func TestAnonymize_ChevauchementMemeScoreLePlusLongGagne(t *testing.T) {
	eng := anonymizer.New()
	out, err := eng.Anonymize("contact: info@presidio.site",
		[]pii.Result{
			res("URL", 14, 27, 0.5),
			res("EMAIL_ADDRESS", 9, 27, 0.5),
		},
		map[string]anonymizer.Operator{"DEFAULT": anonymizer.Replace("<X>")})
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Items) != 1 || out.Items[0].EntityType != "EMAIL_ADDRESS" {
		t.Errorf("le span le plus long doit gagner à score égal : %+v", out.Items)
	}
}

func TestMask(t *testing.T) {
	eng := anonymizer.New()
	out, err := eng.Anonymize("card 4012888888881881",
		[]pii.Result{res("CREDIT_CARD", 5, 21, 1.0)},
		map[string]anonymizer.Operator{"DEFAULT": anonymizer.Mask('*', 12, false)})
	if err != nil {
		t.Fatal(err)
	}
	if out.Text != "card ************1881" {
		t.Errorf("Text = %q", out.Text)
	}
}

func TestMask_FromEnd(t *testing.T) {
	eng := anonymizer.New()
	out, err := eng.Anonymize("card 4012888888881881",
		[]pii.Result{res("CREDIT_CARD", 5, 21, 1.0)},
		map[string]anonymizer.Operator{"DEFAULT": anonymizer.Mask('*', 4, true)})
	if err != nil {
		t.Fatal(err)
	}
	if out.Text != "card 401288888888****" {
		t.Errorf("Text = %q", out.Text)
	}
}

// Like Presidio's hash operator, Hash salts each entity with 32 random bytes,
// so equal values give different digests and short identifiers cannot be
// recovered by trying every possibility.
func TestHash_RandomSaltByDefault(t *testing.T) {
	eng := anonymizer.New()
	ops := map[string]anonymizer.Operator{"DEFAULT": anonymizer.Hash()}
	results := []pii.Result{res("EMAIL_ADDRESS", 2, 20, 0.5)}
	out1, err := eng.Anonymize("x info@presidio.site", results, ops)
	if err != nil {
		t.Fatal(err)
	}
	out2, err := eng.Anonymize("x info@presidio.site", results, ops)
	if err != nil {
		t.Fatal(err)
	}
	if out1.Text == out2.Text {
		t.Error("two hashes of the same value must differ (random salt)")
	}
	const unsalted = "x 3e66dc68d1f4cae7d398dcce076a0525ec69d053eb846a240416439e2e8258f4"
	if strings.Contains(out1.Text, "info@") || len(out1.Text) != len("x ")+64 || out1.Text == unsalted {
		t.Errorf("unexpected hash output %q", out1.Text)
	}
}

// HashWithSalt reproduces Presidio's hash with a user salt: sha256(text + salt),
// deterministic, for referential integrity across a dataset.
func TestHashWithSalt_MatchesPresidioFormula(t *testing.T) {
	op, err := anonymizer.HashWithSalt([]byte("0123456789abcdef"))
	if err != nil {
		t.Fatal(err)
	}
	const want = "x 7a60c6f11cf50d6dbd3e2de76ede6fe3d440a9f7d146d02d6244fab7a0b68a67"
	for range 2 {
		out, err := anonymizer.New().Anonymize("x info@presidio.site",
			[]pii.Result{res("EMAIL_ADDRESS", 2, 20, 0.5)}, map[string]anonymizer.Operator{"DEFAULT": op})
		if err != nil {
			t.Fatal(err)
		}
		if out.Text != want {
			t.Errorf("got %q, want %q", out.Text, want)
		}
	}
}

// Presidio rejects an empty salt or one shorter than 16 bytes (128 bits).
func TestHashWithSalt_RejectsShortSalt(t *testing.T) {
	for _, salt := range [][]byte{nil, []byte("only-15-bytes!!")} {
		if _, err := anonymizer.HashWithSalt(salt); err == nil {
			t.Errorf("salt of %d bytes must be rejected", len(salt))
		}
	}
}

func TestKeep(t *testing.T) {
	eng := anonymizer.New()
	out, err := eng.Anonymize("id 123",
		[]pii.Result{res("ID", 3, 6, 0.9)},
		map[string]anonymizer.Operator{"DEFAULT": anonymizer.Keep()})
	if err != nil {
		t.Fatal(err)
	}
	if out.Text != "id 123" {
		t.Errorf("Keep ne doit rien changer : %q", out.Text)
	}
	if len(out.Items) != 1 {
		t.Errorf("Keep doit quand même tracer l'item : %+v", out.Items)
	}
}

func TestCustom(t *testing.T) {
	eng := anonymizer.New()
	out, err := eng.Anonymize("bonjour José",
		[]pii.Result{res("PERSON", 8, 12, 0.85)},
		map[string]anonymizer.Operator{
			"DEFAULT": anonymizer.Custom("upper", func(v string) (string, error) {
				return strings.ToUpper(v), nil
			}),
		})
	if err != nil {
		t.Fatal(err)
	}
	if out.Text != "bonjour JOSÉ" {
		t.Errorf("Text = %q", out.Text)
	}
}

func TestEncryptDecrypt_RoundTrip(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef") // 32 octets → AES-256-GCM
	eng := anonymizer.New()

	enc, err := anonymizer.Encrypt(key)
	if err != nil {
		t.Fatal(err)
	}
	out, err := eng.Anonymize("mail info@presidio.site",
		[]pii.Result{res("EMAIL_ADDRESS", 5, 23, 0.5)},
		map[string]anonymizer.Operator{"DEFAULT": enc})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.Text, "info@") {
		t.Fatalf("PII encore présente : %q", out.Text)
	}

	dec, err := anonymizer.Decrypt(key)
	if err != nil {
		t.Fatal(err)
	}
	back, err := eng.Deanonymize(out.Text, out.Items,
		map[string]anonymizer.Operator{"DEFAULT": dec})
	if err != nil {
		t.Fatal(err)
	}
	if back.Text != "mail info@presidio.site" {
		t.Errorf("round-trip raté : %q", back.Text)
	}
}

func TestEncrypt_CleInvalide(t *testing.T) {
	if _, err := anonymizer.Encrypt([]byte("trop-courte")); err == nil {
		t.Error("clé de longueur invalide : erreur attendue")
	}
}

func BenchmarkAnonymizeDisjoint(b *testing.B) {
	const count = 1000
	text := strings.Repeat("é ", count)
	results := make([]pii.Result, count)
	for i := range results {
		results[i] = res("ID", 2*i, 2*i+1, 0.7)
	}
	engine := anonymizer.New()
	ops := map[string]anonymizer.Operator{"ID": anonymizer.Redact()}
	for b.Loop() {
		out, err := engine.Anonymize(text, results, ops)
		if err != nil || len(out.Items) != count {
			b.Fatalf("unexpected anonymization: %v", err)
		}
	}
}

func TestAnonymizeCustomUsesOriginalSpans(t *testing.T) {
	results := []pii.Result{res("A", 0, 1, 0.4), res("B", 2, 3, 0.8)}
	ops := map[string]anonymizer.Operator{
		"A": anonymizer.Custom("edit", func(string) (string, error) {
			results[1].Start = 0
			return "X", nil
		}),
	}
	out, err := anonymizer.New().Anonymize("a b", results, ops)
	if err != nil || out.Text != "X <B>" {
		t.Fatalf("unexpected result %+v, err %v", out, err)
	}
}
