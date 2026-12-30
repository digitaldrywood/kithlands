# Kithlands versus WoW Classic

3D Expedition audit · branch `codex/old-mill-3d` · game revision `fea1ddb32` · December 28, 2026

**The biggest missing feature is a middle game.** Kithlands already asks a player to manage a three-person party, choose builds, gather, craft and counter bosses. It gives away most of that progression in a very small area. A fresh automated company reached level 10 in 42 minutes 43 seconds of simulated play. There is no production level 16. Before adding another class, prove that one region can hold a player’s interest across several evenings.

**Recommended product goal** — A first trip to 60 takes roughly 240 active hours, with room for a fast 180-hour route and a thorough 300-hour route. At eight hours a week the midpoint is 30 weeks. Make it possible to finish without any elite finale, rare drop, specific trade, time gate or leveling every companion. The most difficult fights and crafts should offer memorable ways to play, distinctive appearances and a story people remember.

This is an audit and proposed design. No balance, saves, level limits or live game content changed. The reference is original-era PvE through Naxxramas, excluding expansions, seasonal rules and modern scaling. “Present” means found in this revision. It does not certify quality. Exact measurements, historical evidence and proposed targets are separated below.

**December 30 follow-up.** Across four scripted journeys, [intervals ending at hero levels 15–20](proofs/expedition-pace-0oobmxsr/intervals.csv) spent 63–68% of the time travelling and 10–14% in combat. Quest turn-ins paid 97–98% of XP. The level grouping includes some later regions. [Moving patrols without hand-ins](proofs/expedition-pace-0oobmxsr/patrol.csv) paid 25–34 XP per minute over three laps. The immediate problem is how much of each journey asks the player to make a decision. Count the moments that change the outcome before extending a route or increasing enemy health.

## 1. The scale gap

