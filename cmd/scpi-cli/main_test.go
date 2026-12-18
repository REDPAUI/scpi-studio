package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/REDPAUI/scpi-studio/internal/adapter/pdf/mupdf"
	"github.com/REDPAUI/scpi-studio/internal/domain/scpi"
)

const sampleManual = "../../tests/fixtures/manuals/MSO-Programmer-Manual-077130513.pdf"

func TestRunVersion(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"version"}, &out); err != nil {
		t.Fatalf("run(version) = %v", err)
	}
	if !strings.Contains(out.String(), "scpi-cli ") {
		t.Fatalf("version output = %q", out.String())
	}
}

func TestRunValidateConfig(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"validate-config", "../../tests/fixtures/config/valid.json"}, &out); err != nil {
		t.Fatalf("run(validate-config) = %v", err)
	}
	if !strings.Contains(out.String(), "config OK") {
		t.Fatalf("validate output = %q", out.String())
	}

	if err := run([]string{"validate-config", "../../tests/fixtures/config/invalid.json"}, &out); err == nil {
		t.Fatal("run(invalid config) = nil error, want error")
	}
}

func TestRunErrors(t *testing.T) {
	var out bytes.Buffer
	if err := run(nil, &out); err == nil {
		t.Error("run() with no args: want error")
	}
	if err := run([]string{"validate-config"}, &out); err == nil {
		t.Error("run(validate-config) without path: want error")
	}
	if err := run([]string{"bogus"}, &out); err == nil || !strings.Contains(err.Error(), "unknown command") {
		t.Errorf("run(bogus) = %v, want unknown command error", err)
	}
	if err := run([]string{"help"}, &out); err != nil || !strings.Contains(out.String(), "usage:") {
		t.Errorf("run(help) = %v, output %q", err, out.String())
	}
}

func TestRunParsePDFArguments(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"parse-pdf"}, &out); err == nil || !strings.Contains(err.Error(), "usage:") {
		t.Errorf("run(parse-pdf) without path = %v, want usage error", err)
	}
	if err := run([]string{"parse-pdf", "does-not-exist.pdf"}, &out); err == nil {
		t.Error("run(parse-pdf missing file) = nil error, want error")
	}
	if err := run([]string{"parse-pdf", "--bogus", "x.pdf"}, &out); err == nil {
		t.Error("run(parse-pdf unknown flag) = nil error, want error")
	}
}

func TestRunCLIExitCodes(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := runCLI([]string{"version"}, &out, &errBuf); code != 0 || errBuf.Len() != 0 {
		t.Fatalf("runCLI(version) = %d, stderr %q", code, errBuf.String())
	}
	out.Reset()
	errBuf.Reset()
	if code := runCLI([]string{"bogus"}, &out, &errBuf); code != 1 || !strings.Contains(errBuf.String(), "error: unknown command") {
		t.Fatalf("runCLI(bogus) = %d, stderr %q", code, errBuf.String())
	}
}

func TestRunParsePDFRejectsSameOutputAsInput(t *testing.T) {
	var out bytes.Buffer
	err := run([]string{"parse-pdf", "-o", sampleManual, sampleManual}, &out)
	if err == nil || !strings.Contains(err.Error(), "must not be the same as input PDF") {
		t.Fatalf("run(parse-pdf same output) = %v, want same-file error", err)
	}
}

func TestRunParsePDFWritesOutputFile(t *testing.T) {
	outDir := t.TempDir()
	outPath := filepath.Join(outDir, "commands.json")
	var stdout bytes.Buffer
	err := run([]string{"parse-pdf", "-o", outPath, "--manual", "custom.pdf", sampleManual}, &stdout)
	if errors.Is(err, mupdf.ErrUnavailable) {
		t.Skip("MuPDF runtime unavailable in this build")
	}
	if err != nil {
		t.Fatalf("run(parse-pdf -o) = %v", err)
	}
	if !strings.Contains(stdout.String(), "parsed custom.pdf: pages=1770 commands=2429") {
		t.Fatalf("stdout = %q", stdout.String())
	}
	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("read output: %v", err)
	}
	var result scpi.ParseResult
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("parse result JSON: %v", err)
	}
	if result.Manual != "custom.pdf" || len(result.Commands) != 2429 {
		t.Fatalf("result manual=%q commands=%d", result.Manual, len(result.Commands))
	}
	entries, err := os.ReadDir(outDir)
	if err != nil || len(entries) != 1 || entries[0].Name() != "commands.json" {
		t.Fatalf("unexpected output directory contents: %v, %v", entries, err)
	}
}

func TestRunParsePDFOutputWriteFailure(t *testing.T) {
	outPath := filepath.Join(t.TempDir(), "missing-dir", "commands.json")
	var stdout bytes.Buffer
	err := run([]string{"parse-pdf", "-o", outPath, sampleManual}, &stdout)
	if errors.Is(err, mupdf.ErrUnavailable) {
		t.Skip("MuPDF runtime unavailable in this build")
	}
	if err == nil || !strings.Contains(err.Error(), "write parse result") {
		t.Fatalf("run(parse-pdf unwritable output) = %v, want write error", err)
	}
}
