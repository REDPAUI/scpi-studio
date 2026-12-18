package layout

import (
	"math"
	"regexp"
	"strings"
	"unicode"
)

// CleanOptions controls line normalization and filtering.
type CleanOptions struct {
	Ignore []*regexp.Regexp
}

var ligatureReplacer = strings.NewReplacer(
	"\uFB00", "ff",
	"\uFB01", "fi",
	"\uFB02", "fl",
	"\uFB03", "ffi",
	"\uFB04", "ffl",
	"\uFB05", "st",
	"\uFB06", "st",
)

// Clean normalizes text (ligatures, non-breaking spaces, whitespace),
// filters ignored lines such as headers and footers, and derives line styles.
// Line order from the PDF extractor is preserved because MuPDF already emits
// blocks and lines in document reading order.
func Clean(doc *Document, opts CleanOptions) *CleanDocument {
	if doc == nil {
		return &CleanDocument{}
	}
	out := &CleanDocument{Outline: append([]OutlineEntry(nil), doc.Outline...)}
	out.Pages = make([]CleanPage, 0, len(doc.Pages))
	for _, page := range doc.Pages {
		cp := CleanPage{Number: page.Number, Width: page.Width, Height: page.Height}
		for _, block := range page.Blocks {
			for _, line := range block.Lines {
				cl, ok := cleanLine(page.Number, line, opts.Ignore)
				if ok {
					cp.Lines = append(cp.Lines, cl)
				}
			}
		}
		out.Pages = append(out.Pages, cp)
	}
	return out
}

func cleanLine(page int, line Line, ignore []*regexp.Regexp) (CleanLine, bool) {
	raw := line.Text
	if raw == "" {
		var b strings.Builder
		for _, s := range line.Spans {
			b.WriteString(s.Text)
		}
		raw = b.String()
	}
	text := CleanText(raw)
	if text == "" {
		return CleanLine{}, false
	}
	for _, re := range ignore {
		if re.MatchString(text) {
			return CleanLine{}, false
		}
	}
	spans := make([]Span, len(line.Spans))
	for i, s := range line.Spans {
		s.Text = CleanText(s.Text)
		s.BBox = sanitizeBBox(s.BBox)
		s.Origin[0] = sanitizeFloat(s.Origin[0])
		s.Origin[1] = sanitizeFloat(s.Origin[1])
		s.Size = sanitizeFloat(s.Size)
		spans[i] = s
	}

	var dominant *Span
	for i := range spans {
		s := &spans[i]
		if s.Text == "" {
			continue
		}
		if dominant == nil || s.Size > dominant.Size {
			dominant = s
		}
	}
	if dominant == nil {
		return CleanLine{}, false
	}

	cl := CleanLine{
		Page:  page,
		Text:  text,
		BBox:  sanitizeBBox(line.BBox),
		Font:  dominant.Font,
		Size:  dominant.Size,
		Bold:  lineBold(spans),
		Mono:  lineMono(spans),
		Spans: spans,
	}
	return cl, true
}

func sanitizeFloat(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	return v
}

func sanitizeBBox(b [4]float64) [4]float64 {
	for i := range b {
		b[i] = sanitizeFloat(b[i])
	}
	return b
}

func lineBold(spans []Span) bool {
	visible := 0
	for _, s := range spans {
		if s.Text == "" {
			continue
		}
		visible++
		if !s.Bold {
			return false
		}
	}
	return visible > 0
}

func lineMono(spans []Span) bool {
	visible := 0
	for _, s := range spans {
		if s.Text == "" {
			continue
		}
		visible++
		if !s.Monospace {
			return false
		}
	}
	return visible > 0
}

// CleanText expands ligatures, replaces non-breaking and control whitespace,
// collapses whitespace runs to single spaces and trims the result.
func CleanText(s string) string {
	if s == "" {
		return ""
	}
	s = ligatureReplacer.Replace(s)
	var b strings.Builder
	b.Grow(len(s))
	space := false
	for _, r := range s {
		switch {
		case r == '\u00a0' || r == '\u2007' || r == '\u202f' || r == '\t' || r == '\n' || r == '\r':
			r = ' '
		case r == '\u00ad' || r == '\u200b' || r == '\ufeff':
			continue
		case unicode.IsControl(r):
			continue
		}
		if unicode.IsSpace(r) {
			if b.Len() == 0 {
				continue
			}
			if space {
				continue
			}
			space = true
			b.WriteByte(' ')
			continue
		}
		space = false
		b.WriteRune(r)
	}
	return strings.TrimRight(b.String(), " ")
}
