# Contributing to SCPI Studio

Thanks for your interest in contributing.

By participating in this project you agree to follow the guidelines below.

## Reporting issues

- Search existing issues first to avoid duplicates.
- Describe your environment (OS, architecture, SCPI Studio version, instrument model and connection type when relevant).
- For instrument problems, include the exact SCPI command, the expected response, and the observed response. Never include credentials or private network details.

## Pull requests

- Keep changes focused; one logical change per pull request.
- Follow the coding conventions in [AGENTS.md](AGENTS.md).
- Add or update tests for behavior changes.
- Make sure `gofmt`, `go vet`, and `go test ./...` pass.
- Update documentation when public behavior or configuration changes.

## Commit messages

Use concise messages that explain the reason for the change, for example:

```
config: reject configs produced by newer versions
```

## Code of conduct

Be respectful and constructive. Harassment or abusive behavior is not tolerated.
