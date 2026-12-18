package logging

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseLevel(t *testing.T) {
	cases := map[string]slog.Level{
		"debug": slog.LevelDebug,
		"INFO":  slog.LevelInfo,
		" warn": slog.LevelWarn,
		"Error": slog.LevelError,
	}
	for input, want := range cases {
		got, err := ParseLevel(input)
		if err != nil {
			t.Errorf("ParseLevel(%q) error = %v", input, err)
			continue
		}
		if got != want {
			t.Errorf("ParseLevel(%q) = %v, want %v", input, got, want)
		}
	}
	if _, err := ParseLevel("verbose"); err == nil {
		t.Error("ParseLevel(verbose) = nil error, want error")
	}
}

func TestNewWithWriterJSONIncludesComponent(t *testing.T) {
	var buf bytes.Buffer
	logger, err := NewWithWriter(&buf, "debug", "json", "unit")
	if err != nil {
		t.Fatalf("NewWithWriter() = %v", err)
	}
	logger.Info("hello", slog.Int("answer", 42))

	var entry map[string]any
	if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
		t.Fatalf("log output is not JSON: %v\n%s", err, buf.String())
	}
	if entry["msg"] != "hello" || entry["component"] != "unit" || entry["answer"] != float64(42) {
		t.Fatalf("unexpected log entry: %v", entry)
	}
}

func TestNewWithWriterRespectsLevel(t *testing.T) {
	var buf bytes.Buffer
	logger, err := NewWithWriter(&buf, "warn", "text", "")
	if err != nil {
		t.Fatalf("NewWithWriter() = %v", err)
	}
	logger.Info("hidden")
	if buf.Len() != 0 {
		t.Fatalf("info log emitted at warn level: %q", buf.String())
	}
	logger.Warn("shown")
	if !strings.Contains(buf.String(), "shown") {
		t.Fatalf("warn log missing from output: %q", buf.String())
	}
}

func TestNewWithWriterRejectsInvalidOptions(t *testing.T) {
	if _, err := NewWithWriter(nil, "info", "json", ""); err == nil {
		t.Error("nil writer: want error")
	}
	if _, err := NewWithWriter(&bytes.Buffer{}, "info", "xml", ""); err == nil {
		t.Error("invalid format: want error")
	}
	if _, err := NewWithWriter(&bytes.Buffer{}, "verbose", "json", ""); err == nil {
		t.Error("invalid level: want error")
	}
}

func TestNewWritesToFileAndCloses(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.log")
	logger, err := New(Options{Level: "info", Format: "text", Output: path}, "unit")
	if err != nil {
		t.Fatalf("New() = %v", err)
	}
	logger.Info("persisted message", slog.String("k", "v"))
	if err := logger.Close(); err != nil {
		t.Fatalf("Close() = %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read log file: %v", err)
	}
	if !strings.Contains(string(data), "persisted message") || !strings.Contains(string(data), "component=unit") {
		t.Fatalf("log file contents = %q", data)
	}
}

func TestNewReturnsErrorForUnwritableOutput(t *testing.T) {
	if _, err := New(Options{Level: "info", Format: "json", Output: filepath.Join(t.TempDir(), "missing-dir", "app.log")}, "unit"); err == nil {
		t.Fatal("New() with missing parent dir = nil error, want error")
	}
}

func TestNewWritesToStderrOutput(t *testing.T) {
	logger, err := New(Options{Level: "info", Format: "json", Output: " stderr "}, "unit")
	if err != nil {
		t.Fatalf("New(stderr) = %v", err)
	}
	if err := logger.Close(); err != nil {
		t.Fatalf("Close() = %v", err)
	}
	if err := logger.Close(); err != nil {
		t.Fatalf("second Close() = %v, want nil", err)
	}
}

func TestNewCleansUpFileWhenFormatInvalid(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.log")
	if _, err := New(Options{Level: "info", Format: "xml", Output: path}, "unit"); err == nil {
		t.Fatal("New(invalid format, file output) = nil error, want error")
	}
	if err := os.Remove(path); err != nil {
		t.Fatalf("log file was not closed after failed New: %v", err)
	}
}

type failingCloser struct {
	calls int
	err   error
}

func (f *failingCloser) Close() error {
	f.calls++
	return f.err
}

func TestLoggerCloseIsIdempotentAndReturnsError(t *testing.T) {
	closeErr := errors.New("close boom")
	fc := &failingCloser{err: closeErr}
	logger := &Logger{Logger: slog.New(slog.DiscardHandler), closer: fc}
	if err := logger.Close(); !errors.Is(err, closeErr) {
		t.Fatalf("first Close() = %v, want %v", err, closeErr)
	}
	if err := logger.Close(); !errors.Is(err, closeErr) {
		t.Fatalf("second Close() = %v, want %v", err, closeErr)
	}
	if fc.calls != 1 {
		t.Fatalf("closer called %d times, want 1", fc.calls)
	}
}

func TestLoggerCloseWithoutCloserAndNilReceiver(t *testing.T) {
	logger := &Logger{Logger: slog.New(slog.DiscardHandler)}
	if err := logger.Close(); err != nil {
		t.Fatalf("Close() without closer = %v", err)
	}
	var nilLogger *Logger
	if err := nilLogger.Close(); err != nil {
		t.Fatalf("nil Close() = %v", err)
	}
}
