package generic

// ibanMod97 checks the ISO 7064 mod 97-10 checksum of an IBAN (no spaces):
// the first 4 characters move to the end, letters count as 10..35, and the
// remainder modulo 97 must be 1.
func ibanMod97(iban string) bool {
	if len(iban) < 5 {
		return false
	}
	rearranged := iban[4:] + iban[:4]
	n := 0
	for i := 0; i < len(rearranged); i++ {
		c := rearranged[i]
		switch {
		case c >= '0' && c <= '9':
			n = (n*10 + int(c-'0')) % 97
		case c >= 'A' && c <= 'Z':
			v := int(c-'A') + 10
			n = (n*100 + v) % 97
		default:
			return false
		}
	}
	return n == 1
}
