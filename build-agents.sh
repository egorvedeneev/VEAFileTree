#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "$0")" && pwd)"
AGENT_DIR="$ROOT/agent"
OUT_DIR="$ROOT/dist"

mkdir -p "$OUT_DIR"

build() {
  local goos=$1
  local goarch=$2
  local out=$3
  echo "→ $goos/$goarch → $out"
  GOOS=$goos GOARCH=$goarch go build -ldflags="-s -w" -o "$OUT_DIR/$out" "$AGENT_DIR"
}

cd "$AGENT_DIR"
go mod tidy

build windows amd64 pathtree-agent-windows-amd64.exe
build darwin  amd64 pathtree-agent-darwin-amd64
build darwin  arm64 pathtree-agent-darwin-arm64
build linux   amd64 pathtree-agent-linux-amd64

echo
echo "Сборка завершена:"
ls -lh "$OUT_DIR"
