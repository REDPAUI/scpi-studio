package section

import (
	"testing"

	"github.com/REDPAUI/scpi-studio/internal/parser/layout"
)

func line(page int, text, font string, size float64, bold, mono bool) layout.CleanLine {
	return layout.CleanLine{
		Page: page, Text: text, Font: font, Size: size, Bold: bold, Mono: mono,
		Spans: []layout.Span{{Text: text, Font: font, Size: size, Bold: bold, Monospace: mono}},
	}
}

func heading(page int, text string) layout.CleanLine {
	return line(page, text, "ArialNarrow,Bold", 15.9, true, false)
}

func label(page int, text string) layout.CleanLine {
	return line(page, text, "ArialNarrow,Bold", 11.9, true, false)
}

func body(page int, text string) layout.CleanLine {
	return line(page, text, "TimesNewRoman", 11.0, false, false)
}

func syntaxLine(page int, text string) layout.CleanLine {
	return line(page, text, "LucidaConsole", 9.8, false, true)
}

func TestSplitCommandsWithOutline(t *testing.T) {
	doc := &layout.CleanDocument{
		Outline: []layout.OutlineEntry{
			{Level: 2, Title: "Preface", Page: 1},
			{Level: 2, Title: "Commands listed in alphabetical order", Page: 2},
			{Level: 3, Title: "ACQuire:MODe", Page: 2},
			{Level: 2, Title: "Glossary", Page: 4},
		},
		Pages: []layout.CleanPage{
			{Number: 1, Lines: []layout.CleanLine{heading(1, "Should Be Ignored")}},
			{Number: 2, Lines: []layout.CleanLine{
				heading(2, "ACQuire:MODe"),
				body(2, "Sets or queries the acquisition mode."),
				label(2, "Group"),
				body(2, "Acquisition"),
				label(2, "Syntax"),
				syntaxLine(2, "ACQuire:MODe {SAMple|PEAKdetect}"),
				syntaxLine(2, "ACQuire:MODe?"),
				label(2, "Related Commands"),
				syntaxLine(2, "ACQuire:NUMAVg"),
				label(2, "Examples"),
				syntaxLine(2, "ACQUIRE:MODE SAMPLE"),
				heading(2, "DISplay:WAVEView<x>:CURSor:ONEOVERDELTA?"),
				heading(2, "(Query Only)"),
				body(2, "Returns the cursor readout."),
				label(2, "Group"),
				body(2, "Cursor"),
				label(2, "Syntax"),
				syntaxLine(2, "DISplay:WAVEView<x>:CURSor:ONEOVERDELTA?"),
				label(2, "Returns"),
				body(2, "The readout value."),
				label(2, "Examples"),
				syntaxLine(2, "DISPLAY:WAVEVIEW1:CURSOR:ONEOVERDELTA? might return"),
			}},
			{Number: 3, Lines: []layout.CleanLine{
				body(3, "179.3E+3."),
				heading(3, "TRIGger:A:EDGE:SLOPe"),
				body(3, "Sets the edge slope."),
				label(3, "Group"),
				body(3, "Trigger"),
				label(3, "Conditions"),
				body(3, "Requires option XYZ."),
				label(3, "Syntax"),
				syntaxLine(3, "TRIGger:A:EDGE:SLOPe {RISe|FALL}"),
			}},
			{Number: 4, Lines: []layout.CleanLine{heading(4, "Glossary")}},
		},
	}

	cmds, issues := Split(doc, TektronixMSO())
	if len(issues) != 0 {
		t.Fatalf("issues = %+v", issues)
	}
	if len(cmds) != 3 {
		t.Fatalf("commands = %d, want 3: %+v", len(cmds), cmds)
	}
	c0 := cmds[0]
	if c0.Name != "ACQuire:MODe" || c0.QueryOnly || c0.NoQueryForm || c0.Page != 2 {
		t.Errorf("cmd0 = %+v", c0)
	}
	if len(c0.Description) != 1 || c0.Description[0].Text != "Sets or queries the acquisition mode." {
		t.Errorf("cmd0 description = %+v", c0.Description)
	}
	if len(c0.Group) != 1 || c0.Group[0].Text != "Acquisition" || len(c0.Syntax) != 2 || len(c0.Related) != 1 || len(c0.Examples) != 1 {
		t.Errorf("cmd0 sections = %+v", c0)
	}

	c1 := cmds[1]
	if c1.Name != "DISplay:WAVEView<x>:CURSor:ONEOVERDELTA?" || !c1.QueryOnly || c1.Page != 2 {
		t.Errorf("cmd1 heading merge/suffix failed: %+v", c1)
	}
	if len(c1.Returns) != 1 || c1.Returns[0].Text != "The readout value." {
		t.Errorf("cmd1 returns = %+v", c1.Returns)
	}
	if len(c1.Examples) != 2 || c1.Examples[1].Text != "179.3E+3." {
		t.Errorf("cmd1 examples = %+v, want cross-page continuation line", c1.Examples)
	}

	c2 := cmds[2]
	if c2.Name != "TRIGger:A:EDGE:SLOPe" || len(c2.Conditions) != 1 || len(c2.Syntax) != 1 {
		t.Errorf("cmd2 = %+v", c2)
	}
}

