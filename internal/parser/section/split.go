package section

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/REDPAUI/scpi-studio/internal/domain/scpi"
	"github.com/REDPAUI/scpi-studio/internal/parser/layout"
)

var headingSuffixRe = regexp.MustCompile(`(?i)\s*\((Query Only|No Query Form)\)\s*$`)

// RawCommand holds the lines of one command entry grouped by subsection.
type RawCommand struct {
	Heading     string
	Name        string
	QueryOnly   bool
	NoQueryForm bool
	Page        int
	Description []layout.CleanLine
	Group       []layout.CleanLine
	Syntax      []layout.CleanLine
	Arguments   []layout.CleanLine
	Examples    []layout.CleanLine
	Returns     []layout.CleanLine
	Related     []layout.CleanLine
	Conditions  []layout.CleanLine
}

// Split extracts command entries from the pages that belong to the command
// section of the manual.
func Split(doc *layout.CleanDocument, rules Rules) ([]RawCommand, []scpi.ParseIssue) {
	if doc == nil || len(doc.Pages) == 0 {
		return nil, []scpi.ParseIssue{{Reason: "document has no pages"}}
	}
	startPage, endPage, ok := commandPageRange(doc, rules)
	if !ok {
		startPage, endPage = 1, len(doc.Pages)
	}

	var commands []RawCommand
	var issues []scpi.ParseIssue
	var cur *RawCommand
	var curSection string
	headingOpen := false
	flush := func() {
		if cur != nil {
			commands = append(commands, *cur)
			cur = nil
		}
	}
	appendLine := func(cmd *RawCommand, kind string, line layout.CleanLine) {
		switch kind {
		case "group":
			cmd.Group = append(cmd.Group, line)
		case "syntax":
			cmd.Syntax = append(cmd.Syntax, line)
		case "arguments":
			cmd.Arguments = append(cmd.Arguments, line)
		case "examples":
			cmd.Examples = append(cmd.Examples, line)
		case "returns":
			cmd.Returns = append(cmd.Returns, line)
		case "related":
			cmd.Related = append(cmd.Related, line)
		case "conditions":
			cmd.Conditions = append(cmd.Conditions, line)
		default:
			cmd.Description = append(cmd.Description, line)
		}
	}

	for _, page := range doc.Pages {
		if page.Number < startPage || page.Number > endPage {
			continue
		}
		for _, line := range page.Lines {
			if rules.isHeading(line.Font, line.Size, line.Bold) {
				if cur != nil && headingOpen {
					cur.Heading = joinText(cur.Heading, line.Text)
				} else {
					flush()
					cur = &RawCommand{Heading: line.Text, Page: page.Number}
					curSection = ""
					headingOpen = true
				}
				continue
			}
			if cur == nil {
				continue
			}
			headingOpen = false
			if kind, ok := rules.labelKind(line.Font, line.Size, line.Bold, line.Text); ok {
				curSection = kind
				continue
			}
			appendLine(cur, curSection, line)
		}
	}
	flush()

	for i := range commands {
		cmd := &commands[i]
		name, queryOnly, noQuery := parseHeading(cmd.Heading)
		cmd.Name = name
		cmd.QueryOnly = queryOnly
		cmd.NoQueryForm = noQuery
		if cmd.Name == "" {
			issues = append(issues, scpi.ParseIssue{Page: cmd.Page, Reason: fmt.Sprintf("command heading %q has an empty name", cmd.Heading)})
		}
	}
	if len(commands) == 0 {
		issues = append(issues, scpi.ParseIssue{Page: startPage, Reason: fmt.Sprintf("no command headings found on pages %d-%d with rule set %q", startPage, endPage, rules.Name)})
	}
	return commands, issues
}

func parseHeading(raw string) (name string, queryOnly, noQuery bool) {
	text := strings.Join(strings.Fields(raw), " ")
	if m := headingSuffixRe.FindStringSubmatch(text); m != nil {
		switch strings.ToLower(m[1]) {
		case "query only":
			queryOnly = true
		case "no query form":
			noQuery = true
		}
		text = strings.TrimSpace(text[:len(text)-len(m[0])])
	}
	return text, queryOnly, noQuery
}

func joinText(a, b string) string {
	if a == "" {
		return b
	}
	if b == "" {
		return a
	}
	return a + " " + b
}

// commandPageRange uses the PDF outline to find the pages of the command
// reference section. The range ends before the next outline entry at the same
// or a higher level.
func commandPageRange(doc *layout.CleanDocument, rules Rules) (int, int, bool) {
	if rules.CommandSectionTitle == "" || len(doc.Outline) == 0 {
		return 0, 0, false
	}
	want := strings.ToLower(strings.TrimSpace(rules.CommandSectionTitle))
	startIdx := -1
	for i, e := range doc.Outline {
		title := strings.ToLower(strings.TrimSpace(e.Title))
		if title == want || strings.HasPrefix(title, want) {
			if e.Page > 0 {
				startIdx = i
				break
			}
		}
	}
	if startIdx < 0 {
		return 0, 0, false
	}
	start := doc.Outline[startIdx].Page
	total := len(doc.Pages)
	if start < 1 || start > total {
		return 0, 0, false
	}
	level := doc.Outline[startIdx].Level
	end := total
	for i := startIdx + 1; i < len(doc.Outline); i++ {
		e := doc.Outline[i]
		if e.Page > start && e.Level <= level {
			if e.Page > total {
				end = total
			} else {
				end = e.Page - 1
			}
			break
		}
	}
	return start, end, true
}
