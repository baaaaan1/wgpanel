#!/usr/bin/env bash
set -euo pipefail

echo "[1/5] Checking Go..."
command -v go >/dev/null 2>&1 || { echo "Go not found. Install Go 1.22+ first."; exit 1; }

echo "[2/5] Go version:"
go version

echo "[3/5] Fetching dependencies (go mod tidy/download)..."
go mod tidy
go mod download

echo "[4/5] Building binary..."
mkdir -p bin
go build -trimpath -ldflags="-s -w" -o bin/wgpanel ./cmd/wgpanel

echo "[5/5] Done."
echo "Run: ./bin/wgpanel"
echo "Env example:"
echo "  WGPANEL_LISTEN=127.0.0.1:8080 WGPANEL_DB=./wgpanel.db ./bin/wgpanel"
