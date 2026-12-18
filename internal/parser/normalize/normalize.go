// Package normalize canonicalizes command definitions and reports duplicates.
package normalize

import (
	"fmt"
	"strings"

	"github.com/REDPAUI/scpi-studio/internal/domain/scpi"
	"github.com/REDPAUI/scpi-studio/internal/parser/syntax"
)

// Normalize fills canonical IDs and short names, then detects duplicate
// command paths and conflicting definitions.
func Normalize(commands []scpi.CommandSpec) ([]scpi.CommandSpec, []scpi.Duplicate) {
	out := make([]scpi.CommandSpec, len(commands))
	byID := make(map[string][]int)
	var order []string

	for i, cmd := range commands {
		if cmd.ID == "" {
			cmd.ID = syntax.CanonicalID(cmd.Name)
		}
		if cmd.ShortName == "" {
			cmd.ShortName = syntax.ShortForm(cmd.Name)
		}
		out[i] = cmd
		if _, seen := byID[cmd.ID]; !seen {
			order = append(order, cmd.ID)
		}
		byID[cmd.ID] = append(byID[cmd.ID], i)
	}

	duplicates := make([]scpi.Duplicate, 0)
	for _, id := range order {
		indices := byID[id]
		if len(indices) < 2 {
			continue
		}
		pages := make([]int, 0, len(indices))
		for _, idx := range indices {
			pages = append(pages, out[idx].Source.Page)
		}
		first := out[indices[0]]
		conflict := false
		for _, idx := range indices[1:] {
			if definitionsDiffer(first, out[idx]) {
				conflict = true
				break
			}
		}
		reason := "duplicate command path"
		if conflict {
			reason = "duplicate command path with differing syntax or flags"
		}
		duplicates = append(duplicates, scpi.Duplicate{ID: id, Pages: pages, Conflict: conflict, Reason: reason})
	}
	return out, duplicates
}

func definitionsDiffer(a, b scpi.CommandSpec) bool {
	if a.QueryOnly != b.QueryOnly || a.NoQueryForm != b.NoQueryForm {
		return true
	}
	if len(a.Syntax) != len(b.Syntax) {
		return true
	}
	for i := range a.Syntax {
		if a.Syntax[i].Command != b.Syntax[i].Command || a.Syntax[i].Raw != b.Syntax[i].Raw {
			return true
		}
	}
	return false
}

// SyntaxSignature returns a stable textual signature of a command's syntax
// forms, useful for conflict reporting and tests.
func SyntaxSignature(cmd scpi.CommandSpec) string {
	var b strings.Builder
	for _, f := range cmd.Syntax {
		fmt.Fprintf(&b, "%s;", f.Raw)
	}
	return b.String()
}
