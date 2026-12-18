package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunVersion(t *testing.T) {
	var out bytes.Buffer
	if err := run(context.Background(), []string{"--version"}, &out); err != nil {
		t.Fatalf("run(--version) = %v", err)
	}
	if !strings.Contains(out.String(), "scpi-studio ") {
		t.Fatalf("version output = %q", out.String())
	}
}

func TestRunRejectsMissingConfig(t *testing.T) {
	var out bytes.Buffer
	if err := run(context.Background(), []string{"--config", "does-not-exist.json"}, &out); err == nil {
		t.Fatal("run(missing config) = nil error, want error")
	}
}

func TestRunLifecycleWithFileLogging(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "studio.log")
	cfgPath := filepath.Join(dir, "config.json")
	cfgJSON := fmt.Sprintf(`{"version":1,"logging":{"level":"info","format":"json","output":%q}}`, filepath.ToSlash(logPath))
	if err := os.WriteFile(cfgPath, []byte(cfgJSON), 0o644); err != nil {
		t.Fatalf("write temp config: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var out bytes.Buffer
	if err := run(ctx, []string{"--config", cfgPath}, &out); err != nil {
		t.Fatalf("run(cancelled lifecycle) = %v", err)
	}
	data, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("read log file: %v", err)
	}
	if !strings.Contains(string(data), "application started") || !strings.Contains(string(data), "application stopped") {
		t.Fatalf("log contents = %q, want start and stop entries", data)
	}
}

func TestRunRejectsInvalidFlag(t *testing.T) {
	var out bytes.Buffer
	if err := run(context.Background(), []string{"--bogus-flag"}, &out); err == nil {
		t.Fatal("run(invalid flag) = nil error, want error")
	}
}

func TestRunLoggerInitError(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.json")
	logPath := filepath.Join(dir, "missing", "studio.log")
	cfgJSON := fmt.Sprintf(`{"version":1,"logging":{"level":"info","format":"json","output":%q}}`, filepath.ToSlash(logPath))
	if err := os.WriteFile(cfgPath, []byte(cfgJSON), 0o644); err != nil {
		t.Fatalf("write temp config: %v", err)
	}
	var out bytes.Buffer
	err := run(context.Background(), []string{"--config", cfgPath}, &out)
	if err == nil || !strings.Contains(err.Error(), "open log output") {
		t.Fatalf("run(unwritable log output) = %v, want logger init error", err)
	}
}

func TestMainExitCodes(t *testing.T) {
	var out, errBuf bytes.Buffer
	if code := mainExit([]string{"--version"}, &out, &errBuf); code != 0 || !strings.Contains(out.String(), "scpi-studio ") {
		t.Fatalf("mainExit(--version) = %d, stdout %q, stderr %q", code, out.String(), errBuf.String())
	}
	out.Reset()
	errBuf.Reset()
	if code := mainExit([]string{"--config", "does-not-exist.json"}, &out, &errBuf); code != 1 || !strings.Contains(errBuf.String(), "error:") {
		t.Fatalf("mainExit(missing config) = %d, stderr %q", code, errBuf.String())
	}
	out.Reset()
	errBuf.Reset()
	if code := mainExit([]string{"--bogus-flag"}, &out, &errBuf); code != 1 || errBuf.Len() == 0 {
		t.Fatalf("mainExit(invalid flag) = %d, stderr %q", code, errBuf.String())
	}
}
