// Package de provides the German PII recognizers ported from Presidio's
// predefined_recognizers/country_specific/germany (13 recognizers).
//
// Translation to RE2, checked against scripts/gen_de_truth.py:
//   - every pattern gets (?i): Presidio's engine passes IGNORECASE;
//   - Python's \d and \s are Unicode: \d becomes \p{Nd} and \s the exact set
//     of the regex module (pySpace); validators read any Nd digit;
//   - Python's IGNORECASE folds the dotless "ı" onto [A-Z], Go's (?i) does
//     not: full [A-Z] ranges list it explicitly;
//   - lookarounds (?<!\w) and (?!\w) next to a word character are \b; the "-"
//     of KFZ's (?<![\w-]) is recognizer.WithNotPrecededBy; PLZ's
//     (?!01000\b|99999\b) is a validator.
package de

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/YoLaub/PresidioGo/pii"
	"github.com/YoLaub/PresidioGo/recognizer"
)

// All returns the 13 German recognizers for the given language (Presidio
// registers them for "de").
func All(language string) []recognizer.Recognizer {
	return []recognizer.Recognizer{
		NewTaxID(language),
		NewTaxNumber(language),
		NewPassport(language),
		NewIDCard(language),
		NewSocialSecurity(language),
		NewHealthInsurance(language),
		NewKfz(language),
		NewHandelsregister(language),
		NewPlz(language),
		NewLanr(language),
		NewBsnr(language),
		NewVatID(language),
		NewFuehrerschein(language),
	}
}

// pySpace is \s of Python's regex module (V0), probed code point by code point.
const pySpace = `\t-\r \x{85}\x{a0}\x{1680}\x{2000}-\x{200a}\x{2028}\x{2029}\x{202f}\x{205f}\x{3000}`

// upper is [A-Z] under Python's IGNORECASE: it also matches "ı".
const upper = `A-Zı`

// re compiles a Presidio pattern written with \d for Unicode digits and \s
// for pySpace, adding the engine's IGNORECASE.
func re(pattern string) *regexp.Regexp {
	pattern = strings.NewReplacer(`\d`, `\p{Nd}`, `[\s`, `[`+pySpace, `\s`, `[`+pySpace+`]`, `[A-Z`, `[`+upper).Replace(pattern)
	return regexp.MustCompile(`(?i)` + pattern)
}

func pat(name, regex string, score float64) pii.Pattern {
	return pii.Pattern{Name: name, Regex: re(regex), Score: score}
}

func must(name, entity, language string, patterns []pii.Pattern, opts ...recognizer.Option) *recognizer.PatternRecognizer {
	r, err := recognizer.NewPattern(name, entity, language, patterns, opts...)
	if err != nil {
		panic(err)
	}
	return r
}

// digitValue returns the value of a Unicode decimal digit (category Nd), as
// Python's int() does: Nd digits come in contiguous runs from 0 to 9.
func digitValue(r rune) (int, bool) {
	if r >= '0' && r <= '9' {
		return int(r - '0'), true
	}
	if !unicode.Is(unicode.Nd, r) {
		return 0, false
	}
	zero := r
	for unicode.Is(unicode.Nd, zero-1) && r-(zero-1) <= 9 {
		zero--
	}
	return int(r-zero) % 10, true
}

// digits converts s to digit values; ok is false unless every rune is an Nd
// digit (Python's str.isdigit on the strings these patterns can match).
func digits(s string) (out []int, ok bool) {
	for _, r := range s {
		v, isDigit := digitValue(r)
		if !isDigit {
			return nil, false
		}
		out = append(out, v)
	}
	return out, len(out) > 0
}

// mod11x10 is ISO 7064 MOD 11,10 over ds, as Presidio computes it for the
// Steuer-IdNr. and the USt-IdNr.: the expected check digit.
func mod11x10(ds []int) int {
	product := 10
	for _, d := range ds {
		total := (d + product) % 10
		if total == 0 {
			total = 10
		}
		product = (total * 2) % 11
	}
	check := 11 - product
	if check == 10 {
		check = 0
	}
	return check
}

