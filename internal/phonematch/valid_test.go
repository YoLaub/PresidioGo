package phonematch

import (
	"math/rand/v2"
	"testing"

	"github.com/nyaruka/phonenumbers"
)

// TestIsValidNumber_AgreesWithLibrary checks isValidNumber against
// phonenumbers.IsValidNumber, which it replaces on the hot path: the example
// number of every region and type, every non-geographic entity, and random
// digit strings parsed from Presidio's default regions and in international
// format.
func TestIsValidNumber_AgreesWithLibrary(t *testing.T) {
	var nums []*phonenumbers.PhoneNumber
	types := []phonenumbers.PhoneNumberType{
		phonenumbers.FIXED_LINE, phonenumbers.MOBILE, phonenumbers.TOLL_FREE,
		phonenumbers.PREMIUM_RATE, phonenumbers.SHARED_COST, phonenumbers.VOIP,
		phonenumbers.PERSONAL_NUMBER, phonenumbers.PAGER, phonenumbers.UAN,
		phonenumbers.VOICEMAIL,
	}
	for region := range phonenumbers.GetSupportedRegions() {
		for _, typ := range types {
			if n := phonenumbers.GetExampleNumberForType(region, typ); n != nil {
				nums = append(nums, n)
			}
		}
	}
	for cc := range phonenumbers.GetSupportedGlobalNetworkCallingCodes() {
		if n := phonenumbers.GetExampleNumberForNonGeoEntity(cc); n != nil {
			nums = append(nums, n)
		}
	}
	examples := len(nums)
	rng := rand.New(rand.NewPCG(1, 2))
	regions := []string{"US", "GB", "DE", "FR", "IL", "IN", "CA", "BR", "IT", "ES"}
	for range 20000 {
		b := make([]byte, 4+rng.IntN(10))
		for i := range b {
			b[i] = byte('0' + rng.IntN(10))
		}
		s := string(b)
		if rng.IntN(3) == 0 {
			s = "+" + s
		} else if rng.IntN(2) == 0 {
			s = "0" + s
		}
		if n, err := phonenumbers.Parse(s, regions[rng.IntN(len(regions))]); err == nil {
			nums = append(nums, n)
		}
	}
	valid := 0
	for _, n := range nums {
		want := phonenumbers.IsValidNumber(n)
		if got := isValidNumber(n); got != want {
			t.Fatalf("+%d %d (zeros %d): got %v, want %v", n.GetCountryCode(), n.GetNationalNumber(),
				n.GetNumberOfLeadingZeros(), got, want)
		}
		if want {
			valid++
		}
	}
	if examples < 500 || valid < 2000 || valid == len(nums) {
		t.Fatalf("weak sample: %d examples, %d/%d valid", examples, valid, len(nums))
	}
	t.Logf("%d examples, %d/%d valid", examples, valid, len(nums))
}
