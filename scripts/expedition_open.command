#!/bin/bash
# The packaging step installs this as Play, Practice and the boss drills.
set -euo pipefail
cd "$(dirname "$0")"
case "$(basename "$0")" in
  Play.command) port=19710; company=expedition-browser ;;
  Practice.command) port=19711; company=expedition-practice ;;
  "Black Flood drill.command") port=19725; company=flood ;;
  "Aftershock drill.command") port=19715; company=aftershock ;;
  "Vesper drill.command") port=19714; company=vesper ;;
  "Range drill.command") port=19732; company=lane ;;
  "Class drill.command") port=19731; company=hybrids ;;
  "Boss drill.command") port=19713; company=battle ;;
  *) echo "Package a web build with scripts/expedition_browser.sh first." >&2; exit 2 ;;
esac
url="http://127.0.0.1:$port/"
token=$(cat web/release.txt)
same_release() {
  [[ -n "$token" && "$(curl --noproxy '*' -fsS --max-time 2 "${url}release.txt" 2>/dev/null)" == "$token" ]]
}
show_game() {
  local entry="$url"
  if [[ "$company" == hybrids ]]; then entry+="#hybrids"; fi
  if [[ "$company" == battle ]]; then entry+="#drill"; fi
  if [[ "$company" == flood ]]; then entry+="#flood"; fi
  if [[ "$company" == aftershock ]]; then entry+="#aftershock"; fi
  if [[ "$company" == vesper ]]; then entry+="#vesper"; fi
  echo "Kithlands is ready at $entry"
  if [[ -z "${KITHLANDS_NO_OPEN:-}" ]]; then open "$entry"; fi
}
drill=false
if same_release; then show_game; exit 0; fi
if [[ "$company" == lane || "$company" == hybrids || "$company" == battle || "$company" == vesper || "$company" == aftershock || "$company" == flood ]]; then
  # The drill server reads this file once and keeps settings in memory.
  dir="$PWD"
  drill=true
  # Older packages may still be running. Only drills are read-only, so
  # allow them to coexist without sharing a mutable adventure save.
  first=$port
  for ((offset=100;offset<=900;offset+=100)); do
    prior=$(curl --noproxy '*' -fsS --max-time 1 "${url}release.txt" 2>/dev/null) || break
    [[ "$prior" =~ ^[[:xdigit:]]{8}-[[:xdigit:]]{4}-[[:xdigit:]]{4}-[[:xdigit:]]{4}-[[:xdigit:]]{12}$ ]] || break
    port=$((first + offset))
    url="http://127.0.0.1:$port/"
    if same_release; then show_game; exit 0; fi
  done
  echo "Practice party. Press F8 or tap Drill to retry the encounter."
else
  dir="$HOME/Library/Application Support/Kithlands"
  mkdir -p "$dir"
fi
save="$dir/$company.json"
if [[ "$company" == expedition-practice && ! -e "$save" ]]; then
  # Publish a complete seed exactly once, even if two shortcuts race.
  seed=$(mktemp "$dir/.practice-XXXXXXXX")
  trap 'rm -f "$seed"' EXIT
  cp practice.json "$seed"
  ln "$seed" "$save"
  rm -f "$seed"
  trap - EXIT
fi
ready=$(mktemp)
./field -field -drill="$drill" -shared "$PWD/shared" -create -save "$save" -port "$port" -web "$PWD/web" -report-port >"$ready" &
host=$!
cleanup() {
  kill "$host" 2>/dev/null || true
  wait "$host" 2>/dev/null || true
  rm -f "$ready"
}
trap cleanup EXIT
trap 'exit 130' INT TERM HUP
for ((i=0;i<300;i++)); do
  if ! kill -0 "$host" 2>/dev/null; then
    echo "Cannot start on $port. If another release is open, close its game terminal first." >&2
    exit 1
  fi
  if [[ -s "$ready" ]] && same_release; then
    show_game
    echo "Leave this window open while playing. Press Control-C here to stop the game."
    wait "$host"
    exit
  fi
  sleep .1
done
echo "Timed out waiting for the local game server." >&2
exit 1
