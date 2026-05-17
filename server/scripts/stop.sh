#!/bin/bash
# Stop GridShare server
set -e

echo "🛑 Stopping GridShare server..."

# Find and kill the server process
PID=$(pgrep -f "gridshare-server" || true)
if [ -n "$PID" ]; then
    kill "$PID"
    echo "✅ Server stopped (PID: $PID)"
else
    echo "⚠️  No running server found"
fi
