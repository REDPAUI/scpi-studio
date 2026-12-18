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
