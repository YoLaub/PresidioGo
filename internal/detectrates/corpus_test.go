package detectrates

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/YoLaub/PresidioGo/internal/checksum"
)

func digits(s string) string {
	return strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' || r >= 'A' && r <= 'Z' {
			return r
		}
		return -1
	}, s)
}

func TestCorpus_Deterministic(t *testing.T) {
	a, b := Corpus(42, 50), Corpus(42, 50)
	if !slices.EqualFunc(a, b, func(x, y Case) bool { return x.Text == y.Text && slices.Equal(x.Spans, y.Spans) }) {
		t.Fatal("same seed, different corpus")
	}
	if c := Corpus(43, 50); c[0].Text == a[0].Text && c[1].Text == a[1].Text {
		t.Error("another seed should give another corpus")
	}
}

func TestCorpus_SpansPointAtValues(t *testing.T) {
	// Offsets are in runes and each span is non-empty, inside the text and
	// disjoint from the others.
	for _, c := range Corpus(1, 300) {
		runes := []rune(c.Text)
		end := 0
		for _, s := range c.Spans {
			if s.Start < end || s.End <= s.Start || s.End > len(runes) {
				t.Fatalf("bad span %+v in %q", s, c.Text)
			}
			end = s.End
			v := string(runes[s.Start:s.End])
			if strings.TrimSpace(v) != v {
				t.Errorf("span %s %q has surrounding spaces", s.Type, v)
			}
		}
	}
}

func TestCorpus_CoversEveryType(t *testing.T) {
	seen := map[string]int{}
	for _, c := range Corpus(7, 400) {
		for _, s := range c.Spans {
			seen[s.Type]++
		}
	}
	for _, typ := range Types {
		if seen[typ] < 20 {
			t.Errorf("%s: %d occurrences in 400 cases, want >= 20", typ, seen[typ])
		}
	}
}

// values returns every value of the given type in a corpus.
func values(typ string, n int) []string {
	var out []string
	for _, c := range Corpus(3, n) {
		runes := []rune(c.Text)
		for _, s := range c.Spans {
			if s.Type == typ {
				out = append(out, string(runes[s.Start:s.End]))
			}
		}
	}
	return out
}

func TestGenerated_NIRKeysAreValid(t *testing.T) {
	for _, v := range values("FR_NIR", 300) {
		d := digits(v)
		if len(d) != 15 {
			t.Fatalf("NIR %q: %d characters", v, len(d))
		}
		body := strings.Replace(strings.Replace(d[:13], "2A", "19", 1), "2B", "18", 1)
		n, _ := strconv.ParseInt(body, 10, 64)
		key, _ := strconv.Atoi(d[13:])
		if key != int(97-n%97) {
			t.Errorf("NIR %q: bad key", v)
		}
	}
}

func TestGenerated_LuhnValues(t *testing.T) {
	for _, typ := range []string{"FR_SIREN", "FR_SIRET", "CREDIT_CARD"} {
		for _, v := range values(typ, 300) {
			if !checksum.Luhn(digits(v)) {
				t.Errorf("%s %q fails Luhn", typ, v)
			}
		}
	}
}

func TestGenerated_IBANMod97(t *testing.T) {
	for _, v := range values("IBAN_CODE", 300) {
		d := digits(v)
		if len(d) != 27 || !strings.HasPrefix(d, "FR") {
			t.Fatalf("IBAN %q", v)
		}
		re := d[4:] + d[:4]
		rem := 0
		for _, r := range re {
			if r >= 'A' {
				for _, c := range strconv.Itoa(int(r-'A') + 10) {
					rem = (rem*10 + int(c-'0')) % 97
				}
				continue
			}
			rem = (rem*10 + int(r-'0')) % 97
		}
		if rem != 1 {
			t.Errorf("IBAN %q: mod 97 = %d", v, rem)
		}
	}
}

func TestGenerated_PhonesInFictionRanges(t *testing.T) {
	// ARCEP reserves these blocks for fiction: no real subscriber.
	prefixes := []string{"0199", "0261", "0353", "0465", "0536", "0639"}
	for _, v := range values("FR_PHONE_NUMBER", 300) {
		d := digits(strings.Replace(v, "(0)", "", 1))
		if strings.HasPrefix(d, "33") {
			d = "0" + d[2:]
		}
		if len(d) != 10 || !slices.ContainsFunc(prefixes, func(p string) bool { return strings.HasPrefix(d, p) }) {
			t.Errorf("phone %q is outside the fiction ranges", v)
		}
	}
}

func TestGenerated_ReservedDomainsAndIPs(t *testing.T) {
	for _, v := range values("EMAIL_ADDRESS", 300) {
		if !strings.HasSuffix(v, "@example.com") && !strings.HasSuffix(v, "@example.org") && !strings.HasSuffix(v, "@example.net") {
			t.Errorf("email %q not on a reserved domain", v)
		}
	}
	for _, v := range values("IP_ADDRESS", 300) {
		if !strings.HasPrefix(v, "192.0.2.") && !strings.HasPrefix(v, "198.51.100.") && !strings.HasPrefix(v, "203.0.113.") {
			t.Errorf("IP %q not in a documentation range", v)
		}
	}
}
