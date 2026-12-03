// Package checksum holds the check digit algorithms that several recognizer
// packages share.
package checksum

// Luhn reports whether digits (ASCII digits only, no separators) pass the
// Luhn mod 10 check used by card numbers, SIREN/SIRET and NPI.
func Luhn(digits string) bool {
	sum := 0
	double := false
	for i := len(digits) - 1; i >= 0; i-- {
		c := digits[i]
		if c < '0' || c > '9' {
			return false
		}
		d := int(c - '0')
		if double {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}
		sum += d
		double = !double
	}
	return sum%10 == 0
}
