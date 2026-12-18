package layout

import (
	"strings"
	"testing"
)

func FuzzCleanText(f *testing.F) {
	for _, s := range []string{
		"  speci\uFB01c   value  ",
		"\u00a0de\uFB01ned\u200b",
		"line\twith\r\nbreaks",
		"\u201cquoted\u201d \u2014 value",
		"",
	} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		out := CleanText(s)
		if strings.TrimSpace(out) != out {
			t.Fatalf("CleanText(%q) = %q is not trimmed", s, out)
		}
		if strings.ContainsAny(out, "\n\r\t") {
			t.Fatalf("CleanText(%q) = %q contains control whitespace", s, out)
		}
		if strings.Contains(out, "  ") {
			t.Fatalf("CleanText(%q) = %q contains repeated spaces", s, out)
		}
	})
}
