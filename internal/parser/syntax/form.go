package syntax

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/REDPAUI/scpi-studio/internal/domain/scpi"
	"github.com/REDPAUI/scpi-studio/internal/parser/layout"
)

var (
	commandTokenRe    = regexp.MustCompile(`^[A-Za-z*][A-Za-z0-9:*?<>{}|_\-\[\]./+]*$`)
	placeholderRe     = regexp.MustCompile(`^<([^<>]+)>$`)
	placeholderListRe = regexp.MustCompile(`^<([^<>]+)>\[<,>.*\]$`)
	commaListRe       = regexp.MustCompile(`^<([^<>]+)><,>.*$`)
	indexedMnemonicRe = regexp.MustCompile(`^[A-Za-z0-9_.]+<[^<>]*>\[.*\]$`)
)

// ParseLines turns the lines of a Syntax section into syntax forms. Wrapped
// expression lines (including lines split in the middle of a brace group or
// after a colon) are joined to the preceding form.
func ParseLines(lines []layout.CleanLine) ([]scpi.SyntaxForm, []string) {
	var exprs []string
	for _, l := range lines {
		text := strings.TrimSpace(l.Text)
		if text == "" {
			continue
		}
		if len(exprs) == 0 {
			exprs = append(exprs, text)
			continue
		}
		last := exprs[len(exprs)-1]
		join := endsWithContinuation(last) || !startsNewForm(text)
		if !join && hasUnclosedGroup(last) && !looksLikeFullCommand(text) {
			join = true
		}
		if join {
			if last[len(last)-1] == ':' || last[len(last)-1] == '_' || last[len(last)-1] == '-' ||
				last[len(last)-1] == '/' || last[len(last)-1] == '<' || last[len(last)-1] == '[' ||
				last[len(last)-1] == '{' || last[len(last)-1] == '|' || last[len(last)-1] == ',' {
				exprs[len(exprs)-1] = last + text
			} else {
				exprs[len(exprs)-1] = last + " " + text
			}
		} else {
			exprs = append(exprs, text)
		}
	}
	forms := make([]scpi.SyntaxForm, 0, len(exprs))
	var warnings []string
	for _, expr := range exprs {
		form, formWarnings := ParseForm(expr)
		forms = append(forms, form)
		warnings = append(warnings, formWarnings...)
	}
	return forms, warnings
}

func endsWithContinuation(s string) bool {
	t := strings.TrimSpace(s)
	if t == "" {
		return false
	}
	last := t[len(t)-1]
	return strings.IndexByte(":|,_-/[{(<", last) >= 0
}

func looksLikeFullCommand(text string) bool {
	token := text
	if idx := strings.IndexAny(text, " \t"); idx >= 0 {
		token = text[:idx]
	}
	return strings.Contains(token, ":") || strings.HasPrefix(token, "*")
}

// hasUnclosedGroup reports whether brace or bracket groups remain open at the
// end of a syntax line. Lines that end with a closing delimiter are treated as
// complete even when the manual omitted an opening delimiter.
func hasUnclosedGroup(s string) bool {
	curly, bracket := 0, 0
	for _, r := range s {
		switch r {
		case '{':
			curly++
		case '}':
			if curly > 0 {
				curly--
			}
		case '[':
			bracket++
		case ']':
			if bracket > 0 {
				bracket--
			}
		}
	}
	t := strings.TrimSpace(s)
	if t == "" {
		return false
	}
	last := t[len(t)-1]
	if last == '}' || last == ']' || last == ')' {
		return false
	}
	return curly > 0 || bracket > 0
}

func startsNewForm(text string) bool {
	first := text[0]
	switch first {
	case '{', '|', '<', '[', ')', '}', ']', ',', '"':
		return false
	}
	if first >= 0x80 {
		// Curly quotes and other non-ASCII leading punctuation continue the previous form.
		return false
	}
	return true
}

