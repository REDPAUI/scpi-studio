// Package instrumentmock provides a scripted, in-memory instrument transport for tests.
package instrumentmock

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/REDPAUI/scpi-studio/internal/domain/instrument"
)

var _ instrument.Transport = (*Transport)(nil)

type Transport struct {
	mu        sync.Mutex
	opened    bool
	commands  []string
	responses map[string]string
	openErr   error
	writeErr  error
	queryErr  error
}

func New() *Transport {
	return &Transport{responses: make(map[string]string)}
}

// OnQuery scripts the response returned for a query command.
func (t *Transport) OnQuery(command, response string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.responses[command] = response
}

func (t *Transport) FailOpen(err error)    { t.mu.Lock(); t.openErr = err; t.mu.Unlock() }
func (t *Transport) FailWrites(err error)  { t.mu.Lock(); t.writeErr = err; t.mu.Unlock() }
func (t *Transport) FailQueries(err error) { t.mu.Lock(); t.queryErr = err; t.mu.Unlock() }

func (t *Transport) Open(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("mock open: %w", err)
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.openErr != nil {
		return fmt.Errorf("mock open: %w", t.openErr)
	}
	t.opened = true
	return nil
}

func (t *Transport) Close() error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.opened = false
	return nil
}

func (t *Transport) Write(ctx context.Context, command string) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if err := t.checkReady(ctx, "write"); err != nil {
		return err
	}
	if t.writeErr != nil {
		return fmt.Errorf("mock write %q: %w", command, t.writeErr)
	}
	t.commands = append(t.commands, command)
	return nil
}

func (t *Transport) Query(ctx context.Context, command string) (string, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if err := t.checkReady(ctx, "query"); err != nil {
		return "", err
	}
	if t.queryErr != nil {
		return "", fmt.Errorf("mock query %q: %w", command, t.queryErr)
	}
	t.commands = append(t.commands, command)
	response, ok := t.responses[command]
	if !ok {
		return "", fmt.Errorf("mock query %q: no scripted response", command)
	}
	return response, nil
}

// Commands returns a copy of every command accepted so far, in order.
func (t *Transport) Commands() []string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return append([]string(nil), t.commands...)
}

// Opened reports whether the transport is currently open.
func (t *Transport) Opened() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.opened
}

func (t *Transport) checkReady(ctx context.Context, op string) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("mock %s: %w", op, err)
	}
	if !t.opened {
		return fmt.Errorf("mock %s: %w", op, errors.New("transport is not open"))
	}
	return nil
}
