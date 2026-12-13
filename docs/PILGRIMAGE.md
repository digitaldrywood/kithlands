# Expedition pacing and restart gate

[Compare the same party against Vesper](proofs/expedition-vesper-OGXRl91V/README.md)
with and without active special abilities, including the camp rematch.
Use the two saved starting points to separate the effect of player input
from the benefit of restoring a downed tank.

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

## Personal stories and pledges

The ordinary seed and `/manual` modes skip optional bond chains. The two longer modes use the council replies on screen, complete all nine origin stories, then set out from camp with each companion for three more chapters. The last leg continues through trade commissions, the Far Roads, contracts, Confluence and all return tiers in the same company. Run from `server`.

```sh
KITHLANDS_PILGRIMAGE=2048/bonds,7331/bonds-alt,2048 go test ./cmd/mill_preview -run '^TestPilgrimage$' -count=1 -v -timeout=25m
```

- `/bonds` chooses the first pledge in every homeland. `/bonds-alt` chooses the second. This covers 18 distinct openings and 18 shared chapters across the two runs.
- Each run checks all 27 hand-ins and the chosen pledge for every hero. It verifies the unchosen opening remains incomplete at home. Each chain adds a save and a fresh load for 29 checkpoints overall.
- The party purchases available supplies, gathers the remainder, prepares recipes at the named stations and hunts live patrols via normal engagement orders. It returns through the reopened gates to defeat Vesper on two separate visits and the Belfry Queen once more. Each can respawn after the original dungeon run.
- The route focuses on one chain at a time. Stage times include cooldown waits for depleted resources and local patrols. Players who gather on the move or advance several active companions together can reduce those waits.

### Blockers found

An opened chest stays empty. Mira needed two new chests and Sol needed three, with only new actions while each companion was present counting. Clearing treasure before those chapters left no recovery path. Mira now asks for two batches of iron ink to restore faded abbey records. Sol asks for three pieces of silver to repair a signal mirror. Both replacements use replenishing materials and retain the original quest IDs, story outcomes and rewards. Completed chapters stay complete. The new silver objective uses current inventory instead of an old partial chest count.

The added crafting and hand-ins also draw from supplies used by the Mining commission. A high enough skill level alone could leave the route short of silver or star slate. The driver now checks both quantities before leaving the mine circuit and retries an interrupted shop or workstation approach before placing an order.

### Pledge comparison on layout 2048

The second column uses `2048/bonds`, the third uses `2048/bonds-alt`. Both are assisted, enter their first personal chapter at 1,030.0 seconds and complete all 27 chapters.

| Hero | First reply, seconds | Second reply, seconds |
| --- | ---: | ---: |
| Alden | 225.0 | 225.0 |
| Rook | 111.6 | 106.2 |
| Mira | 261.0 | 297.9 |
| Brin | 266.4 | 278.1 |
| Kest | 193.5 | 198.0 |
| Fenn | 276.3 | 274.5 |
| Vara | 186.3 | 150.3 |
| Oren | 477.0 | 380.7 |
| Sol | 220.5 | 216.0 |
| All personal stories | 2,217.6 | 2,126.7 |
| Full campaign through third contracts | 8,220.9 | 8,132.7 |

The two scripts take about 137 and 136 simulated minutes respectively. They include all contract rounds, the three repeat voyages, harvesting waits, patrol respawns and optional journeys. Combat accounts for 1,884.4 and 1,874.2 seconds. Neither run records a down, with a low of 31% HP in both. The three core heroes finish at personal level 15, while all six reserves reach 12. Every hero earns maximum mastery. This timing includes repeated encounters and does not establish two hours of unique authored story or two hours of human play.

Oren takes longest in both runs. A separate test should compare gathering lantern nettles and reeds earlier against following one objective at a time. Signposting useful plants or sending the player to a second source would reduce the incentive to wait at one node. On both paths the company hits level 15 by Confluence. Compare alternative parties on the same route before increasing enemy power to compensate.

## Tempest difficulty

Open **Party → Difficulty** at camp or an inn with three heroes to change the current company. Older saves open in Normal. Origin stories remain solo with Normal rules. The server blocks switches during combat, contracts, rescues and travel. All existing movement and cast warnings remain available.

