package logging

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"
	"sync"
)

type Options struct {
	Level  string
	Format string
	Output string
}

// Logger wraps slog.Logger with an optional owned file that must be closed.
// Close is safe to call multiple times and from multiple goroutines.
type Logger struct {
	*slog.Logger
	closer    io.Closer
	closeOnce sync.Once
	closeErr  error
}

func ParseLevel(level string) (slog.Level, error) {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "debug":
		return slog.LevelDebug, nil
	case "info":
		return slog.LevelInfo, nil
	case "warn":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return 0, fmt.Errorf("unknown log level %q: expected debug, info, warn, or error", level)
	}
}

func New(opts Options, component string) (*Logger, error) {
	writer, closer, err := openWriter(opts.Output)
	if err != nil {
		return nil, err
	}
	logger, err := NewWithWriter(writer, opts.Level, opts.Format, component)
	if err != nil {
		if closer != nil {
			if closeErr := closer.Close(); closeErr != nil {
				return nil, errors.Join(err, fmt.Errorf("close log output: %w", closeErr))
			}
		}
		return nil, err
	}
	return &Logger{Logger: logger, closer: closer}, nil
}

func NewWithWriter(w io.Writer, level, format, component string) (*slog.Logger, error) {
	if w == nil {
		return nil, fmt.Errorf("log writer must not be nil")
	}
	lvl, err := ParseLevel(level)
	if err != nil {
		return nil, err
	}
	handlerOpts := &slog.HandlerOptions{Level: lvl}
	var handler slog.Handler
	switch strings.ToLower(strings.TrimSpace(format)) {
	case "json":
		handler = slog.NewJSONHandler(w, handlerOpts)
	case "text":
		handler = slog.NewTextHandler(w, handlerOpts)
	default:
		return nil, fmt.Errorf("unknown log format %q: expected json or text", format)
	}
	logger := slog.New(handler)
	if component != "" {
		logger = logger.With(slog.String("component", component))
	}
	return logger, nil
}

func (l *Logger) Close() error {
	if l == nil {
		return nil
	}
	l.closeOnce.Do(func() {
		if l.closer != nil {
			l.closeErr = l.closer.Close()
		}
	})
	return l.closeErr
}

func openWriter(output string) (io.Writer, io.Closer, error) {
	switch strings.ToLower(strings.TrimSpace(output)) {
	case "", "stdout":
		return os.Stdout, nil, nil
	case "stderr":
		return os.Stderr, nil, nil
	default:
		f, err := os.OpenFile(output, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
		if err != nil {
			return nil, nil, fmt.Errorf("open log output %q: %w", output, err)
		}
		return f, f, nil
	}
}
