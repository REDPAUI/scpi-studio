package main

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/REDPAUI/scpi-studio/internal/app"
	"github.com/REDPAUI/scpi-studio/internal/config"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout io.Writer) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	switch args[0] {
	case "help", "-h", "--help":
		fmt.Fprintln(stdout, usage)
		return nil
	case "version":
		fmt.Fprintf(stdout, "scpi-cli %s (commit %s, built %s)\n", app.Version, app.Commit, app.BuildDate)
		return nil
	case "validate-config":
		if len(args) != 2 {
			return errors.New("usage: scpi-cli validate-config <path>")
		}
		if _, err := config.Load(args[1]); err != nil {
			return err
		}
		fmt.Fprintf(stdout, "config OK: %s\n", args[1])
		return nil
	default:
		return fmt.Errorf("unknown command %q\n%s", args[0], usage)
	}
}

const usage = `usage: scpi-cli <command> [arguments]

commands:
  version                        print version information
  validate-config <path>         validate a configuration file
  help                           show this help`