In Tempest, enemies gain 3 power, attack intervals are divided by 1.22 and area attacks occur every second hit. A blast gains 6 power for each additional hero inside at impact. Heavies already double damage after armor, so a party standing inside one warning can lose its healer in a single cycle. Spread formation, moving allies, interrupting and timing group guard all matter. Kills and contracts pay 30% additional gold rounded down per award. Boss and contract drops gain one rarity tier up to the existing cap. Bosses also grant two star filings. Difficulty tuning lives in `shared/field_combat.json`.

Run from `server`. The prepared routes activate companion skills, ask the healer to use Sustain, spread the party and equip earned gear when the actual stat comparison shows a gain with no losses. These runs skip optional bonds. The retry control deliberately uses a lightly equipped column and Rescue healing for the first Queen encounter on seed 2048.

```sh
go test ./cmd/mill_preview -run '^TestTempest' -count=1
KITHLANDS_PILGRIMAGE=2048/prepared,2048/tempest,2048/tempest-retry,7331/tempest go test ./cmd/mill_preview -run '^TestPilgrimage$' -count=1 -v -timeout=25m
```

| Route | Elapsed seconds | Encounters | Lowest HP | Party wipes | Final gold |
| --- | ---: | ---: | ---: | ---: | ---: |
| 2048 prepared, Normal | 5,676.5 | 292 | 50% | 0 | 6,232 |
| 2048 prepared, Tempest | 5,685.5 | 291 | 1% | 0 | 7,517 |
| 2048 Tempest retry | 5,743.3 | 301 | 0% | 1 | 7,627 |
| 7331 prepared, Tempest | 5,724.2 | 294 | 45% | 0 | 7,586 |

The column lost its first Queen fight 535 seconds after creation. Two members hit zero HP before the final fall triggered automatic recall. The test then saves and cold loads at camp, changes formation and healing priorities, equips earned upgrades, re-enters the vault and defeats the Queen. That extra checkpoint brings the retry run to 21 restarts. All four parties finished the third contract round. On 2048 the prepared time difference was nine seconds, with a much smaller HP margin. The second seed exposes significant variance. These results cover one founder and party composition, with no claim of identical challenge across layouts.

## Fieldwork and the Winter seed fund

```sh
cd server
KITHLANDS_PILGRIMAGE=2048/fieldwork,7331/fieldwork go test ./cmd/mill_preview -run '^TestPilgrimage$' -count=1 -v
```

This shorter branch leaves the normal route after Valley trades and ends after a second cold reload at the market. It buys only missing goods, trains Tailoring and Enchanting, reserves three supplies and walks to an empty bed. It plants golden squash, adds leaf compost and reloads with the preparations and treated crop intact. The party gathers mint, catches fish, mines iron and makes a river prism and Wind veil before harvesting the squash, recovering the seed and filling the Winter seed fund commission. Separate tests exercise refunds, repeated harvests, specialist discovery bonuses, crop treatment restrictions and recipe outputs.

Seeds 2048 and 7331 both took 152.2 simulated seconds beyond Valley trades, with 60 more actions, 470 m walked and six additional encounters. Gold fell from 296 to 207 while buying supplies and recovered to 285 after combat and delivery. These checks cover two early economies and one commission. They do not establish long-run prices or human reading time.

## Keeping the council promise

From `server`, run the two natural campaign branches together.

```sh
KITHLANDS_PILGRIMAGE=7331/bonds,7331/bonds-alt go test ./cmd/mill_preview -run '^TestPilgrimage$' -v -count=1 -timeout=20m
go test ./cmd/mill_preview -run 'TestChronicle|TestPledge|TestCouncil|TestFieldRoster|TestFieldSections|TestOriginsAsFirstUnlock' -count=1
```

A new promise now opens a local quest after the guardian. The player follows evidence at familiar landmarks and answers the speaker using clues from that journey. The first route above chooses the first promise and gives the correct answer in all nine regions, earning two field supplies and four base points of trade practice per quest. The second picks each alternate promise and deliberately misses every answer, follows the repair route and recovers half the reward. The outcome follows the hero into the roster. These extra tasks apply only to promises made with the updated game. Existing saves retain previous unlocks, chapter numbers and choices. Evidence, mistakes and rewards survive cold reloads.