// NewTaxID detects the Steueridentifikationsnummer (DE_TAX_ID): 11 digits,
// no leading 0, no digit more than three times in the first ten, MOD 11,10.
func NewTaxID(language string) *recognizer.PatternRecognizer {
	return must("DeTaxIdRecognizer", "DE_TAX_ID", language,
		[]pii.Pattern{pat("Steueridentifikationsnummer (High)", `\b[1-9]\d{10}\b`, 0.5)},
		recognizer.WithValidate(func(m string) recognizer.Verdict {
			ds, ok := digits(m)
			if !ok || len(ds) != 11 || ds[0] == 0 {
				return recognizer.Invalid
			}
			var count [10]int
			for _, d := range ds[:10] {
				if count[d]++; count[d] > 3 {
					return recognizer.Invalid
				}
			}
			return recognizer.ValidIf(mod11x10(ds[:10]) == ds[10])
		}),
		recognizer.WithContextWords("steueridentifikationsnummer", "steuer-id", "steuerid",
			"steuerliche identifikationsnummer", "steuerliche identifikation",
			"persönliche identifikationsnummer", "steuer identifikation", "idnr", "steuer-idnr",
			"steuernummer", "bzst"))
}

// NewTaxNumber detects the Steuernummer (DE_TAX_NUMBER), ELSTER or with
// slashes; no checksum.
func NewTaxNumber(language string) *recognizer.PatternRecognizer {
	return must("DeTaxNumberRecognizer", "DE_TAX_NUMBER", language,
		[]pii.Pattern{
			pat("Steuernummer ELSTER (bundeseinheitlich, 13-stellig)", `\b(0[1-9]|1[0-6])\d{11}\b`, 0.5),
			pat("Steuernummer mit Schrägstrich (Bayern/BW: 3/3/5)", `\b\d{3}/\d{3}/\d{5}\b`, 0.4),
			pat("Steuernummer mit Schrägstrich (NW: 3/4/4 oder allgemein 2-3/3-4/4-5)",
				`\b\d{2,3}/\d{3,4}/\d{4,5}\b`, 0.2),
		},
		recognizer.WithContextWords("steuernummer", "steuer-nr", "steuer nr", "st.-nr", "st-nr",
			"finanzamt", "umsatzsteuer", "einkommensteuer", "körperschaftsteuer", "gewerbesteuer",
			"steuerveranlagung", "steuerbescheid"))
}

// icaoCheck validates the ICAO Doc 9303 check digit (weights 7, 3, 1; A=10)
// at position 9, as Presidio's passport and ID card recognizers do.
func icaoCheck(s string) bool {
	rs := []rune(s)
	last, ok := digitValue(rs[8])
	if !ok {
		return false
	}
	weights := [3]int{7, 3, 1}
	total := 0
	for i, c := range rs[:8] {
		var v int
		switch {
		case c >= '0' && c <= '9':
			v = int(c - '0')
		case c >= 'A' && c <= 'Z':
			v = int(c-'A') + 10
		default:
			if d, isDigit := digitValue(c); isDigit {
				v = d
			} else {
				return false
			}
		}
		total += v * weights[i%3]
	}
	return total%10 == last
}

const icaoPattern = `\b[CFGHJKLMNPRTVWXYZ][CFGHJKLMNPRTVWXYZ0-9]{7}[0-9]\b`

// NewPassport detects German passport numbers (DE_PASSPORT), ICAO check digit.
func NewPassport(language string) *recognizer.PatternRecognizer {
	return must("DePassportRecognizer", "DE_PASSPORT", language,
		[]pii.Pattern{pat("Reisepassnummer (Strict ICAO charset)", icaoPattern, 0.4)},
		recognizer.WithValidate(func(m string) recognizer.Verdict {
			m = strings.ToUpper(strings.TrimSpace(m))
			if len([]rune(m)) != 9 || strings.ContainsAny(string([]rune(m)[:8]), "ABDEIOQSU") {
				return recognizer.Invalid
			}
			return recognizer.ValidIf(icaoCheck(m))
		}),
		recognizer.WithContextWords("reisepass", "pass", "passnummer", "reisepassnummer", "passport",
			"passport number", "pass-nr", "dokumentennummer", "bundesrepublik deutschland",
			"ausweisdokument", "mrz"))
}

// NewIDCard detects Personalausweis numbers (DE_ID_CARD): the nPA format with
// its ICAO check digit, and the legacy "T + 8 digits" kept at pattern score.
func NewIDCard(language string) *recognizer.PatternRecognizer {
	return must("DeIdCardRecognizer", "DE_ID_CARD", language,
		[]pii.Pattern{
			pat("Personalausweisnummer nPA (ICAO charset + check digit)", icaoPattern, 0.4),
			pat("Personalausweisnummer alt (T + 8 Ziffern)", `\bT\d{8}\b`, 0.5),
		},
		recognizer.WithValidate(func(m string) recognizer.Verdict {
			m = strings.ToUpper(strings.TrimSpace(m))
			rs := []rune(m)
			if len(rs) != 9 {
				return recognizer.Invalid
			}
			if _, ok := digits(string(rs[1:])); rs[0] == 'T' && ok {
				return recognizer.Neutral
			}
			return recognizer.ValidIf(icaoCheck(m))
		}),
		recognizer.WithContextWords("personalausweis", "ausweis", "personalausweisnummer",
			"ausweisnummer", "ausweisdokument", "dokumentennummer", "seriennummer", "npa",
			"neuer personalausweis", "personalausweisgesetz", "pauwsg", "bundespersonalausweis",
			"identity card", "national id"))
}

