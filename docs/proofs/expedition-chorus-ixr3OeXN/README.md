# Three attacks on the return voyage

[Mac Metal fights](native.webp) show the first marked circle, the impact underneath a fresh warning and the remaining aftershock. The rows show Ilyra, Morr and the Pilot. Ilyra's notes rise in alternating arches. Sparks spray out of Morr's cracked anvil mark. The Pilot rolls four sails around a compass rose. The leader's feet stay visible through the open middle.

![Full and reduced motion on a slope](marks.webp)

The left column shows the animated releases 38% through their 620 ms lifetime. Reduced motion holds a low shape and fades it in place. Each release uses one instance of the same sheet as the orchard and reef, with its own material. A red warning always draws above it. The visual is cosmetic. The Go simulation fixes the impact location, radius and damage before the client sees the event.

## Playtest

[Portrait touch emulation](touch.webp) used the stick against Ilyra. [Desktop Chrome](desktop.webp) used the right arrow against Morr and the Pilot. The party let the first hit land together, then moved when the second warning appeared. The leader cleared the follow-up by 4.67, 5.93 and 5.46 world units respectively and took no damage from it. These are scripted reactions from three isolated mid-fight saves. They do not establish typical player reaction time or full campaign balance.

The browser initially crashed while loading Ilyra's arena into a fresh profile. Her arena and the Far Roads share a latitude. The loader requested the wrong set of residents, leaving Fenn unavailable when the Confluence appeared. Region selection now checks both axes using the same half-open boundaries as the renderer. On Mac the [first frame](arrival.webp) briefly showed the valley until the next camera tick. The lower shot shows the same frame after following the leader on arrival.

Retuned notes, metal and surf play from the impact center. The dummy audio mixer measured peaks of 0.1143, 0.1718 and 0.1531 respectively. Physical speaker listening and real tablet input remain open.

## Reproduce from the repository root

~~~sh
make validate-data
make balance-sim
make test
(cd client && npx prettier --check e2e/expedition-party-battle.mjs && npm test -- --maxWorkers=2 && npm run build)
FIELD_PORT=20252 scripts/expedition.command build
FIELD_RECKONING_BOSS=wake_singer node client/e2e/expedition-party-battle.mjs 20252 --reckoning --evade --tall
FIELD_RECKONING_BOSS=wake_forger node client/e2e/expedition-party-battle.mjs 20252 --reckoning --evade
FIELD_RECKONING_BOSS=wake_lord node client/e2e/expedition-party-battle.mjs 20252 --reckoning --evade
game="$PWD/client/tmp/expedition-20252/game"
for name in rupture road_rigs pack_barrier audio audio_mix; do
  godot --headless --audio-driver Dummy --path "$game" --script "$PWD/scripts/field_${name}_test.gd" || exit 1
done
out=$(mktemp -d "$PWD/client/tmp/impact-XXXXXXXX")
STUDIO_OUT="$out" godot --path "$game" --script "$PWD/scripts/field_rupture_test.gd" --resolution 560x400 --rendering-method forward_plus --rendering-driver metal --audio-driver Dummy
~~~

To replay on Mac, start a private server for each boss. Set FIELD_RECKONING_BOSS to one of the three above. Use a fresh output folder each time. The native harness checks the first frame and records the warning, impact and follow-up without sending movement commands.

~~~sh
out=$(mktemp -d "$PWD/client/tmp/impact-XXXXXXXX")
(cd server/cmd/mill_preview && FIELD_RECKONING_SAVE="$out/fight.json" go test . -run '^TestReckoningDrillSave$' -count=1)
client/tmp/expedition-20252/field -field -create -shared "$PWD/shared" -save "$out/fight.json" -port 20254 &
pid=$!
FIELD_PORT=20254 STUDIO_OUT="$out" godot --path "$game" --script "$PWD/scripts/field_reckoning_capture.gd" --resolution 1280x720 --max-fps 60 --audio-driver Dummy --rendering-method forward_plus --rendering-driver metal
kill "$pid"
~~~
