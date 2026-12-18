package app

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/REDPAUI/scpi-studio/internal/config"
	"github.com/REDPAUI/scpi-studio/internal/logging"
)

func TestRunLogsLifecycleUntilCancelled(t *testing.T) {
	var buf bytes.Buffer
	logger, err := logging.NewWithWriter(&buf, "info", "json", "app-test")
	if err != nil {
		t.Fatalf("NewWithWriter() = %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if err := New(config.Default(), logger).Run(ctx); err != nil {
		t.Fatalf("Run() = %v, want nil", err)
	}
	out := buf.String()
	if !strings.Contains(out, `"msg":"application started"`) {
		t.Errorf("missing start log: %s", out)
	}
	if !strings.Contains(out, `"msg":"application stopped"`) {
		t.Errorf("missing stop log: %s", out)
	}
	if !strings.Contains(out, `"component":"app-test"`) {
		t.Errorf("missing component attribute: %s", out)
	}
}

func TestNewHandlesNilLogger(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := New(config.Default(), nil).Run(ctx); err != nil {
		t.Fatalf("Run() with nil logger = %v, want nil", err)
	}
}

func TestBuildMetadataDefaults(t *testing.T) {
	if Version == "" || Commit == "" || BuildDate == "" {
		t.Fatalf("build metadata must not be empty: version=%q commit=%q buildDate=%q", Version, Commit, BuildDate)
	}
}
