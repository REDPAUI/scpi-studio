package app

import (
	"context"
	"log/slog"
	"runtime"
	"time"

	"github.com/REDPAUI/scpi-studio/internal/config"
)

// Build metadata can be overridden at link time with -ldflags "-X ...".
var (
	Version   = "dev"
	Commit    = "unknown"
	BuildDate = "unknown"
)

type App struct {
	cfg    config.Config
	logger *slog.Logger
}

func New(cfg config.Config, logger *slog.Logger) *App {
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	return &App{cfg: cfg, logger: logger}
}

// Run blocks until ctx is cancelled, then performs a graceful shutdown.
func (a *App) Run(ctx context.Context) error {
	startedAt := time.Now()
	a.logger.Info("application started",
		slog.String("version", Version),
		slog.String("commit", Commit),
		slog.String("build_date", BuildDate),
		slog.String("go_version", runtime.Version()),
		slog.String("platform", runtime.GOOS+"/"+runtime.GOARCH),
		slog.Int("config_version", a.cfg.Version),
		slog.Int("instruments_configured", len(a.cfg.Instruments)),
	)

	<-ctx.Done()

	a.logger.Info("application stopped",
		slog.String("reason", context.Cause(ctx).Error()),
		slog.Duration("uptime", time.Since(startedAt)),
	)
	return nil
}
