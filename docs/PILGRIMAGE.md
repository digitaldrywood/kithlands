# Expedition pacing and restart gate

Run from the repository root. The first command after changing directories runs a quick regression for saving before the first objective. The longer test is opt-in. It uses separate temporary directories for each run and needs neither a running server nor a player's save.

```sh
cd server
go test ./cmd/mill_preview -run '^TestFounderFirstReload$' -count=1
KITHLANDS_PILGRIMAGE=2048,2048/manual,7331 go test ./cmd/mill_preview -run '^TestPilgrimage$' -count=1 -timeout=20m -v
```

Use `2048,2048` to check repeatability of checkpoint reports. Use any positive integer up to 2^52 to try another layout. Increase the timeout for many seeds or instrumentation. Compare simulated seconds, action counts and progression across runs. Wall time includes world initialization, frame assembly, disk I/O and other load on the machine.

## What the route measures

The Go harness starts at an empty creation screen, creates Rowan as a Riverfolk Mill Warden and verifies one level-one adventurer with zero XP, goods and money. The production layout is random. Before the first movement, the harness writes the new expedition with the requested seed and clears the initial patrol list so the normal loader reconstructs it for that seed. It checks patrol count and health. Everything after bootstrap comes from ordinary player commands, including every movement, reward, sale, craft, level, unlock and victory.

The driver uses the existing campaign helpers to make decisions every 0.9 simulated seconds at 10 ticks per second. Individual companion orders take a tick each. It selects skills based on availability, enemy windup and party injuries. Both routes issue column formation and caster/wounded priorities. Assisted runs also cycle the two companions to their first automatic skill plan. Manual runs retain ordinary autoattacks and the driver's skill choices. Different fight times can change harvest availability, pull additional patrols and alter later XP.

The route knows site IDs, quest order, where to find secrets and how to solve the Amber Court puzzle. It deliberately visits optional content. These timings measure scripted game time for this route. Human reading, navigation, discovery, UI latency and rendering require separate playtests.

## Seed 2048 with companion plans before mentoring

| Checkpoint | Stage seconds | Total seconds | Company level | Cumulative combat seconds | Lowest HP so far |
| --- | ---: | ---: | ---: | ---: | ---: |
| Founder chapter | 78.3 | 78.3 | 2 | 12.1 | 94% |
| Two recruits join Rowan, orders | 151.6 | 229.9 | 4 | 33.0 | 87% |
| Hearthvale trades and errands | 179.1 | 409.0 | 6 | 46.5 | 81% |
| Two bells | 86.4 | 495.4 | 7 | 60.0 | 80% |
| Queen defeated and Court unlocked | 95.4 | 590.8 | 8 | 102.7 | 71% |
| Vesper, final errands, six chapters | 432.0 | 1,022.8 | 10 | 162.3 | 46% |
| Mining specialty, commission, Candlefen | 380.7 | 1,403.5 | 11 | 187.0 | 46% |
| Hartwood | 180.0 | 1,583.5 | 11 | 200.6 | 46% |
| Sootscar, export and barter | 185.4 | 1,768.9 | 11 | 214.6 | 46% |
| Cloudbreak | 199.8 | 1,968.7 | 12 | 231.9 | 46% |
| First nine contracts | 762.5 | 2,731.2 | 12 | 504.5 | 33% |
| Confluence rescue | 353.7 | 3,084.9 | 13 | 558.9 | 33% |
| Second nine contracts | 794.0 | 3,878.9 | 13 | 865.0 | 33% |
| Second Tide | 475.2 | 4,354.1 | 14 | 1,044.5 | 33% |
| High Water | 495.9 | 4,850.0 | 15 | 1,239.4 | 33% |
| Black Flood | 517.5 | 5,367.5 | 15 | 1,459.6 | 33% |
| Third nine contracts and home | 804.8 | 6,172.3 | 15 | 1,771.1 | 33% |

Each of the 17 rows ends with a save and cold reload. There is an additional restart during a sentinel encounter on each return voyage. Each restart instantiates a new game from shared data and the save file. Assertions cover party, position, progression, orders, hero training, goods, trade XP, gear, campaign flags, rescue progress and sentinel HP. The initial bootstrap is excluded from save timings. The end gate requires all journal quests, all nine chapters and three rounds of contracts per hero, every road and cache, every profession exercised, all three voyage rewards and a safe swap at camp. A trade with earned XP passes this coverage check. Only Mining is deliberately advanced to specialization.

## Comparisons

