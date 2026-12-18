#!/usr/bin/env bash
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
WORKSPACE_ROOT="$(cd "$REPO_ROOT/.." && pwd)"

GO_BIN="${GO_BIN:-}"
if [[ -z "$GO_BIN" ]]; then
  if command -v go >/dev/null 2>&1; then
    GO_BIN="$(command -v go)"
  else
    echo "error: go not found; add it to PATH or set GO_BIN" >&2
    exit 1
  fi
fi
GOFMT_BIN="${GOFMT_BIN:-$(dirname "$GO_BIN")/gofmt}"
if [[ ! -x "$GOFMT_BIN" ]] && command -v gofmt >/dev/null 2>&1; then
  GOFMT_BIN="$(command -v gofmt)"
fi

export TMP="$WORKSPACE_ROOT/cache/tmp"
export TEMP="$TMP"
export TMPDIR="$TMP"
export GOCACHE="$WORKSPACE_ROOT/cache/go-build"
export GOMODCACHE="$WORKSPACE_ROOT/cache/go-mod"
export GOTMPDIR="$WORKSPACE_ROOT/cache/go-tmp"
export GOPATH="$WORKSPACE_ROOT/cache/go-path"
export GOENV="$WORKSPACE_ROOT/cache/tools/go-env"
export PYTHONPYCACHEPREFIX="$WORKSPACE_ROOT/cache/python"

mkdir -p "$TMP" "$GOCACHE" "$GOMODCACHE" "$GOTMPDIR" "$GOPATH" \
  "$WORKSPACE_ROOT/test-output/unit" \
  "$WORKSPACE_ROOT/test-output/integration" \
  "$WORKSPACE_ROOT/test-output/coverage" \
  "$WORKSPACE_ROOT/test-output/logs"

# Locate a C compiler for cgo (MuPDF adapter). Prefer the toolchain in PATH,
# then a workspace-provided MINGW_BIN, then the machine-wide C:\config install.
if ! command -v gcc >/dev/null 2>&1; then
  for candidate in "${MINGW_BIN:-}" "/c/config/w64devkit/bin"; do
    if [[ -n "$candidate" && -x "$candidate/gcc.exe" ]]; then
      export PATH="$candidate:$PATH"
      break
    fi
  done
fi

GOOS_VAL="$("$GO_BIN" env GOOS)"
GOARCH_VAL="$("$GO_BIN" env GOARCH)"
MUPDF_RUNTIME="$WORKSPACE_ROOT/runtimes/mupdf/$GOOS_VAL/$GOARCH_VAL"

if [[ -d "$MUPDF_RUNTIME/include" && -d "$MUPDF_RUNTIME/lib" ]] && command -v gcc >/dev/null 2>&1; then
  export CGO_ENABLED=1
  export CGO_CFLAGS="-I$MUPDF_RUNTIME/include${CGO_CFLAGS:+ $CGO_CFLAGS}"
  export CGO_LDFLAGS="-L$MUPDF_RUNTIME/lib${CGO_LDFLAGS:+ $CGO_LDFLAGS}"
  case "$GOOS_VAL" in
    windows) export PATH="$MUPDF_RUNTIME/lib:$PATH" ;;
    linux) export LD_LIBRARY_PATH="$MUPDF_RUNTIME/lib${LD_LIBRARY_PATH:+:$LD_LIBRARY_PATH}" ;;
    darwin) export DYLD_LIBRARY_PATH="$MUPDF_RUNTIME/lib${DYLD_LIBRARY_PATH:+:$DYLD_LIBRARY_PATH}" ;;
  esac
  echo "[env] cgo enabled; MuPDF runtime: $MUPDF_RUNTIME"
else
  export CGO_ENABLED=0
  echo "[env] cgo disabled (C compiler or MuPDF runtime missing); stub PDF extractor will be tested"
fi

cd "$REPO_ROOT"

echo "[1/5] gofmt check"
unformatted="$("$GOFMT_BIN" -l .)"
if [[ -n "$unformatted" ]]; then
  echo "unformatted files:" >&2
  echo "$unformatted" >&2
  exit 1
fi
echo "ok"

echo "[2/5] go vet"
"$GO_BIN" vet ./...
echo "ok"

echo "[3/5] go test (cross-package coverage)"
"$GO_BIN" test -count=1 -covermode=atomic -coverpkg=./... \
  -coverprofile="$WORKSPACE_ROOT/test-output/coverage/coverage.out" ./... \
  | tee "$WORKSPACE_ROOT/test-output/unit/test.log"

echo "[4/5] coverage reports"
"$GO_BIN" tool cover -func="$WORKSPACE_ROOT/test-output/coverage/coverage.out" \
  > "$WORKSPACE_ROOT/test-output/coverage/coverage-summary.txt"
"$GO_BIN" tool cover -html="$WORKSPACE_ROOT/test-output/coverage/coverage.out" \
  -o "$WORKSPACE_ROOT/test-output/coverage/coverage.html"
tail -n 1 "$WORKSPACE_ROOT/test-output/coverage/coverage-summary.txt"

if [[ "$CGO_ENABLED" == "1" ]]; then
  echo "[5/5] stub adapter tests (CGO_ENABLED=0)"
  CGO_ENABLED=0 GOOS="$GOOS_VAL" GOARCH="$GOARCH_VAL" \
    "$GO_BIN" test -count=1 ./internal/adapter/pdf/mupdf/ \
    | tee "$WORKSPACE_ROOT/test-output/unit/stub-adapter.log"
else
  echo "[5/5] stub adapter tests already covered by the main run"
fi

if [[ "${CHECK_RACE:-0}" == "1" ]]; then
  echo "[race] go test -race"
  "$GO_BIN" test -race -count=1 ./... | tee "$WORKSPACE_ROOT/test-output/logs/race.log"
fi

echo "verification passed; outputs under $WORKSPACE_ROOT/test-output"