// letterOrdinal returns Python's str(ord(c) - ord("A") + 1).zfill(2).
func letterOrdinal(c rune) string {
	s := strconv.Itoa(int(c - 'A' + 1))
	if len(s) < 2 {
		s = "0" + s
	}
	return s
}

// crossSumCheck sums the cross-sums of eff[i]*weights[i] (zip semantics:
// the shorter one bounds) and compares the total mod 10 to check.
func crossSumCheck(eff string, weights []int, check int) bool {
	ds, ok := digits(eff)
	if !ok {
		return false
	}
	total := 0
	for i := 0; i < len(ds) && i < len(weights); i++ {
		p := ds[i] * weights[i]
		total += p/10 + p%10
	}
	return total%10 == check
}

// NewSocialSecurity detects the Rentenversicherungsnummer (DE_SOCIAL_SECURITY),
// validated by the VKVV § 4 checksum and the birth day/month ranges.
func NewSocialSecurity(language string) *recognizer.PatternRecognizer {
	return must("DeSocialSecurityRecognizer", "DE_SOCIAL_SECURITY", language,
		[]pii.Pattern{
			pat("Rentenversicherungsnummer (Strict, with birth date structure)",
				`\b\d{2}(0[1-9]|[12]\d|3[01]|5[1-9]|[67]\d|8[01])(0[1-9]|1[0-2])\d{2}[A-Z]\d{2}[0-9]\b`, 0.5),
			pat("Rentenversicherungsnummer (Relaxed)", `\b\d{8}[A-Z]\d{3}\b`, 0.3),
		},
		recognizer.WithValidate(func(m string) recognizer.Verdict {
			rs := []rune(strings.ToUpper(strings.TrimSpace(m)))
			if len(rs) != 12 {
				return recognizer.Invalid
			}
			head, ok1 := digits(string(rs[:8]))
			tail, ok2 := digits(string(rs[9:]))
			if !ok1 || !ok2 || rs[8] < 'A' || rs[8] > 'Z' {
				return recognizer.Invalid
			}
			day, month := head[2]*10+head[3], head[4]*10+head[5]
			validDay := day >= 1 && day <= 31 || day >= 51 && day <= 81
			if !validDay || month < 1 || month > 12 {
				return recognizer.Invalid
			}
			eff := string(rs[:8]) + letterOrdinal(rs[8]) + string(rs[9:11])
			return recognizer.ValidIf(crossSumCheck(eff, []int{2, 1, 2, 5, 7, 1, 2, 1, 2, 1, 2, 1}, tail[2]))
		}),
		recognizer.WithContextWords("rentenversicherungsnummer", "sozialversicherungsnummer",
			"versicherungsnummer", "rvnr", "svnr", "sv-nummer", "rente", "rentenversicherung",
			"deutsche rentenversicherung", "drv", "sozialversicherung", "sozialversicherungsausweis",
			"rentenausweis"))
}

// NewHealthInsurance detects the Krankenversichertennummer (DE_HEALTH_INSURANCE),
// validated by the § 290 SGB V checksum.
func NewHealthInsurance(language string) *recognizer.PatternRecognizer {
	return must("DeHealthInsuranceRecognizer", "DE_HEALTH_INSURANCE", language,
		[]pii.Pattern{pat("Krankenversicherungsnummer KVNR (letter + 9 digits)", `\b[A-Z]\d{9}\b`, 0.3)},
		recognizer.WithValidate(func(m string) recognizer.Verdict {
			rs := []rune(strings.ToUpper(strings.TrimSpace(m)))
			if len(rs) != 10 || rs[0] < 'A' || rs[0] > 'Z' {
				return recognizer.Invalid
			}
			ds, ok := digits(string(rs[1:]))
			if !ok {
				return recognizer.Invalid
			}
			eff := letterOrdinal(rs[0]) + string(rs[1:9])
			return recognizer.ValidIf(crossSumCheck(eff, []int{1, 2, 1, 2, 1, 2, 1, 2, 1, 2}, ds[8]))
		}),
		recognizer.WithContextWords("krankenversicherungsnummer", "krankenversichertennummer",
			"versichertennummer", "kvnr", "krankenkasse", "krankenversicherung", "gesundheitskarte",
			"egk", "elektronische gesundheitskarte", "gkv", "gesetzliche krankenversicherung",
			"krankenversicherungsausweis", "versichertenausweis", "versichertenkarte", "aok", "tkk",
			"barmer", "dak"))
}