// ParseForm parses a single SCPI syntax expression such as
// "ACQuire:FASTAcq:PALEtte {NORMal|TEMPerature|SPECtral|INVErted}".
func ParseForm(expr string) (scpi.SyntaxForm, []string) {
	expr = strings.Join(strings.Fields(expr), " ")
	if expr == "" {
		return scpi.SyntaxForm{}, []string{"empty syntax expression"}
	}
	form := scpi.SyntaxForm{Raw: expr}
	var warnings []string

	token, argsExpr := expr, ""
	if idx := strings.IndexAny(expr, " \t"); idx >= 0 {
		token = expr[:idx]
		argsExpr = strings.TrimSpace(expr[idx+1:])
	}
	// Some manuals print the query mark separated from the command by a space.
	if strings.HasPrefix(argsExpr, "?") {
		if !strings.HasSuffix(token, "?") {
			token += "?"
		}
		argsExpr = strings.TrimSpace(strings.TrimPrefix(argsExpr, "?"))
	}
	if !commandTokenRe.MatchString(token) {
		warnings = append(warnings, fmt.Sprintf("syntax token %q contains unexpected characters", token))
	}
	longForm, shortForm := ExpandCommand(token)
	form.Command = longForm
	form.ShortCommand = shortForm
	form.Query = strings.Contains(longForm, "?")

	if argsExpr != "" {
		params, paramWarnings := parseArgumentExpression(argsExpr)
		form.Parameters = params
		warnings = append(warnings, paramWarnings...)
	}
	return form, warnings
}

func parseArgumentExpression(expr string) ([]scpi.Parameter, []string) {
	var params []scpi.Parameter
	var warnings []string
	add := func(groups []string) {
		for _, g := range groups {
			p, ok, warns := parseArgumentGroup(g)
			warnings = append(warnings, warns...)
			if ok {
				params = append(params, p)
			}
		}
	}
	for _, field := range topLevelFields(expr) {
		if strings.Contains(field, "<,>") {
			add([]string{field})
			continue
		}
		groups := splitTopLevel(field, ',')
		if len(groups) == 1 && strings.HasPrefix(field, "{") && strings.HasSuffix(field, "}") && balanced(field) {
			inner := strings.TrimSpace(field[1 : len(field)-1])
			if parts := splitTopLevel(inner, ','); len(parts) > 1 {
				groups = parts
			}
		}
		add(groups)
	}
	return params, warnings
}

// topLevelFields splits an argument expression on whitespace outside braces,
// brackets and quoted strings.
func topLevelFields(s string) []string {
	var fields []string
	depthCurly, depthBracket := 0, 0
	inQuote := false
	start := -1
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 0x80 && i+2 < len(s) && c == 0xE2 && s[i+1] == 0x80 && (s[i+2] == 0x9C || s[i+2] == 0x9D) {
			inQuote = s[i+2] == 0x9C
			i += 2
			if start < 0 {
				start = i - 2
			}
			continue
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
		}
		if isSpaceByte(c) && depthCurly == 0 && depthBracket == 0 && !inQuote {
			if start >= 0 {
				fields = append(fields, s[start:i])
				start = -1
			}
			continue
		}
		if start < 0 {
			start = i
		}
	}
	if start >= 0 {
		fields = append(fields, s[start:])
	}
	return fields
}

func isSpaceByte(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r'
}

