#!/bin/bash
set -eu
cd "$(dirname "$0")/.."
export PATH="$PATH:/opt/homebrew/bin:/usr/local/bin:/usr/local/go/bin"
web="$PWD/client/tmp/old-mill-web"
mkdir -p "$web"
godot --headless --path godot --import
godot --headless --path godot --export-release Web "$web/index.html"
save="${MILL_SAVE:-$HOME/Library/Application Support/Kithlands/old-mill.json}"
cd server
go build -o ../client/tmp/old-mill-server ./cmd/mill_preview
exec ../client/tmp/old-mill-server -web "$web" -save "$save"
