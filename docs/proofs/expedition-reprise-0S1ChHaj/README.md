# Try the same warning twice

Open **Aftershock drill.command** in a new Mac browser package. Press **2** for Bulwark before the first circle bursts. Open **Drill** or press **F8**. The bars show current health, which may already include a companion heal. Choose **Retry fight** and press **5** for Daze. The second attempt should interrupt the same opening cast before it hurts anyone.

[Mac Metal](mac.webp) and [Chrome](chrome.webp) show the first hit, the pause panel, Settings, then the interrupt. [Touch controls](touch.webp) show a portrait Chrome run with emulated taps. This is not hardware tablet timing.

The Go server keeps the original bytes of each drill in memory. Pressing Retry reloads the Godot scene and sends a one-time command. It does not relaunch the server. Refreshing the browser resumes the current attempt. All tabs on the same drill server share one party. Preferences last through retries until the server closes. An ordinary adventure ignores the drill controls.

We compared three retries apiece from the Iron Steward, Vesper and Nameless Pilot packages. The original party, leader, target, gold, auto-loot preference, world and all enemies matched. Settings changed during the session survived retry without writing a preferences file. Comparing all enemies caught a dungeon seed error that checking only the visible boss would have missed. The dungeon generator and character loader now share the same source bytes.

## How much time do you have?

The Pilot's opening warning had 2.3 seconds remaining when the server loaded the save. The client used to lose up to 0.4 seconds to scene preparation. Both the first snapshot and the next playable step now show 2.3 seconds on each attempt. The test also pauses during the second warning, opens Settings and resumes with the same remaining time.

**Second circle.** [27 scripted dodges](aftershock.csv) cover three guardians after a guarded first hit. The leader started stationary and held right at full speed after the listed delay. In all three encounters the leader escaped after waiting 1.5 seconds. At 1.7 seconds all three landed a hit. The ending distance is sampled at the end of the 100 ms server step, which can be slightly later than impact. These figures describe these positions and this direction only.

**Undertow Archivist.** [16 matched fights](archivist.csv) used Alden, Rook and Mira. Each seed earned its own checkpoint. The driver observed warnings every 100 ms and made routine attack and recovery decisions every 900 ms. After the specified delay it tried Daze, then Bulwark if Daze was unavailable. A blocked decision could be retried while the warning lasted. A counter used the input slot if it coincided with a routine action. A delay of −100 in the CSV means no manual counters. Damage counts guardian warning hits across all heroes.

| Response | Damage on seed 2048 | Damage on seed 9107 |
| --- | ---: | ---: |
| 0.3 s | 18 | 56 |
| 1.5 s | 47 | 47 |
| 1.9 s | 85 | 85 |
| 2.3 s | 194 | 156 |
| No counters | 194 | 156 |

All 16 active rotations won without a knockdown. Neither seed produced an aftershock here. Healing, cooldowns and encounter duration varied with the counter schedule. This experiment measures server behavior. It cannot establish first-time player reaction speed or whether the warning is obvious to a new player. Combat statistics were unchanged.

## Replay on Mac

From the repository root, use a fresh build port. The browser tests create independent saves below client/tmp.

~~~sh
FIELD_PORT=20283 scripts/expedition.command build
pkg=$(bash scripts/expedition_browser.sh 20283)
node client/e2e/expedition-party-battle.mjs 20283 --reckoning --brief --guard --retry --headless
node client/e2e/expedition-party-battle.mjs 20283 --reckoning --brief --guard --retry --headless --tall
node client/e2e/expedition-loot.mjs 20283
(
  set -eu
  out=$(mktemp -d "$PWD/client/tmp/native-XXXXXXXX")
  "$pkg/field" -port 0 -report-port -field -drill -create -shared "$pkg/shared" -save "$pkg/aftershock.json" > "$out/port" &
  pid=$!
  trap 'kill "$pid" 2>/dev/null || true' EXIT
  until test -s "$out/port"; do kill -0 "$pid"; sleep .1; done
  FIELD_PORT=$(head -1 "$out/port") STUDIO_OUT="$out" godot --path client/tmp/expedition-20283/game --resolution 1280x720 --rendering-method forward_plus --rendering-driver metal --max-fps 60 --script "$PWD/scripts/field_drill_capture.gd"
)
(
  cd server/cmd/mill_preview
  go vet .
  go test -race . -run '^Test(DrillReplay|WarningClock|WarningExpired|IndependentCompanies|Vault.*|Preferences.*|FieldSave.*|ReckoningRelease)$' -count=1
  go test . -run '^TestAftershockDelay$' -count=1 -v
  KITHLANDS_WARNING_DELAYS=1 KITHLANDS_PILGRIMAGE=2048/profiles-archivist,9107/profiles-archivist go test . -run '^Test(Pilgrimage|WarningClock|WarningExpired)$' -count=1 -v
)
GOGC=160 make test
make balance-sim
(cd client && npm test -- --maxWorkers=2 && npm run build)
~~~