func parseArgumentGroup(group string) (scpi.Parameter, bool, []string) {
	var warnings []string
	group = strings.TrimSpace(group)
	if group == "" {
		return scpi.Parameter{}, false, nil
	}

	if inner, quoted := unquoteLiteral(group); quoted {
		return parseQuotedArgument(inner), true, warnings
	}

	optional := false
	if len(group) >= 2 && group[0] == '[' && group[len(group)-1] == ']' && balanced(group) {
		optional = true
		group = strings.TrimSpace(group[1 : len(group)-1])
	}
	if strings.HasPrefix(group, "{") {
		group = strings.TrimSpace(group[1:])
		group = strings.TrimSpace(strings.TrimSuffix(group, "}"))
	}

	options := splitTopLevel(group, '|')
	var expandedOptions []string
	for _, opt := range options {
		opt = strings.TrimSpace(opt)
		if !strings.ContainsAny(opt, "[]<>\"\u201c\u201d") && strings.ContainsAny(opt, " \t") {
			expandedOptions = append(expandedOptions, strings.Fields(opt)...)
		} else {
			expandedOptions = append(expandedOptions, opt)
		}
	}
	var placeholderNames, placeholderTypes, literals []string
	for _, opt := range expandedOptions {
		opt = strings.TrimSpace(opt)
		if opt == "" {
			continue
		}
		if inner, quoted := unquoteLiteral(opt); quoted {
			if inner != "" {
				literals = append(literals, inner)
			}
			continue
		}
		if strings.HasPrefix(opt, "{") && strings.HasSuffix(opt, "}") && balanced(opt) {
			nested, ok, nestedWarnings := parseArgumentGroup(opt)
			warnings = append(warnings, nestedWarnings...)
			if ok {
				if nested.Type != "enum" {
					placeholderTypes = append(placeholderTypes, nested.Type)
					if strings.HasPrefix(nested.Name, "<") {
						placeholderNames = append(placeholderNames, nested.Name)
					}
				}
				for _, ev := range nested.Enum {
					literals = append(literals, ev.Value)
				}
			}
			continue
		}
		if m := placeholderRe.FindStringSubmatch(opt); m != nil {
			inner := strings.TrimSpace(m[1])
			placeholderNames = append(placeholderNames, "<"+inner+">")
			placeholderTypes = append(placeholderTypes, normalizePlaceholderType(inner))
			continue
		}
		if m := placeholderListRe.FindStringSubmatch(opt); m != nil {
			inner := strings.TrimSpace(m[1])
			placeholderNames = append(placeholderNames, "<"+inner+">")
			placeholderTypes = append(placeholderTypes, normalizePlaceholderType(inner))
			continue
		}
		if m := commaListRe.FindStringSubmatch(opt); m != nil {
			inner := strings.TrimSpace(m[1])
			placeholderNames = append(placeholderNames, "<"+inner+">")
			placeholderTypes = append(placeholderTypes, normalizePlaceholderType(inner))
			continue
		}
		if indexedMnemonicRe.MatchString(opt) {
			literals = append(literals, opt)
			continue
		}
		if isPlainLiteral(opt) {
			literals = append(literals, opt)
			continue
		}
		warnings = append(warnings, fmt.Sprintf("unrecognized syntax element %q in argument %q", opt, group))
		literals = append(literals, opt)
	}

	param := scpi.Parameter{Optional: optional}
	if len(placeholderTypes) > 0 {
		param.Name = strings.Join(uniqueStrings(placeholderNames), "|")
		param.Type = strings.Join(uniqueStrings(placeholderTypes), "|")
		if len(literals) > 0 {
			param.Enum = enumValues(literals)
		}
	} else {
		param.Name = "value"
		param.Type = "enum"
		param.Enum = enumValues(literals)
	}
	if len(literals) == 0 && param.Type == "enum" {
		return scpi.Parameter{}, false, warnings
	}
	return param, true, warnings
}

func parseQuotedArgument(inner string) scpi.Parameter {
	inner = strings.TrimSpace(inner)
	switch strings.ToLower(inner) {
	case "":
		return scpi.Parameter{Name: "value", Type: "String"}
	case "qstring":
		return scpi.Parameter{Name: "<QString>", Type: "QString"}
	case "block":
		return scpi.Parameter{Name: "<Block>", Type: "Block"}
	}
	if strings.ContainsAny(inner, ", ") {
		return scpi.Parameter{Name: "value", Type: "String"}
	}
	return scpi.Parameter{Name: "value", Type: "enum", Enum: []scpi.EnumValue{{Value: inner}}}
}

func unquoteLiteral(s string) (string, bool) {
	s = strings.TrimSpace(s)
	if len(s) >= 2 {
		if s[0] == '"' && s[len(s)-1] == '"' {
			return s[1 : len(s)-1], true
		}
		if strings.HasPrefix(s, "\u201c") && strings.HasSuffix(s, "\u201d") {
			inner := strings.TrimPrefix(s, "\u201c")
			inner = strings.TrimSuffix(inner, "\u201d")
			return inner, true
		}
	}
	return "", false
}

func isPlainLiteral(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		switch r {
		case ' ', '\t', '\n', '\r', '{', '}', '|', '"', '\u201c', '\u201d':
			return false
		}
	}
	return true
}

func enumValues(values []string) []scpi.EnumValue {
	out := make([]scpi.EnumValue, 0, len(values))
	seen := make(map[string]bool, len(values))
	for _, v := range values {
		if seen[v] {
			continue
		}
		seen[v] = true
		out = append(out, scpi.EnumValue{Value: v})
	}
	return out
}

func uniqueStrings(in []string) []string {
	out := make([]string, 0, len(in))
	seen := make(map[string]bool, len(in))
	for _, s := range in {
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	return out
}

func normalizePlaceholderType(inner string) string {
	lower := strings.ToLower(inner)
	switch lower {
	case "nr1":
		return "NR1"
	case "nr2":
		return "NR2"
	case "nr3":
		return "NR3"
	case "nrf":
		return "NRf"
	case "nra":
		return "NRa"
	case "nrb":
		return "NRb"
	}
	return inner
}