func TestSplitParseHeadingNoQueryForm(t *testing.T) {
	doc := &layout.CleanDocument{
		Pages: []layout.CleanPage{{
			Number: 1,
			Lines: []layout.CleanLine{
				heading(1, "ALIas:DELEte (No Query Form)"),
				label(1, "Syntax"),
				syntaxLine(1, "ALIas:DELEte"),
			},
		}},
	}
	cmds, issues := Split(doc, TektronixMSO())
	if len(issues) != 0 || len(cmds) != 1 {
		t.Fatalf("cmds=%+v issues=%+v", cmds, issues)
	}
	if cmds[0].Name != "ALIas:DELEte" || !cmds[0].NoQueryForm || cmds[0].QueryOnly {
		t.Errorf("heading parse = %+v", cmds[0])
	}
}

func TestSplitNoCommandsReportsIssue(t *testing.T) {
	doc := &layout.CleanDocument{
		Outline: []layout.OutlineEntry{{Level: 2, Title: "Commands listed in alphabetical order", Page: 1}},
		Pages:   []layout.CleanPage{{Number: 1, Lines: []layout.CleanLine{body(1, "just body text")}}},
	}
	cmds, issues := Split(doc, TektronixMSO())
	if len(cmds) != 0 || len(issues) != 1 {
		t.Fatalf("cmds=%+v issues=%+v, want one issue", cmds, issues)
	}
}

func TestSplitNilDocument(t *testing.T) {
	if _, issues := Split(nil, TektronixMSO()); len(issues) != 1 {
		t.Fatalf("issues = %+v, want 1", issues)
	}
}

func TestParseHeadingEmptyName(t *testing.T) {
	doc := &layout.CleanDocument{Pages: []layout.CleanPage{{Number: 1, Lines: []layout.CleanLine{heading(1, "(Query Only)")}}}}
	cmds, issues := Split(doc, TektronixMSO())
	if len(cmds) != 1 || len(issues) != 1 {
		t.Fatalf("cmds=%+v issues=%+v", cmds, issues)
	}
}

func TestSplitFallsBackWhenOutlinePageOutOfRange(t *testing.T) {
	doc := &layout.CleanDocument{
		Outline: []layout.OutlineEntry{
			{Level: 2, Title: "Commands listed in alphabetical order", Page: 99},
		},
		Pages: []layout.CleanPage{{
			Number: 1,
			Lines: []layout.CleanLine{
				heading(1, "ACQuire?"),
				label(1, "Syntax"),
				syntaxLine(1, "ACQuire?"),
			},
		}},
	}
	cmds, issues := Split(doc, TektronixMSO())
	if len(issues) != 0 || len(cmds) != 1 || cmds[0].Name != "ACQuire?" {
		t.Fatalf("cmds=%+v issues=%+v, want fallback scan of all pages", cmds, issues)
	}
}