| Layout 7331 | Simulated seconds | Encounters | Lowest HP | Cold reloads | Final gold |
| --- | ---: | ---: | ---: | ---: | ---: |
| First promises, correct | 8,483.7 | 384 | 49% | 29 | 7,639 |
| Alternate promises, recovered | 8,527.8 | 384 | 31% | 29 | 7,636 |

Both runs finished 27 personal chapters, all returns and all third contracts at level 15 with zero downs. The automated player knows the solutions. The figures measure game time and route coverage, with no allowance for a human reading the clues or learning the puzzles.

## The Fifth Crossing

From `server`, use the optional crossing branch after the founding trio.

```sh
KITHLANDS_PILGRIMAGE=2048/crossing,7331/crossing go test ./cmd/mill_preview -run '^TestPilgrimage$|TestCrossing' -v -count=1
```

The journal offers this journey as soon as three heroes can travel together. The driver visits a new side path in each of Candlefen, Hartwood and Sootscar with a different leader and formation at each shrine. In Cloudbreak it rings a deliberately incorrect bell, retries, saves after two correct notes, and calls the Toll Collector. The driver knows the seeded order. A player can derive it from the three companion accounts in the journal. The end of the fight opens the last mooring and allows a one-time reward. Two pairs of arches remain open after reloading.

| Seed | Seconds since recruiting a trio | Extra encounters | Lowest HP | Final level | Return gold |
| --- | ---: | ---: | ---: | ---: | ---: |
| 2048 | 214.5 | 7 | 40% | 6 | 261 |
| 7331 | 217.2 | 8 | 37% | 6 | 271 |

Both groups started at level four with 94 gold. Neither suffered a down. Combat around the three-phase collector took 31–32 simulated seconds. Tests cover all six puzzle permutations, formation and leader gates, pre-expansion saves without the patrol, duplicate rewards and both directions of both shortcuts. The standard 2048 pilgrimage also returned from its third contracts with 293 encounters and 20 cold reloads.

## Mobile companion plans

Open **Party orders** with T or its touch button. Cycle a follower's Skills button to **Outrider** (tank), **Skirmish** (damage) or **Lifeline** (healing). Each is optional. The leader stays under player control. Hold here and Set position override evasion until cancelled. Changing leaders recalculates a march from the new leader's position. Skills already paid for finish even when their caster takes the lead.

Mobile followers try to walk out of incoming blasts, wait outside a dangerous formation slot and then rejoin. A wall, short warning or explicit hold can still cost health. Melee followers may intercept nearby active enemies without pulling neutral groups. Lifeline puts living allies below 40% health first when choosing an individual heal. At higher levels the class healing skill can cover the party.

Run from `server` to compare the mobile plans against the prepared Tempest setup above. Both routes use the same refit decisions, formation and action bar driver.

```sh
go test ./cmd/mill_preview -run 'TestFormation|TestTactics|TestResumeMarch|TestCompanion|TestTempest' -count=1
KITHLANDS_PILGRIMAGE=2048/tempest-mobile,2048/tempest,7331/tempest-mobile,7331/tempest go test ./cmd/mill_preview -run '^TestPilgrimage$' -count=1 -v -timeout=25m
```

| Tempest route | Elapsed seconds | Combat seconds | Encounters | Lowest HP | Downs | Final gold |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| 2048 mobile | 5,675.0 | 1,148.9 | 294 | 60% | 0 | 7,552 |
| 7331 mobile | 5,723.6 | 1,156.5 | 296 | 77% | 0 | 7,588 |

Both runs completed three rounds of contracts, the return voyages and 20 cold reloads apiece. The prepared control on 2048 reached 1% HP and completed 291 encounters in 5,685.5 seconds. The mobile setup provided a large safety margin here. The difference includes changes to skill use and encounter timing. These measurements do not isolate the effects of movement. The lightly equipped column control still lost its first Queen encounter and recovered at camp. Separate movement tests exercise 144 pairs of overlapping blast circles against a wall, a short warning, an explicit hold and a ranged duo without a tank.

## Signature techniques

