//go:build cgo

// Package mupdf extracts structured text layout from PDF manuals using MuPDF.
package mupdf

/*
#cgo LDFLAGS: -lmupdf -lm
#include <stdlib.h>
// mupdf_extract_json returns a malloc'ed JSON buffer (ownership passes to Go,
// which must free it with free()) or NULL with a malloc'ed error string in
// err_out. max_pages <= 0 disables the page limit.
char *mupdf_extract_json(const char *path, int max_pages, char **err_out, size_t *out_len);
const char *mupdf_version_string(void);
*/
import "C"

import (
	"context"
	"fmt"
	"math"
	"os"
	"unsafe"

	"github.com/REDPAUI/scpi-studio/internal/parser/layout"
)

// ErrUnavailable is returned by the non-cgo stub implementation.
var ErrUnavailable = fmt.Errorf("mupdf extractor unavailable")

// Extractor implements layout extraction on top of the MuPDF C library.
type Extractor struct{}

// New returns a MuPDF-backed extractor.
func New() *Extractor { return &Extractor{} }

// Version returns the linked MuPDF library version.
func Version() string { return C.GoString(C.mupdf_version_string()) }

// Extract reads all pages and the outline of the PDF at path using default
// file-size and page-count limits.
func (e *Extractor) Extract(ctx context.Context, path string) (*layout.Document, error) {
	return e.ExtractWithLimits(ctx, path, ExtractOptions{})
}

// ExtractWithLimits reads the PDF at path subject to the provided limits.
// Context cancellation is checked before and after the native extraction call;
// the call itself is bounded by the file-size and page-count limits.
func (*Extractor) ExtractWithLimits(ctx context.Context, path string, opts ExtractOptions) (*layout.Document, error) {
	opts = opts.withDefaults()
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("mupdf extract %q: %w", path, err)
	}
	if path == "" {
		return nil, fmt.Errorf("mupdf extract: path must not be empty")
	}
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("mupdf extract %q: stat file: %w", path, err)
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("mupdf extract %q: not a regular file", path)
	}
	if info.Size() > opts.MaxFileSize {
		return nil, fmt.Errorf("mupdf extract %q: file size %d bytes exceeds limit of %d bytes", path, info.Size(), opts.MaxFileSize)
	}

	cpath := C.CString(path)
	defer C.free(unsafe.Pointer(cpath))

	var cerr *C.char
	var n C.size_t
	res := C.mupdf_extract_json(cpath, C.int(opts.MaxPages), &cerr, &n)
	if res == nil {
		msg := "unknown MuPDF error"
		if cerr != nil {
			msg = C.GoString(cerr)
			C.free(unsafe.Pointer(cerr))
		}
		return nil, fmt.Errorf("mupdf extract %q: %s", path, msg)
	}
	defer C.free(unsafe.Pointer(res))

	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("mupdf extract %q: %w", path, err)
	}
	if uint64(n) > math.MaxInt32 {
		return nil, fmt.Errorf("mupdf extract %q: extracted layout (%d bytes) exceeds supported buffer size", path, uint64(n))
	}
	data := C.GoBytes(unsafe.Pointer(res), C.int(n))
	doc, err := decodeLayout(data)
	if err != nil {
		return nil, fmt.Errorf("mupdf extract %q: %w", path, err)
	}
	doc.Path = path
	return doc, nil
}
