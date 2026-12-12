# Stormbreak · veteran contract tactics

At a camp or inn with a full company, select Tempest. A board enters tier 3 after two clears. On Tempest only, patrols on these veteran boards open each wave with Stormbreak. The contract card and current objective describe the danger. Solo journeys, Normal, tiers 1 and 2, enemy health, rewards and the guardians’ own openers are unchanged.

## How to respond

1. Choose spread formation and evasive companion orders before approaching the objective. The first patrol marks the visible living ally furthest from the objective. Its partner marks the visible ally furthest from that first position. Marks are locked, including across a reload.
2. The first impact arrives after 2.2 seconds and the second after 3.0 seconds. Move outside the 2.4 m circles. Running into the other circle can still get you hit. Every extra hero caught in a blast adds six power per hit under the existing Tempest rules.
3. Interrupt one caster or guard. Interrupting the selected patrol leaves the partner active. A red timer on your party frame can differ from the target cast bar because it forecasts the earliest strike that threatens that party member.
4. If you lose the whole party, regroup at camp. The board keeps its previous clears. You can change tactics or return to Normal before trying again.

## Evidence

The Chrome run used a synthetic level 10 Alden, Rook and Mira party in The Cracked Sluice. The unextended `casting.json` fixture starts immediately after the two casts begin. The inspected 1280 × 720 frame shows both danger zones, a 1.2 s target bar, Alden’s 2.0 s personal warning and the instruction to spread or interrupt. In the server trace, control moved to Mira before the second hit. Health went from 89/79/82 to 59/60/82. Control returned to Alden before the next recorded heal to 89/79/82. The wave then left combat. Local proof is `client/tmp/storm-1797097824467-0.png` and `client/tmp/storm-1797097824467.log`. These numbers describe one browser run.

### Simulation

The optional matrix uses a synthetic level 10 company, three seeded gear rolls, the ordinary equip command and all nine boards per seed. Each attempt starts from a separate fixture. The old Tempest control moves the opening above the highest available tier on that test copy. Column and mobile use the same reactive skill driver. Mobile changes both formation and companion orders, so this comparison cannot isolate their separate effects.

| Strategy | 2048 | 7331 | 9107 | Clears | Median minimum HP |
|---|---:|---:|---:|---:|---:|
| Normal, column | 9/9 | 9/9 | 9/9 | 27/27 | 68% |
| Prior Tempest, column | 6/9 | 6/9 | 6/9 | 18/27 | 44% |
| Stormbreak, column | 6/9 | 6/9 | 6/9 | 18/27 | 31% |
| Stormbreak, spread and evade | 9/9 | 9/9 | 9/9 | 27/27 | 70% |

The columns labeled by seed show successful clears. Minimum HP is the lowest individual percentage reached during an attempt, including zero on defeat. See the local simulation log at `client/tmp/storm-final-1797097732.log`.

In a column, the overall clear count held steady while median minimum health fell from 44% to 31%. That party lost on Rook, Mira and Brin for every seed. Oren became easier for the same driver. Spread and evasive orders recovered all nine losses.

The first draft opened guardian fights with an extra strike. In a seed-2048 trial that wiped the column on all nine boards. Smaller circles and longer timers did not resolve that failure. Keeping the guardians’ individual openings preserved counterplay and left the patrol sequence intact.

A separate fully prepared company replayed a completed seed-2048 pilgrimage through 27 combinations of hero and class on their respective veteran boards. All 27 cleared Tempest, spanning 117 encounters, 22,273 ticks and 7,242 combat ticks. The weakest party member reached a median minimum of 83% HP and a worst minimum of 29%. Highly developed companies can still clear this challenge reliably. These are deterministic tests of specific builds and reaction times.

The simulator now checks for a new clear after every contract attempt. It counts a wipe even when all three heroes drop and respawn within one tick. This prevents old victories or a full HP bar at camp from hiding failed runs.

### Reproduction

From `server/cmd/mill_preview` run the following commands. The pressure matrix does not require a player save. The optional career test uses the same local archive as [the save soak](SAVE_MIGRATION_SOAK.md).

```sh
go test . -run '^TestTempest|^TestVeteranWipeMetrics$|^TestResonanceCounterplay$' -count=1
KITHLANDS_VETERAN_PRESSURE=1 go test . -run '^TestVeteranPressureMatrix$' -count=1 -timeout 25m -v
KITHLANDS_CAREER_SAVE=../../../client/tmp/accords-1797065254952/historical/af6ae0e9b0c93818.json KITHLANDS_CAREER_STYLE=tempest go test . -run '^TestCareerContracts$' -count=1 -timeout 20m -v
```
