package instrumentmock

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
)

func TestWriteAndQueryRecordCommands(t *testing.T) {
	ctx := context.Background()
	tr := New()
	tr.OnQuery("*IDN?", "Mock,Scope,0,1.0")

	if err := tr.Open(ctx); err != nil {
		t.Fatalf("Open() = %v", err)
	}
	if !tr.Opened() {
		t.Fatal("Opened() = false after Open")
	}
	if err := tr.Write(ctx, ":RUN"); err != nil {
		t.Fatalf("Write() = %v", err)
	}
	resp, err := tr.Query(ctx, "*IDN?")
	if err != nil || resp != "Mock,Scope,0,1.0" {
		t.Fatalf("Query() = %q, %v; want scripted response", resp, err)
	}
	if err := tr.Close(); err != nil {
		t.Fatalf("Close() = %v", err)
	}
	if tr.Opened() {
		t.Fatal("Opened() = true after Close")
	}
	got := tr.Commands()
	want := []string{":RUN", "*IDN?"}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("Commands() = %v, want %v", got, want)
	}
}

func TestRequiresOpenTransport(t *testing.T) {
	tr := New()
	if err := tr.Write(context.Background(), ":RUN"); err == nil || !strings.Contains(err.Error(), "not open") {
		t.Fatalf("Write() before Open = %v, want not open error", err)
	}
	if _, err := tr.Query(context.Background(), "*IDN?"); err == nil || !strings.Contains(err.Error(), "not open") {
		t.Fatalf("Query() before Open = %v, want not open error", err)
	}
}

func TestUnscriptedQueryFails(t *testing.T) {
	tr := New()
	_ = tr.Open(context.Background())
	if _, err := tr.Query(context.Background(), ":MEAS?"); err == nil || !strings.Contains(err.Error(), "no scripted response") {
		t.Fatalf("Query(unscripted) = %v, want no scripted response error", err)
	}
}

func TestInjectedFailures(t *testing.T) {
	ctx := context.Background()
	tr := New()
	boom := errors.New("boom")
	tr.FailOpen(boom)
	if err := tr.Open(ctx); !errors.Is(err, boom) {
		t.Fatalf("Open() = %v, want boom", err)
	}

	tr = New()
	_ = tr.Open(ctx)
	tr.FailWrites(boom)
	if err := tr.Write(ctx, ":RUN"); !errors.Is(err, boom) {
		t.Fatalf("Write() = %v, want boom", err)
	}
	tr.FailQueries(boom)
	if _, err := tr.Query(ctx, "*IDN?"); !errors.Is(err, boom) {
		t.Fatalf("Query() = %v, want boom", err)
	}
	tr.OnQuery("*IDN?", "ok")
	tr.FailQueries(nil)
	if resp, err := tr.Query(ctx, "*IDN?"); err != nil || resp != "ok" {
		t.Fatalf("Query() after clearing failure = %q, %v; want ok", resp, err)
	}
}

func TestCancelledContextIsRejected(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	tr := New()
	if err := tr.Open(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("Open(cancelled) = %v, want context.Canceled", err)
	}
}

func TestCancelledContextAfterOpenIsRejected(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	tr := New()
	if err := tr.Open(ctx); err != nil {
		t.Fatalf("Open() = %v", err)
	}
	tr.OnQuery("*IDN?", "Mock,Scope,0,1.0")
	cancel()
	if err := tr.Write(ctx, ":RUN"); !errors.Is(err, context.Canceled) {
		t.Fatalf("Write(cancelled) = %v, want context.Canceled", err)
	}
	if _, err := tr.Query(ctx, "*IDN?"); !errors.Is(err, context.Canceled) {
		t.Fatalf("Query(cancelled) = %v, want context.Canceled", err)
	}
}

func TestConcurrentAccessIsRaceFree(t *testing.T) {
	ctx := context.Background()
	tr := New()
	tr.OnQuery("*IDN?", "Mock,Scope,0,1.0")
	if err := tr.Open(ctx); err != nil {
		t.Fatalf("Open() = %v", err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				_ = tr.Write(ctx, fmt.Sprintf(":CMD%d:%d", n, j))
				_, _ = tr.Query(ctx, "*IDN?")
				_ = tr.Commands()
				_ = tr.Opened()
				tr.OnQuery("*IDN?", "Mock,Scope,0,1.0")
			}
		}(i)
	}
	wg.Wait()
	if got := len(tr.Commands()); got != 8*50*2 {
		t.Fatalf("Commands() len = %d, want %d", got, 8*50*2)
	}
	if err := tr.Close(); err != nil {
		t.Fatalf("Close() = %v", err)
	}
}