At camp, open **Party → Talents**, spend four points, then choose **Techniques**. A hero earns one of two mutually exclusive techniques at 510 personal training XP. It improves automatically at 1,190 and 3,000. The panel previews the next rank. The action bar describes the equipped technique, and a cyan callout over the caster marks an actual effect.

A technique modifies the full-party signature. Solo and duo skills keep their existing progression. The choice follows the hero and class, even on the bench. Refunding the current build also clears its technique. Legacy builds retain all six original talent bits and start with neither upper bit set.

| Career | First choice | Second choice |
| --- | --- | --- |
| Mill Warden | Turn the mill recharges Daze on a guarded or multi-target Crescent. | Rallying cry supplies ally mana while guarded. |
| Ember Mage | Cinder rain splashes two nearby foes. | Rekindle rewards targeting wounded enemies with faster casts through reduced cooldown. |
| Springkeeper | Undertow shortens the cooldown after an emergency heal. | High tide rewards early healing with party haste. |
| Stonebreaker | Keystone extends a running ward. | Fault line roots nearby secondary enemies. |
| Pine Hunter | Pinning shot roots a distant foe. | Third flight adds a third hit, returning to the first target if needed. |
| Field Alchemist | Mirror ward punishes nearby attackers and casting foes. | Refraction restores mana to the lowest ally while protected. |
| Frostblade | Shatter rewards interrupting a cast. | Hoarfrost restores mana to the caster and healer while protected. |
| Fen Druid | Bramble cage roots engaged enemies. | Nectar scales party healing with the pack size. |
| Dusk Knight | Blood bond helps an injured ally or shares mana with a healthy group. | Night hunger steals extra health when the knight falls below 75%. |

Run both routes from `server`. Both spend the same four core points for each career, select opposite techniques, and move to Tempest after the second round of contracts. The driver uses proactive group healing when useful and reserves emergency healing for low health. It checks objective marks before leaving each Far Roads site because brief ambushes can cancel movement and end in the same decision interval.

```sh
go test ./cmd/mill_preview -run '^Test(Technique|Talent|Lesson|Training)' -count=1 -race
KITHLANDS_PILGRIMAGE=2048/techniques,2048/techniques-alt go test ./cmd/mill_preview -run '^TestPilgrimage$' -v -count=1 -timeout=25m
```

| Route | Elapsed seconds | Combat seconds | Encounters | Lowest HP | Downs | Cold reloads |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| 2048 techniques | 6,132.7 | 1,650.0 | 298 | 26% | 0 | 20 |
| 2048 techniques-alt | 6,223.6 | 1,596.1 | 310 | 27% | 0 | 20 |

Both parties finished level 15 with all nine heroes specialized. The three original companions earned rank 3 and the other six earned rank 2. The routes activated 16 of the 18 effects in play. The default group rotation gave Third flight and Nectar no successful activations. Both require suitable groups of enemies or injured allies. The focused combat suite verifies all 18 effects, including Ricochet returning to its first target and a separate negative test when a second enemy is out of combat. Route timing includes different patrol encounters, travel distances and party decisions. It cannot isolate the damage advantage of a technique.

## Guild works and merchant prices

```sh
cd server
KITHLANDS_PILGRIMAGE=2048/works,7331/works,2048/fieldwork go test ./cmd/mill_preview -run '^TestPilgrimage$' -count=1 -v
go test ./cmd/mill_preview -run '^TestGuild' -count=1
```

The works route branches after the Valley trades. It buys missing staples, makes two lengths of linen, prepares iron ink and compost, grows a fed squash crop and finds fern. At Bram's Provisions, Trade → Works opens the paper mill. The driver reloads before investing and during the shared cooldown. A first shift presses linen and fern into Dewheart and press paper. After 45 seconds it exports compost and squash for 22 gold and a seal. Each seed reached funding at 528.8 simulated seconds with 273 gold, then 251 gold after opening. Licensing at 576.5 seconds restored the 22 gold, granted freight access and raised the local Moonblossom bid from 7 to 15 gold. The first export repays the opening fee only. Building supplies, processing inputs and crops still cost time and materials.

