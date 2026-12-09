// Package detectrates measures how much personal data PresidioGo masks in
// French text. It generates a synthetic corpus (fictional values with valid
// checksums, reserved phone ranges, documentation IPs and domains) from
// everyday templates, runs the analyzer, and counts, per entity type, the
// values fully masked, partly masked (a leak) and missed, plus the
// detections on text that holds no personal data.
//
// Templates are written by hand: the rates are a reference point for a DPIA,
// not a promise on real text, which is messier.
package detectrates

import (
	"fmt"
	"math/rand/v2"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/YoLaub/PresidioGo/internal/checksum"
)

// Span is an expected entity, offsets in runes.
type Span struct {
	Type       string
	Start, End int
}

// Case is one text of the corpus with its expected entities, sorted.
type Case struct {
	Text  string
	Spans []Span
}

// Types lists the measured entity types, in report order.
var Types = []string{
	"PERSON", "LOCATION", "EMAIL_ADDRESS", "FR_PHONE_NUMBER", "FR_NIR",
	"FR_SIREN", "FR_SIRET", "IBAN_CODE", "CREDIT_CARD", "FR_LICENSE_PLATE",
	"IP_ADDRESS",
}

// templates mix labelled values ("SIRET 123...") and bare ones. {ORDER},
// {REF} and {AMOUNT} are numbers that are not personal data: they measure
// false positives.
var templates = []string{
	"Bonjour {PERSON}, votre dossier est bien reçu. Merci de confirmer votre numéro de sécurité sociale : {FR_NIR}.",
	"De : {PERSON} <{EMAIL_ADDRESS}>\nObjet : remboursement\nMon IBAN est {IBAN_CODE}, merci d'avance.",
	"Facture {REF} : le fournisseur, SIRET {FR_SIRET}, demande un règlement de {AMOUNT} €.",
	"Le véhicule immatriculé {FR_LICENSE_PLATE} appartient à {PERSON}, domicilié à {LOCATION}.",
	"Rappelle-moi au {FR_PHONE_NUMBER} avant 18 h, sinon écris à {EMAIL_ADDRESS}.",
	"Paiement refusé pour la carte {CREDIT_CARD} (commande {ORDER}).",
	"Connexion suspecte depuis {IP_ADDRESS} sur le compte de {PERSON}.",
	"{PERSON} a déménagé à {LOCATION} ; nouveau portable : {FR_PHONE_NUMBER}.",
	"Entreprise inscrite au RCS de {LOCATION} sous le numéro {FR_SIREN}.",
	"Ci-joint l'attestation de {PERSON} ({FR_NIR}).",
	"Merci de virer {AMOUNT} € sur {IBAN_CODE} au nom de {PERSON}.",
	"Ticket {REF} : l'utilisateur {EMAIL_ADDRESS} ne peut plus se connecter depuis {IP_ADDRESS}.",
	"Ordonnance pour {PERSON}, né à {LOCATION}, assuré n° {FR_NIR}.",
	"Contact chantier : {PERSON}, {FR_PHONE_NUMBER}, camionnette {FR_LICENSE_PLATE}.",
	"CB {CREDIT_CARD} expirée, merci de la mettre à jour avant la commande {ORDER}.",
	"Réunion avec {PERSON} et {PERSON} à {LOCATION} le mois prochain.",
	"Commande {ORDER} expédiée, colis {REF}, total {AMOUNT} €.",
	"Numéro client {ORDER}, à rappeler au {FR_PHONE_NUMBER}.",
	"salut c'est {person}, mon mail perso c'est {EMAIL_ADDRESS} et mon numéro a changé : {FR_PHONE_NUMBER}",
	"Le prestataire {FR_SIREN} a envoyé son RIB : {IBAN_CODE}.",
	"Établissement secondaire {FR_SIRET}, adresse IP du terminal {IP_ADDRESS}.",
	"Paiement de {AMOUNT} € avec la carte {CREDIT_CARD} au nom de {PERSON}.",
	"Le PV concerne la plaque {FR_LICENSE_PLATE}, relevée à {LOCATION}.",
	"Société SIREN {FR_SIREN}, gérant : {PERSON}, joignable au {FR_PHONE_NUMBER}.",
}

