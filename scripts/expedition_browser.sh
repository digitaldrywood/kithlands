#!/bin/bash
# Make a standalone set of local browser launchers from a tested build-only export.
# The package is immutable while served. Use a fresh directory for the next release.
set -euo pipefail
cd "$(dirname "$0")/.."
port=${1:?Pass the FIELD_PORT used for a build-only export}
if [[ ! "$port" =~ ^[1-9][0-9]{3,4}$ ]] || (( port > 65535 )); then exit 2; fi
src="$PWD/client/tmp/expedition-$port"
for path in field web/index.html web/index.wasm web/index.pck web/index.js web/compass.svg; do
  test -s "$src/$path" || { echo "Missing $src/$path" >&2; exit 1; }
done
if grep -Fq '<meta name="kithlands-run" content=' "$src/web/index.html"; then
  echo "Cannot distribute a QA tour. Rebuild without FIELD_PROFILE or FIELD_DEATH." >&2
  exit 1
fi
pkg=$(mktemp -d "$PWD/client/tmp/Kithlands-Browser-XXXXXXXX")
# webAsset rejects stale encodings by timestamp. Preserve that order when copying.
cp -Rp "$src/web" "$src/field" "$pkg/"
mkdir "$pkg/shared"
rsync -a --include='*/' --include='*.json' --exclude='*' shared/ "$pkg/shared/"
(
  cd server/cmd/mill_preview
  KITHLANDS_PRACTICE_AUTO=1 KITHLANDS_PARTY_FIXTURE="$pkg/practice.json" go test . -run '^TestPartyFixture$' -count=1 >&2
  FIELD_RECKONING_BOSS=wake_lord FIELD_RECKONING_SAVE="$pkg/aftershock.json" go test . -run '^TestReckoningDrillSave$' -count=1 >&2
  KITHLANDS_PILOT_SAVE="$pkg/flood.json" go test . -run '^TestReturnVoyage$/^recover$' -count=1 >&2
  KITHLANDS_COURT_FIXTURE="$pkg/vesper.json" go test . -run '^TestCourtFixture$' -count=1 >&2
  KITHLANDS_LANE_FIXTURE="$pkg/lane.json" go test . -run '^TestRangedExchange$' -count=1 >&2
  KITHLANDS_HYBRID_FIXTURE="$pkg/hybrids.json" go test . -run '^TestHybridDrill$' -count=1 >&2
  KITHLANDS_BATTLE_FIXTURE="$pkg/battle.json" go test . -run '^TestPartyBattleFixture$' -count=1 >&2
)
test -s "$pkg/flood.json"
test -s "$pkg/aftershock.json"
test -s "$pkg/vesper.json"
test -s "$pkg/hybrids.json"
test -s "$pkg/lane.json"
test -s "$pkg/battle.json"
test -s "$pkg/practice.json"
# Distinguish a previously running package even if only the Go binary changed.
uuidgen > "$pkg/web/release.txt"
for mode in Play Practice "Range drill" "Class drill" "Boss drill" "Vesper drill" "Aftershock drill" "Black Flood drill"; do
  cp scripts/expedition_open.command "$pkg/$mode.command"
  chmod +x "$pkg/$mode.command"
done
echo "$pkg"
