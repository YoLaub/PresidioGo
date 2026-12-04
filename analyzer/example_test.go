package analyzer_test

import (
	"context"
	"fmt"

	"github.com/YoLaub/PresidioGo/analyzer"
	"github.com/YoLaub/PresidioGo/anonymizer"
	"github.com/YoLaub/PresidioGo/registry"
)

// Detect the PII of an English text, then anonymize it: the card is masked
// except its last 4 digits, every other entity is replaced.
func Example() {
	eng, err := analyzer.New(analyzer.WithRegistry(registry.Default("en")))
	if err != nil {
		panic(err)
	}

	text := "Email: info@presidio.site, card 4012-8888-8888-1881, IBAN GB29NWBK60161331926819"

	results, _ := eng.Analyze(context.Background(), text, analyzer.MinScore(0.4))

	out, _ := anonymizer.New().Anonymize(text, results, map[string]anonymizer.Operator{
		"CREDIT_CARD": anonymizer.Mask('*', 15, false),
		"DEFAULT":     anonymizer.Replace("<PII>"),
	})
	fmt.Println(out.Text)
	// Output:
	// Email: <PII>, card ***************1881, IBAN <PII>
}

// Each result gives the entity type, its position in runes and its score.
func ExampleEngine_Analyze() {
	eng, _ := analyzer.New(analyzer.WithRegistry(registry.Default("en")))

	text := "Café crème, mail jane.doe@example.com"
	results, _ := eng.Analyze(context.Background(), text, analyzer.Entities("EMAIL_ADDRESS"))
	for _, r := range results {
		fmt.Printf("%s [%d:%d] %.2f %q\n", r.EntityType, r.Start, r.End, r.Score, string([]rune(text)[r.Start:r.End]))
	}
	// Output:
	// EMAIL_ADDRESS [17:37] 0.50 "jane.doe@example.com"
}
