#!/bin/bash
# Test a nearly expired shield in an isolated Aftershock drill, with no personal save.
set -euo pipefail
cd "$(dirname "$0")/.."
pkg=${1:?Pass the directory from scripts/expedition_browser.sh}
test -x "$pkg/field" && test -s "$pkg/aftershock.json" || exit 1
out=$(mktemp -d "$PWD/client/tmp/aftershock-clock-XXXXXXXX")
echo "$out"
python3 - "$pkg/aftershock.json" "$out/clock.json" <<'PY'
import json
import sys

with open(sys.argv[1], encoding="utf-8") as src:
    scene = json.load(src)
boss = next(enemy for enemy in scene["Foes"] if enemy["id"] == scene["Target"])
assert boss["remaining"] > 0
scene["Shield"] = boss["remaining"] + .01
scene["Cooldowns"]["interrupt"] = boss["remaining"] + 2
with open(sys.argv[2], "x", encoding="utf-8") as dest:
    json.dump(scene, dest)
PY
"$pkg/field" -field -create -drill -shared "$pkg/shared" -save "$out/clock.json" \
  -port 0 -report-port >"$out/port" 2>"$out/server.log" &
host=$!
trap 'kill "$host" 2>/dev/null || true; wait "$host" 2>/dev/null || true' EXIT
for ((i=0; i<150; i++)); do
  if [[ -s "$out/port" ]]; then break; fi
  kill -0 "$host" || exit 1
  sleep .1
done
read -r FIELD_PORT <"$out/port"
export FIELD_PORT
renderer=(--headless)
if [[ ${FIELD_CLOCK_CAPTURE:-0} == 1 ]]; then
  renderer=(--rendering-method gl_compatibility)
  if [[ $(uname -s) == Darwin ]]; then
    renderer=(--rendering-method forward_plus --rendering-driver metal)
  fi
fi
STUDIO_OUT="$out" godot --path godot "${renderer[@]}" --resolution 1280x720 --max-fps 60 \
  --script "$PWD/scripts/field_clock_test.gd" -- overlap | tee "$out/clock.log"
grep -q '^PASS:' "$out/clock.log"
if [[ ${FIELD_CLOCK_CAPTURE:-0} == 1 ]]; then
  test -s "$out/covered.png"
fi
