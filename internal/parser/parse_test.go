package parser

import (
	"strings"
	"testing"

	"github.com/REDPAUI/scpi-studio/internal/domain/scpi"
	"github.com/REDPAUI/scpi-studio/internal/parser/layout"
)

func mkSpan(text, font string, size float64, bold, mono bool) layout.Span {
	return layout.Span{Text: text, Font: font, Size: size, Bold: bold, Monospace: mono}
}

func mkLine(text string, spans ...layout.Span) layout.Line {
	if len(spans) == 0 {
		spans = []layout.Span{mkSpan(text, "TimesNewRoman", 11, false, false)}
	}
	return layout.Line{Text: text, Spans: spans}
}

func headingLine(text string) layout.Line {
	return mkLine(text, mkSpan(text, "ArialNarrow,Bold", 15.9, true, false))
}

func labelLine(text string) layout.Line {
	return mkLine(text, mkSpan(text, "ArialNarrow,Bold", 11.9, true, false))
}

func bodyLine(text string) layout.Line {
	return mkLine(text, mkSpan(text, "TimesNewRoman", 11, false, false))
}

func monoLine(text string) layout.Line {
	return mkLine(text, mkSpan(text, "LucidaConsole", 9.8, false, true))
}

func mixedLine(key, rest string) layout.Line {
	return mkLine(key+rest,
		mkSpan(key, "LucidaConsole", 9.8, false, true),
		mkSpan(rest, "TimesNewRoman", 11, false, false),
	)
}

func sampleDocument() *layout.Document {
	return &layout.Document{
		PageCount: 3,
		Outline: []layout.OutlineEntry{
			{Level: 2, Title: "Commands listed in alphabetical order", Page: 1},
			{Level: 2, Title: "Glossary", Page: 3},
		},
		Pages: []layout.Page{
			{
				Number: 1, Width: 612, Height: 792,
				Blocks: []layout.Block{{Lines: []layout.Line{
					bodyLine("Commands listed in alphabetical order"),
					bodyLine("NOTE. Some commands may be unavailable."),
					headingLine("ACQuire:FASTAcq:PALEtte"),
					bodyLine("Sets or queries the waveform grading for fast acquisition mode."),
					bodyLine("NOTE. Applies to fast acquisition mode only."),
					labelLine("Group"),
					bodyLine("Acquisition"),
					labelLine("Syntax"),
					monoLine("ACQuire:FASTAcq:PALEtte {NORMal|TEMPerature|SPECtral|INVErted}"),
					monoLine("ACQuire:FASTAcq:PALEtte?"),
					labelLine("Arguments"),
					mixedLine("NORMal", " colors traces according to their channel."),
					bodyLine("This is the default color palette."),
					mixedLine("TEMPerature", " colors all traces using a multicolored palette."),
					labelLine("Related Commands"),
					bodyLine("ACQuire:MODe"),
					labelLine("Examples"),
					mixedLine("ACQUIRE:FASTACQ:PALETTE", " TEMPerature sets the palette."),
					monoLine("ACQUIRE:FASTACQ:PALETTE? might return :ACQUIRE:FASTACQ:PALETTE"),
					monoLine("TEMPERATURE."),
					headingLine("ACQuire:NUMACq?"),
					headingLine("(Query Only)"),
					bodyLine("This query returns the number of acquisitions."),
					labelLine("Group"),
					bodyLine("Acquisition"),
					labelLine("Syntax"),
					monoLine("ACQuire:NUMACq?"),
					labelLine("Returns"),
					bodyLine("The number of acquisitions as an integer."),
					labelLine("Conditions"),
					bodyLine("Requires option FASTRUN."),
					labelLine("Examples"),
					monoLine("ACQUIRE:NUMACQ?"),
					bodyLine("2-142"),
					bodyLine("4/5/6 Series MSO, 6 Series LPD Programmer Manual"),
				}}},
			},
			{
				Number: 2,
				Blocks: []layout.Block{{Lines: []layout.Line{
					headingLine("TRIGger:{A|B}"),
					bodyLine("Sets the trigger level to 50%."),
					labelLine("Group"),
					bodyLine("Trigger"),
					labelLine("Syntax"),
					monoLine("TRIGger:{A|B} SETLevel"),
					monoLine("TRIGger:{A|B}? "),
					labelLine("Arguments"),
					mixedLine("SETLevel", " sets the trigger level to 50% of the range."),
				}}},
			},
			{
				Number: 3,
				Blocks: []layout.Block{{Lines: []layout.Line{headingLine("Glossary")}}},
			},
		},
	}
}

