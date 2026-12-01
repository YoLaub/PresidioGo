package generic

import (
	"regexp"

	"github.com/YoLaub/PresidioGo/pii"
	"github.com/YoLaub/PresidioGo/recognizer"
)

// datePatterns are extracted verbatim (by AST) from Presidio's
// date_recognizer.py — do not edit by hand. (?i) mirrors Presidio's default
// IGNORECASE flag (month names). Known divergence: Go's \b and \d are ASCII,
// Python's are Unicode (a date glued to an accented letter, like "é5/21",
// is found here but not by Presidio).
var datePatterns = []pii.Pattern{
	{Name: "Datetime (yyyy-mm-ddThh:mm[:ss[.f]] with timezone)", Regex: regexp.MustCompile(`(?i)\b(?:(\d{4}-(?:0[1-9]|1[0-2])-(?:0[1-9]|[12]\d|3[01])T[0-2]\d:[0-5]\d:[0-5]\d\.\d+([+-][0-2]\d:[0-5]\d|Z))|(\d{4}-(?:0[1-9]|1[0-2])-(?:0[1-9]|[12]\d|3[01])T[0-2]\d:[0-5]\d:[0-5]\d([+-][0-2]\d:[0-5]\d|Z))|(\d{4}-(?:0[1-9]|1[0-2])-(?:0[1-9]|[12]\d|3[01])T[0-2]\d:[0-5]\d([+-][0-2]\d:[0-5]\d|Z)))\b`), Score: 0.8},
	{Name: "mm/dd/yyyy or mm/dd/yy", Regex: regexp.MustCompile(`(?i)\b(([1-9]|0[1-9]|1[0-2])/([1-9]|0[1-9]|[1-2][0-9]|3[0-1])/(\d{4}|\d{2}))\b`), Score: 0.6},
	{Name: "dd/mm/yyyy or dd/mm/yy", Regex: regexp.MustCompile(`(?i)\b(([1-9]|0[1-9]|[1-2][0-9]|3[0-1])/([1-9]|0[1-9]|1[0-2])/(\d{4}|\d{2}))\b`), Score: 0.6},
	{Name: "yyyy/mm/dd", Regex: regexp.MustCompile(`(?i)\b(\d{4}/([1-9]|0[1-9]|1[0-2])/([1-9]|0[1-9]|[1-2][0-9]|3[0-1]))\b`), Score: 0.6},
	{Name: "mm-dd-yyyy", Regex: regexp.MustCompile(`(?i)\b(([1-9]|0[1-9]|1[0-2])-([1-9]|0[1-9]|[1-2][0-9]|3[0-1])-\d{4})\b`), Score: 0.6},
	{Name: "dd-mm-yyyy", Regex: regexp.MustCompile(`(?i)\b(([1-9]|0[1-9]|[1-2][0-9]|3[0-1])-([1-9]|0[1-9]|1[0-2])-\d{4})\b`), Score: 0.6},
	{Name: "yyyy-mm-dd", Regex: regexp.MustCompile(`(?i)\b(\d{4}-([1-9]|0[1-9]|1[0-2])-([1-9]|0[1-9]|[1-2][0-9]|3[0-1]))\b`), Score: 0.6},
	{Name: "dd.mm.yyyy or dd.mm.yy", Regex: regexp.MustCompile(`(?i)\b(([1-9]|0[1-9]|[1-2][0-9]|3[0-1])\.([1-9]|0[1-9]|1[0-2])\.(\d{4}|\d{2}))\b`), Score: 0.6},
	{Name: "dd-MMM-yyyy or dd-MMM-yy", Regex: regexp.MustCompile(`(?i)\b(([1-9]|0[1-9]|[1-2][0-9]|3[0-1])-(JAN|FEB|MAR|APR|MAY|JUN|JUL|AUG|SEP|OCT|NOV|DEC)-(\d{4}|\d{2}))\b`), Score: 0.6},
	{Name: "MMM-yyyy or MMM-yy", Regex: regexp.MustCompile(`(?i)\b((JAN|FEB|MAR|APR|MAY|JUN|JUL|AUG|SEP|OCT|NOV|DEC)-(\d{4}|\d{2}))\b`), Score: 0.6},
	{Name: "dd-MMM or dd-MMM", Regex: regexp.MustCompile(`(?i)\b(([1-9]|0[1-9]|[1-2][0-9]|3[0-1])-(JAN|FEB|MAR|APR|MAY|JUN|JUL|AUG|SEP|OCT|NOV|DEC))\b`), Score: 0.6},
	{Name: "mm/yyyy or m/yyyy", Regex: regexp.MustCompile(`(?i)\b(([1-9]|0[1-9]|1[0-2])/\d{4})\b`), Score: 0.2},
	{Name: "mm/yy or m/yy", Regex: regexp.MustCompile(`(?i)\b(([1-9]|0[1-9]|1[0-2])/\d{2})\b`), Score: 0.1},
}

// NewDate detects dates and ISO 8601 date-times (DATE_TIME).
func NewDate(language string) *recognizer.PatternRecognizer {
	return mustPattern("DateRecognizer", "DATE_TIME", language, datePatterns,
		recognizer.WithContextWords("date", "birthday"))
}
