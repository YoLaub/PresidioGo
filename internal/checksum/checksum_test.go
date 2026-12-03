package checksum

import "testing"

func TestLuhn(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want bool
	}{
		{"4012888888881881", true},
		{"5555555555554444", true},
		{"4012888888881882", false},
		{"40128888888818a1", false},
	} {
		if got := Luhn(tc.in); got != tc.want {
			t.Errorf("Luhn(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}
