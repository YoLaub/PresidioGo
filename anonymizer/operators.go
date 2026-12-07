// Package anonymizer replaces detected PII entities with the output of
// operators (replace, mask, hash, encrypt...), resolving overlaps between
// entities.
package anonymizer

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
)

// Operator transforms the value of a detected entity.
type Operator interface {
	Name() string
	Operate(value string) (string, error)
}

type funcOperator struct {
	name string
	fn   func(string) (string, error)
}

func (o funcOperator) Name() string                         { return o.name }
func (o funcOperator) Operate(value string) (string, error) { return o.fn(value) }

// Replace replaces the entity with a fixed value.
func Replace(newValue string) Operator {
	return funcOperator{"replace", func(string) (string, error) { return newValue, nil }}
}

// Redact removes the entity from the text.
func Redact() Operator {
	return funcOperator{"redact", func(string) (string, error) { return "", nil }}
}

// Keep leaves the entity as it is (but records it in the items).
func Keep() Operator {
	return funcOperator{"keep", func(v string) (string, error) { return v, nil }}
}

// Custom applies a function provided by the caller.
func Custom(name string, fn func(string) (string, error)) Operator {
	return funcOperator{name, fn}
}

// Mask hides charsToMask characters (runes) with maskChar, from the start
// or from the end. If charsToMask exceeds the length, everything is masked.
func Mask(maskChar rune, charsToMask int, fromEnd bool) Operator {
	return funcOperator{"mask", func(v string) (string, error) {
		runes := []rune(v)
		n := min(charsToMask, len(runes))
		start := 0
		if fromEnd {
			start = len(runes) - n
		}
		for i := start; i < start+n; i++ {
			runes[i] = maskChar
		}
		return string(runes), nil
	}}
}

// Hash replaces the entity with the hex SHA-256 of the value followed by 32
// random bytes drawn for each entity, like Presidio's hash operator: equal
// values give different digests, and short identifiers (phone, NIR) cannot
// be recovered by trying every possibility. Use HashWithSalt when equal
// values must map to the same digest.
func Hash() Operator {
	return funcOperator{"hash", func(v string) (string, error) {
		salt := make([]byte, 32)
		if _, err := rand.Read(salt); err != nil {
			return "", fmt.Errorf("anonymizer: hash salt: %w", err)
		}
		return saltedSHA256(v, salt), nil
	}}
}

// HashWithSalt replaces the entity with the hex SHA-256 of the value followed
// by salt, as Presidio does with a user salt. The digest is deterministic, which
// keeps referential integrity across a dataset; keep the salt secret, since
// anyone holding it can test candidate values. Like Presidio, it rejects a salt
// shorter than 16 bytes (128 bits).
func HashWithSalt(salt []byte) (Operator, error) {
	if len(salt) < 16 {
		return nil, fmt.Errorf("anonymizer: hash salt must be at least 16 bytes (128 bits), got %d", len(salt))
	}
	salt = append([]byte(nil), salt...)
	return funcOperator{"hash", func(v string) (string, error) {
		return saltedSHA256(v, salt), nil
	}}, nil
}

func saltedSHA256(value string, salt []byte) string {
	sum := sha256.Sum256(append([]byte(value), salt...))
	return hex.EncodeToString(sum[:])
}

func newGCM(key []byte) (cipher.AEAD, error) {
	switch len(key) {
	case 16, 24, 32:
	default:
		return nil, fmt.Errorf("anonymizer: the AES key must be 16, 24 or 32 bytes, got %d", len(key))
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

// Encrypt encrypts the entity with AES-GCM; output base64(nonce||ciphertext).
// Reversible with Decrypt and the same key.
func Encrypt(key []byte) (Operator, error) {
	gcm, err := newGCM(key)
	if err != nil {
		return nil, err
	}
	return funcOperator{"encrypt", func(v string) (string, error) {
		nonce := make([]byte, gcm.NonceSize())
		if _, err := rand.Read(nonce); err != nil {
			return "", err
		}
		sealed := gcm.Seal(nonce, nonce, []byte(v), nil)
		return base64.StdEncoding.EncodeToString(sealed), nil
	}}, nil
}

// Decrypt reverses Encrypt (same key).
func Decrypt(key []byte) (Operator, error) {
	gcm, err := newGCM(key)
	if err != nil {
		return nil, err
	}
	return funcOperator{"decrypt", func(v string) (string, error) {
		raw, err := base64.StdEncoding.DecodeString(v)
		if err != nil {
			return "", fmt.Errorf("anonymizer: invalid base64: %w", err)
		}
		if len(raw) < gcm.NonceSize() {
			return "", errors.New("anonymizer: encrypted data is truncated")
		}
		plain, err := gcm.Open(nil, raw[:gcm.NonceSize()], raw[gcm.NonceSize():], nil)
		if err != nil {
			return "", fmt.Errorf("anonymizer: decryption failed: %w", err)
		}
		return string(plain), nil
	}}, nil
}
