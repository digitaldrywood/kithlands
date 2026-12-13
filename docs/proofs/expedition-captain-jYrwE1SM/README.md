# Black Flood · reacting while Rook casts

In the Mac browser package, open **Black Flood drill.command**. This starts a level 14 Alden, Rook and Mira at the Nameless Pilot on the third voyage. The exercise uses a checkpoint from the simulated campaign immediately after the wardens. The original travel party, equipment, cooldowns, mana and positions carry through. The drill stays in memory.

1. Wait for the Pilot's first warning and for Wildfire to be ready.
2. Press **3**, then **5** while the blue bar is still filling. Daze interrupts the Pilot. Rook keeps casting and Wildfire lands on its original target. Try **2** to shield instead.
3. Open **F8 → Retry fight**. Compare manual play with **T → Orders** and Auto on the two companions.

[Chrome keyboard](counters.webp) · [Chrome portrait touch](touch.webp) · [Mac Metal](metal.webp) · [Opening view before and after](camera.webp)

The camera chooses a starting direction once when a large nearby elite would block the leader on entry. The player can then turn it freely. The hovering Pilot leans back at melee range so Alden's blue cloak and position remain visible. The book can still overlap his head at some angles. No changes to damage, hitboxes, health or warning timers.

## What the comparison measures

[All 28 replays](pilot.csv) use the same saved moment on seed 30. The simulation starts the return voyage from a prepared level 10 party and plays the earlier tiers through the normal server commands. It verifies the starting HP, mana, cooldowns, positions, elapsed time and boss HP on each reload. The player controls Alden. The driver decides every 900 ms. Outcomes describe one encounter with one party and equipment roll.

| Companion orders | Tank inputs | Result | Lowest party member HP | Time |
| --- | --- | --- | ---: | ---: |
| Manual | Wait for other spells | Wipe | 0% | 71.1 s |
| Manual | Allow instant counters during spells | Victory | 48% | 59.4 s |
| Both Auto | Regular skills | Victory | 65% | 52.2 s |
| Both Auto | No counters | Victory | 15% | 67.5 s |
| Both Auto | Basic attacks only | Wipe | 0% | 117.9 s |
| Both Auto without dodging | No counters | Wipe | 0% | 59.4 s |

**Reading the CSV.** Regular waits when a party spell is already in progress. React uses the same schedule and can spend that idle turn on a highlighted counter. No-counter keeps offensive skills and emergency recovery. Basic withholds all player skill commands. Only-Mira and only-Rook enable Auto on that companion alone. Rook-dodge and Mira-dodge enable Auto on both with only the named hero dodging. Guardian damage counts marked attacks against all allies. Tank damage includes ordinary attacks. Each victim counts separately. The script samples HP every server step.

The original regular run and the manual react run both triggered four aftershocks. The successful run used fewer counters in total. Earlier access to the tank changed the timing of the fight. All seven basic-only runs wiped. These results do not establish the right difficulty for every party or justify increasing enemy HP.

## Release checks

The browser driver verifies nine decoded HTTP responses against the original files across JavaScript, WebAssembly and the game pack with identity, gzip and Brotli requests. It caught an older gzip pack after a partial rebuild. The package copier now preserves modification times so the server can reject outdated compression. All three game pack downloads on the rebuilt local preview produced SHA-256 `0aa3372b90bb5c87b328df20dc4dea61d66186063629a850e7075f21cf55d7e1`. This digest identifies the inspected local export only.

The packaged Chrome runs checked keyboard and simulated touch on Mac, the selected target, an interrupt while Rook's channel was still live, the subsequent hit, the restored retry state and unchanged practice file. Native capture checked the opening direction, both abilities, stable heading and manual reset. Android hardware was not part of this run.

~~~sh
FIELD_PORT=20289 scripts/expedition.command build
pkg=$(bash scripts/expedition_browser.sh 20289)
node client/e2e/expedition-flood.mjs "$pkg"
node client/e2e/expedition-flood.mjs "$pkg" --touch
node client/e2e/expedition-party-battle.mjs 20289 --reckoning --headless --guard --retry --brief
(
  set -eu
  out=$(mktemp -d "$PWD/client/tmp/captain-XXXXXXXX")
  "$pkg/field" -port 0 -report-port -field -drill -create -shared "$pkg/shared" -save "$pkg/flood.json" > "$out/port" &
  pid=$!
  trap 'kill "$pid" 2>/dev/null || true' EXIT
  until test -s "$out/port"; do kill -0 "$pid"; sleep .1; done
  FIELD_PORT=$(head -1 "$out/port") STUDIO_OUT="$out" godot --path client/tmp/expedition-20289/game --resolution 1280x720 --rendering-method forward_plus --rendering-driver metal --max-fps 60 --script "$PWD/scripts/field_flood_capture.gd"
)
for check in motion creature_contact; do
  godot --headless --path client/tmp/expedition-20289/game --script "$PWD/scripts/field_${check}_test.gd"
done
(
  cd server/cmd/mill_preview
  go vet .
  go test -race . -run '^Test(Counter.*|SparkChannelOwnership|MendChannelOwnership|Profile.*|Tactics.*|BulwarkCoverage|DrillReplay|ReckoningRelease)$' -count=1
  KITHLANDS_PILOT_STUDY=1 go test . -run '^TestReturnVoyage$/^recover$' -count=1 -v
)
GOGC=160 make test
make balance-sim
(cd client && npm test -- --maxWorkers=2 && npm run build && npx prettier --check e2e/expedition-flood.mjs)
~~~
