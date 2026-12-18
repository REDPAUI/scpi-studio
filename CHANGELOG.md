# Changelog

All notable changes to SCPI Studio are documented in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project intends to follow [Semantic Versioning](https://semver.org/).

## [Unreleased]

### Added

- Go module skeleton (`github.com/REDPAUI/scpi-studio`) with `scpi-studio` desktop entry and `scpi-cli` utility.
- Configuration package with defaults, JSON Schema, version migration hook, and validation.
- Structured logging package built on `log/slog`.
- Application lifecycle skeleton with graceful shutdown on interrupt.
- Instrument `Transport` contract and scripted mock transport for testing.
- Verification and cross-platform build scripts.
- Architecture, development, testing, and compatibility documentation.
- MuPDF cgo adapter (`internal/adapter/pdf/mupdf`) extracting per-page text blocks/spans with font styles, positions and the PDF outline; non-cgo stub fallback.
- SCPI manual parser pipeline: layout cleanup, Tektronix-style section splitting, mnemonic/short-form expansion, syntax-form and parameter parsing (enums, placeholder types, ranges, units), argument-description enrichment, and duplicate/conflict detection.
- `scpi-cli parse-pdf` command producing raw command-definition JSON with source pages and parse issues.
- Sample Tektronix 4/5/6 Series MSO programmer manual fixture (1770 pages) and end-to-end integration tests parsing 2429 commands.
- Windows/amd64 MuPDF 1.28.2 runtime bundle under `runtimes/mupdf/windows/amd64` and MinGW-w64 (w64devkit) cgo toolchain integration in scripts.

### Changed

- Verification script now measures cross-package coverage (`-coverpkg=./...`), emits an HTML report, runs stub adapter tests, and supports `CHECK_RACE=1`.
- PDF extraction enforces configurable file-size (256 MiB) and page-count (10000) limits, validates regular files, and exposes reusable layout decoding.
- `parse-pdf` writes output atomically and refuses to overwrite its input PDF.
- `scpi-cli` and `scpi-studio` entry points separate exit-code handling from `main` for testability.

### Fixed

- Config parsing now rejects unknown fields, missing/null `version`, trailing data, and files larger than 1 MiB while accepting a UTF-8 BOM.
- Logger `Close` is idempotent and reports cleanup errors from failed initialization.
- Optional SCPI mnemonic nodes such as `TRIGger[:SENSe]` now get proper long/short forms; nested brace options no longer yield an empty parameter name; duplicate placeholder names are deduplicated; numeric argument ranges are attached only to the first numeric parameter; argument description lookup is deterministic.
- Non-finite PDF layout coordinates/sizes are sanitized; out-of-range outline page numbers fall back or clamp instead of silently dropping commands; removed an unreachable range check in outline page-range calculation.
