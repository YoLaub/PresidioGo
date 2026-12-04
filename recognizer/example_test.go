package recognizer_test

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/YoLaub/PresidioGo/analyzer"
	"github.com/YoLaub/PresidioGo/pii"
	"github.com/YoLaub/PresidioGo/recognizer"
	"github.com/YoLaub/PresidioGo/registry"
)

// A custom recognizer for employee IDs such as "EMP-12345-7", whose last
// digit is the sum of the others modulo 10. The validation returns a
// Verdict: Valid raises the score to pii.MaxScore, Invalid drops the match,
// Neutral keeps the pattern score. Here the first ID passes its check and
// the second one is dropped.
func ExampleNewPattern() {
	rec, err := recognizer.NewPattern("EmployeeIDRecognizer", "EMPLOYEE_ID", "en",
		[]pii.Pattern{{Name: "employee id", Regex: regexp.MustCompile(`\bEMP-\d{5}-\d\b`), Score: 0.3}},
		recognizer.WithValidate(func(match string) recognizer.Verdict {
			digits := strings.ReplaceAll(strings.TrimPrefix(match, "EMP-"), "-", "")
			sum := 0
			for _, d := range digits[:5] {
				sum += int(d - '0')
			}
			return recognizer.ValidIf(sum%10 == int(digits[5]-'0'))
		}),
		recognizer.WithContextWords("employee"))
	if err != nil {
		panic(err)
	}

	reg := registry.Default("en")
	reg.Add(rec)
	eng, _ := analyzer.New(analyzer.WithRegistry(reg))

	text := "Employee EMP-12345-5 replaced EMP-12345-9."
	results, _ := eng.Analyze(context.Background(), text, analyzer.Entities("EMPLOYEE_ID"))
	for _, r := range results {
		fmt.Printf("%s %q %.2f\n", r.EntityType, string([]rune(text)[r.Start:r.End]), r.Score)
	}
	// Output:
	// EMPLOYEE_ID "EMP-12345-5" 1.00
}
