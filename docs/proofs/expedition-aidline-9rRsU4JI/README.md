# Choosing what to take

[Mill Bat](bat.webp) · Defeat awards XP. The bat still has six gold and a Stonecut edge. Take the gold and close the window. The sparks stay. After a server restart, the pouch still has the same piece of gear. Take it and the marker disappears. This test starts beside the bat with three heroes.

[Back at camp](camp.webp) · Mac Metal on the left and Chrome on the right. A final champion can trigger immediate travel, restoring another patrol in the same enemy slot. The server remembers the specific drop ID before restoring that patrol and moves only that unopened pouch to camp. Ordinary kills and champions with a following objective keep their loot where they fell. Contract pay and XP still arrive immediately. Existing saves keep their stored drop positions.

The camp fixture starts after defeating the Rafter Duchess. The player gets Bell ash only after selecting it. Server tests also cover Rook, Fenn and Sol with automatic pickup both on and off. Mira's contract checks that a champion without immediate travel still leaves the drop at the fight.

[Portrait touch controls](touch.webp) · This Chrome run uses two nearby drops and an intentionally long item name. Inspecting the gear leaves it in place. Taking it, then enabling Auto-loot on the other pouch, grants the remaining seven gold. Restarting preserved the preference, the gold balance and exactly one copy of the equipment. The Satchel switch turned it off again.

## Healing across walls

The seven tests in `aid_geometry_test.go` use a wall between Alden and Mira. They cover choosing an unobstructed ally, refusing a blocked cast without spending mana, checking sight again at release, and saving Ripple when a heal cannot land. An open lane still works at eight metres. This is a server test. The [28 Black Flood runs](../expedition-captain-jYrwE1SM/pilot.csv) reproduced the earlier rows exactly after the change.

## Reproduce in an isolated save

Run from the repository root. The browser tests make their own saves, browser profiles and screenshot directories under `client/tmp`.

```sh
FIELD_PORT=20291 scripts/expedition.command build
for test in loot_select loot_window loot_pose loot_order; do
  godot --headless --path client/tmp/expedition-20291/game --script "$PWD/scripts/field_${test}_test.gd"
done
node client/e2e/expedition-loot.mjs 20291 --camp
node client/e2e/expedition-loot.mjs 20291 --battle --return
node client/e2e/expedition-loot.mjs 20291 --inspect --long-name
(cd server/cmd/mill_preview && go vet . && go test -race . -run '^Test(Loot.*|AidGeometry.*|ProfileHealingWhileOutOfReach|Support.*|Hybrid.*|Tactics.*|Counter.*)$' -count=1)
(cd server/cmd/mill_preview && KITHLANDS_PILOT_STUDY=1 go test . -run '^TestReturnVoyage$/^recover$' -count=1 -v)
```

For the Mac captures, run this in a subshell.

```sh
(
  set -eu
  out=$(mktemp -d "$PWD/client/tmp/camp-XXXXXXXX")
  echo "$out"
  (cd server/cmd/mill_preview && KITHLANDS_LOOT_FIXTURE="$out/camp.json" KITHLANDS_LOOT_BATTLE=camp go test . -run '^TestLootFixture$' -count=1)
  client/tmp/expedition-20291/field -port 0 -report-port -field -create -shared "$PWD/shared" -save "$out/camp.json" > "$out/port" &
  pid=$!
  trap 'kill "$pid" 2>/dev/null || true' EXIT
  until test -s "$out/port"; do kill -0 "$pid"; sleep .1; done
  FIELD_PORT=$(head -1 "$out/port") STUDIO_OUT="$out" godot --path client/tmp/expedition-20291/game --resolution 1280x720 --rendering-method forward_plus --rendering-driver metal --max-fps 60 --script "$PWD/scripts/field_loot_capture.gd"
)
```
