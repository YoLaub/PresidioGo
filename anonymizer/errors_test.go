package anonymizer_test

import (
	"testing"

	"github.com/YoLaub/PresidioGo/anonymizer"
	"github.com/YoLaub/PresidioGo/pii"
)

func TestErrors_AreEnglish(t *testing.T) {
	if _, err := anonymizer.Encrypt([]byte("short")); err == nil || err.Error() != "anonymizer: the AES key must be 16, 24 or 32 bytes, got 5" {
		t.Errorf("Encrypt error = %v", err)
	}
	dec, _ := anonymizer.Decrypt(make([]byte, 16))
	_, err := anonymizer.New().Anonymize("abc", []pii.Result{{EntityType: "X", Start: 0, End: 3}},
		map[string]anonymizer.Operator{"X": dec})
	if err == nil || err.Error() != "anonymizer: operator decrypt on X: anonymizer: invalid base64: illegal base64 data at input byte 0" {
		t.Errorf("Decrypt error = %v", err)
	}
	_, err = anonymizer.New().Anonymize("abc", []pii.Result{{EntityType: "X", Start: 0, End: 9}}, nil)
	if err == nil || err.Error() != "anonymizer: offsets [0:9] out of range for a text of 3 runes" {
		t.Errorf("range error = %v", err)
	}
}