func TestParseDocumentEndToEnd(t *testing.T) {
	res := ParseDocument(sampleDocument(), Options{Manual: "sample.pdf"})
	if res.Manual != "sample.pdf" || res.PageCount != 3 || res.RuleSet != "tektronix-mso" {
		t.Fatalf("result meta = %+v", res)
	}
	if len(res.Issues) != 0 {
		t.Fatalf("issues = %+v", res.Issues)
	}
	if len(res.Duplicates) != 0 {
		t.Fatalf("duplicates = %+v", res.Duplicates)
	}
	if len(res.Commands) != 3 {
		t.Fatalf("commands = %d, want 3", len(res.Commands))
	}

	c0 := res.Commands[0]
	if c0.ID != "ACQUIRE:FASTACQ:PALETTE" || c0.ShortName != "ACQ:FASTA:PALE" {
		t.Errorf("c0 IDs = %q / %q", c0.ID, c0.ShortName)
	}
	if c0.QueryOnly || c0.NoQueryForm || c0.Group != "Acquisition" {
		t.Errorf("c0 flags/group = %+v", c0)
	}
	if c0.Description != "Sets or queries the waveform grading for fast acquisition mode." {
		t.Errorf("c0 description = %q", c0.Description)
	}
	if len(c0.Notes) != 1 || !strings.HasPrefix(c0.Notes[0], "NOTE. Applies to fast acquisition") {
		t.Errorf("c0 notes = %v", c0.Notes)
	}
	if len(c0.Syntax) != 2 || c0.Syntax[0].Query || !c0.Syntax[1].Query {
		t.Errorf("c0 syntax = %+v", c0.Syntax)
	}
	if len(c0.Parameters) != 1 || c0.Parameters[0].Type != "enum" || len(c0.Parameters[0].Enum) != 4 {
		t.Fatalf("c0 parameters = %+v", c0.Parameters)
	}
	if got := c0.Parameters[0].Enum[0].Description; got != "colors traces according to their channel. This is the default color palette." {
		t.Errorf("NORMal desc = %q", got)
	}
	if len(c0.RelatedCommands) != 1 || c0.RelatedCommands[0] != "ACQuire:MODe" {
		t.Errorf("c0 related = %v", c0.RelatedCommands)
	}
	if len(c0.Examples) != 2 {
		t.Fatalf("c0 examples = %v, want 2", c0.Examples)
	}
	if !strings.Contains(c0.Examples[1], "TEMPERATURE.") {
		t.Errorf("c0 example1 not joined: %q", c0.Examples[1])
	}
	if c0.Source.Manual != "sample.pdf" || c0.Source.Page != 1 {
		t.Errorf("c0 source = %+v", c0.Source)
	}

	c1 := res.Commands[1]
	if c1.Name != "ACQuire:NUMACq?" || c1.ID != "ACQUIRE:NUMACQ" || !c1.QueryOnly {
		t.Errorf("c1 = %+v", c1)
	}
	if !strings.Contains(c1.Returns, "The number of acquisitions as an integer.") || c1.ResponseType != "Integer" {
		t.Errorf("c1 returns = %q type = %q", c1.Returns, c1.ResponseType)
	}
	if c1.Conditions != "Requires option FASTRUN." {
		t.Errorf("c1 conditions = %q", c1.Conditions)
	}

	c2 := res.Commands[2]
	if c2.ID != "TRIGGER:{A|B}" || len(c2.Syntax) != 2 {
		t.Errorf("c2 = %+v", c2)
	}
	if len(c2.Parameters) != 1 || c2.Parameters[0].Enum[0].Value != "SETLevel" {
		t.Fatalf("c2 parameters = %+v", c2.Parameters)
	}
	if c2.Parameters[0].Enum[0].Description != "sets the trigger level to 50% of the range." {
		t.Errorf("c2 SETLevel desc = %q", c2.Parameters[0].Enum[0].Description)
	}
}