TestGuildWorks uses fixture supplies to check all five businesses through four pairs of shifts each, including Maker and Broker bonuses, remote seal costs, stale orders, premium sales and reloads. TestGuildPrices checks shopping advice and rejects a repeatable export sourced entirely from retail stock. These fixture runs establish transaction behavior. The two no-grant routes above measure the first mill, leaving human pacing and full-network profitability for longer playtests.

## Full cooperative network after Black Flood

```sh
cd server
KITHLANDS_PILGRIMAGE=2048/network,7331/network go test ./cmd/mill_preview -run '^TestPilgrimage$' -count=1 -v
go test ./cmd/mill_preview -run '^TestGuild' -count=1 -race
```

The network route extends the ordinary assisted campaign through all three contract rounds and return voyages. It buys staples at Bram’s, prepares the beds and separately grows squash and two successive sunroot crops. It combines the paper mill schedule with foraging, mining, honey and fishing trips. The party trains eligible processing and export specialists at camp, then takes a caravan through the four outposts. Every business finishes four processing and export pairs. Each produces a commissioned artifact for the leader’s personal pack. The last four exports travel by freight from one merchant.

| Observation | Seed 2048 | Seed 7331 |
| --- | ---: | ---: |
| Simulated seconds through final reload | 7,595.5 | 7,662.1 |
| Network segment only | 1,383.6 | 1,388.1 |
| Explicit waits during that segment | 418.5 | 441.9 |
| Wallet before the network | 6,232 | 6,261 |
| Wallet after five commissions | 5,379 | 5,352 |
| Encounters across entire campaign | 326 | 323 |
| Save and reload checkpoints | 26 | 26 |

Both routes submitted 36 staple purchases and 33 crafting commands. Both spent 855 gold on supplies and 332 opening businesses. Export sales earned 1,435 gold, a cash margin of 248 before commissions. The five artifacts cost 1,390 gold and ten seals. After four freight charges, seals rose from one to twelve. Wallet totals also include combat rewards. The margin excludes both the market value of gathered inputs and the value of retained rare goods. It is a cash-flow measurement, not an optimal farming strategy.

An earlier seed 2048 replay from the same endgame checkpoint took 2,167.5 simulated seconds with 124 purchase and 75 crafting commands. It earned 924 gold on sales with the same 855 staple and 332 opening costs. It did one chore at a time and never commissioned gear, routed freight or trained new specialists. That comparison helped identify excessive repeated transactions and slow late shifts. The improvement combines different route decisions with game changes, including reviewable batches of up to five, shorter shifts on licensing and mastery, and better export rates. The replay and current runs use different waiting strategies, so their explicit wait counters are not directly comparable.

The route still spends about 30% of this focused segment waiting on crops, resources and shifts. The simulation makes no attempt to interleave optional quests or dungeons. Both characters finish with thousands of gold despite paying for all five pieces. Further testing should compare a slower player who buys and enchants more gear throughout the story and a player trading surplus gear regularly.

### Browser checks

A disposable copy of the level-15 campaign at Cloudbreak had 6,172 gold and 18 seals. The Orders review quoted 320 gold, two seals, one sealed hide and one blue oil. Confirming deposited Weirguard Reef sabatons of the Fox in Rowan’s pack. Gold fell to 5,852 and seals to 16. The comparison predicted three net power despite the item’s raw thirteen power. Equipping visibly changed the boots and moved total power from 27 to 30. A five-mint purchase cost 35 and selling those five returned 10. A separate review at the camp workbench showed that five linen batches would leave three flax and three mint from eight of each. Crafting produced five linen, left the indicated stock and raised Tailoring from level one to three.

## Active workshop investment

```sh
cd server
KITHLANDS_PILGRIMAGE=2048/toolsmith,7331/toolsmith go test ./cmd/mill_preview -run '^TestPilgrimage$' -count=1 -v -timeout=20m
go test ./cmd/mill_preview -run '^TestWorkshop|^TestGuild' -count=1 -race
```

Trade → Tools offers one permanent tool for each of the five cooperatives. Level two in either relevant profession unlocks its purchase at any merchant. The tool immediately increases the listed harvests, including eligible garden crops. During a shift each practice of one of those professions, including each material batch, advances the work by 15 seconds. The merchant also lets players finish early by matching two settings. Overshooting resets the settings while the deadline keeps running. Changing merchant invalidates old inputs. Installations, deadlines and partially tuned gauges survive reloads.

