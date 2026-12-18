// Package scpi defines the domain model for extracted SCPI command definitions.
package scpi

// Source records where a command definition came from in the PDF manual.
type Source struct {
	Manual  string `json:"manual,omitempty"`
	Page    int    `json:"page,omitempty"` // 1-based PDF page number of the command heading
	Section string `json:"section,omitempty"`
}

// EnumValue is one keyword or literal accepted by a parameter.
type EnumValue struct {
	Value       string `json:"value"`
	Description string `json:"description,omitempty"`
}

// Range is a numeric argument range extracted from argument documentation.
type Range struct {
	Min *float64 `json:"min,omitempty"`
	Max *float64 `json:"max,omitempty"`
	Raw string   `json:"raw,omitempty"`
}

// Parameter describes one argument slot of a SCPI command.
type Parameter struct {
	Name        string      `json:"name"`
	Type        string      `json:"type"`
	Optional    bool        `json:"optional,omitempty"`
	Enum        []EnumValue `json:"enum,omitempty"`
	Range       *Range      `json:"range,omitempty"`
	Unit        string      `json:"unit,omitempty"`
	Description string      `json:"description,omitempty"`
}

// SyntaxForm is one valid form (set or query) of a command.
type SyntaxForm struct {
	Raw          string      `json:"raw"`
	Command      string      `json:"command"`
	ShortCommand string      `json:"short_command"`
	Query        bool        `json:"query"`
	Parameters   []Parameter `json:"parameters,omitempty"`
}

// CommandSpec is the normalized definition of one SCPI command extracted from a manual.
type CommandSpec struct {
	ID              string       `json:"id"`
	Name            string       `json:"name"`
	ShortName       string       `json:"short_name"`
	QueryOnly       bool         `json:"query_only,omitempty"`
	NoQueryForm     bool         `json:"no_query_form,omitempty"`
	Group           string       `json:"group,omitempty"`
	Description     string       `json:"description"`
	Notes           []string     `json:"notes,omitempty"`
	Conditions      string       `json:"conditions,omitempty"`
	Syntax          []SyntaxForm `json:"syntax"`
	Parameters      []Parameter  `json:"parameters,omitempty"`
	Returns         string       `json:"returns,omitempty"`
	ResponseType    string       `json:"response_type,omitempty"`
	Examples        []string     `json:"examples,omitempty"`
	RelatedCommands []string     `json:"related_commands,omitempty"`
	Source          Source       `json:"source"`
	Warnings        []string     `json:"warnings,omitempty"`
}

// Duplicate reports a command path defined more than once in the manual.
type Duplicate struct {
	ID       string `json:"id"`
	Pages    []int  `json:"pages"`
	Conflict bool   `json:"conflict"`
	Reason   string `json:"reason,omitempty"`
}

// ParseIssue reports a command or region that could not be parsed cleanly.
type ParseIssue struct {
	Page    int    `json:"page,omitempty"`
	Command string `json:"command,omitempty"`
	Reason  string `json:"reason"`
}

// ParseResult is the complete output of parsing one manual.
type ParseResult struct {
	Manual     string        `json:"manual"`
	PageCount  int           `json:"page_count"`
	RuleSet    string        `json:"rule_set"`
	Commands   []CommandSpec `json:"commands"`
	Duplicates []Duplicate   `json:"duplicates"`
	Issues     []ParseIssue  `json:"issues"`
}
