#!/bin/bash
# Open a running local expedition on one already authorized USB tablet.
# Do not expose a save service on the LAN or install anything on the device.
set -euo pipefail
export PATH="$PATH:/opt/homebrew/bin:/usr/local/bin:$HOME/Library/Android/sdk/platform-tools:$HOME/Android/Sdk/platform-tools"
if [[ -n "${ANDROID_HOME:-}" ]]; then
  export PATH="$ANDROID_HOME/platform-tools:$PATH"
fi
port="${FIELD_PORT:-18772}"
if [[ ! "$port" =~ ^[1-9][0-9]{0,4}$ ]] || ((port > 65535)); then
  echo "Set FIELD_PORT to the web server's port." >&2
  exit 2
fi
if ! curl -fsS --max-time 5 "http://127.0.0.1:$port/" | grep -q 'kithlandsReady'; then
  echo "Start scripts/expedition.command web first on port $port." >&2
  exit 1
fi
if ! command -v adb >/dev/null; then
  echo "Android SDK Platform Tools are required for USB play. See docs/EXPEDITION.md." >&2
  exit 1
fi
if ! adb -d get-state | grep -qx device; then
  echo "Connect one authorized USB tablet." >&2
  exit 1
fi
adb -d reverse --no-rebind "tcp:$port" "tcp:$port"
trap 'adb -d reverse --remove "tcp:$port" || true' EXIT
adb -d shell am start -a android.intent.action.VIEW -d "http://localhost:$port/"
echo "Sharing this expedition over USB. Use one screen at a time."
read -r -p "Press Return to close the USB connection. " _