The toolsmith test repeats the full assisted campaign. It buys all five tools for 3,880 gold after Black Flood and the final contracts. The route can skip replanting a second root crop if the first harvest covers the smokehouse. It adjusts gauges only when a shift would otherwise block progress. The solver uses the displayed increments and targets. It sends each move through the same command path as a player.

| Observation | Seed 2048 | Seed 7331 |
| --- | ---: | ---: |
| Network seconds without tools | 1,383.6 | 1,388.1 |
| Network seconds with tools | 941.6 | 915.5 |
| Explicit waiting without tools | 418.5 | 441.9 |
| Explicit waiting with tools | 65.7 | 67.5 |
| Shifts adjusted manually | 29 | 31 |
| Gauge moves | 101 | 94 |
| Final wallet with tools | 1,422 | 1,467 |
| Total simulated campaign seconds | 7,153.5 | 7,189.5 |

Both invested runs completed all 40 shifts, the five artifact commissions, four freight orders and 27 save/reload checkpoints. The same 1,435 gold from exports, 855 supply cost and 332 opening fees left the underlying trade margin unchanged. Harvest improvements also reduced gathering trips, so the amount of combat gold changed slightly. Waiting fell to about 7% of this segment. The solver makes no mistakes and does no reading. Human puzzle time and interest over many shifts still need playtesting. Players can skip any adjustment and keep gathering, crafting or adventuring while work completes.

In Chrome, installing the cedar smoke rack at Cloudbreak reduced 6,172 gold to 5,182. Two Smoke inputs raised the displays to 4/4 and 2/5 with 22 seconds left. Vent filled the second gauge, made export immediately available, and the export paid the displayed 99 gold and two seals. The new shift started on its own 38-second deadline.

## One company from creation through the cooperatives

Run from server with a private test directory. The initial world seed is
fixed for comparison. The driver starts a new company, plays the stories
and buys materials with earned gold. It never reads a player's save.

```sh
KITHLANDS_PILGRIMAGE=2048/grand,7331/grand-alt go test ./cmd/mill_preview -run '^TestPilgrimage$' -count=1 -v -timeout 45m
```

This route takes the first or second pledge in every homeland. It follows
each choice into a three-chapter companion story and continues into the
Far Roads. It brings the same group through the first contract circuit,
Crownwater, the fifth crossing, the Ninth Lock and the river memorial.
It then sells spare equipment through the merchant's surplus review,
builds workshop tools, opens cooperatives and completes trade shifts.
The last leg repeats contracts at higher tiers and plays the three
return voyages.

| Seed 2048 checkpoint | Simulated minutes elapsed | Encounters | Gold |
| --- | ---: | ---: | ---: |
| Nine stories, Vale and both courts | 24.5 | 52 | 1,135 |
| Companion chapters | 58.3 | 156 | 2,619 |
| First nine contracts | 84.4 | 237 | 3,898 |
| Paper boats | 96.9 | 276 | 4,862 |
| All cooperatives | 111.1 | 293 | 1,908 |
| Higher tiers and voyages | 162.6 | 431 | 5,337 |

The first attempt lacked cash for the second cooperative. Selling surplus
gear raised 1,980 gold before the retry reached the workshops. The trade
circuit used 40 purchases, 29 crafts and 40 shifts, including 48.6 seconds
waiting on production. Exports paid 1,435 gold against opening and stock
costs of 332 and 909 gold. Commissions and tool investments are separate.
The result suggests keeping a reserve of saleable finds before attempting
all cooperatives in one visit.

These times include walking, repeat harvests, encounters and production.
They exclude human reading and decision time. The driver knows the
solutions, takes optional routes and does not use the paid coaches.
No claim about a typical player's completion time follows from this run.

Seed 7331 with the alternate pledge also completed all 40 shifts and
45 save cycles. First clears took 6,826.9 simulated seconds with 301
encounters. Including the additional tiers and voyages the route took
9,922.5 seconds (2 h 45 min 22.5 s) with 438 encounters, 3,080 actions,
25.68 km walked, minimum health 38% and no knockouts. Surplus gear
provided 1,819 gold. The company returned home with 5,236 gold.