func TestSplitClampsOutlineEndToPageCount(t *testing.T) {
	doc := &layout.CleanDocument{
		Outline: []layout.OutlineEntry{
			{Level: 2, Title: "Commands listed in alphabetical order", Page: 1},
			{Level: 2, Title: "Glossary", Page: 99},
		},
		Pages: []layout.CleanPage{
			{Number: 1, Lines: []layout.CleanLine{heading(1, "ACQuire:MODe"), label(1, "Syntax"), syntaxLine(1, "ACQuire:MODe {ON|OFF}")}},
			{Number: 2, Lines: []layout.CleanLine{heading(2, "TRIGger:A"), label(2, "Syntax"), syntaxLine(2, "TRIGger:A?")}},
		},
	}
	cmds, issues := Split(doc, TektronixMSO())
	if len(issues) != 0 || len(cmds) != 2 {
		t.Fatalf("cmds=%+v issues=%+v, want both commands included", cmds, issues)
	}
}

func TestSplitCustomRulesWithoutFontFilters(t *testing.T) {
	rules := Rules{
		Name:           "custom",
		HeadingMinSize: 10,
		LabelMinSize:   8,
		LabelMaxSize:   12,
		Labels:         map[string]string{"syntax": "syntax"},
	}
	doc := &layout.CleanDocument{Pages: []layout.CleanPage{{
		Number: 1,
		Lines: []layout.CleanLine{
			line(1, "ACQuire?", "AnyFont", 12, true, false),
			line(1, "Syntax", "AnyFont", 9, true, false),
			line(1, "ACQuire?", "AnyFont", 9, false, true),
		},
	}}}
	cmds, issues := Split(doc, rules)
	if len(issues) != 0 || len(cmds) != 1 {
		t.Fatalf("cmds=%+v issues=%+v", cmds, issues)
	}
	if cmds[0].Name != "ACQuire?" || len(cmds[0].Syntax) != 1 {
		t.Fatalf("cmd = %+v", cmds[0])
	}
}

func TestRulesRejectMismatchedStyle(t *testing.T) {
	rules := TektronixMSO()
	if rules.isHeading("TimesNewRoman", 16, true) {
		t.Error("isHeading accepted wrong font")
	}
	if rules.isHeading("ArialNarrow", 16, false) {
		t.Error("isHeading accepted non-bold line")
	}
	if _, ok := rules.labelKind("TimesNewRoman", 11.9, true, "Syntax"); ok {
		t.Error("labelKind accepted wrong font")
	}
	if _, ok := rules.labelKind("ArialNarrow", 14, true, "Syntax"); ok {
		t.Error("labelKind accepted size out of range")
	}
}

func TestJoinTextAndCommandPageRangeEdges(t *testing.T) {
	if joinText("", "b") != "b" || joinText("a", "") != "a" || joinText("a", "b") != "a b" {
		t.Error("joinText edge case failed")
	}
	doc := &layout.CleanDocument{Pages: []layout.CleanPage{{Number: 1}}}
	if _, _, ok := commandPageRange(doc, Rules{CommandSectionTitle: "Commands"}); ok {
		t.Error("commandPageRange(no outline) = true, want false")
	}
	doc.Outline = []layout.OutlineEntry{{Level: 2, Title: "Other", Page: 1}}
	if _, _, ok := commandPageRange(doc, Rules{CommandSectionTitle: "Commands"}); ok {
		t.Error("commandPageRange(title mismatch) = true, want false")
	}
	doc.Outline = []layout.OutlineEntry{{Level: 2, Title: "Commands", Page: 0}}
	if _, _, ok := commandPageRange(doc, Rules{CommandSectionTitle: "Commands"}); ok {
		t.Error("commandPageRange(zero page) = true, want false")
	}
}
