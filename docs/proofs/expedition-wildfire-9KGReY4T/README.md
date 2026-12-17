# Vesper’s Wildfire

During the second phase, Vesper marks a wide circle for 2.6 seconds. Leave the area, interrupt the cast or use Guard. The revised attack adds three points of power at impact. It does not change the warning time, radius, ordinary strikes or earlier encounters.

[Wildfire warning](briar_fire-warning.jpg) and [release](briar_fire-crest.jpg) show the same circle in the browser. The live test matched the centre, radius and effect of all three casts. A separate party interrupted the first cast, [defeated Vesper](result.jpg) and received the objective to return to Old Tor. Reproduce with `node client/e2e/expedition-party-battle.mjs 21092 --court --briar` and `node client/e2e/expedition-party-battle.mjs 21092 --court --counter` against the same build.

## Recovery after defeat

On seed 9107, 216 fights covered the same eight policies across 27 parties. With basic attacks and default healing, 27 parties won with eight individual knockdowns and median minimum health of 20%. Healing at 90% gave 27 wins and six knockdowns. Waiting until 60% gave 21 wins and 25 knockdowns. The other five policies each won all 27 fights without a knockdown.

The first comparison used the simulator’s camp return. We repeated the six losses with the live graveyard rules. Alden and Sol each lost with Oren paired with either Kest or Rook. Brin lost with Mira paired with either Kest or Rook. Each test saved the fallen party and loaded that same save separately for each choice, checking the lineup and all recorded damage entries. All six reclaimed their bodies with protection and all six revived at the graveyard with weakness. With active skill use and the tank back in control, all 12 rematches ended in victory without a knockdown. Time from defeat through victory was 19.9–22.6 simulated seconds for the spirit run and 26.2–28.9 for revival.

Run from server/cmd/mill_preview to repeat the losing setups. The test retries each defeat via both choices.

```sh
KITHLANDS_COURT_MATRIX=1 KITHLANDS_COURT_SEED=9107 go test . -run '^TestCourtPressure$/^((sol|alden)-(kest|rook)-oren|brin-(kest|rook)-mira)$/^basic-late$' -v -count=1 -timeout=25m
```

## Comparing the same parties

Each of the 27 default trios earned its equipment and reached the Amber Court on seed 7331. The test reloads that party’s checkpoint for each policy and checks HP, positions, clock and mana. It includes the walk through the arch. Different teams arrive with different resources. The comparison uses each team as its own control.

Across 648 scripted fights, default basic attacks with automatic companions won 27 times on the original settings and 27 times with the chosen increase. Knockdowns rose from four to nine. The median of the lowest individual health percentages fell from 32% to 20%. With the larger increase of six, five teams wiped, all with Oren healing. That setting was rejected.

| Input with the chosen increase | Wins | Knockdowns | Median lowest HP |
|---|---:|---:|---:|
| Regular skills | 27 | 0 | 76% |
| Slower skills | 27 | 0 | 59% |
| Skills without player counters | 27 | 0 | 55% |
| Basic attacks and Guard | 27 | 0 | 53% |
| Basic attacks and interrupt | 27 | 0 | 46% |
| Basic attacks only, heal at 90% | 27 | 9 | 36% |
| Basic attacks only, heal at 80% | 27 | 9 | 20% |
| Basic attacks only, heal at 60% | 23 | 24 | 0% |

[Chosen increase](moderate.csv) and [larger trial](vesper.csv) share the same baseline. The test counts every previously living party member on a wipe. The withheld column counts available player responses skipped by the driver, including repeated opportunities in one cast. These are simulated decisions on one seed. They do not measure human reaction times.

Run from server/cmd/mill_preview with the second warden_hound phase’s impact set to 0, 3 or 6 in shared/field_combat.json. The comparisons used a temporary Go test overlay to assign the trial value after loading the checkpoint.

```sh
KITHLANDS_COURT_MATRIX=1 KITHLANDS_COURT_SEED=7331 go test . -run '^TestCourtPressure$' -v -count=1 -timeout=25m
```
