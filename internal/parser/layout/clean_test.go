package layout

import (
	"math"
	"regexp"
	"testing"
)

func TestCleanText(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"  speci\uFB01c   value  ", "specific value"},
		{"\u00a0de\uFB01ned\u200b", "defined"},
		{"line\twith\r\nbreaks", "line with breaks"},
		{"", ""},
		{"   ", ""},
	}
	for _, tc := range cases {
		if got := CleanText(tc.in); got != tc.want {
			t.Errorf("CleanText(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestCleanDerivesStylesAndFiltersLines(t *testing.T) {
	doc := &Document{
		PageCount: 1,
		Outline:   []OutlineEntry{{Level: 1, Title: "Commands", Page: 1}},
		Pages: []Page{{
			Number: 1, Width: 612, Height: 792,
			Blocks: []Block{{
				Lines: []Line{
					{Text: "Commands listed in alphabetical order", Spans: []Span{{Text: "Commands listed in alphabetical order", Font: "TimesNewRoman", Size: 11}}},
					{Text: "[Heading] ACQuire:MODe", Spans: []Span{{Text: "[Heading] ACQuire:MODe", Font: "ArialNarrow,Bold", Size: 15.9, Bold: true}}},
					{Text: "ACQUIRE:MODE?", Spans: []Span{{Text: "ACQUIRE:MODE?", Font: "LucidaConsole", Size: 9.8, Monospace: true}}},
					{Text: "NORMal colors traces", Spans: []Span{
						{Text: "NORMal", Font: "LucidaConsole", Size: 9.8, Monospace: true},
						{Text: " colors traces", Font: "TimesNewRoman", Size: 11},
					}},
					{Text: "2-141", Spans: []Span{{Text: "2-141", Font: "TimesNewRoman", Size: 11}}},
					{Text: "   ", Spans: []Span{{Text: "   ", Font: "TimesNewRoman", Size: 11}}},
				},
			}},
		}},
	}
	cleaned := Clean(doc, CleanOptions{Ignore: []*regexp.Regexp{
		regexp.MustCompile(`^Commands listed in alphabetical order$`),
		regexp.MustCompile(`^\d+-\d+$`),
	}})
	if len(cleaned.Pages) != 1 || len(cleaned.Pages[0].Lines) != 3 {
		t.Fatalf("clean lines = %+v, want 3 lines", cleaned.Pages)
	}
	heading := cleaned.Pages[0].Lines[0]
	if !heading.Bold || heading.Mono || heading.Font != "ArialNarrow,Bold" || heading.Size != 15.9 {
		t.Errorf("heading style = %+v", heading)
	}
	syntax := cleaned.Pages[0].Lines[1]
	if !syntax.Mono || syntax.Bold || !syntax.StartsMono() {
		t.Errorf("syntax style = %+v", syntax)
	}
	body := cleaned.Pages[0].Lines[2]
	if body.Mono || body.Bold || !body.StartsMono() {
		t.Errorf("body style = %+v (StartsMono should be true)", body)
	}
	if len(cleaned.Outline) != 1 || cleaned.Outline[0].Page != 1 {
		t.Errorf("outline not preserved: %+v", cleaned.Outline)
	}
}

func TestCleanLineFallsBackToSpanText(t *testing.T) {
	doc := &Document{Pages: []Page{{Number: 1, Blocks: []Block{{Lines: []Line{
		{Spans: []Span{
			{Text: "ACQuire", Font: "LucidaConsole", Size: 9.8, Monospace: true},
			{Text: "?", Font: "LucidaConsole", Size: 9.8, Monospace: true},
		}},
	}}}}}}
	cleaned := Clean(doc, CleanOptions{})
	if got := cleaned.Pages[0].Lines[0].Text; got != "ACQuire?" {
		t.Fatalf("Text = %q, want ACQuire?", got)
	}
}

func TestCleanNilDocument(t *testing.T) {
	if got := Clean(nil, CleanOptions{}); got == nil || len(got.Pages) != 0 {
		t.Fatalf("Clean(nil) = %+v, want empty document", got)
	}
}

func TestStartsMonoSkipsEmptySpans(t *testing.T) {
	l := CleanLine{Spans: []Span{{Text: "", Monospace: false}, {Text: "ABC", Monospace: true}}}
	if !l.StartsMono() {
		t.Fatal("StartsMono() = false, want true")
	}
	if (CleanLine{}).StartsMono() {
		t.Fatal("StartsMono() on empty line = true, want false")
	}
}

func TestCleanDropsLineWithOnlyEmptySpans(t *testing.T) {
	doc := &Document{Pages: []Page{{Number: 1, Blocks: []Block{{Lines: []Line{
		{Text: "has text but empty spans", Spans: []Span{{Text: "", Font: "TimesNewRoman", Size: 11}}},
	}}}}}}
	cleaned := Clean(doc, CleanOptions{})
	if len(cleaned.Pages) != 1 || len(cleaned.Pages[0].Lines) != 0 {
		t.Fatalf("lines = %+v, want none", cleaned.Pages)
	}
}

func TestLineStyleHelpersIgnoreEmptySpans(t *testing.T) {
	if lineBold([]Span{{Text: ""}}) {
		t.Error("lineBold(all empty) = true, want false")
	}
	if lineMono([]Span{{Text: ""}}) {
		t.Error("lineMono(all empty) = true, want false")
	}
	if got := CleanText("a\u00adb\u200bc\u0000d"); got != "abcd" {
		t.Errorf("CleanText control chars = %q, want abcd", got)
	}
}

func TestCleanSanitizesNonFiniteGeometry(t *testing.T) {
	doc := &Document{Pages: []Page{{
		Number: 1,
		Blocks: []Block{{Lines: []Line{{
			BBox: [4]float64{math.NaN(), math.Inf(1), math.Inf(-1), 12},
			Text: "body",
			Spans: []Span{{
				Text:   "body",
				BBox:   [4]float64{math.Inf(1), 1, math.NaN(), 2},
				Origin: [2]float64{math.NaN(), math.Inf(1)},
				Font:   "TimesNewRoman",
				Size:   math.NaN(),
			}},
		}}}},
	}}}
	cleaned := Clean(doc, CleanOptions{})
	if len(cleaned.Pages) != 1 || len(cleaned.Pages[0].Lines) != 1 {
		t.Fatalf("unexpected cleaned lines: %+v", cleaned.Pages)
	}
	line := cleaned.Pages[0].Lines[0]
	if line.BBox != [4]float64{0, 0, 0, 12} {
		t.Errorf("line BBox = %v, want sanitized values", line.BBox)
	}
	if line.Size != 0 {
		t.Errorf("line Size = %v, want 0 for NaN", line.Size)
	}
	span := line.Spans[0]
	if span.BBox != [4]float64{0, 1, 0, 2} || span.Origin != [2]float64{0, 0} {
		t.Errorf("span geometry = %+v, want sanitized values", span)
	}
}
