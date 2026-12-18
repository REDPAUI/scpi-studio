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

cd "$REPO_ROOT"

echo "[1/4] gofmt check"
unformatted="$("$GOFMT_BIN" -l .)"
if [[ -n "$unformatted" ]]; then
  echo "unformatted files:" >&2
  echo "$unformatted" >&2
  exit 1
fi
echo "ok"

echo "[2/4] go vet"
"$GO_BIN" vet ./...
echo "ok"

echo "[3/4] go test"
"$GO_BIN" test -count=1 -covermode=atomic -coverprofile="$WORKSPACE_ROOT/test-output/coverage/coverage.out" ./... \
  | tee "$WORKSPACE_ROOT/test-output/unit/test.log"

echo "[4/4] coverage summary"
"$GO_BIN" tool cover -func="$WORKSPACE_ROOT/test-output/coverage/coverage.out" \
  > "$WORKSPACE_ROOT/test-output/coverage/coverage-summary.txt"
tail -n 1 "$WORKSPACE_ROOT/test-output/coverage/coverage-summary.txt"

echo "verification passed; outputs under $WORKSPACE_ROOT/test-output"