| Measure | Kithlands today | Classic reference | What matters |
|---|---|---|---|
| Level runway | 15 levels, 5,020 cumulative XP | 60 levels | 45 levels have no production thresholds. Level numbers alone cannot measure percent complete. |
| Talents | 3 trees × 18 nodes per class, 51 points by 5,020 training | 51 points from levels 10–60 | Keep build choices coming through the last zone. [Blizzard primer](https://news.blizzard.com/en-gb/article/23090134/wow-classic-primer-for-new-players) |
| Starting identities | 9 homelands, 12 classes, 38 allowed pairings, 4–5 per origin | 6 starting regions and overlapping routes across two continents | Kithlands has breadth at creation. Invest in what happens after leaving home. [Classic route table](https://legacyofwarcraft.com/guide-classic-leveling.html) |
| Geography | 15 almanac places, 17 physically separate navigation components | 37 distinct leveling zone names counted in the same Classic route table across both factions | Places, navigation islands and full zones are different units. A dungeon room can be its own component. |
| Quest depth | 33 shared one-time assignments. Up to 87 with origin-specific side content and memories across the full roster, plus nine separate origin stories | One database indexes 36 quests in Elwynn Forest, 76 in Duskwood and 4,128 records overall | Even a single Classic region can have about as many assignments as our shared journal. Database records include faction, class, branch and repeatable entries. No player completes the catalog. [Elwynn](https://legacyofwarcraft.com/db/classic/quests/elwynn-forest.html) · [Classic index](https://legacyofwarcraft.com/db/classic/quests/index.html) |
| Group content | Two main branching dungeon layouts, a reprise, regional hunts, contracts and linked finales | Icy Veins lists 23 dungeon entries counting wings separately and seven raid destinations | Offer different destinations at each band, with gear that helps elsewhere. [Dungeon and raid guide](https://www.icy-veins.com/wow-classic/raids-and-dungeons-guide) |

### How large is the world?

I loaded three fresh layouts in the Go server and summed non-overlapping navigation cells after obstacles. Each came to **114,398 m², or 0.1144 km²**. This includes interiors, gated spaces and all homelands. It excludes scenery, inaccessible hills and water. The server measures legal character centers in metres. A player starting on one shore cannot walk to everything. The same total across seeds does not imply identical routes.

| Connected ground, seed 2048 | Area | Example route between distant sites | Uninterrupted on foot at 4.6 m/s |
|---|---:|---:|---:|
| Nine homelands combined | 41,341 m² | 150–197 m within one homeland | 33–43 seconds |
| Alden’s homeland alone, included above | 4,234 m² | 168 m | 37 seconds |
| Kingfisher Vale | 9,794 m² | 175 m | 38 seconds |
| Connected wilderness and Sunwash | 36,368 m² | 624 m | 2 minutes 16 seconds |
| Frontier | 21,129 m² | 919 m | 3 minutes 20 seconds |
| Other five components together | 5,768 m² | Includes small separated rooms | Travel links required |

Component areas are rounded individually. For each component the probe chooses the site pair farthest apart in a straight line, then measures the routed path. This is a sample of traversal, not a maximum possible path. The world contains 552 registered sites, including technical interaction locations. Neither sites nor rectangles are towns.

For context, 720 Zone’s community measurements reported about **86.5 km²** of [Eastern Kingdoms](https://www.wowhead.com/classic/news/how-big-is-the-continent-of-the-eastern-kingdoms-381886) and **131 km²** of [Kalimdor](https://www.wowhead.com/forever-ptr/news/he-ran-across-the-continent-of-kalimdor-just-to-see-how-big-it-really-is-382089). The Kalimdor crossing took over 96 minutes. Those estimates trace map outlines including inaccessible surfaces, while our figure measures navigable floor. Dividing the two would give a misleading size multiplier. The useful difference is that our starter places can be crossed in seconds and our longer sampled routes in minutes.

**Design decision** — Expand what players discover between landmarks. Pilot a region with a 5–8 minute purposeful unmounted crossing, two settlements, a dangerous shortcut, a cave loop, an optional elite lair and a return route earned through play. Aim for a meaningful observation or decision every 30–60 seconds in unfamiliar territory. Track empty stretches and repeated backtracking before enlarging the next region. Preserve the speed and responsiveness of movement.

## 2. Quest and story depth

The [journal test](../server/cmd/mill_preview/field_progression_test.go) checks 88 reward IDs at every current level. That number answers a different question from “How many adventures can I play?”

| Counted once per assignment | Available content | Limits |
|---|---:|---|
| [Base book](../shared/field_quests.json), [party lesson](../shared/field_combat.json) | 18 + 1 | Six campaign and twelve side records, plus The second lantern |
| [Far Roads](../shared/field_wilderness.json), [crossing](../shared/field_crossing.json), [Sunwash](../shared/field_sunwash.json) | 8 + 1 + 1 | Four regional stories with a hunt each, then two tales |
| [Ninth Lock](../shared/field_ninth_lock.json) | 4 | One root and three homecoming assignments |
| Detours and fellowships | 18 | Two per origin, alternatives count once |
| [Memories](../server/cmd/mill_preview/memories.go) | 27 of 36 | Choose one of two openings plus two follow-ups per identity. Requires the relevant companion. |
| Keepsake returns | 9 | Gold-only hand-ins, outside the XP test |
| **One-time ceiling** | **87** | 33 shared + 18 + 27 + 9. Three identities contribute up to 51 including the shared book, before access gates. This is an inventory ceiling, not a completed route. |

The test’s 88 are 33 shared + 18 detours/fellowships + all 36 memory alternatives + one repeatable Bell entry. Separately, each homeland has one ten-step solo story. Nine stories are not ninety quests. Contracts, hunts, guild work, rescues and repeated voyage stages are separate activities.

**Where the road ends.** The 33 shared assignments break down by listed level as 3, 6, 3, 5, 3, 3, 3 and 7 at levels 1–8. There are zero at 9–15 in this category. Their listed rewards sum to 1,640 XP. Adding 575 memory XP, 165 detour XP and 72 fellowship XP brings the one-time subtotal to 2,452 before reductions. Other XP comes from stories, combat and other activities. The subtotal is not a guarantee of progress for any individual hero.

**Where repetition shows.** The nine [openings](../shared/field_origins.json) put combat at steps two and four. The [additional chapters](../shared/field_chronicles.json) share the same sequence of NPC, prop, enemy, altar and treasure. Candlefen, Hartwood, Sootscar and Cloudbreak have distinct settings but repeat pickup → inspection → interaction → supplies → guardian → return. Each pairs five ordinary patrols and a guardian with a hunt for 4, 5, 6 or 7 kills. The last two quotas force revisiting spawns. This is a good place for deliberate farming when requested, a poor substitute for a plot twist.

**Proposed regional standard.** Give each homeland 8–12 independently accepted quests across three linked stories, a profession introduction, a class problem and a dangerous optional landmark. Give a full leveling zone 24–36 assignments, 3–5 interwoven chains, two rival local interests, two flexible hunt loops, one puzzle or investigation, an optional named hunt and a consequence visible on the return trip. Count a quest only when a player can accept, progress and finish it. A new voice line, kill quota or higher tier does not earn another count.

**Example for Alden.** The mill produces flour but no bread reaches the island. Follow the leaking sacks, choose whether to expose the ferryman or repair his boat, then decide which settlement gets the first shipment. A cook can feed volunteers. A fighter can clear a flooded shortcut. Either choice opens the next road. On return the chosen settlement has a working oven, a different price for food and a witness who can identify the optional smuggler boss. Failed escorts restart at the last safe pier. Test both branches without a crafting profession, with full bags, after a death and after reloading midway.

## 3. What the combat tests say

I ran the unmodified [campaign driver](../server/cmd/mill_preview/field_campaign_test.go) against a temporary save on seed 2048. It uses server commands, auto-loot and fast decisions. It starts from the field fixture, skips reading and does not reproduce a human’s camera, menus or learning time. These are elapsed simulated minutes. A checkpoint can be later than the level-up itself.

| Checkpoint | Time | Company level | Encounters | Downs |
|---|---:|---:|---:|---:|
| Founding party | 5:22 | 3 | 9 | 0 |
| Valley trades | 12:12 | 5 | 28 | 0 |
| Belfry | 16:18 | 7 | 46 | 0 |
| Amber Court | 17:57 | 8 | 50 | 0 |
| All nine origins | 35:46 | 9 | 102 | 0 |
| Five contracts | 42:43 | 10 | 125 | 0 |

At the last checkpoint the party had spent 529.1 seconds fighting, about 21% of simulated time. The lowest reported health was 28%. Of 29 gear acquisitions, nine were heirlooms, eight quest rewards, five contracts, four pickups, two chests and one craft. **Reducing corpse drops alone misses 25 of those 29 items.** Measure actual upgrades, how long they stay equipped and whether they change a decision. A scripted route collecting heirlooms is not a population drop-rate study.

- **Solo pressure already exists.** The [attrition test](../server/cmd/mill_preview/homeland_pressure_test.go) left Alden on 31 then 15 HP and defeated him on the third successive pull. The active three-enemy attempt survived with 7 HP. Turning every damage number up would penalize the solo player.
- **Groups can erase the encounter.** In the same suite, step-three Alden took 3.8 seconds active solo versus 1.0 second with a trio. A passive solo double pull killed him. A trio returning to low-level content should feel strong. An at-level trio needs dedicated camps with linked defenders, ranged crossfire, healers and interruptible reinforcements. Keep the early solo road gentle through level 2.
- **Boss mechanics make a difference.** Against the Belfry boss at level 8, the passive case left the boss alive. The active case won in 70.5 seconds with one party member down. That is a better model for optional fights than blanket HP inflation.
- **Original measurement gap.** The audit run stopped at 49:08 on a profession assertion. The older [grand route](proofs/expedition-route-vcca96PT/manual.txt) logged a level-15 checkpoint at 3:42:02. This is historical scripted evidence only. We have no measured first-time human median for 1–15 or 1–60.

**December 29 follow-up.** The [two private level 20 roads](proofs/expedition-crossing-PhkVCUrd/crossing.csv) rely heavily on hand-ins. Main jobs account for 67,120 of 73,962 company XP across eight rehearsals. In six isolated controls at [Cod’s End](proofs/expedition-split-keel-bJ8VcYGS/split-keel.webp), the trio’s low point changed from 19% when stationary to 80% spread out and 100% with an interrupt. Solo went from 43% stationary to 74% reacting. Compare those choices in context on the full route. The [Oil Thief](proofs/expedition-oil-torch-nHpxHokX/oil-torch.webp) illustrates why this matters. Automatic companions used the longer fight to heal, so the idle group finished healthier. Neither test establishes a first-play duration.

### What a challenging pull should test

| Situation | Proposed acceptance test, self-found gear in the intended band |
|---|---|
| First two levels | Teach targeting, one interrupt and recovery safely. No mandatory deaths or spending the last coin on food. |
| Solo, level 3 onward | One even opponent is reliable with basic play. Two are dangerous but tools can turn it. Three usually defeat an unprepared player. Test every class with and without a cooldown. |
| Sustained hunting | A typical solo build chooses recovery after roughly 2–4 meaningful fights. Healers trade health pressure for mana pressure. Measure retreat, food, bandage and downtime separately. |
| Three heroes | A pack lasts long enough for a real choice. Compare basic attacks, intentional Normal profiles, tuned Boss profiles and manual swaps using identical gear. Reward good automation. Require a human decision for the hardest mechanics. |
| Failure | Identify the killing blow and missed counter. Recover without a second unavoidable pull. Test corpse runs, weakness, disconnect, loot ownership and repeated wipes with empty bags. |

## 4. Designing a level-60 journey

Classic time-to-cap estimates vary by route and player. [Warcraft Tavern](https://www.warcrafttavern.com/wow-classic/guides/how-long-to-60/) models both ten and twenty days of played time. The following **240-hour budget is a design choice**, not a claim about a Classic average. Count travel, recovery, reading and crafting during play. Exclude AFK time, offline rest, menus left open and optional post-cap projects.

| From → to | Active hours | Cumulative | First-play focus |
|---|---:|---:|---|
| 1 → 10 | 10 | 10 | Home, class identity, first ally, gathering, rescue, first dangerous camp |
| 10 → 20 | 24 | 34 | Two competing regional routes, build choices, first full dungeon and workshop chain |
| 20 → 30 | 34 | 68 | Cross-region mystery, patrol tactics, specializations and material markets |
| 30 → 40 | 44 | 112 | Rival settlements, elite bounties, expedition provisions and a mount goal |
| 40 → 50 | 56 | 168 | Hostile borderlands, multi-wing expeditions and masterwork components |
| 50 → 60 | 72 | 240 | Converging stories, veteran camps, faction conclusions and optional relic paths |

For an eight-hour player this is about seven months. At five hours per week it is 48 weeks, at twelve it is 20. Faster mastery should be allowed. Never force logins, prevent rested play or inflate enemy health to enforce a calendar.

**The budget must balance.** A candidate 240-hour route could spend 90 hours on 360 accepted quests averaging 15 minutes including local fights and travel, 60 on chosen farming and contracts, 36 on expeditions, 30 on trades and 24 on exploration, errands and training. Classify each minute once. Offer substitutes for players who dislike dungeons or crafting. If a playtest finishes 360 quests in 30 hours the plan is short by 60 hours. Do not silently charge that deficit to mandatory kills.

**Content planning assumption.** Nine expanded homelands and about 18 substantial shared regions with multiple routes would yield 504–756 assignments at the proposed densities. That is a catalog target, not a promise of unique hours. Check that a single legitimate roster can encounter 360 worthwhile assignments without running every other starter map. Plan at least two viable routes in every ten-level band. Only count a band as ready when a fresh save can leave it with viable equipment, supplies and a clear next destination.

### Progression problems to solve before raising the cap

1. **Version the curve.** The [current thresholds](../shared/field_combat.json) are cumulative. [Company progression](../server/cmd/mill_preview/field_progression.go) synchronizes the first ten levels after recruitment. Personal training gates 11–15. Initiates use their own training. Company and personal totals can exceed the last threshold. Preserve current level, progress fraction, earned choices, inventory and quest flags. Record overflow as legacy progress instead of silently promoting a capped save through unwritten zones.
2. **Keep switching characters enjoyable.** Let each recruit earn a real opening and class lesson. Offer reserve training on already-cleared content up to a fraction of the leader’s progress, with a field trial to rejoin. Never require nine full 240-hour grinds. Keep a separate fresh-start mode for players who want each career from zero.
3. **Redistribute rewards.** Keep early active skills. For new campaigns, try one point per level from 10 to 60 and distinct trainer or class quests between. Preserve escalating reset costs and preview changes. Give existing characters an explicit migration preview and free rebuild. Test rank caps, mutually exclusive paths and percentage scaling with actual level 20, 40 and 60 gear.
4. **Fix the XP economy.** Base patrol levels in the measured map stop at 10. Their histogram at levels 1–10 is 12, 21, 15, 16, 22, 14, 14, 39, 4, 24. The 181 placements include gated content and exclude dynamically substituted encounter levels. A level-15 kill goes gray at 22. Quest rewards retain a 10% floor, so a repeatable level-10 contract worth 60 XP can still pay 6 XP at 60 under the formula. Separate first-clear rewards from repeatable payouts. Retire trivial XP while keeping useful materials, reputation and cosmetic reasons to return.
5. **Derive XP from measured activity.** For each level, measure XP per active hour on a mixed route, then multiply by intended active hours for that level. Replay with different classes, rested bonuses, shared gear, solos, trios and optimized farms. Investigate sustained outliers above 1.5× the mixed route. Preserve fixed monster and quest levels, with clear warnings for dangerous ground.

## 5. Feature parity and practical priorities

P0 protects ordinary play and measurement. P1 proves the expanded game loop. P2 adds breadth when that loop works. “Defer” is an intentional product choice.

| System | Current 3D game | Next build and acceptance check |
|---|---|---|
| P0 · Controls, camera and playability | Keyboard and mouse travel, zoom, jump, facing, targeting and contextual interactions exist. Choppiness and lost input have been reported. | Reproduce after focus loss, mouse capture, dragging, menus, held keys and tab switching. Trace click → server → visible movement in a busy town and boss fight. Keep a recovery key and test remapping. |
| P0 · Client performance | Godot and Go, native Mac and browser. [Earlier Metal runs](EXPEDITION_PROGRESS.md) reported median regional p95 frame time 24.05 ms and movement update gaps 69 ms despite a 60 FPS median. | Run the same 30-minute route on Mac and browser, then tablet. Record p50/p95/p99 frame and input gaps, audio interruptions, memory, stalls and cold start. Aim for 60 FPS desktop, sustainable 30 on lower settings, zero frozen controls. Report by device. |
| P0 · Saves and regression | Multiple adventures, rest, resume, roster, irreversible deletion confirmation and vaults. New consumables broke assumptions in long-route tests. | Test old and fresh saves, interrupted writes, death during reload, pending mail, full bags, alt deletion and rollback. Verify exactly what is shared within a company versus between separate saves. |
| P0 · Quest clarity | Journal, tracking, turn-ins, markers, dialogue and escorts exist. A large number of objectives are reused. | Observe an unfamiliar player accept, track, gather, escort, abandon, resume and turn in without coaching. Test overlapping NPCs, optional tracking off, skipped dialogue and no forced travel. |
| P1 · Party tactics | Direct handoff and saved Normal/Boss profiles are distinctive. Lineup enforces one hero per role. | Keep trio encounters. Add visible decision reasons, manual override, focus/interrupt assignments, rescue priority and safe formation recovery. Test two targets casting together and a fallen tank. Decide explicitly whether duplicate roles belong in optional content. |
| P1 · Threat, control and resources | Melee, ranged, taunts, telegraphs, mana, guard, healing and interrupts exist. | Test sight lines, bad pulls, patrol adds, leashes, kiting and aggro transfers. Add readable enemy cast schools and counterplay where every class has a response or escape. |
| P1 · Buffs and ailments | Timed portrait effects, opt-in rebuff and dispel, wounds, poison, disease and curses exist. | Verify all healer pairings, simultaneous conditions, no healer, cooldown clashes, deaths, range and reserve. Add crafted counters for groups lacking the right dispel. |
| P1 · Gear and loot | 15 slots, four armor types, 86 base equipment records, eight sets, six rarities and level checks. Stat tiers stop at 15. | Build distinct sources and stat budgets to 60. Test armor restrictions, both rings, switching classes, full bags, click-to-loot, receipt timing, salvaging and duplicates. Compare equip duration across chest, heirloom, quest, boss and craft. |
| P1 · Economy and mounts | Nine mounts, merchants, gear mail, shared storage, specialist bags, sorting and gold sinks. | Measure net gold after food, recipes and repairs or training costs where applicable. Make the mount a meaningful savings choice. Test no-gold recovery, price loops, different professions, and stash-assisted alts. |
| P1 · Professions | Two primary choices, associated harvesting, Fishing, Farming, First Aid and Cooking. Secondary training includes four ranks to 300. | Measure hours to useful crafts, assignment of each ingredient, blocked combinations and the share of useful outputs before they are obsolete. Give all trade paths a distinct advantage. |
| P1 · World and narrative | Routes, coaches, map discovery, gathering filters, settlements, environmental details, music and quest voices. | Give each place a continuing conflict, a named rival, one permanent change and a later reason to visit. Test fog and profession filters after hero swaps, map versus terrain, narration skip and missing audio fallback. |
| P1 · Dungeons and bosses | Seeded paths, guardians, pressure events and multi-stage finales. | Add a dungeon ladder with exclusive mechanics and optional entrances. Test fresh clears, imperfect play, wipe recovery, resets, interrupted loot and save resumption at each boss. |
| P2 · Factions and social life | Guild orders, community projects and regional characters can support local identity. No equivalent realm-wide player economy or broad faction ladder established here. | Let competing towns react to choices. Unlock recipes, passage, companions and cosmetic rewards. Test whether hostile choices still leave a leveling route and essential vendors. |
| P2 · Presentation and accessibility | Character equipment previews, armor silhouettes, mounts, animation, weather and audio have prior proof. Current visual quality was not re-rated in this server audit. | Review every race and armor weight moving, turning, mounted and casting. Test large text, color-independent warnings, icon clutter, subtitles, sound mixing, key-only access and tablet reach. |
| P2 · Long-term collection | Almanac, relics, wildlife discoveries, recipes, sets and mounts provide hooks. | Add a source-aware collection journal, rare variants and achievements tied to exploration or skill. Keep emotes behind core usability. |
| Defer · MMO services | A locally controlled party cannot reproduce a populated realm, an auction house, competitive seasons or 40 independent players. | Keep player guilds, PvP, raids requiring strangers and a live market out of the critical path. Model trade demand, rival expeditions and large battles through authored NPCs unless multiplayer becomes a separate product decision. |

## 6. Making hard content worth choosing

**Existing ladder.** The [Vault](../shared/field_vault.json) has four branch sets and [Amber Court](../shared/field_amber.json) has three wings. Both lead to level-7 finales. A seeded layout is variety between saves and cannot be counted as a new dungeon every run. The Bell Diver’s Ledger has two routes. The Ninth Lock follows the Queen at level 8. There are five base hunt targets, nine homeland targets and six relics. Nine [homeland contracts](../shared/field_contracts.json) run five stages each at tiers 6, 8 and 10. The last tier repeats.

The [Crownwater Rescue](../server/cmd/mill_preview/confluence.go) has 18 stages, with a full-party and boss history gate for new campaigns. [The River Runs Backwards](../shared/field_reckoning.json) uses a 16-stage route, seven foe definitions and three tiers, Second Tide at 10, High Water at 12 and Black Flood at 15. These are escalating challenges on a shared route. Keep them as legacy achievements. Do not force a 60-bound player through one specific trio or prestige challenge.

**Proposed ladder.** Across a full 1–60 journey, budget for 10–12 distinct dungeon destinations, six roaming regional threats and three capstone expeditions. Count a new destination only when it changes navigation, tactics and rewards. Let each ten-level range offer a short 20–30 minute delve and a longer 45–75 minute group outing. Keep the last boss optional where a story route enters a dungeon. Give longer expeditions resumable checkpoints and an alternate source of essential story materials. Keep enemy levels fixed and publish recommended levels at the entrance.

### Example optional boss · The Bell Beneath the Ice

A ferryman rings a submerged bell every time he loses a passenger. In the approach, the party learns that a dry bell stuns an attacker and a flooded bell summons drowned oarsmen. The boss room uses those same rules.

1. The tank faces a cleaving ferryman away from the others. The healer can cleanse the chill or the affected hero can cross a heated grate. A distinct sound and outline identify the next frozen lane.
2. The water rises. The player chooses which of two winches to protect. One saves an NPC boat and opens a safe path. The other exposes a weak point and risks an extra wave. A companion can be stationed at the second winch.
3. The bell starts a final toll. Interrupt, ring a dry bell or move the party behind a surviving pier. The reward is an inscribed clapper that changes a defensive ability, a pattern fragment and a visible trophy back at the ferry.

Veteran mode changes the order of flooding and the safe paths. Mastery mode offers a cosmetic for saving every boat. Keep emergency counters usable without a particular healer. Test a missed interrupt, a dead tank, a manual character handoff, accidental adds, missing audio, color-blind mode and a wipe just after the reward event. A first defeat should teach the next attempt. A hard fight that only lasts longer fails the brief.

## 7. Crafting that tells a story

The server assembled **244 recipes** per tested world. The [economy catalog](../shared/field_economy.json), [professional recipes](../shared/field_professions.json), [exchange](../shared/field_exchange.json), [projects](../shared/field_projects.json), [patterns](../shared/field_patterns.json), nursery and hunt additions contribute 124 + 49 + 24 + 12 + 18 + 6 + 11. There are 79 exchange orders. The catalog includes outputs a single hero cannot learn together. The trade rank on a recipe and the secondary skill number are different scales.

The problem is distribution and purpose. In the static breakdown 180 entries require trade rank 3 or lower. Seventeen specify quality 5, including twelve rank-8 commissions. Quality can also change through expertise and finishing. A high-quality output is not automatically a story. The player should be able to explain who taught them, where the difficult material came from and why the item is worth keeping. [Blizzard’s Molten Core retrospective](https://worldofwarcraft.blizzard.com/en-gb/news/13936505/re-visiting-heroisms-past-molten-core) illustrates the appeal of connecting rare equipment with an expedition.

**Proposed epic chain · The Kiln That Remembers**

| Milestone | What the hero does | What the hero keeps |
|---|---|---|
| 12 | Repair a guild kiln with river clay, salvaged metal and a local artisan’s help. | A practical leveling tool with a named maker. |
| 22 | Track a volcanic grazer, recover shed plates without killing the herd, or trade for salvage from a dangerous pass. | A heat-resistant lining or a recipe for it. |
| 34 | Ask a tide smith or a treant keeper to teach a quench. The decision changes the item’s trait and the mentor’s later dialogue. | A choice between a protection effect and resource recovery. |
| 46 | Rebuild a public furnace using one personally made component and two commissioned parts. | A working town station and a reusable pattern. |
| 55 | Win a heartstone from an optional guardian, or assemble it from guaranteed fragments through skilled contracts. | A bound core and a visible progress counter. |
| 60 | Temper the piece under pressure, demonstrate the chosen effect and name the finished relic. | A class-fitted sidegrade, appearance and maker’s mark. No mandatory best-in-slot monopoly. |

Let the two-profession limit create trade decisions. NPC commissions must cover other crafts without requiring an alt. Provide noncombat disciplines with equivalent capstones, such as a feast that feeds a besieged town or a field hospital that changes a rescue. Recipes can be discovered or taught. Display the next lead, approximate source and fallback for each rare part. Keep intermediate rewards useful long before 60.

**Tests.** Complete each path on a fresh self-found character and a wealthy alt. Try incompatible trades, respecialization, full bags, lost materials, repeated turn-in, reload during crafting and changing heroes at the forge. Guarantee a finish after a published number of qualifying attempts for progression-critical parts. Compare time to first useful craft, median and worst-case attempts, upgrades worn through the next region, and whether crafted builds crowd out every boss drop.

## 8. Build order and decision gates

| Order | Deliverable | Proof before moving on |
|---|---|---|
| 1 | Restore clean campaign evidence. | All three broken checks below pass with the real starting inventory and an earned First Aid action. Run two seeds through the finale. Report unfinished checkpoints explicitly. |
| 2 | Record first-session play. | Have unfamiliar players start solo and in a formed party. Measure time to first choice, first quest turn-in, first upgrade, first unprompted recovery, first wipe and first confusing interaction. Capture frame and input timing in the same run. |
| 3 | Build one deep route from an existing homeland through levels 10–20. | Include an alternate path, a meaningful profession story, a return to a changed town and the optional boss. Test the bypass with no profession. Verify at least two viable advancement loops before expanding the map. |
| 4 | Version progression, gear and talent migration. | Load real-format fixtures at levels 1, 9, 10, 14 and capped 15 with overflow, rested and benched heroes. Verify earned skills, ownership, XP fractions and refunds through reload. Keep the old save recoverable. |
| 5 | Open the next band only with its content. | Start at the previous band’s exit with ordinary gear. Reach the next hub without a forced farming wall. Validate solo, trio, low-income, self-found, optimized and returning-player routes. |
| 6 | Prove the 60 endgame. | Offer at least one combat, one crafting and one exploration goal with independent rewards. A new level 60 can explain the next goal and make progress on it in an ordinary session. |

**Measurements to keep.** For every band record active time by activity, distance, quest abandonment, repeated kills per named camp, XP by source, time without a meaningful decision, median and 90th-percentile upgrade drought, death cause, recovery time, gold balance, automated versus manual casts and frame stalls. Keep telemetry local and opt-in for human playtests. Compare unfamiliar players with experienced players. Do not infer enjoyment from completion time alone. Ask what they remember, what surprised them and where they would go next.

## 9. Validation and limitations

**115 of 118 existing top-level Go tests passed** across the selected runs. The separate census probe is excluded. All 38 founder/class combinations in TestFounderOrigins passed. Passing combat and inventory checks do not establish that a whole adventure can be finished on this revision. Three checks failed.

| Failed check | Observed evidence | Required repair |
|---|---|---|
| [TestPilgrimage, seed 2048/grand](../server/cmd/mill_preview/pilgrimage_test.go#L78) | Rejected Alden’s starting state. Diagnostic inspection showed one level-1 hero, zero XP and gold, three rations and two waters. The check requires empty inventory. | Assert the intended starting bundle, no extra items, and no duplicate grants on reload. Rerun the complete route. |
| [TestAllClassLessons](../server/cmd/mill_preview/field_founder_test.go#L237) | Stops at the same empty-inventory precondition on Alden before validating all lessons. | Share the starter contract with the journey test while keeping every class-specific lesson check. |
| [TestFieldCampaign](../server/cmd/mill_preview/field_campaign_test.go#L2222) | The route checks that every listed profession gained XP. First Aid was unused. The focused bandage and supply checks passed. | Gather materials, train, make and use a bandage. Explicitly distinguish elected professions from common skills and verify the rest of the run. |

These are **test failures, not three demonstrated player blockers**. This audit did not alter the tests to get a green result. The campaign and class failures were reproduced on stock code. The census ran through a temporary Go overlay that only added a measuring test. A separate temporary diagnostic logged the starting inventory after the failed assertion. No personal save was loaded.

- [Test results and selected observations](proofs/expedition-classic-audit-fea1ddb32/results.txt) · [Navigation output](proofs/expedition-classic-audit-fea1ddb32/world.txt) · [Census source](proofs/expedition-classic-audit-fea1ddb32/census_test.go.txt)
- [Server navigation geometry](../server/cmd/mill_preview/field_nav.go) · [Movement](../server/cmd/mill_preview/field_move.go) · [Talents](../shared/field_talents.json) · [Equipment scaling](../server/cmd/mill_preview/item_attributes.go) · [Storage](EXPEDITION_STORAGE.md) · [Party controls](EXPEDITION_PARTY_PLAY.md)
- Tests used isolated headless Go sessions. No live Mac/browser/tablet frame benchmarking, new human playthrough, player population study, exhaustive content completion or full repository test run was performed. The [original Phaser game](decisions/ADR-006-authored-expedition.md) and its balance simulator are outside these numbers.

**Reproduce the census** from the repository root using Go and Python 3. The overlay adds a test without writing into the game package.

```sh
proof="$PWD/docs/proofs/expedition-classic-audit-fea1ddb32"
tmp=$(mktemp -d)
cp "$proof/census_test.go.txt" "$tmp/census_test.go"
cd server
python3 - "$tmp" <<'PY'
import json
import pathlib
import sys
temp = pathlib.Path(sys.argv[1])
target = pathlib.Path.cwd() / "cmd/mill_preview/audit_census_test.go"
(temp / "map.json").write_text(json.dumps({"Replace": {str(target): str(temp / "census_test.go")}}))
PY
GOMAXPROCS=1 go test -overlay="$tmp/map.json" ./cmd/mill_preview -run '^TestExpeditionCensus$' -v -count=1
```