| Layout and companions | Elapsed seconds | Combat seconds | Encounters | Actions | Meters walked | Lowest HP | Downs | Final XP | Gold |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| 2048 assisted | 6,172.3 | 1,771.1 | 292 | 2,041 | 16,738 | 33% | 0 | 7,530 | 6,239 |
| 2048 manual | 6,392.6 | 1,866.4 | 317 | 2,247 | 17,106 | 29% | 0 | 7,806 | 6,404 |
| 7331 assisted | 6,243.4 | 1,796.1 | 296 | 2,065 | 16,929 | 33% | 0 | 7,582 | 6,267 |

These are pre-mentoring measurements from the Go expedition at `e3d1983`. Two assisted 2048 runs agreed at every checkpoint. One took 79.259 seconds of wall time at 778.7 ticks per second. Its 20 saves took 82 ms combined with a largest file of 105,615 bytes. Cold reloads took 1.829 seconds combined. Seed 7331 interrupted the Vesper hand-in with a roaming wolf. The driver now handles the fight and retries the hand-in.

The walk estimate counts movement under one meter per tick and excludes portal jumps. Combat is sampled at the end of each tick. An encounter is a transition into combat, even if several enemies join. HP is the lowest sampled integer percentage among party members. Actions count issued commands, including retries and unavailable requests. A down means the HP of an active slot changed from positive to zero.

## Findings before mentoring

1. **Protect the new-game save.** The first run exposed a panic on the first objective after saving immediately on creation. JSON omitted the empty chapter map. Commit `455af26` initializes it on load and adds `TestFounderFirstReload`. Keep this fast test in normal CI.
2. **Vary the second half.** Seed 2048 reaches the first Confluence rescue in 51 minutes 25 seconds and finishes this route in 102 minutes 52 seconds. The three contract rounds account for 2,361.3 seconds (38.3%). The three return voyages account for another 1,488.6 seconds (24.1%). Together they take over three fifths of this run. Prioritize different objectives and consequential route choices before increasing travel distance or enemy health. The route alone falls short of two hours.
3. **Check the incentive to rotate heroes.** Alden, Rook and Mira finish at personal level 15 with 6,293 to 6,568 training. The other six all finish at 10 with 198 to 771 training even after their third contract. Level 11 requires 1,640. Test a contract-specific personal training bonus or a way to mentor a chosen reserve with excess XP. Compare a rotating roster against this fixed trio before settling on a catch-up rate.
4. **Watch early companion decisions.** By Amber Court, the 2048 manual run reaches 29% HP versus 71% with companion plans. Assisted play reduces actions by 206 and saves 220.3 seconds across the route. Part of this gap comes from 25 fewer encounters. Follow up with a slower decision cadence and a fresh player, especially around the queen and the first rescue. Automatic skills can protect a new party without guaranteeing that the player understands how to enable them.
5. **Check spending opportunities.** The assisted 2048 route ends with 6,239 gold despite commissioning goods and buying ingredients. It skips most equipment improvements. Compare a route that buys upgrades between contracts before adjusting prices. The current route cannot establish whether players who spend freely will have enough currency.

## Reserve mentoring follow-up

The most experienced active hero shares newly earned personal XP above the level cap with all unlocked reserves. The `mastery.mentoring` settings in `shared/field_combat.json` set the share to 100% and the ceiling to level 12. Crossing the cap shares only the remainder. Multiple mentors cannot stack their contribution. Swapping into the active party allows the hero to keep gaining normal XP above the ceiling. Shared training leaves gold, company XP and individual Valor/Guild mastery untouched.

| Assisted layout | Final reserve levels before | Final reserve levels after | Elapsed before | Elapsed after | Combat after | Downs after |
| --- | --- | --- | ---: | ---: | ---: | ---: |
| 2048 | Six at 10 | Six at 11 | 6,172.3 s | 6,157.9 s | 1,759.3 s | 0 |
| 7331 | Six at 10 | Five at 11, one at 12 | 6,243.4 s | 6,229.9 s | 1,784.4 s | 0 |

Both comparisons use the same routes, inputs and pre-memory quest set. On 2048, the six reserves finish with 1,746–2,199 training. On 7331, Brin earns 2,251 training including ordinary active XP. The level 12 mentoring limit applies to passive gains only. The clock difference first appears in third contracts. On both seeds the final XP, gold, encounter count and lowest HP match the corresponding baseline. Keep measuring paths that rotate heroes before Confluence, and repeat with personal quests to check the interaction between rewards.

Run `go test ./cmd/mill_preview -run '^TestFieldMentoring' -count=1` from `server` to isolate cap crossings, fractional rates, reserve eligibility, progression displays, reload and party swaps.
