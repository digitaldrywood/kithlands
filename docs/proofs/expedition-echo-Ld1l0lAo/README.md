# The Pilot’s second circle

Open **Aftershock drill.command** in the Mac browser package and press **Enter the fight**. Choose one of three responses.

- Press **5** immediately to interrupt the opening cast. [See the retry](drill.webp).
- Press **2** to protect this trio. After two or more heroes are caught, look for double arrows inside the new circle. Press **5** to stop the second hit. [See keyboard](keyboard.webp) or [portrait touch](touch.webp).
- Walk outside the second circle before the wave reaches the edge. [See a joystick escape](escape.webp). The arrows mark the edge, not a route around obstacles or other hazards.

[Mac Metal](metal.webp) shows the opening cast, the follow-up on the first attempt and the interrupted opening cast on retry. The browser touch run uses Chrome emulation on Mac. The browser captures and server events agree that the second warning was interrupted after guarding. The healer can restore health during that interval. The unguarded touch escape finished 5.76 world units outside the circle with a healing penalty still active. This does not measure first-time player reaction speed.

## Why the second cast looks different

Go owns the choice to schedule another hit and sends a flag only on the live follow-up. In Godot, the same shader draws the warning and the arrows. The distance from the disk center still determines where the wave ends. Folding the coordinates into eight wedges lets a single pair of strokes repeat around the rim without adding a texture, mesh or draw call. Pausing or retrying the encounter keeps the pattern tied to the cast.

The quest prompt used to cover the right edge on narrow screens. While already fighting the selected frontier opponent within clear attack range, the prompt to engage that opponent disappears. Changing targets, losing reach, or ending the fight restores the applicable action. The map pin remains. A running task also hides its own start button.

## Companion check

A healthy tank who leaves a blast used to spend 12 mana and start a nine-second cooldown to protect an ally even when Bulwark only covered the tank. Auto and the action bar now check the same coverage. The regression covers an early trio, a duo, party protection at level four with three heroes, the tank still inside, two casters, everyone outside, low tank health and older unmarked casts. An interrupt can still protect an ally before party-wide Guard is learned.

## Three guardians and the return voyage

[Compare Ilyra, Morr and the Pilot](guardians.webp). Each row shows the first warning, a guarded hit that still triggers a second circle and the result of Daze against that new cast. The captures use the actual server-selected caster and impact coordinates.

The scripted three-tier Return Voyage gives a second view of the balance question. Totals include the first two tiers. Each ally struck counts as a hit, even if protected. Only the two rows with seed 30 share the starting gear roll.

| Seed | Companion orders | Encounters | Lowest HP | Knockdowns | Wipes | Second casts | Hits |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| 7331 | Spread formation, no Auto | 61 | 0% | 1 | 0 | 18 | 11 |
| 30 | Auto from departure | 58 | 49% | 0 | 0 | 0 | 0 |
| 30 | Auto after defeat | 62 | 0% | 5 | 1 | 18 | 10 |

On seed 30, delaying Auto led to a wipe at the Pilot on encounter 61. The party returned to camp, reloaded, enabled Auto and cleared the final fight from the checkpoint. All three runs verified one copy of each reward. Early Auto appears very effective here. These runs use a scripted tank with Auto on the other two roles, so they do not isolate the effect of the tank fix or establish balance across team compositions.

## Reproduce

Use a free port. The browser driver creates a disposable server for each run. Waiting for the first playable step matters because the initial response can still be under the loading screen.

~~~sh
FIELD_PORT=20288 scripts/expedition.command build
pkg=$(bash scripts/expedition_browser.sh 20288)
node client/e2e/expedition-party-battle.mjs 20288 --reckoning --headless --guard --break-echo --brief
node client/e2e/expedition-party-battle.mjs 20288 --reckoning --headless --guard --break-echo --brief --tall
node client/e2e/expedition-party-battle.mjs 20288 --reckoning --headless --guard --retry --brief
node client/e2e/expedition-party-battle.mjs 20288 --reckoning --headless --evade --tall
for boss in wake_singer wake_forger; do
  FIELD_RECKONING_BOSS=$boss node client/e2e/expedition-party-battle.mjs 20288 --reckoning --headless --guard --break-echo
done
(
  set -eu
  out=$(mktemp -d "$PWD/client/tmp/echo-XXXXXXXX")
  "$pkg/field" -port 0 -report-port -field -drill -create -shared "$pkg/shared" -save "$pkg/aftershock.json" > "$out/port" &
  pid=$!
  trap 'kill "$pid" 2>/dev/null || true' EXIT
  until test -s "$out/port"; do kill -0 "$pid"; sleep .1; done
  FIELD_PORT=$(head -1 "$out/port") STUDIO_OUT="$out" godot --path client/tmp/expedition-20288/game --resolution 1280x720 --rendering-method forward_plus --rendering-driver metal --max-fps 60 --script "$PWD/scripts/field_drill_capture.gd"
)
(
  cd server/cmd/mill_preview
  go vet .
  go test . -run '^Test(Confluence.*|Frontier.*|ReckoningRelease|BulwarkCoverage|Tactics.*|Resonance.*|ReturnVoyage|TideTactics|GuardianNoticeLifetime|DrillReplay)$' -count=1 -v
  go test -race . -run '^Test(FrontierEngagePrompt|ReckoningRelease|BulwarkCoverage|CounterHint|Tactics.*|Resonance.*|ReturnVoyage|TideTactics|WarningClock|WarningExpired|GuardianNoticeLifetime|DrillReplay)$' -count=1
)
GOGC=160 make test
make balance-sim
(cd client && npm test -- --maxWorkers=2 && npm run build)
~~~
