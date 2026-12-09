package anonymizer

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"sync"

	"github.com/YoLaub/PresidioGo/pii"
)

// Vault maps the pseudonyms written by Engine.Pseudonymize (<PERSON_1>,
// <EMAIL_ADDRESS_2>...) to the original values. Use one vault per
// conversation or document set: a value keeps its pseudonym for as long as
// the vault lives, so a text sent to an LLM stays coherent from turn to turn
// and the answer can be restored with Restore.
//
// The vault holds the original values in memory. Seal encrypts it for
// storage. A Vault is safe for concurrent use.
//
// Pseudonymized text is still personal data under the GDPR for whoever holds
// the vault: this hides direct identifiers from a third party, it does not
// make the text anonymous.
type Vault struct {
	mu       sync.RWMutex
	byValue  map[vaultKey]string // (type, value) -> token
	byToken  map[string]string   // token -> value
	counters map[string]int      // type -> last number used
	entries  []vaultEntry        // insertion order, for Seal
}

type vaultKey struct{ entityType, value string }

type vaultEntry struct {
	Type  string `json:"t"`
	Value string `json:"v"`
	N     int    `json:"n"`
}

// NewVault returns an empty vault.
func NewVault() *Vault {
	return &Vault{
		byValue:  map[vaultKey]string{},
		byToken:  map[string]string{},
		counters: map[string]int{},
	}
}

// Len returns the number of distinct values in the vault.
func (v *Vault) Len() int {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return len(v.entries)
}

// token returns the pseudonym of value, creating it on first sight. The
// match is exact: "06 12 34 56 78" and "0612345678" get two pseudonyms.
func (v *Vault) token(entityType, value string) string {
	k := vaultKey{entityType, value}
	v.mu.RLock()
	tok, ok := v.byValue[k]
	v.mu.RUnlock()
	if ok {
		return tok
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	if tok, ok := v.byValue[k]; ok {
		return tok
	}
	v.counters[entityType]++
	v.add(vaultEntry{Type: entityType, Value: value, N: v.counters[entityType]})
	return v.byValue[k]
}

// add records e; the caller holds the write lock.
func (v *Vault) add(e vaultEntry) {
	tok := "<" + e.Type + "_" + strconv.Itoa(e.N) + ">"
	v.byValue[vaultKey{e.Type, e.Value}] = tok
	v.byToken[tok] = e.Value
	v.entries = append(v.entries, e)
}

// tokenRe matches anything shaped like a pseudonym; Restore only replaces
// the ones the vault knows.
var tokenRe = regexp.MustCompile(`<[^<>\s]+>`)

// Restore replaces every pseudonym of the vault found in text with its
// original value, wherever it is: an LLM answer moves, repeats and drops
// pseudonyms, so offsets from Pseudonymize would not apply. Pseudonyms the
// vault does not know, and the rest of the text, are left as they are.
func (v *Vault) Restore(text string) string {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return tokenRe.ReplaceAllStringFunc(text, func(tok string) string {
		if value, ok := v.byToken[tok]; ok {
			return value
		}
		return tok
	})
}

// sealMagic prefixes a sealed vault and names its format version.
var sealMagic = []byte("PGVAULT1")

// Seal encrypts the vault with AES-GCM (key of 16, 24 or 32 bytes) for
// storage, for instance between two requests of a stateless proxy. Keep the
// key in a secret store: with it, the sealed vault gives back every value.
func (v *Vault) Seal(key []byte) ([]byte, error) {
	gcm, err := newGCM(key)
	if err != nil {
		return nil, err
	}
	v.mu.RLock()
	plain, err := json.Marshal(v.entries)
	v.mu.RUnlock()
	if err != nil {
		return nil, fmt.Errorf("anonymizer: sealing the vault: %w", err)
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, fmt.Errorf("anonymizer: sealing the vault: %w", err)
	}
	out := append(bytes.Clone(sealMagic), nonce...)
	return gcm.Seal(out, nonce, plain, sealMagic), nil
}

// OpenVault decrypts a vault written by Seal with the same key. Numbering
// goes on where it stopped.
func OpenVault(sealed, key []byte) (*Vault, error) {
	gcm, err := newGCM(key)
	if err != nil {
		return nil, err
	}
	if !bytes.HasPrefix(sealed, sealMagic) || len(sealed) < len(sealMagic)+gcm.NonceSize() {
		return nil, errors.New("anonymizer: not a sealed vault")
	}
	rest := sealed[len(sealMagic):]
	plain, err := gcm.Open(nil, rest[:gcm.NonceSize()], rest[gcm.NonceSize():], sealMagic)
	if err != nil {
		return nil, fmt.Errorf("anonymizer: opening the vault: %w", err)
	}
	var entries []vaultEntry
	if err := json.Unmarshal(plain, &entries); err != nil {
		return nil, fmt.Errorf("anonymizer: opening the vault: %w", err)
	}
	v := NewVault()
	for _, e := range entries {
		v.add(e)
		v.counters[e.Type] = max(v.counters[e.Type], e.N)
	}
	return v, nil
}

// Pseudonymize replaces each entity of results with a numbered pseudonym
// from vault: the same value of the same type always gets the same
// pseudonym (<PERSON_1>), a new value the next number. Overlaps are resolved
// as in Anonymize. Restore reverses it on any text, such as an LLM answer.
func (e *Engine) Pseudonymize(text string, results []pii.Result, vault *Vault) (*Result, error) {
	if vault == nil {
		return nil, errors.New("anonymizer: a vault is required (NewVault)")
	}
	operators := make(map[string]Operator, len(results))
	for _, r := range results {
		if _, ok := operators[r.EntityType]; ok {
			continue
		}
		entityType := r.EntityType
		operators[entityType] = funcOperator{"pseudonymize", func(value string) (string, error) {
			return vault.token(entityType, value), nil
		}}
	}
	return e.Anonymize(text, results, operators)
}
