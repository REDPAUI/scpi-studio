package mupdf

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const sampleManual = "../../../../tests/fixtures/manuals/MSO-Programmer-Manual-077130513.pdf"

func TestVersionNonEmpty(t *testing.T) {
	if Version() == "" {
		t.Fatal("Version() is empty")
	}
}

func TestExtractCancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := New().Extract(ctx, sampleManual); !errors.Is(err, context.Canceled) {
		t.Fatalf("Extract(cancelled) = %v, want context.Canceled", err)
	}
}

func TestExtractEmptyPath(t *testing.T) {
	if _, err := New().Extract(context.Background(), ""); err == nil {
		t.Fatal("Extract(empty path) = nil error, want error")
	}
}

func TestExtractInvalidFile(t *testing.T) {
	_, err := New().Extract(context.Background(), "does-not-exist.pdf")
	if err == nil {
		t.Fatal("Extract(missing) = nil error, want error")
	}
	if errors.Is(err, ErrUnavailable) {
		t.Skip("MuPDF runtime unavailable in this build")
	}
	if !strings.Contains(err.Error(), "mupdf extract") {
		t.Fatalf("error = %v, want mupdf extract context", err)
	}
}

func TestExtractInvalidPDFContent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "not-a.pdf")
	if err := os.WriteFile(path, []byte("this is not a pdf"), 0o644); err != nil {
		t.Fatalf("write invalid pdf: %v", err)
	}
	_, err := New().Extract(context.Background(), path)
	if errors.Is(err, ErrUnavailable) {
		t.Skip("MuPDF runtime unavailable in this build")
	}
	if err == nil {
		t.Fatal("Extract(invalid PDF) = nil error, want error")
	}
	if !strings.Contains(err.Error(), "mupdf extract") {
		t.Fatalf("error = %v, want mupdf extract context", err)
	}
}

func TestExtractRejectsNonRegularFile(t *testing.T) {
	_, err := New().Extract(context.Background(), t.TempDir())
	if errors.Is(err, ErrUnavailable) {
		t.Skip("MuPDF runtime unavailable in this build")
	}
	if err == nil || !strings.Contains(err.Error(), "not a regular file") {
		t.Fatalf("Extract(directory) = %v, want not a regular file error", err)
	}
}

func TestExtractEnforcesLimits(t *testing.T) {
	ctx := context.Background()
	_, err := New().ExtractWithLimits(ctx, sampleManual, ExtractOptions{MaxFileSize: 10})
	if errors.Is(err, ErrUnavailable) {
		t.Skip("MuPDF runtime unavailable in this build")
	}
	if err == nil || !strings.Contains(err.Error(), "exceeds limit") {
		t.Fatalf("ExtractWithLimits(size) = %v, want file size limit error", err)
	}

	_, err = New().ExtractWithLimits(ctx, sampleManual, ExtractOptions{MaxPages: 2})
	if err == nil || !strings.Contains(err.Error(), "exceeding limit of 2 pages") {
		t.Fatalf("ExtractWithLimits(pages) = %v, want page limit error", err)
	}
}

func TestExtractOptionsDefaults(t *testing.T) {
	got := (ExtractOptions{}).withDefaults()
	if got.MaxFileSize != DefaultMaxFileSize || got.MaxPages != DefaultMaxPages {
		t.Fatalf("defaults = %+v", got)
	}
	custom := ExtractOptions{MaxFileSize: -1, MaxPages: 5}.withDefaults()
	if custom.MaxFileSize != DefaultMaxFileSize || custom.MaxPages != 5 {
		t.Fatalf("custom defaults = %+v", custom)
	}
}

func TestDecodeLayout(t *testing.T) {
	if _, err := decodeLayout([]byte(`{"page_count":`)); err == nil || !strings.Contains(err.Error(), "decode layout JSON at offset") {
		t.Fatalf("decodeLayout(invalid) = %v, want offset error", err)
	}
	if _, err := decodeLayout([]byte(`{"page_count":2,"pages":[]}`)); err == nil || !strings.Contains(err.Error(), "inconsistent page count") {
		t.Fatalf("decodeLayout(inconsistent) = %v, want page count error", err)
	}
	doc, err := decodeLayout([]byte(`{"page_count":1,"outline":[{"level":1,"title":"t","page":1}],"pages":[{"number":1,"width":10,"height":20,"blocks":[]}]}`))
	if err != nil {
		t.Fatalf("decodeLayout(valid) = %v", err)
	}
	if doc.PageCount != 1 || len(doc.Pages) != 1 || doc.Pages[0].Number != 1 || len(doc.Outline) != 1 {
		t.Fatalf("decoded doc = %+v", doc)
	}
}

func TestExtractSampleManual(t *testing.T) {
	doc, err := New().Extract(context.Background(), sampleManual)
	if errors.Is(err, ErrUnavailable) {
		t.Skip("MuPDF runtime unavailable in this build")
	}
	if err != nil {
		t.Fatalf("Extract(sample manual) = %v", err)
	}
	if doc.PageCount != 1770 || len(doc.Pages) != 1770 {
		t.Fatalf("pages = %d/%d, want 1770", doc.PageCount, len(doc.Pages))
	}
	if doc.Pages[0].Number != 1 || doc.Pages[154].Number != 155 {
		t.Errorf("page numbering = %d, %d", doc.Pages[0].Number, doc.Pages[154].Number)
	}

	foundSection := false
	foundFirstCmd := false
	for _, e := range doc.Outline {
		if e.Title == "Commands listed in alphabetical order" && e.Page == 155 && e.Level == 2 {
			foundSection = true
		}
		if strings.HasPrefix(e.Title, "ACQuire?") && e.Page == 155 {
			foundFirstCmd = true
		}
	}
	if !foundSection {
		t.Error("outline missing 'Commands listed in alphabetical order' at page 155 level 2")
	}
	if !foundFirstCmd {
		t.Error("outline missing ACQuire? command entry at page 155")
	}

	page := doc.Pages[154]
	headingFound, syntaxFound := false, false
	for _, b := range page.Blocks {
		for _, l := range b.Lines {
			if strings.Contains(l.Text, "NORMal") {
				syntaxFound = true
			}
			for _, s := range l.Spans {
				if strings.Contains(s.Text, "ACQuire:FASTAcq:PALEtte") && s.Bold && strings.Contains(s.Font, "ArialNarrow") && s.Size >= 14 {
					headingFound = true
				}
			}
		}
	}
	if !headingFound {
		t.Error("page 155 missing command heading text")
	}
	if !syntaxFound {
		t.Error("page 155 missing argument/syntax text")
	}
}
