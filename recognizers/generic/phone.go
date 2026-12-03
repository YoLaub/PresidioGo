package generic

import (
	"context"
	"slices"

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

// DefaultPhoneRegions returns a copy of the regions searched by default, as
// in Presidio's PhoneRecognizer. A number written in international format
// (+CC…) is found whatever the region list.
func DefaultPhoneRegions() []string { return slices.Clone(defaultPhoneRegions) }

var defaultPhoneRegions = []string{"US", "GB", "DE", "FR", "IL", "IN", "CA", "BR"}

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
		regions:  slices.Clone(defaultPhoneRegions),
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

// Analyze validates phone candidates for each region and merges the matches
// in region order so ties have deterministic explanations.
func (r *PhoneRecognizer) Analyze(_ context.Context, text string, _ *nlp.Artifacts) ([]pii.Result, error) {
	perRegion := phonematch.FindRegions(text, r.regions, phonematch.Leniency(r.leniency))
	type regionalMatch struct {
		phonematch.Match
		region string
	}
	total := 0
	for _, ms := range perRegion {
		total += len(ms)
	}
	matches := make([]regionalMatch, 0, total)
	for i, ms := range perRegion {
		for _, m := range ms {
			matches = append(matches, regionalMatch{m, r.regions[i]})
		}
	}
	slices.SortStableFunc(matches, func(a, b regionalMatch) int {
		if a.Start != b.Start {
			return a.Start - b.Start
		}
		return b.End - a.End
	})

	// Scores are equal. In start order (longest first on ties), a match
	// is contained exactly when its end has already been reached.
	var results []pii.Result
	lastEnd := 0
	for _, m := range matches {
		if m.End <= lastEnd {
			continue
		}
		lastEnd = m.End
		results = append(results, pii.Result{
			EntityType: phoneEntity,
			Start:      m.Start,
			End:        m.End,
			Score:      phoneScore,
			Explanation: &pii.Explanation{
				Recognizer:    phoneName,
				Pattern:       "Recognized as " + numberRegion(m.Raw, m.region) + " region phone number, using PhoneRecognizer",
				OriginalScore: phoneScore,
			},
		})
	}
	return results, nil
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
