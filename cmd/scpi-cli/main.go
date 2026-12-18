package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/REDPAUI/scpi-studio/internal/adapter/pdf/mupdf"
	"github.com/REDPAUI/scpi-studio/internal/adapter/persistence/filesystem"
	"github.com/REDPAUI/scpi-studio/internal/app"
	"github.com/REDPAUI/scpi-studio/internal/config"
	"github.com/REDPAUI/scpi-studio/internal/parser"
)

func main() {
	os.Exit(runCLI(os.Args[1:], os.Stdout, os.Stderr))
}

func runCLI(args []string, stdout, stderr io.Writer) int {
	if err := run(args, stdout); err != nil {
		fmt.Fprintln(stderr, "error:", err)
		return 1
	}
	return 0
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
	case "parse-pdf":
		return runParsePDF(args[1:], stdout)
	default:
		return fmt.Errorf("unknown command %q\n%s", args[0], usage)
	}
}

func runParsePDF(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("parse-pdf", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	output := fs.String("o", "", "write the parsed command JSON to this file")
	manual := fs.String("manual", "", "manual name recorded in command sources (default: PDF file name)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return errors.New("usage: scpi-cli parse-pdf [-o output.json] [--manual name] <manual.pdf>")
	}
	pdfPath := fs.Arg(0)
	if *output != "" && sameFilePath(pdfPath, *output) {
		return fmt.Errorf("parse-pdf: output path %q must not be the same as input PDF %q", *output, pdfPath)
	}
	manualName := *manual
	if manualName == "" {
		manualName = filepath.Base(pdfPath)
	}

	doc, err := mupdf.New().Extract(context.Background(), pdfPath)
	if err != nil {
		return err
	}
	result := parser.ParseDocument(doc, parser.Options{
		Manual: manualName,
		Rules:  parser.DefaultRules(),
	})
	if *output != "" {
		data, err := json.MarshalIndent(result, "", "  ")
		if err != nil {
			return fmt.Errorf("encode parse result: %w", err)
		}
		if err := filesystem.WriteFileAtomic(*output, data, 0o644); err != nil {
			return fmt.Errorf("write parse result %q: %w", *output, err)
		}
	}
	fmt.Fprintf(stdout, "parsed %s: pages=%d commands=%d duplicates=%d issues=%d\n",
		manualName, result.PageCount, len(result.Commands), len(result.Duplicates), len(result.Issues))
	return nil
}

func sameFilePath(a, b string) bool {
	absA, errA := filepath.Abs(a)
	absB, errB := filepath.Abs(b)
	if errA == nil && errB == nil && filepath.Clean(absA) == filepath.Clean(absB) {
		return true
	}
	infoA, errA := os.Stat(a)
	infoB, errB := os.Stat(b)
	return errA == nil && errB == nil && os.SameFile(infoA, infoB)
}

const usage = `usage: scpi-cli <command> [arguments]

commands:
  version                        print version information
  validate-config <path>         validate a configuration file
  parse-pdf <manual.pdf>         extract SCPI commands using MuPDF
                                 options: -o <output.json>, --manual <name>
  help                           show this help`