// NewKfz detects vehicle registration plates (DE_KFZ); no checksum.
func NewKfz(language string) *recognizer.PatternRecognizer {
	return must("DeKfzRecognizer", "DE_KFZ", language,
		[]pii.Pattern{
			pat("KFZ-Kennzeichen (mit Leerzeichen)", `\b[A-ZÄÖÜ]{1,3}\s[A-Z]{1,2}\s\d{1,4}[EH]?\b`, 0.3),
			pat("KFZ-Kennzeichen (mit Bindestrich)", `\b[A-ZÄÖÜ]{1,3}-[A-Z]{1,2}-\d{1,4}[EH]?\b`, 0.3),
			pat("KFZ-Kennzeichen (Bindestrich + Leerzeichen)", `\b[A-ZÄÖÜ]{1,3}-[A-Z]{1,2}\s\d{1,4}[EH]?\b`, 0.3),
			pat("KFZ-Kennzeichen (ASCII only, mit Leerzeichen)", `\b[A-Z]{1,3}\s[A-Z]{1,2}\s\d{1,4}[EH]?\b`, 0.2),
			pat("KFZ-Kennzeichen (ASCII only, Bindestrich + Leerzeichen)", `\b[A-Z]{1,3}-[A-Z]{1,2}\s\d{1,4}[EH]?\b`, 0.2),
		},
		recognizer.WithNotPrecededBy("-"),
		recognizer.WithContextWords("kennzeichen", "kfz-kennzeichen", "kraftfahrzeugkennzeichen",
			"nummernschild", "fahrzeugkennzeichen", "zulassung", "kfz", "fahrzeug", "auto", "pkw",
			"lkw", "fahrzeugschein", "fahrzeugbrief", "zulassungsbescheinigung", "amtliches kennzeichen"))
}

// NewHandelsregister detects commercial register numbers HRA/HRB
// (DE_HANDELSREGISTER); no checksum.
func NewHandelsregister(language string) *recognizer.PatternRecognizer {
	return must("DeHandelsregisterRecognizer", "DE_HANDELSREGISTER", language,
		[]pii.Pattern{pat("Handelsregisternummer HRA/HRB", `\bHR[AB]\s*\d{1,6}\b`, 0.5)},
		recognizer.WithContextWords("handelsregister", "handelsregisternummer", "amtsgericht",
			"registergericht", "hra", "hrb", "hr-nummer", "registerauszug", "handelsregistereintrag",
			"firma", "gesellschaft", "gmbh", "ag", "ug", "kg", "ohg", "einzelkaufmann",
			"einzelkauffrau", "handelsregisterblattnummer"))
}

// NewPlz detects postal codes (DE_PLZ) at a very low base score (0.05):
// context words are what make them actionable.
func NewPlz(language string) *recognizer.PatternRecognizer {
	return must("DePlzRecognizer", "DE_PLZ", language,
		[]pii.Pattern{pat("Postleitzahl (5 digits, very low base confidence – context required)",
			`\b(0[1-9]\d{3}|[1-9]\d{4})\b`, 0.05)},
		recognizer.WithValidate(func(m string) recognizer.Verdict {
			if m == "01000" || m == "99999" { // Presidio's (?!01000\b|99999\b)
				return recognizer.Invalid
			}
			return recognizer.Neutral
		}),
		recognizer.WithContextWords("plz", "postleitzahl", "postanschrift", "adresse", "wohnort",
			"ort", "wohnanschrift", "lieferadresse", "rechnungsadresse", "straße", "strasse",
			"hausnummer", "postfach", "bundesland", "gemeinde", "stadt", "dorf"))
}

