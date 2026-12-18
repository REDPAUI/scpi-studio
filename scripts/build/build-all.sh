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

export TMP="$WORKSPACE_ROOT/cache/tmp"
export TEMP="$TMP"
export TMPDIR="$TMP"
export GOCACHE="$WORKSPACE_ROOT/cache/go-build"
export GOMODCACHE="$WORKSPACE_ROOT/cache/go-mod"
export GOTMPDIR="$WORKSPACE_ROOT/cache/go-tmp"
export GOPATH="$WORKSPACE_ROOT/cache/go-path"
export GOENV="$WORKSPACE_ROOT/cache/tools/go-env"
export PYTHONPYCACHEPREFIX="$WORKSPACE_ROOT/cache/python"

if ! command -v gcc >/dev/null 2>&1; then
  for candidate in "${MINGW_BIN:-}" "/c/config/w64devkit/bin"; do
    if [[ -n "$candidate" && -x "$candidate/gcc.exe" ]]; then
      export PATH="$candidate:$PATH"
      break
    fi
  done
fi

HOST_OS="$("$GO_BIN" env GOOS)"
HOST_ARCH="$("$GO_BIN" env GOARCH)"
MUPDF_RUNTIME="$WORKSPACE_ROOT/runtimes/mupdf/$HOST_OS/$HOST_ARCH"
HAVE_CGO=0
if [[ -d "$MUPDF_RUNTIME/include" && -d "$MUPDF_RUNTIME/lib" ]] && command -v gcc >/dev/null 2>&1; then
  HAVE_CGO=1
fi

VERSION="${VERSION:-dev}"
COMMIT="${COMMIT:-$(git -C "$REPO_ROOT" rev-parse --short HEAD 2>/dev/null || echo unknown)}"
BUILD_DATE="${BUILD_DATE:-$(date -u +%Y-%m-%dT%H:%M:%SZ)}"
LDFLAGS="-s -w -X github.com/REDPAUI/scpi-studio/internal/app.Version=${VERSION} -X github.com/REDPAUI/scpi-studio/internal/app.Commit=${COMMIT} -X github.com/REDPAUI/scpi-studio/internal/app.BuildDate=${BUILD_DATE}"

TARGETS=(
  "windows/amd64"
  "windows/arm64"
  "linux/amd64"
  "linux/arm64"
  "darwin/amd64"
  "darwin/arm64"
)

cd "$REPO_ROOT"
for target in "${TARGETS[@]}"; do
  goos="${target%/*}"
  arch="${target#*/}"
  out_os="$goos"
  if [[ "$goos" == "darwin" ]]; then
    out_os="macos"
  fi
  out_dir="$WORKSPACE_ROOT/build-output/$out_os/$arch"
  ext=""
  if [[ "$goos" == "windows" ]]; then
    ext=".exe"
  fi
  mkdir -p "$out_dir"

  if [[ "$HAVE_CGO" == "1" && "$goos" == "$HOST_OS" && "$arch" == "$HOST_ARCH" ]]; then
    echo "building $out_os/$arch (cgo + MuPDF)"
    CGO_ENABLED=1 GOOS="$goos" GOARCH="$arch" \
      CGO_CFLAGS="-I$MUPDF_RUNTIME/include" CGO_LDFLAGS="-L$MUPDF_RUNTIME/lib" \
      "$GO_BIN" build -trimpath -ldflags "$LDFLAGS" -o "$out_dir/scpi-studio$ext" ./cmd/scpi-studio
    CGO_ENABLED=1 GOOS="$goos" GOARCH="$arch" \
      CGO_CFLAGS="-I$MUPDF_RUNTIME/include" CGO_LDFLAGS="-L$MUPDF_RUNTIME/lib" \
      "$GO_BIN" build -trimpath -ldflags "$LDFLAGS" -o "$out_dir/scpi-cli$ext" ./cmd/scpi-cli
    find "$MUPDF_RUNTIME/lib" -maxdepth 1 -type f \( -name "*.dll" -o -name "*.so*" -o -name "*.dylib" \) \
      -exec cp -f {} "$out_dir/" \;
  else
    echo "building $out_os/$arch (stub extractor)"
    CGO_ENABLED=0 GOOS="$goos" GOARCH="$arch" "$GO_BIN" build -trimpath -ldflags "$LDFLAGS" \
      -o "$out_dir/scpi-studio$ext" ./cmd/scpi-studio
    CGO_ENABLED=0 GOOS="$goos" GOARCH="$arch" "$GO_BIN" build -trimpath -ldflags "$LDFLAGS" \
      -o "$out_dir/scpi-cli$ext" ./cmd/scpi-cli
  fi
done

echo "builds written under $WORKSPACE_ROOT/build-output"
