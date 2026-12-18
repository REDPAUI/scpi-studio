// Package syntax parses SCPI command syntax lines into structured forms,
// parameters and abbreviations.
package syntax

import (
	"strings"
	"unicode"
)

const maxExpansionDepth = 32

// ExpandCommand returns the canonical long and short forms of a SCPI command
// token. Uppercase letters in each mnemonic form the short form, following the
// SCPI convention (for example ACQuire -> short ACQ, long ACQUIRE).
func ExpandCommand(token string) (longForm, shortForm string) {
	token = strings.TrimSpace(token)
	query := strings.HasSuffix(token, "?")
	base := strings.TrimSuffix(token, "?")

	parts := splitTopLevel(base, ':')
	longParts := make([]string, 0, len(parts))
	shortParts := make([]string, 0, len(parts))
	for _, part := range parts {
		l, s := expandFragmentDepth(part, 0)
		longParts = append(longParts, l)
		shortParts = append(shortParts, s)
	}
	longForm = strings.Join(longParts, ":")
	shortForm = strings.Join(shortParts, ":")
	if query {
		longForm += "?"
		shortForm += "?"
	}
	return longForm, shortForm
}

func expandFragmentDepth(fragment string, depth int) (longForm, shortForm string) {
	if depth > maxExpansionDepth {
		return fragment, fragment
	}
	if len(fragment) >= 2 && fragment[0] == '{' && fragment[len(fragment)-1] == '}' &&
		balanced(fragment) {
		inner := fragment[1 : len(fragment)-1]
		alts := splitTopLevel(inner, '|')
		longAlts := make([]string, len(alts))
		shortAlts := make([]string, len(alts))
		for i, alt := range alts {
			longAlts[i], shortAlts[i] = expandCommandPathDepth(alt, depth+1)
		}
		return "{" + strings.Join(longAlts, "|") + "}", "{" + strings.Join(shortAlts, "|") + "}"
	}
	if len(fragment) >= 2 && fragment[0] == '[' && fragment[len(fragment)-1] == ']' &&
		balanced(fragment) {
		inner := fragment[1 : len(fragment)-1]
		l, s := expandCommandPathDepth(inner, depth+1)
		return "[" + l + "]", "[" + s + "]"
	}
	return expandSegment(fragment)
}

func expandCommandPathDepth(path string, depth int) (longForm, shortForm string) {
	parts := splitTopLevel(path, ':')
	longParts := make([]string, len(parts))
	shortParts := make([]string, len(parts))
	for i, part := range parts {
		longParts[i], shortParts[i] = expandFragmentDepth(part, depth+1)
	}
	return strings.Join(longParts, ":"), strings.Join(shortParts, ":")
}

func expandSegment(seg string) (longForm, shortForm string) {
	prefix := ""
	if strings.HasPrefix(seg, "*") {
		prefix = "*"
		seg = seg[1:]
	}
	if seg == "" {
		return prefix, prefix
	}
	var alpha, suffix string
	runes := []rune(seg)
	idx := 0
	for idx < len(runes) && unicode.IsLetter(runes[idx]) {
		idx++
	}
	alpha = string(runes[:idx])
	suffix = string(runes[idx:])
	if alpha == "" {
		return prefix + seg, prefix + seg
	}
	longAlpha := strings.ToUpper(alpha)
	var shortBuilder strings.Builder
	for _, r := range alpha {
		if unicode.IsUpper(r) {
			shortBuilder.WriteRune(r)
		}
	}
	shortAlpha := shortBuilder.String()
	if shortAlpha == "" {
		shortAlpha = longAlpha
	}
	longSuffix, shortSuffix := expandSuffix(suffix, 0)
	return prefix + longAlpha + longSuffix, prefix + shortAlpha + shortSuffix
}

// expandSuffix expands optional brackets and brace groups embedded in a
// mnemonic suffix, for example TRIGger[:SENSe] or POWer[1-11]Val.
func expandSuffix(suffix string, depth int) (longForm, shortForm string) {
	var lb, sb strings.Builder
	for i := 0; i < len(suffix); {
		c := suffix[i]
		if (c == '[' || c == '{') && depth <= maxExpansionDepth {
			if j := findMatchingClose(suffix, i); j > i {
				inner := suffix[i+1 : j]
				l, s := expandCommandPathDepth(inner, depth+1)
				if c == '[' {
					lb.WriteString("[" + l + "]")
					sb.WriteString("[" + s + "]")
				} else {
					lb.WriteString("{" + l + "}")
					sb.WriteString("{" + s + "}")
				}
				i = j + 1
				continue
			}
		}
		lb.WriteByte(c)
		sb.WriteByte(c)
		i++
	}
	return lb.String(), sb.String()
}

func findMatchingClose(s string, start int) int {
	open := s[start]
	var close byte
	switch open {
	case '[':
		close = ']'
	case '{':
		close = '}'
	default:
		return -1
	}
	depth := 0
	for i := start; i < len(s); i++ {
		switch s[i] {
		case open:
			depth++
		case close:
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

// CanonicalID returns the long-form command path without a trailing query
// mark, suitable as a unique key in a registry. Alphabetic mnemonics are
// uppercased while placeholder spelling (for example <x>) is preserved.
func CanonicalID(name string) string {
	long, _ := ExpandCommand(name)
	return strings.TrimSuffix(long, "?")
}

// ShortForm returns the abbreviated form of a command heading.
func ShortForm(name string) string {
	_, short := ExpandCommand(name)
	return short
}

// splitTopLevel splits s on sep while ignoring separators inside braces,
// brackets and quoted strings. Angle brackets are intentionally not tracked so
// that malformed placeholder typos in manuals do not hide option separators.
func splitTopLevel(s string, sep byte) []string {
	var parts []string
	depthCurly, depthBracket := 0, 0
	inQuote := false
	start := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 0x80 && (i+2) < len(s) {
			// Curly double quotes U+201C / U+201D in UTF-8.
			if c == 0xE2 && s[i+1] == 0x80 && (s[i+2] == 0x9C || s[i+2] == 0x9D) {
				inQuote = s[i+2] == 0x9C
				i += 2
				continue
			}
		}
		switch c {
		case '"':
			inQuote = !inQuote
		case '{':
			depthCurly++
		case '}':
			if depthCurly > 0 {
				depthCurly--
			}
		case '[':
			depthBracket++
		case ']':
			if depthBracket > 0 {
				depthBracket--
			}
		default:
			if c == sep && depthCurly == 0 && depthBracket == 0 && !inQuote {
				parts = append(parts, s[start:i])
				start = i + 1
			}
		}
	}
	parts = append(parts, s[start:])
	return parts
}

// balanced reports whether curly braces and square brackets are balanced.
func balanced(s string) bool {
	depthCurly, depthBracket := 0, 0
	for _, r := range s {
		switch r {
		case '{':
			depthCurly++
		case '}':
			depthCurly--
		case '[':
			depthBracket++
		case ']':
			depthBracket--
		}
		if depthCurly < 0 || depthBracket < 0 {
			return false
		}
	}
	return depthCurly == 0 && depthBracket == 0
}
