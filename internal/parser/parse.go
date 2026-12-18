// Package parser orchestrates layout cleaning, section splitting, SCPI syntax
// parsing and normalization into command definitions.
package parser

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/REDPAUI/scpi-studio/internal/domain/scpi"
	"github.com/REDPAUI/scpi-studio/internal/parser/layout"
	"github.com/REDPAUI/scpi-studio/internal/parser/normalize"
	"github.com/REDPAUI/scpi-studio/internal/parser/section"
	"github.com/REDPAUI/scpi-studio/internal/parser/syntax"
)

// Options configures parsing of one manual.
type Options struct {
	Manual string // manual file name recorded in command sources
	Rules  section.Rules
}

var (
	exampleStartRe = regexp.MustCompile(`^[A-Za-z*][A-Za-z0-9_:<>?{}|*]*$`)
	notePrefix     = "NOTE."
)

// DefaultRules returns the rule set used when Options.Rules is not set.
func DefaultRules() section.Rules {
	return section.TektronixMSO()
}

// ParseDocument cleans raw extracted layout and parses it into command specs.
func ParseDocument(doc *layout.Document, opts Options) *scpi.ParseResult {
	if opts.Rules.Name == "" {
		opts.Rules = DefaultRules()
	}
	cleaned := layout.Clean(doc, layout.CleanOptions{Ignore: opts.Rules.Ignore})
	return ParseClean(cleaned, opts)
}

// ParseClean parses a cleaned document into command specs.
func ParseClean(doc *layout.CleanDocument, opts Options) *scpi.ParseResult {
	if opts.Rules.Name == "" {
		opts.Rules = DefaultRules()
	}
	pageCount := 0
	if doc != nil {
		pageCount = len(doc.Pages)
	}
	result := &scpi.ParseResult{
		Manual:     opts.Manual,
		PageCount:  pageCount,
		RuleSet:    opts.Rules.Name,
		Commands:   []scpi.CommandSpec{},
		Duplicates: []scpi.Duplicate{},
		Issues:     []scpi.ParseIssue{},
	}
	rawCommands, issues := section.Split(doc, opts.Rules)
	result.Issues = append(result.Issues, issues...)

	specs := make([]scpi.CommandSpec, 0, len(rawCommands))
	for _, raw := range rawCommands {
		spec, cmdIssues := buildCommand(raw, opts)
		specs = append(specs, spec)
		result.Issues = append(result.Issues, cmdIssues...)
	}
	specs, duplicates := normalize.Normalize(specs)
	result.Commands = specs
	result.Duplicates = duplicates
	return result
}

func buildCommand(raw section.RawCommand, opts Options) (scpi.CommandSpec, []scpi.ParseIssue) {
	var issues []scpi.ParseIssue
	spec := scpi.CommandSpec{
		Name:        raw.Name,
		QueryOnly:   raw.QueryOnly,
		NoQueryForm: raw.NoQueryForm,
		Group:       joinLineText(raw.Group),
		Conditions:  joinLineText(raw.Conditions),
		Source: scpi.Source{
			Manual: opts.Manual,
			Page:   raw.Page,
		},
	}

	spec.Description, spec.Notes = parseDescription(raw.Description)

	forms, warnings := syntax.ParseLines(raw.Syntax)
	for _, w := range warnings {
		spec.Warnings = append(spec.Warnings, w)
		issues = append(issues, scpi.ParseIssue{Page: raw.Page, Command: raw.Name, Reason: w})
	}
	for i := range forms {
		if len(forms[i].Parameters) > 0 {
			forms[i].Parameters = syntax.EnrichParameters(forms[i].Parameters, raw.Arguments)
		}
	}
	if len(forms) == 0 {
		reason := fmt.Sprintf("command %q has no syntax lines", raw.Name)
		spec.Warnings = append(spec.Warnings, reason)
		issues = append(issues, scpi.ParseIssue{Page: raw.Page, Command: raw.Name, Reason: reason})
	}
	spec.Syntax = forms
	spec.Parameters = mergeParameters(forms)

	spec.Returns = joinLineText(raw.Returns)
	spec.ResponseType = syntax.InferResponseType(spec.Returns)
	spec.Examples = parseExamples(raw.Examples)
	spec.RelatedCommands = parseRelated(raw.Related)
	return spec, issues
}

func joinLineText(lines []layout.CleanLine) string {
	parts := make([]string, 0, len(lines))
	for _, l := range lines {
		if t := strings.TrimSpace(l.Text); t != "" {
			parts = append(parts, t)
		}
	}
	return strings.Join(parts, " ")
}

func parseDescription(lines []layout.CleanLine) (string, []string) {
	var descParts, notes []string
	var current strings.Builder
	flush := func() {
		text := strings.TrimSpace(current.String())
		current.Reset()
		if text == "" {
			return
		}
		if strings.HasPrefix(text, notePrefix) {
			notes = append(notes, text)
		} else {
			descParts = append(descParts, text)
		}
	}
	for _, l := range lines {
		text := strings.TrimSpace(l.Text)
		if text == "" {
			continue
		}
		if strings.HasPrefix(text, notePrefix) && current.Len() > 0 {
			flush()
		}
		if current.Len() > 0 {
			current.WriteByte(' ')
		}
		current.WriteString(text)
	}
	flush()
	return strings.Join(descParts, " "), notes
}

func parseExamples(lines []layout.CleanLine) []string {
	var examples []string
	for _, l := range lines {
		text := strings.TrimSpace(l.Text)
		if text == "" {
			continue
		}
		start := false
		if l.StartsMono() {
			token := text
			if idx := strings.IndexByte(text, ' '); idx >= 0 {
				token = text[:idx]
			}
			if exampleStartRe.MatchString(token) {
				start = true
			}
		}
		if start || len(examples) == 0 {
			examples = append(examples, text)
		} else {
			examples[len(examples)-1] += " " + text
		}
	}
	return examples
}

func parseRelated(lines []layout.CleanLine) []string {
	var related []string
	seen := make(map[string]bool)
	for _, l := range lines {
		for _, field := range strings.Fields(l.Text) {
			if field == "" || seen[field] {
				continue
			}
			if !strings.ContainsAny(field, ":?*") && !exampleStartRe.MatchString(field) {
				continue
			}
			seen[field] = true
			related = append(related, field)
		}
	}
	return related
}

func mergeParameters(forms []scpi.SyntaxForm) []scpi.Parameter {
	var out []scpi.Parameter
	seen := make(map[string]bool)
	add := func(f scpi.SyntaxForm) {
		for _, p := range f.Parameters {
			key := parameterKey(p)
			if seen[key] {
				continue
			}
			seen[key] = true
			out = append(out, p)
		}
	}
	for _, f := range forms {
		if !f.Query {
			add(f)
		}
	}
	if len(out) == 0 {
		for _, f := range forms {
			add(f)
		}
	}
	return out
}

func parameterKey(p scpi.Parameter) string {
	var b strings.Builder
	b.WriteString(p.Name)
	b.WriteByte('|')
	b.WriteString(p.Type)
	for _, ev := range p.Enum {
		b.WriteByte('|')
		b.WriteString(ev.Value)
	}
	return b.String()
}
