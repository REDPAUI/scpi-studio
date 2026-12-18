package main

import (
	"bytes"
	"strings"
	"testing"
)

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
