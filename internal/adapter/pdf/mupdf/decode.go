package mupdf

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/REDPAUI/scpi-studio/internal/parser/layout"
)

// decodeLayout decodes the JSON produced by the C shim. It is kept independent
// of cgo so its error handling can be unit tested in every build mode.
func decodeLayout(data []byte) (*layout.Document, error) {
	var doc layout.Document
	if err := json.Unmarshal(data, &doc); err != nil {
		offset := int64(-1)
		var synErr *json.SyntaxError
		if errors.As(err, &synErr) {
			offset = synErr.Offset
		}
		return nil, fmt.Errorf("decode layout JSON at offset %d: %w", offset, err)
	}
	if doc.PageCount < 0 || len(doc.Pages) != doc.PageCount {
		return nil, fmt.Errorf("decode layout JSON: inconsistent page count %d (got %d pages)", doc.PageCount, len(doc.Pages))
	}
	return &doc, nil
}
