#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
if [[ $(uname -s) != Darwin || $# -lt 1 || $# -gt 2 ]]; then
  echo "On Mac, run $0 new | /full/path/to/fresh20-folder | /full/path/to/trial20-folder | --headless [path/to/Kithlands.app]" >&2
  exit 2
fi
app=${2:-"$PWD/client/tmp/expedition-18768/Kithlands.app"}
if [[ ! -x "$app/Contents/MacOS/KithlandsRenderer" || ! -s "$app/Contents/Resources/KithlandsRenderer.pck" ]]; then
  echo 'Pass a signed Kithlands.app as the second argument or build it with ./scripts/expedition.command app.' >&2
  exit 1
fi
export PATH="$PATH:/opt/homebrew/bin:/usr/local/bin:/usr/local/go/bin"
tools=${KITHLANDS_TOOLS-"$HOME/Library/Application Support/Kithlands/Tools/current"}
if [[ -n "$tools" && -x "$tools/bin/go" ]]; then
  export PATH="$tools/bin:$PATH"
fi
if [[ "$1" == new ]]; then mkdir -p client/tmp; fi
KITHLANDS_TRIAL_APP=$(cd "$app" && pwd -P)
export KITHLANDS_TRIAL_APP
export KITHLANDS_TRIAL_MAC="$1"
unset KITHLANDS_TRIAL_FRESH KITHLANDS_TRIAL_RUN KITHLANDS_TRIAL_WEB
cd server
exec go test -p 1 ./cmd/mill_preview -v -count=1 -timeout=0 -run '^TestPlayTrial20Mac$'
