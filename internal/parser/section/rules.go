// Package section splits a cleaned manual into raw command sections using
// vendor-configurable style rules and PDF outline information.
package section

import (
	"regexp"
	"strings"
)

// Rules describes how to find the command section, command headings and
// subsection labels in a vendor's programming manual.
type Rules struct {
	Name                string
	CommandSectionTitle string
	HeadingMinSize      float64
	HeadingFontContains string
	LabelMinSize        float64
	LabelMaxSize        float64
	LabelFontContains   string
	Labels              map[string]string
	Ignore              []*regexp.Regexp
}

// TektronixMSO returns rules for the Tektronix 4/5/6 Series MSO programmer
// manuals (alphabetical command reference with Group/Syntax/Arguments/Examples).
func TektronixMSO() Rules {
	labels := map[string]string{
		"group":            "group",
		"syntax":           "syntax",
		"arguments":        "arguments",
		"examples":         "examples",
		"returns":          "returns",
		"related commands": "related",
		"conditions":       "conditions",
	}
	var ignore []*regexp.Regexp
	for _, pattern := range []string{
		`^Commands listed in alphabetical order$`,
		`^\d+-\d+$`,
		`Programmer Manual$`,
	} {
		ignore = append(ignore, regexp.MustCompile(pattern))
	}
	return Rules{
		Name:                "tektronix-mso",
		CommandSectionTitle: "Commands listed in alphabetical order",
		HeadingMinSize:      14.0,
		HeadingFontContains: "arialnarrow",
		LabelMinSize:        11.4,
		LabelMaxSize:        13.5,
		LabelFontContains:   "arialnarrow",
		Labels:              labels,
		Ignore:              ignore,
	}
}

func (r Rules) isHeading(font string, size float64, bold bool) bool {
	if !bold || size < r.HeadingMinSize {
		return false
	}
	if r.HeadingFontContains != "" && !strings.Contains(strings.ToLower(font), r.HeadingFontContains) {
		return false
	}
	return true
}

func (r Rules) labelKind(font string, size float64, bold bool, text string) (string, bool) {
	if !bold || size < r.LabelMinSize || size > r.LabelMaxSize {
		return "", false
	}
	if r.LabelFontContains != "" && !strings.Contains(strings.ToLower(font), r.LabelFontContains) {
		return "", false
	}
	key := strings.ToLower(strings.TrimSpace(text))
	kind, ok := r.Labels[key]
	return kind, ok
}