var firstNames = []string{
	"Marie", "Jean", "Camille", "Lucas", "Léa", "Hugo", "Chloé", "Louis", "Manon",
	"Gabriel", "Inès", "Arthur", "Zoé", "Nathan", "Élodie", "Thomas", "Sarah",
	"Yanis", "Aïcha", "Mehdi", "Gwenaëlle", "Loïc", "Fatou", "Bao",
}

var lastNames = []string{
	"Martin", "Bernard", "Dubois", "Durand", "Lefebvre", "Moreau", "Laurent",
	"Simon", "Michel", "Garcia", "Roux", "Fournier", "Girard", "Bonnet",
	"Mercier", "Le Gall", "N'Diaye", "Benali", "Lemoine", "Kerjean", "Nguyen",
}

var cities = []string{
	"Rennes", "Lyon", "Saint-Étienne", "Quimper", "Aix-en-Provence", "Lille",
	"Bordeaux", "Nantes", "Plouharnel", "Montreuil", "Clermont-Ferrand", "Brest",
}

// Corpus generates n cases from seed; the same seed gives the same corpus.
func Corpus(seed uint64, n int) []Case {
	g := &gen{r: rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))}
	out := make([]Case, n)
	for i := range out {
		out[i] = g.fill(templates[g.r.IntN(len(templates))])
	}
	return out
}

type gen struct {
	r      *rand.Rand
	person string // last name used, so that the email matches it
}

func (g *gen) fill(tpl string) Case {
	var b strings.Builder
	var spans []Span
	runes := 0
	for {
		i := strings.IndexByte(tpl, '{')
		if i < 0 {
			b.WriteString(tpl)
			return Case{Text: b.String(), Spans: spans}
		}
		j := strings.IndexByte(tpl[i:], '}') + i
		b.WriteString(tpl[:i])
		runes += utf8.RuneCountInString(tpl[:i])
		slot := tpl[i+1 : j]
		v := g.value(slot)
		b.WriteString(v)
		n := utf8.RuneCountInString(v)
		if !isNoise(slot) {
			spans = append(spans, Span{strings.ToUpper(slot), runes, runes + n})
		}
		runes += n
		tpl = tpl[j+1:]
	}
}

func isNoise(slot string) bool { return slot == "ORDER" || slot == "REF" || slot == "AMOUNT" }

func (g *gen) pick(list []string) string { return list[g.r.IntN(len(list))] }

func (g *gen) digits(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte('0' + g.r.IntN(10))
	}
	return string(b)
}

func (g *gen) value(slot string) string {
	switch slot {
	case "PERSON":
		g.person = g.pick(firstNames) + " " + g.pick(lastNames)
		if g.r.IntN(5) == 0 {
			return strings.Fields(g.person)[0]
		}
		return g.person
	case "person": // written in lower case, as in a quick message
		return strings.ToLower(g.value("PERSON"))
	case "LOCATION":
		return g.pick(cities)
	case "EMAIL_ADDRESS":
		return g.email()
	case "FR_PHONE_NUMBER":
		return g.phone()
	case "FR_NIR":
		return g.nir()
	case "FR_SIREN":
		s := g.siren()
		return g.oneOf(s, s[:3]+" "+s[3:6]+" "+s[6:])
	case "FR_SIRET":
		s := g.siren()
		siret := withLuhn(s + g.digits(4))
		return g.oneOf(siret, s[:3]+" "+s[3:6]+" "+s[6:]+" "+siret[9:])
	case "IBAN_CODE":
		return g.iban()
	case "CREDIT_CARD":
		if g.r.IntN(4) == 0 { // American Express: 15 digits, 4-6-5
			c := withLuhn(g.oneOf("34", "37") + g.digits(12))
			return g.oneOf(c, c[:4]+" "+c[4:10]+" "+c[10:])
		}
		c := withLuhn("4970" + g.digits(11))
		return g.oneOf(c, group(c, 4, " "), group(c, 4, "-"), group(c, 4, nbsp))
	case "FR_LICENSE_PLATE":
		const letters = "ABCDEFGHJKLMNPQRSTVWXYZ"
		l := func() byte { return letters[g.r.IntN(len(letters))] }
		if g.r.IntN(4) == 0 { // FNI, before 2009, still on the road
			return fmt.Sprintf("%s %c%c %02d", g.digits(4), l(), l(), 1+g.r.IntN(95))
		}
		return fmt.Sprintf("%c%c-%s-%c%c", l(), l(), g.digits(3), l(), l())
	case "IP_ADDRESS":
		return g.pick([]string{"192.0.2.", "198.51.100.", "203.0.113."}) + strconv.Itoa(1+g.r.IntN(254))
	case "ORDER":
		return g.digits(9)
	case "REF":
		return g.digits(14)
	case "AMOUNT":
		return fmt.Sprintf("%d %03d,%02d", 1+g.r.IntN(9), g.r.IntN(1000), g.r.IntN(100))
	}
	panic("detectrates: unknown slot " + slot)
}

