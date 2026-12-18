# SCPI Studio

SCPI Studio is a cross-platform desktop application for controlling electronic measurement instruments. It combines instrument connection management, SCPI programming manual parsing, a reviewed SCPI action registry, natural-language control powered by a local model, and automated SCPI execution in one workspace.

## Capabilities

- **Instrument management** — configure, connect, inspect, and disconnect instruments over TCP Socket, Serial, USBTMC, and VISA.
- **Manual parsing** — import text-based SCPI programming manuals (PDF) and extract commands, parameters, ranges, response types, examples, and source page references.
- **Action registry** — review extracted command definitions and promote approved actions into a JSON registry validated against JSON Schema.
- **AI assistant** — describe an operation in natural language; a local Qwen3-0.6B model (GGUF, Q8_0) served by llama-server maps the request to approved actions.
- **SCPI console** — send raw SCPI commands interactively and inspect responses.
- **Safety controls** — model output, action IDs, and parameters are always validated by the Go core before anything is sent to an instrument; high-risk actions require explicit confirmation.
- **Automation** — compose approved actions into repeatable instrument procedures.

## Architecture at a glance

SCPI Studio uses a Go modular monolith with layered boundaries:

- **Domain** — instruments, SCPI definitions, actions, execution models.
- **Service** — manual parsing, registry, instrument management, assistant, automation workflows.
- **Adapter** — MuPDF, llama-server, instrument transports, persistence.
- **Desktop** — Energy WV window and WebView host, Go/JavaScript bridge.
- **Parser** — PDF layout, section, SCPI syntax, and normalization rules.

Business logic stays independent of any single operating system implementation; platform-specific code is isolated in adapter layers.

## Supported platforms

| OS | Architecture | Minimum target |
| --- | --- | --- |
| Windows | AMD64 | Windows 10 |
| Windows | ARM64 | Windows 10 ARM64 |
| Linux | AMD64 | Ubuntu 22.04 LTS |
| Linux | ARM64 | Ubuntu 22.04 LTS |
| macOS | Intel x86_64 | macOS 10.15 |
| macOS | Apple Silicon ARM64 | macOS 11.0 |

## Documentation

Project documentation lives in [`docs/`](docs/), including architecture, development, testing, and compatibility notes.

## License

The project license has not been selected yet.