// NewLanr detects the Lebenslange Arztnummer (DE_LANR), KBV check digit.
func NewLanr(language string) *recognizer.PatternRecognizer {
	return must("DeLanrRecognizer", "DE_LANR", language,
		[]pii.Pattern{pat("Lebenslange Arztnummer LANR (9 digits)", `\b\d{9}\b`, 0.3)},
		recognizer.WithValidate(func(m string) recognizer.Verdict {
			ds, ok := digits(strings.TrimSpace(m))
			if !ok || len(ds) != 9 {
				return recognizer.Invalid
			}
			weights := [6]int{4, 9, 4, 9, 4, 9}
			total := 0
			for i, w := range weights {
				total += ds[i] * w
			}
			return recognizer.ValidIf(ds[6] == (10-total%10)%10)
		}),
		recognizer.WithContextWords("arztnummer", "lanr", "lebenslange arztnummer", "arzt-nr",
			"arzt nr", "arzt-nummer", "vertragsarzt", "kassenarzt", "niedergelassener arzt", "kbv",
			"kassenärztliche vereinigung", "kv-nummer", "rezept", "verschreibung",
			"behandelnder arzt", "hausarzt", "facharzt"))
}

// NewBsnr detects the Betriebsstättennummer (DE_BSNR). It has no public
// checksum: only all-zero input is rejected, the rest keeps the 0.2 score.
func NewBsnr(language string) *recognizer.PatternRecognizer {
	return must("DeBsnrRecognizer", "DE_BSNR", language,
		[]pii.Pattern{pat("Betriebsstättennummer BSNR (9 digits)", `\b\d{9}\b`, 0.2)},
		recognizer.WithValidate(func(m string) recognizer.Verdict {
			m = strings.TrimSpace(m)
			if ds, ok := digits(m); !ok || len(ds) != 9 || m == "000000000" {
				return recognizer.Invalid
			}
			return recognizer.Neutral
		}),
		recognizer.WithContextWords("betriebsstättennummer", "betriebsstätten-nummer", "bsnr",
			"betriebsstätte", "praxisnummer", "arztpraxis", "praxis", "kassenärztliche vereinigung",
			"kv-nummer", "kv nummer", "praxisadresse", "praxisstandort", "nebenbetriebsstätte",
			"hauptbetriebsstätte", "behandlungsort", "vertragsarztpraxis"))
}

// vatStrip removes what Presidio's _NORMALIZATION_STRIP ([\s.\-]) removes.
var vatStrip = regexp.MustCompile(`[` + pySpace + `.\-]`)

// NewVatID detects the Umsatzsteuer-Identifikationsnummer (DE_VAT_ID). A
// passing MOD 11,10 raises it to the maximum score; a failing one keeps the
// pattern score (Presidio's default, non-strict mode).
func NewVatID(language string) *recognizer.PatternRecognizer {
	return must("DeVatIdRecognizer", "DE_VAT_ID", language,
		[]pii.Pattern{
			pat("Umsatzsteuer-Identifikationsnummer USt-IdNr. (DE + 9 digits)", `\bDE\d{9}\b`, 0.5),
			pat("Umsatzsteuer-Identifikationsnummer USt-IdNr. (with separators)",
				`\bDE[\s.\-]?\d{3}[\s.\-]?\d{3}[\s.\-]?\d{3}\b`, 0.4),
		},
		recognizer.WithValidate(func(m string) recognizer.Verdict {
			n := vatStrip.ReplaceAllString(strings.ToUpper(m), "")
			if !strings.HasPrefix(n, "DE") {
				return recognizer.Invalid
			}
			ds, ok := digits(n[2:])
			if !ok || len(ds) != 9 {
				return recognizer.Invalid
			}
			if mod11x10(ds[:8]) == ds[8] {
				return recognizer.Valid
			}
			return recognizer.Neutral
		}),
		recognizer.WithContextWords("umsatzsteuer-identifikationsnummer",
			"umsatzsteueridentifikationsnummer", "ust-idnr", "ust-id", "ustidnr", "umsatzsteuer-id",
			"mehrwertsteuer", "vat", "vat-id", "vat id", "steueridentifikation", "bzst",
			"bundeszentralamt für steuern", "finanzamt", "invoice", "rechnung"))
}

// NewFuehrerschein detects post-2013 driving licence numbers
// (DE_FUEHRERSCHEIN); the check character's formula is not public.
func NewFuehrerschein(language string) *recognizer.PatternRecognizer {
	return must("DeFuehrerscheinRecognizer", "DE_FUEHRERSCHEIN", language,
		[]pii.Pattern{pat("Führerscheinnummer (Post-2013 EU-Format, 11 Zeichen)", `\b[A-Z]{2}\d{8}[A-Z0-9]\b`, 0.35)},
		recognizer.WithContextWords("führerscheinnummer", "führerschein", "fahrerlaubnis",
			"fahrerlaubnisnummer", "fahrerlaubnisklasse", "führerscheininhaber", "fev", "kba",
			"kraftfahrt-bundesamt", "driving licence", "driving license", "driver's license",
			"licence number", "license number", "dokument nr", "dokument-nr", "feld 5"))
}
