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

// Default returns a registry filled for the requested languages: the
// generic recognizers for each language, plus the available locales ("en":
// US + UK, "fr": France, "de": Germany, "es": Spain, "it": Italy). Presidio
// ships its German recognizers disabled; here asking for "de" is enough.
// For "es", NIF and NIE as in Presidio, without the passport.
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
