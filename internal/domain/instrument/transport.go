package instrument

import "context"

// Transport is the protocol-independent contract for instrument communication.
// Implementations live in internal/adapter/transport and tests/mocks.
type Transport interface {
	Open(ctx context.Context) error
	Close() error
	Write(ctx context.Context, command string) error
	Query(ctx context.Context, command string) (string, error)
}
