// Showcase: a French customer message, what PresidioGo detects in it, and the
// anonymized result. The output is pinned by showcase_test.go
// (testdata/output.golden) and quoted in the README, so what you read there is
// what the library produces.
//
// All values are synthetic: identifiers are generated with valid checksums,
// the phone number is in the range ARCEP reserves for fiction, the IP address
// is a documentation range (RFC 5737) and the email uses example.org.
package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/YoLaub/PresidioGo/analyzer"
	"github.com/YoLaub/PresidioGo/anonymizer"
	"github.com/YoLaub/PresidioGo/registry"
)

const text = "Bonjour, je m'appelle Claire Dubois, née le 14/03/1990. " +
	"Mon numéro de sécurité sociale : 2 90 03 75 056 412 54. " +
	"Pour le remboursement, mon IBAN est FR76 3000 1000 6400 0123 4567 831 " +
	"et ma carte 4012 8888 8888 1881. " +
	"Vous pouvez me joindre au 01 99 00 12 34 ou à claire.dubois@example.org. " +
	"Mon entreprise (SIREN 732 829 320) a immatriculé le véhicule AB-123-CD. " +
	"Dernière connexion depuis 192.0.2.44."

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(w io.Writer) error {
	eng, err := analyzer.New(
		analyzer.WithRegistry(registry.Default("fr")),
		analyzer.WithDefaultLanguage("fr"),
	)
	if err != nil {
		return err
	}
	results, err := eng.Analyze(context.Background(), text, analyzer.MinScore(0.4))
	if err != nil {
		return err
	}

	var b strings.Builder
	b.WriteString("INPUT\n\n" + text + "\n\n")

	b.WriteString("DETECTED (score >= 0.4)\n\n")
	runes := []rune(text)
	for _, r := range results {
		how := ""
		if e := r.Explanation; e != nil {
			how = e.Recognizer
			if e.ContextBoost > 0 {
				how += fmt.Sprintf(", context +%.2f", e.ContextBoost)
			}
		}
		fmt.Fprintf(&b, "%-17s [%3d:%3d] %.2f  %-36q %s\n",
			r.EntityType, r.Start, r.End, r.Score, string(runes[r.Start:r.End]), how)
	}

	out, err := anonymizer.New().Anonymize(text, results, map[string]anonymizer.Operator{
		"CREDIT_CARD": anonymizer.Mask('*', 15, false), // keep the last 4 digits
		// Any other entity: the default operator, Replace("<ENTITY_TYPE>").
	})
	if err != nil {
		return err
	}
	b.WriteString("\nANONYMIZED\n\n" + out.Text + "\n")
	b.WriteString("\nNOT DETECTED\n\n" +
		`"Claire Dubois": names need the optional NER (build tag onnx).` + "\n")

	_, err = io.WriteString(w, b.String())
	return err
}
