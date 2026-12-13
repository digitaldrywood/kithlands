# A drop at the mill and a garden at camp

## The Mill Bat

[See the browser captures](loot.webp). The party earned XP on defeat. The bat held six gold and a Stonecut edge. Tapping the body opened its inventory. After taking the gold, closing the window and restarting the server, the pouch held the same item. Loot all removed the prompt and sparks. A separate two-drop run checked portrait controls, saving the auto-loot preference and disabling it again in the Satchel.

## The camp bed

[Compare Chrome before and after](bed.webp). The top row shows the previous build. Read each row from left to right for planting, watering and harvest. The browser run saved and reloaded between watering and harvesting. It checked that the apple count rose and the bed emptied.

[Inspect six angles on Mac](pour.webp). The native test holds the same pose while orbiting a three-person party. The camera looks over obstructions near the plant and hands at close zoom. The leader can still hide part of the can from directly behind and a companion's staff can cross the stream. Hiding the HUD or choosing reduced motion disables the lift.

Go labels a successful action. Godot waits until the menu closes, then animates it. A single MultiMesh draws up to 44 drops with independent trajectories. Only the first pour creates that node. The labor test covered nine rigs with three careers each, including two-handed grip, predicted landing, repeat pours and cancellation. All 5,330 checks passed. The bed test covered six plants at four sites through three growth stages and legacy flax.

## Reproduce from the branch root on Mac

~~~sh
FIELD_PORT=20279 scripts/expedition.command build
node client/e2e/expedition-loot.mjs 20279 --battle
node client/e2e/expedition-loot.mjs 20279 --battle --return
node client/e2e/expedition-loot.mjs 20279
node client/e2e/expedition-party.mjs 20279 --garden --close --headless
dir="$PWD/client/tmp/expedition-20279"
godot --headless --path "$dir/game" --script "$PWD/scripts/field_labor_test.gd"
(
  set -eu
  d=$(mktemp -d "$PWD/client/tmp/canopy-XXXXXXXX")
  (cd server/cmd/mill_preview && KITHLANDS_PARTY_FIXTURE="$d/save.json" go test . -run '^TestPartyFixture$' -count=1)
  "$dir/field" -port 0 -report-port -field -create -shared "$PWD/shared" -save "$d/save.json" > "$d/port" &
  pid=$!
  trap 'kill "$pid" 2>/dev/null || true' EXIT
  until test -s "$d/port"; do kill -0 "$pid"; sleep .1; done
  export FIELD_PORT=$(head -1 "$d/port")
  curl -sf -d '{"init":true}' "http://127.0.0.1:$FIELD_PORT/step?slot=1" > "$d/init.json"
  godot --headless --path "$dir/game" --script "$PWD/scripts/field_garden_test.gd" -- "$d/init.json"
  PROFILE_OUT="$d/native" godot --path "$dir/game" --resolution 1280x720 --rendering-method forward_plus --rendering-driver metal --max-fps 60 --script "$PWD/scripts/field_garden_camera.gd"
)
GOGC=160 make test
(cd server && go vet ./cmd/mill_preview && go test -race ./cmd/mill_preview -run '^Test(GardenGestures|FieldGarden|FieldLoot.*)$' -count=1)
(cd client && npm test -- --maxWorkers=2 && npm run build)
~~~
