package mupdf

const (
	// DefaultMaxFileSize bounds the input PDF size (256 MiB) to avoid
	// exhausting memory on oversized or malformed documents.
	DefaultMaxFileSize int64 = 256 << 20
	// DefaultMaxPages bounds the number of pages extracted from one PDF.
	DefaultMaxPages = 10000
)

// ExtractOptions bounds resource usage during PDF extraction. Zero or negative
// values select the corresponding default limit.
type ExtractOptions struct {
	MaxFileSize int64
	MaxPages    int
}

func (o ExtractOptions) withDefaults() ExtractOptions {
	if o.MaxFileSize <= 0 {
		o.MaxFileSize = DefaultMaxFileSize
	}
	if o.MaxPages <= 0 {
		o.MaxPages = DefaultMaxPages
	}
	return o
}
