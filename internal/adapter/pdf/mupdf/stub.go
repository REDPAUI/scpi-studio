//go:build !cgo

package mupdf

import (
	"context"
	"errors"
	"fmt"

	"github.com/REDPAUI/scpi-studio/internal/parser/layout"
)

// ErrUnavailable is returned when the binary was built without cgo support.
var ErrUnavailable = errors.New("mupdf extractor unavailable: build with CGO_ENABLED=1 and the MuPDF runtime")

// Extractor is a stub used when cgo is disabled.
type Extractor struct{}

// New returns a stub extractor.
func New() *Extractor { return &Extractor{} }

// Version reports that MuPDF is not linked.
func Version() string { return "unavailable (cgo disabled)" }

// Extract always fails in stub builds.
func (e *Extractor) Extract(ctx context.Context, path string) (*layout.Document, error) {
	return e.ExtractWithLimits(ctx, path, ExtractOptions{})
}

// ExtractWithLimits always fails in stub builds.
func (*Extractor) ExtractWithLimits(ctx context.Context, path string, _ ExtractOptions) (*layout.Document, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("mupdf extract %q: %w", path, err)
	}
	return nil, fmt.Errorf("mupdf extract %q: %w", path, ErrUnavailable)
}
