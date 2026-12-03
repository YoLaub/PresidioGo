package registry

import (
	"github.com/YoLaub/PresidioGo/recognizers/de"
	"github.com/YoLaub/PresidioGo/recognizers/es"
	"github.com/YoLaub/PresidioGo/recognizers/fr"
	"github.com/YoLaub/PresidioGo/recognizers/generic"
	"github.com/YoLaub/PresidioGo/recognizers/it"
	"github.com/YoLaub/PresidioGo/recognizers/uk"
	"github.com/YoLaub/PresidioGo/recognizers/us"
)

// Default retourne un registry pré-rempli pour les langues demandées :
// les recognizers génériques pour chaque langue, plus les locales
// disponibles ("en" → US + UK, "fr" → France, "de" → Allemagne, "es" →
// Espagne, "it" → Italie ; Presidio livre ses recognizers allemands
// désactivés, ici demander "de" suffit ; pour "es", NIF et NIE comme chez
// Presidio, sans le passeport).
func Default(languages ...string) *Registry {
	reg := New()
	for _, lang := range languages {
		for _, rec := range generic.All(lang) {
			reg.Add(rec)
		}
		switch lang {
		case "en":
			for _, rec := range us.All(lang) {
				reg.Add(rec)
			}
			for _, rec := range uk.All(lang) {
				reg.Add(rec)
			}
		case "fr":
			for _, rec := range fr.All(lang) {
				reg.Add(rec)
			}
		case "de":
			for _, rec := range de.All(lang) {
				reg.Add(rec)
			}
		case "es":
			for _, rec := range es.All(lang) {
				reg.Add(rec)
			}
		case "it":
			for _, rec := range it.All(lang) {
				reg.Add(rec)
			}
		}
	}
	return reg
}
