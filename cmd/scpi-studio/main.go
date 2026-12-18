package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/REDPAUI/scpi-studio/internal/app"
	"github.com/REDPAUI/scpi-studio/internal/config"
	"github.com/REDPAUI/scpi-studio/internal/logging"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("scpi-studio", flag.ContinueOnError)
	configPath := fs.String("config", "", "path to config JSON file (built-in defaults if omitted)")
	showVersion := fs.Bool("version", false, "print version and exit")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *showVersion {
		fmt.Fprintf(stdout, "scpi-studio %s (commit %s, built %s)\n", app.Version, app.Commit, app.BuildDate)
		return nil
	}

	cfg := config.Default()
	if *configPath != "" {
		loaded, err := config.Load(*configPath)
		if err != nil {
			return err
		}
		cfg = loaded
	}

	logger, err := logging.New(logging.Options{
		Level:  cfg.Logging.Level,
		Format: cfg.Logging.Format,
		Output: cfg.Logging.Output,
	}, "scpi-studio")
	if err != nil {
		return err
	}
	defer logger.Close()

	return app.New(cfg, logger.Logger).Run(ctx)
}
