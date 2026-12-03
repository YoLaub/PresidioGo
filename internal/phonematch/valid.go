package phonematch

import (
	"regexp"
	"strconv"
	"strings"
	"sync"

	"github.com/nyaruka/phonenumbers"
)

// isValidNumber answers like phonenumbers.IsValidNumber, without its
// allocations: nyaruka rebuilds "^(?:" + pattern + ")$" (patterns run to
// kilobytes) for every number type it tests, only to look the compiled regex
// up in its cache, and runs each pattern twice. Here each pattern is compiled
// once, keyed by its metadata pointer. The logic is nyaruka's v1.8.1
// IsValidNumber -> GetRegionCodeForNumber -> IsValidNumberForRegion ->
// getNumberTypeHelper, reduced to "is the type known".
func isValidNumber(num *phonenumbers.PhoneNumber) bool {
	meta := loadMetadata()
	cc := int(num.GetCountryCode())
	nsn := nationalSignificantNumber(num)

	region := ""
	switch regions := phonenumbers.GetRegionCodesForCountryCode(cc); len(regions) {
	case 0:
	case 1:
		region = regions[0]
	default:
		for _, r := range regions {
			md := meta.regions[r]
			if md.GetLeadingDigits() != "" {
				if meta.regex(md.GetLeadingDigits(), "^(?:", ")").MatchString(nsn) {
					region = r
					break
				}
			} else if meta.knownType(nsn, md) {
				region = r
				break
			}
		}
	}

	var md *phonenumbers.PhoneMetadata
	if region == phonenumbers.REGION_CODE_FOR_NON_GEO_ENTITY {
		md = meta.nonGeo[cc]
	} else {
		md = meta.regions[region]
		if md != nil && cc != phonenumbers.GetCountryCodeForRegion(region) {
			return false
		}
	}
	return md != nil && meta.knownType(nsn, md)
}

// nationalSignificantNumber is phonenumbers.GetNationalSignificantNumber.
func nationalSignificantNumber(num *phonenumbers.PhoneNumber) string {
	digits := strconv.FormatUint(num.GetNationalNumber(), 10)
	zeros := int(num.GetNumberOfLeadingZeros())
	if !num.GetItalianLeadingZero() || zeros <= 0 {
		return digits
	}
	return strings.Repeat("0", min(zeros, phonenumbers.MAX_LENGTH_FOR_NSN)) + digits
}

type metadata struct {
	regions map[string]*phonenumbers.PhoneMetadata
	nonGeo  map[int]*phonenumbers.PhoneMetadata
	cache   sync.Map // pattern -> *regexp.Regexp
}

var loadMetadata = sync.OnceValue(func() *metadata {
	coll, err := phonenumbers.MetadataCollection()
	if err != nil {
		panic(err) // nyaruka panics on the same embedded data at init
	}
	m := &metadata{
		regions: make(map[string]*phonenumbers.PhoneMetadata),
		nonGeo:  make(map[int]*phonenumbers.PhoneMetadata),
	}
	for _, md := range coll.GetMetadata() {
		if md.GetId() == phonenumbers.REGION_CODE_FOR_NON_GEO_ENTITY {
			m.nonGeo[int(md.GetCountryCode())] = md
		} else {
			m.regions[md.GetId()] = md
		}
	}
	return m
})

type regexKey struct{ pattern, prefix string }

// regex returns prefix+pattern+suffix compiled, from the cache when it is
// there. The key holds the pattern string itself, which is shared with the
// metadata: looking it up allocates nothing.
func (m *metadata) regex(pattern, prefix, suffix string) *regexp.Regexp {
	key := regexKey{pattern, prefix}
	if re, ok := m.cache.Load(key); ok {
		return re.(*regexp.Regexp)
	}
	re := regexp.MustCompile(prefix + pattern + suffix)
	m.cache.Store(key, re)
	return re
}

// knownType reports whether getNumberTypeHelper would return anything but
// UNKNOWN: the general description matches, and so does one of the types.
func (m *metadata) knownType(nsn string, md *phonenumbers.PhoneMetadata) bool {
	if !m.matchesDesc(nsn, md.GetGeneralDesc()) {
		return false
	}
	for _, desc := range []*phonenumbers.PhoneNumberDesc{
		md.GetPremiumRate(), md.GetTollFree(), md.GetSharedCost(), md.GetVoip(),
		md.GetPersonalNumber(), md.GetPager(), md.GetUan(), md.GetVoicemail(),
		md.GetFixedLine(), md.GetMobile(),
	} {
		if m.matchesDesc(nsn, desc) {
			return true
		}
	}
	return false
}

// matchesDesc is nyaruka's isNumberMatchingDesc: the length is one of the
// possible lengths (when listed) and the whole number matches the pattern.
func (m *metadata) matchesDesc(nsn string, desc *phonenumbers.PhoneNumberDesc) bool {
	if lengths := desc.GetPossibleLength(); len(lengths) > 0 {
		found := false
		for _, l := range lengths {
			if int(l) == len(nsn) {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return m.regex(desc.GetNationalNumberPattern(), "^(?:", ")$").MatchString(nsn)
}
