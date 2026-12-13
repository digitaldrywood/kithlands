# A response to Briar Circle

When Vesper starts a cast, look for the turquoise outline and downward
chevron. In this party **5** breaks the cast and **2** shields the group.
Go checks the selected enemy, threatened allies, line of sight, mana,
readiness and existing protection. Godot draws the cue on the matching
action until the cast runs out. It issues no command.

![Chrome before and after pressing 5, then Metal and the Chrome victory](counter.webp)

Chrome reported a Daze hit on Vesper from Rowan and cleared the cue.
The browser driver resumed its regular rotation and defeated Vesper.
The native capture stops at the first cue. The automated tests use
disposable saves. The device runs here cover desktop only.

## Does the party need more healing?

[126 replays](court.csv) cover all nine default trios with Oren on Normal
on seeds 2048 and 7331. Each trio earned its checkpoint through the
starter stories, crafting and the court puzzle. Seven approaches start
from each checkpoint. The controlled hero auto-attacks while the other
two follow Auto profiles. The two single-skill runs attempt that action
only when the selected enemy is winding up. The automatic companions
can still use their own abilities.

| Player input | Boss heal threshold | Knockdowns | Wipes | Median lowest party HP |
|---|---:|---:|---:|---:|
| Basic only | 80% | 13 | 2 | 2% |
| Basic only | 90% | 4 | 0 | 8.5% |
| Basic only | 60% | 18 | 1 | 0% |
| Add Bulwark | 80% | 0 | 0 | 46% |
| Add Daze | 80% | 0 | 0 | 42% |
| Regular rotation | 80% | 0 | 0 | 78% |
| Slower rotation | 80% | 0 | 0 | 62% |

A wipe counts all remaining living members as down. The default basic
wipes were Sol and Alden with Kest on seed 2048. An earlier heal helped
in this sample. Both active responses protected every trio. We kept the
existing defaults and made the timing of a response visible. These
scripted inputs do not establish how easily people notice the cue.
Results are specific to this encounter, difficulty, class mix and gear.

In the CSV, low is the lowest individual HP percentage seen. Seconds
include approach. Received and restored count slot zero's hit damage
and effective healing. Counters count that slot's guard and interrupt
events. Skipped counts deliberately passed interrupt opportunities.

## Repeat

Run from the expedition checkout. The two seed runs measured the
combat logic before adding the display hint. The hint test and both
rendered runs use the updated code.

```sh
(
  cd server
  for seed in 2048 7331; do
    KITHLANDS_COURT_SEED=$seed KITHLANDS_COURT_MATRIX=1 go test ./cmd/mill_preview -run '^TestCourtPressure$/.*-oren$' -count=1 -v -parallel=5 -timeout=20m
  done
  go vet ./cmd/mill_preview
  go test ./cmd/mill_preview -run '^Test(CounterHint|Profile.*|Party.*|FieldCombat.*|VeteranWipeMetrics)$' -count=1 -timeout=8m
)
FIELD_PORT=20137 scripts/expedition.command build
node client/e2e/expedition-party-battle.mjs 20137 --court --counter
pkg=$(bash scripts/expedition_browser.sh 20137 | tail -1)
FIELD_SCENARIO="$pkg/vesper.json" FIELD_PORT=20138 FIELD_DEN=1 FIELD_COUNTER=1 FIELD_PROOF="$(mktemp -d)/mac" scripts/expedition.command mac
```