// nbsp is the no-break space word processors put between digit groups.
const nbsp = "\u00a0"

func (g *gen) oneOf(options ...string) string { return options[g.r.IntN(len(options))] }

var asciiFold = strings.NewReplacer("é", "e", "É", "e", "è", "e", "ë", "e", "ï", "i", "î", "i", "ç", "c", " ", "", "'", "")

func (g *gen) email() string {
	name := g.person
	if name == "" || g.r.IntN(3) == 0 {
		name = g.pick(firstNames) + " " + g.pick(lastNames)
	}
	parts := strings.SplitN(name, " ", 2)
	local := asciiFold.Replace(strings.ToLower(parts[0]))
	if len(parts) == 2 {
		local += g.oneOf(".", "_", "") + asciiFold.Replace(strings.ToLower(parts[1]))
	}
	return local + "@example." + g.oneOf("com", "org", "net")
}

// phone draws from the ARCEP blocks reserved for fiction.
func (g *gen) phone() string {
	blocks := []string{"019900", "026191", "035301", "046571", "053649", "063998"}
	d := g.pick(blocks) + g.digits(4)
	switch g.r.IntN(8) {
	case 0:
		return d
	case 1:
		return group(d, 2, ".")
	case 2:
		return "+33 " + d[1:2] + " " + group(d[2:], 2, " ")
	case 3:
		return "+33 (0)" + d[1:2] + " " + group(d[2:], 2, " ")
	case 4:
		return group(d, 2, "-")
	case 5:
		return group(d, 2, nbsp) // pasted from a word processor
	default:
		return group(d, 2, " ")
	}
}

func (g *gen) nir() string {
	sex := strconv.Itoa(1 + g.r.IntN(2))
	year := g.digits(2)
	month := fmt.Sprintf("%02d", 1+g.r.IntN(12))
	dept := fmt.Sprintf("%02d", 1+g.r.IntN(95))
	switch {
	case dept == "20":
		dept = g.oneOf("2A", "2B")
	case g.r.IntN(20) == 0:
		dept = "2A"
	}
	commune := fmt.Sprintf("%03d", 1+g.r.IntN(989))
	order := fmt.Sprintf("%03d", 1+g.r.IntN(998))
	body := sex + year + month + dept + commune + order
	num := strings.Replace(strings.Replace(body, "2A", "19", 1), "2B", "18", 1)
	n, _ := strconv.ParseInt(num, 10, 64)
	key := fmt.Sprintf("%02d", 97-n%97)
	return g.oneOf(body+key, strings.Join([]string{sex, year, month, dept, commune, order, key}, " "))
}

func (g *gen) siren() string { return withLuhn(g.digits(8)) }

func (g *gen) iban() string {
	bban := g.digits(23)
	check := 98 - mod97(bban+"152700") // "FR00" moved to the end, F=15 R=27
	iban := fmt.Sprintf("FR%02d%s", check, bban)
	return g.oneOf(iban, group(iban, 4, " "), group(iban, 4, nbsp))
}

func mod97(digits string) int {
	rem := 0
	for _, c := range digits {
		rem = (rem*10 + int(c-'0')) % 97
	}
	return rem
}

// withLuhn appends the Luhn check digit.
func withLuhn(body string) string {
	for d := byte('0'); d <= '9'; d++ {
		if s := body + string(d); checksum.Luhn(s) {
			return s
		}
	}
	panic("unreachable")
}

func group(s string, size int, sep string) string {
	var parts []string
	for len(s) > size {
		parts = append(parts, s[:size])
		s = s[size:]
	}
	return strings.Join(append(parts, s), sep)
}
