#!/bin/bash
# Build all GridShare components
set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ROOT_DIR="$(dirname "$SCRIPT_DIR")"

echo "🔨 Building GridShare v0.1.0"
echo "=============================="

# Build Go Server
echo ""
echo "📦 Building Server..."
cd "$ROOT_DIR/server"
go build -o "$ROOT_DIR/dist/gridshare-server" .

# Build CLI for all platforms
echo ""
echo "📦 Building CLI..."
cd "$ROOT_DIR/cli"

echo "  - Linux amd64..."
GOOS=linux GOARCH=amd64 go build -o "$ROOT_DIR/dist/gridshare-cli-linux-amd64" .

echo "  - Linux arm64..."
GOOS=linux GOARCH=arm64 go build -o "$ROOT_DIR/dist/gridshare-cli-linux-arm64" .

echo "  - Darwin amd64..."
GOOS=darwin GOARCH=amd64 go build -o "$ROOT_DIR/dist/gridshare-cli-darwin-amd64" .

echo "  - Darwin arm64..."
GOOS=darwin GOARCH=arm64 go build -o "$ROOT_DIR/dist/gridshare-cli-darwin-arm64" .

echo "  - Windows amd64..."
GOOS=windows GOARCH=amd64 go build -o "$ROOT_DIR/dist/gridshare-cli-windows-amd64.exe" .

# Build Web Console
echo ""
echo "📦 Building Web Console..."
cd "$ROOT_DIR/web"
if command -v pnpm &> /dev/null; then
    pnpm install
    pnpm build
    echo "  - Web console built to web/dist/"
else
    echo "  ⚠️  pnpm not found, skipping web build"
fi

echo ""
echo "✅ Build complete!"
echo "=============================="
echo "Server:    dist/gridshare-server"
echo "CLI:       dist/gridshare-cli-*"
echo "Web:       web/dist/"
