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
