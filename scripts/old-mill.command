#!/bin/bash
set -eu
cd "$(dirname "$0")/.."
export PATH="$PATH:/opt/homebrew/bin:/usr/local/bin:/usr/local/go/bin"
tmp=$(mktemp -d)
pid=""
cleanup() {
    if [ -n "$pid" ]; then kill "$pid" 2>/dev/null || true; fi
    rm -rf "$tmp"
}
trap cleanup EXIT
(cd server && go build -o "$tmp/preview" ./cmd/mill_preview)
godot --headless --path godot --import
"$tmp/preview" -shared ./shared &
pid=$!
sleep 0.3
kill -0 "$pid"
godot --path godot "$@"
