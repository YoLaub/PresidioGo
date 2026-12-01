package generic

import (
	"context"
	"slices"
	"sync"

	"github.com/nyaruka/phonenumbers"

	"github.com/YoLaub/PresidioGo/internal/phonematch"
	"github.com/YoLaub/PresidioGo/nlp"
	"github.com/YoLaub/PresidioGo/pii"
)

const (
	phoneEntity = "PHONE_NUMBER"
	phoneName   = "PhoneRecognizer"
	phoneScore  = 0.4
)

// DefaultPhoneRegions are the regions searched by default, as in Presidio's
// PhoneRecognizer. A number written in international format (+CC…) is found
// whatever the region list.
var DefaultPhoneRegions = []string{"US", "GB", "DE", "FR", "IL", "IN", "CA", "BR"}

var phoneContext = []string{"phone", "number", "telephone", "cell", "cellphone", "mobile", "call"}

// PhoneLeniency is how strict the recognizer is when accepting a number.
// Presidio's leniencies 2 (STRICT_GROUPING) and 3 (EXACT_GROUPING) are not
// supported.
type PhoneLeniency int

const (
	// PhonePossible accepts numbers of a possible length, even if invalid.
	PhonePossible PhoneLeniency = PhoneLeniency(phonematch.Possible)
	// PhoneValid accepts valid numbers only (Presidio's default).
	PhoneValid PhoneLeniency = PhoneLeniency(phonematch.Valid)
)

// PhoneOption configures NewPhone.
type PhoneOption func(*PhoneRecognizer)

// WithPhoneRegions replaces the regions assumed for numbers written in
// national format (ISO 3166 codes, e.g. "FR").
func WithPhoneRegions(regions ...string) PhoneOption {
	return func(r *PhoneRecognizer) { r.regions = slices.Clone(regions) }
}

// WithPhoneLeniency sets the leniency (default PhoneValid).
func WithPhoneLeniency(l PhoneLeniency) PhoneOption {
	return func(r *PhoneRecognizer) { r.leniency = l }
}

// PhoneRecognizer detects multi-regional phone numbers (PHONE_NUMBER) using
// libphonenumber's matching rules, like Presidio's PhoneRecognizer.
type PhoneRecognizer struct {
	language string
	regions  []string
	leniency PhoneLeniency
}

// NewPhone returns a PHONE_NUMBER recognizer for the given language.
func NewPhone(language string, opts ...PhoneOption) *PhoneRecognizer {
	r := &PhoneRecognizer{
		language: language,
		regions:  slices.Clone(DefaultPhoneRegions),
		leniency: PhoneValid,
	}
	for _, opt := range opts {
		opt(r)
	}
	return r
}

// Name returns the recognizer name.
func (r *PhoneRecognizer) Name() string { return phoneName }

// SupportedEntities returns PHONE_NUMBER.
func (r *PhoneRecognizer) SupportedEntities() []string { return []string{phoneEntity} }

// Language returns the supported language.
func (r *PhoneRecognizer) Language() string { return r.language }

// ContextWords returns Presidio's phone context words.
func (r *PhoneRecognizer) ContextWords() []string { return slices.Clone(phoneContext) }

// Analyze searches text once per region and merges the matches: duplicates
// and spans contained in another one are dropped (Presidio's remove_duplicates).
// Regions are searched concurrently (parsing dominates the cost); results are
// merged in region order, so the output is deterministic.
func (r *PhoneRecognizer) Analyze(_ context.Context, text string, _ *nlp.Artifacts) ([]pii.Result, error) {
	perRegion := make([][]pii.Result, len(r.regions))
	var wg sync.WaitGroup
	for i, region := range r.regions {
		wg.Go(func() { perRegion[i] = r.analyzeRegion(text, region) })
	}
	wg.Wait()
	return removeContained(slices.Concat(perRegion...)), nil
}

func (r *PhoneRecognizer) analyzeRegion(text, region string) []pii.Result {
	matches := phonematch.Find(text, region, phonematch.Leniency(r.leniency))
	results := make([]pii.Result, 0, len(matches))
	for _, m := range matches {
		results = append(results, pii.Result{
			EntityType: phoneEntity,
			Start:      m.Start,
			End:        m.End,
			Score:      phoneScore,
			Explanation: &pii.Explanation{
				Recognizer:    phoneName,
				Pattern:       "Recognized as " + numberRegion(m.Raw, region) + " region phone number, using PhoneRecognizer",
				OriginalScore: phoneScore,
			},
		})
	}
	return results
}

// numberRegion returns the region of a number written in international
// format, or the region it was found with otherwise.
func numberRegion(raw, fallback string) string {
	num, err := phonenumbers.Parse(raw, "")
	if err != nil {
		return fallback
	}
	if region := phonenumbers.GetRegionCodeForNumber(num); region != "" {
		return region
	}
	return fallback
}

// removeContained sorts results by position and drops those equal to or
// contained in an earlier one with a score at least as high. For equal spans
// the first found (earliest region) is kept.
func removeContained(results []pii.Result) []pii.Result {
	slices.SortStableFunc(results, func(a, b pii.Result) int {
		if a.Start != b.Start {
			return a.Start - b.Start
		}
		return (b.End - b.Start) - (a.End - a.Start)
	})
	out := results[:0]
	for _, res := range results {
		if !slices.ContainsFunc(out, func(k pii.Result) bool {
			return k.Start <= res.Start && res.End <= k.End && res.Score <= k.Score
		}) {
			out = append(out, res)
		}
	}
	return out
}