func TestParseDocumentReportsMissingSyntax(t *testing.T) {
	doc := &layout.Document{
		PageCount: 1,
		Pages: []layout.Page{{
			Number: 1,
			Blocks: []layout.Block{{Lines: []layout.Line{
				headingLine("ACQuire?"),
				bodyLine("Queries the acquisition state."),
			}}},
		}},
	}
	res := ParseDocument(doc, Options{Manual: "sample.pdf"})
	if len(res.Commands) != 1 {
		t.Fatalf("commands = %d", len(res.Commands))
	}
	if len(res.Commands[0].Syntax) != 0 || len(res.Commands[0].Warnings) != 1 {
		t.Errorf("warnings = %v, syntax = %+v", res.Commands[0].Warnings, res.Commands[0].Syntax)
	}
	if len(res.Issues) != 1 || !strings.Contains(res.Issues[0].Reason, "no syntax lines") {
		t.Errorf("issues = %+v", res.Issues)
	}
}

func TestParseDocumentDuplicateCommands(t *testing.T) {
	doc := &layout.Document{
		PageCount: 1,
		Pages: []layout.Page{{
			Number: 1,
			Blocks: []layout.Block{{Lines: []layout.Line{
				headingLine("ACQuire:MODe"),
				labelLine("Syntax"),
				monoLine("ACQuire:MODe {SAMple|AVErage}"),
				headingLine("ACQuire:MODe"),
				labelLine("Syntax"),
				monoLine("ACQuire:MODe {SAMple|PEAKdetect}"),
			}}},
		}},
	}
	res := ParseDocument(doc, Options{Manual: "sample.pdf"})
	if len(res.Duplicates) != 1 || !res.Duplicates[0].Conflict || len(res.Duplicates[0].Pages) != 2 {
		t.Fatalf("duplicates = %+v", res.Duplicates)
	}
}

func TestParseDocumentEmpty(t *testing.T) {
	res := ParseDocument(nil, Options{Manual: "empty.pdf"})
	if res == nil || len(res.Commands) != 0 || len(res.Issues) == 0 {
		t.Fatalf("result = %+v", res)
	}
	if res.Commands == nil || res.Duplicates == nil || res.Issues == nil {
		t.Error("result slices must be non-nil for stable JSON output")
	}
}

func TestParseDocumentUsesDefaultRules(t *testing.T) {
	res := ParseDocument(sampleDocument(), Options{Manual: "sample.pdf"})
	if res.RuleSet != "tektronix-mso" {
		t.Errorf("RuleSet = %q, want tektronix-mso", res.RuleSet)
	}
}

func TestParseCleanUsesDefaultRules(t *testing.T) {
	rules := DefaultRules()
	cleaned := layout.Clean(sampleDocument(), layout.CleanOptions{Ignore: rules.Ignore})
	res := ParseClean(cleaned, Options{Manual: "sample.pdf"})
	if res.RuleSet != "tektronix-mso" || len(res.Commands) != 3 {
		t.Fatalf("result = %+v, want default rules and 3 commands", res)
	}
}

func TestParseHelperEdgeCases(t *testing.T) {
	desc, notes := parseDescription([]layout.CleanLine{{Text: "   "}, {Text: ""}})
	if desc != "" || len(notes) != 0 {
		t.Errorf("empty description = %q, notes %v", desc, notes)
	}

	examples := parseExamples([]layout.CleanLine{{Text: "first body line"}, {Text: "  "}, {Text: "second body line"}})
	if len(examples) != 1 || examples[0] != "first body line second body line" {
		t.Errorf("examples = %v", examples)
	}

	related := parseRelated([]layout.CleanLine{{Text: "A:B *IDN? 123"}})
	if len(related) != 2 || related[0] != "A:B" || related[1] != "*IDN?" {
		t.Errorf("related = %v", related)
	}

	if got := joinLineText([]layout.CleanLine{{Text: "  "}, {Text: "value"}}); got != "value" {
		t.Errorf("joinLineText = %q", got)
	}

	params := mergeParameters([]scpi.SyntaxForm{
		{Query: true, Parameters: []scpi.Parameter{{Name: "<NR1>", Type: "NR1"}}},
	})
	if len(params) != 1 || params[0].Type != "NR1" {
		t.Errorf("mergeParameters query fallback = %+v", params)
	}
}
