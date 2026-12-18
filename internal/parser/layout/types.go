// Package layout holds the PDF text-layout model and cleaning helpers shared
// between the PDF adapter and the SCPI parsing rules.
package layout

// Span is a run of characters sharing one font, size and style.
type Span struct {
	Text      string     `json:"text"`
	BBox      [4]float64 `json:"bbox"`
	Origin    [2]float64 `json:"origin"`
	Font      string     `json:"font"`
	Size      float64    `json:"size"`
	Bold      bool       `json:"bold"`
	Monospace bool       `json:"monospace"`
	Color     uint32     `json:"color"`
}

// Line is a visual text line composed of spans.
type Line struct {
	BBox  [4]float64 `json:"bbox"`
	Text  string     `json:"text"`
	Spans []Span     `json:"spans"`
}

// Block groups lines (typically a paragraph or table cell) in reading order.
type Block struct {
	BBox  [4]float64 `json:"bbox"`
	Lines []Line     `json:"lines"`
}

// Page is one PDF page with 1-based number and page bounds.
type Page struct {
	Number int     `json:"number"`
	Width  float64 `json:"width"`
	Height float64 `json:"height"`
	Blocks []Block `json:"blocks"`
}

// OutlineEntry is a PDF bookmark entry.
type OutlineEntry struct {
	Level int    `json:"level"`
	Title string `json:"title"`
	Page  int    `json:"page"` // 1-based page number, 0 if unresolved
}

// Document is the raw structured-text extraction of a PDF file.
type Document struct {
	Path      string         `json:"-"`
	PageCount int            `json:"page_count"`
	Outline   []OutlineEntry `json:"outline"`
	Pages     []Page         `json:"pages"`
}

// CleanLine is a normalized line with derived style information.
type CleanLine struct {
	Page  int
	Text  string
	BBox  [4]float64
	Font  string
	Size  float64
	Bold  bool
	Mono  bool
	Spans []Span
}

// StartsMono reports whether the first visible span uses a monospace font.
func (l CleanLine) StartsMono() bool {
	for _, s := range l.Spans {
		if s.Text == "" {
			continue
		}
		return s.Monospace
	}
	return false
}

// CleanPage is a page after text normalization and line filtering.
type CleanPage struct {
	Number int
	Width  float64
	Height float64
	Lines  []CleanLine
}

// CleanDocument is the cleaned form of a Document.
type CleanDocument struct {
	Outline []OutlineEntry
	Pages   []CleanPage
}
