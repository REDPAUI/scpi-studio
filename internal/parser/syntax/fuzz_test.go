package syntax

import (
	"strings"
	"testing"

	"github.com/REDPAUI/scpi-studio/internal/parser/layout"
)

func FuzzParseSyntax(f *testing.F) {
	seeds := []string{
		"ACQuire:FASTAcq:PALEtte {NORMal|TEMPerature|SPECtral|INVErted}",
		"ACQuire:FASTAcq:PALEtte?",
		"TRIGger:{A|B}:BUS:B<x>:ARINC429A:CONDition {SOW|LABel|DATa}",
		"POWer:POWer<x>:POWERQUALITY:CCYCles {ON | OFF 1 | 0}",
		"VISual:AREA<x>:VERTICES \u201c<NR3>, <NR3> [,<NR3>]\u201d",
		`MEASUrement:ADDNew "QString"`,
		"TRIGger:A ?",
		"FILESystem:COPy {<source_file_path>,<destination_file_path>}",
		"ALIas:DEFine <QString><,>{<QString>|<Block>}",
		"{",
		strings.Repeat("{", 64) + "A",
		"ranges from 1 mV to 5 mV",
	}
	for _, s := range seeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, expr string) {
		form, _ := ParseForm(expr)
		if form.Command != "" && form.Query != strings.Contains(form.Command, "?") {
			t.Fatalf("query flag mismatch for %q: command=%q query=%v", expr, form.Command, form.Query)
		}
		forms, _ := ParseLines([]layout.CleanLine{{Text: expr}})
		if expr != "" && len(strings.TrimSpace(expr)) > 0 && len(forms) == 0 {
			t.Fatalf("ParseLines(%q) returned no forms", expr)
		}
		ExpandCommand(expr)
		CanonicalID(expr)
		ShortForm(expr)
		ParseRange(expr)
		InferResponseType(expr)
	})
}
