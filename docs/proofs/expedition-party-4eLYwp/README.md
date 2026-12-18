# From an empty roster to Black Flood

Two new parties finished all 17 Vale quests, all nine starter stories, three contracts per hero and all three return voyages. Both returned to camp with a usable roster. Each party took a different set of pledges, finished its companion stories, worked the five cooperative yards and cleared the Ninth Lock.

| Result | [1218, first pledges](first.txt) | [1812, alternate pledges](alternate.txt) |
| --- | ---: | ---: |
| Loot after selecting a pile | Take all | Manual |
| Encounters | 729 | 717 |
| Quest approaches on foot | 656 | 662 |
| Saves reloaded and checked | 45 | 45 |
| Largest save in bytes | 318,754 | 314,612 |
| Lowest health through Black Flood | 29% | 29% |
| Lowest health after third contracts | 16% | 16% |
| Heroes down | 0 | 0 |

The two runs used the field service at a697aa2f. The driver creates a level-one founder, fixes the patrol seed before movement and plays through server commands. Checkpoints reopen a temporary save and compare party, position, health, progression, equipment, quest marks, trade and supplies. The driver knows the routes. Its simulated time cannot establish how easily a new player can find the next objective.

## Starter and recovery coverage

[Career and recovery checks](careers.txt) covered all 38 permitted race and class combinations once as founder and once as recruit. Twenty-five recruits joined directly. Thirteen had the same role as the founder and went to reserve. Each recruit was selected and reloaded. Separate forced defeats tested nine contract guardians and 34 rescue stages. These are deliberate defeats in prepared encounters.

[Save checks](archive.txt) reopened 14 historical solo saves, replayed nine distinct starter checkpoints and tested 18 combinations of party size and XP from the older format. Historical saves are private and excluded. The two long campaigns supply the mid-fight voyage saves.

## Same name, different target

The follow-up at 51d6cf7d uses party slots to determine who should move. Headless Chrome loaded an isolated party with a tank and healer named Oren. The player switched to healer, damage dealer and tank. [Wildfire threatened the tank and Vara](5.webp), then [Aftershock threatened the healer](6.webp). The party defeated Vesper. The career, recovery and archive checks included the slot fix.

## How much did the counter matter?

[Six parties replayed Vesper](wildfire.csv) with basic attacks between Wildfire counters. All six won at response delays of 0, 700, 1,500 and 2,300 milliseconds. No hero fell with immediate input. Four heroes fell across the six wins at each of the other three delays. With no counter, all six parties wiped. At 2,700 milliseconds the warning had already expired, so the driver issued no command and all six wiped again.

The separate TestWildfireCounterDeadline sent actual guard and interrupt commands either side of the 2,600 millisecond deadline with 150, 200 and 300 millisecond update gaps. These simulations measure the server response. Player reaction time, frame pacing and recognition of the warning during a busy fight still need human playtesting.

## Regression coverage

The full make test run started during the December 18 combat prompt change and passed, including the field package in 970.644 seconds. The subsequent Aftershock cleanup and party slot changes were covered by targeted tests. At 51d6cf7d, Go vet, build, shared data validation, the ten-battle balance smoke check, standard and relaxed field campaigns, cast deadlines, counter availability, guard coverage and the six-party Wildfire replay passed. Godot ran the notice tests headlessly. The Chrome party playthrough used an isolated save.

No known critical gameplay or save blocker remained in these checks. The Linux runner, physical device validation, an unassisted player session and a full regression on the final release revision remain outside this result.

## Repeat from the server directory

```sh
KITHLANDS_PILGRIMAGE=1218/grand KITHLANDS_PILGRIMAGE_LOOT=auto go test ./cmd/mill_preview -timeout 60m -run '^TestPilgrimage$' -v -count=1
KITHLANDS_PILGRIMAGE=1812/grand-alt KITHLANDS_PILGRIMAGE_LOOT=manual go test ./cmd/mill_preview -timeout 60m -run '^TestPilgrimage$' -v -count=1
KITHLANDS_CAREERS=1 go test ./cmd/mill_preview -run '^Test(CareerOrigins|RecruitAcrossCareers|Graveyard.*|.*Wipe.*|.*CheckpointRecovery|.*Migration|.*Legacy.*|Exposed.*)$' -timeout 30m -v -count=1
KITHLANDS_WILDFIRE_DELAYS=1 go test ./cmd/mill_preview -timeout 30m -run '^Test(VesperWildfireDelay|WildfireCounterDeadline)$' -v -count=1
KITHLANDS_SAVE_ARCHIVE="$ARCHIVED_COPIES" go test ./cmd/mill_preview -run '^Test(SaveArchive|ResumeArchivedStories|CompletedJourneyHandoffOnLoad|LegacyPartyResumesPlay|ExposedParty|ExposedNamesakes)$' -v -count=1
```

For the last command, set ARCHIVED_COPIES to a directory of copied historical expedition saves. The test checks a temporary copy of each file.
