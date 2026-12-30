# The road to 60

**Current decision.** Keep the public cap at 15. Judge the next trial by whether both roads make players choose whom to protect, what supplies to bring and when to take control. Record how those choices affect the next encounter. A rescue that plays out the same way without the player needs another pass.

**Next playable milestone — both roads from the Mint.** [Start the trial](http://127.0.0.1:19731/) and use F8 slot 2 for the party at the crossroads. Leave unrelated errands out of this release. Report one result for each road, with the build, the starting party, where players got lost, the outcome of ignoring or answering the main threat, and the upgrades still worn at the end. A new encounter counts toward this milestone only after the full journey works with it. Compare solo, default party, edited orders and manual handoffs. Keep scripted and first-time player minutes separate.

**Release priority.** Hold new routes beyond the trial while we finish the two roads to 20. Ship them together with an understandable first departure, a fight that rewards taking control, a choice with a visible consequence, a useful upgrade and a reliable return home on both platforms. Prove the whole trip again after changes to XP or encounter difficulty. Report playable changes first, then evidence, outstanding blockers and the next decision. Record first-time player minutes separately from scripted journeys.

**December 30 release decision at 5a4f7e0c4.** Both routes are playable in the [level 20 trial](http://127.0.0.1:19731/). The regular cap stays at 15. The [four guild journeys](proofs/expedition-slate-bYX8ZI71/journeys.csv) from the Mint took 20–30 simulated minutes apiece. All four crews finished with the upgraded ring and 928–1,225 gold after commissioning it. Those balances leave little reason to choose between services. Check the lowest-income routes before changing pay. First-time human pacing remains unknown.

| Road | Decision tested | Observed problem and change | Still open |
|---|---|---|---|
| Lightship | The solo founder used two bandages. The preset trio needed none. In a separate guard test, taking control beat both lantern guards in 16.5 seconds. An idle leader made no kills in 60.9 seconds. | The docks pointed across water and Aster gave no return marker. [The central passage and boat guide](proofs/expedition-home-EiYJ1ZQp/aster.webp) passed directional and saved return tests. | Verify first-time discovery of the route, timing of recovery and the first camera turn on native Mac. |
| Orchard | The solo founder used nine meals and three waters. The preset crew took one rest and fought eight optional encounters. [The roof choice](proofs/expedition-slate-bYX8ZI71/roofs.webp) persists through the return. | An agent spent over six minutes looking for the way around the Beam. Four directional approaches passed after the change. [Pell now guides the crew home](proofs/expedition-home-EiYJ1ZQp/pell.webp). | Check the first lamp marker after riding the cage and the new turn guidance without route knowledge. |

**December 30 party controls.** The same earned trio returned on [eight routes with delayed combat inputs](proofs/expedition-well-Z3rBzW6N/party-orders.csv) on fccae76fb. Lightship required fights dealt 725 damage on presets, 301 with the Auto switch alone, 267 with edited Auto profiles and 303 with those edits plus two handoffs. Orchard gave 865, 321, 233 and 264. The number of fights varied in Orchard. Only compare handoffs to the edited Auto run when considering player control. The healer used 75% and 90% thresholds, dispels and rebuffs. The damage dealer kept 20 mana and used available cooldowns in normal encounters. All eight trips finished with zero downs in a combined 3.20 simulated hours. Confirm whether players discover these settings and whether bosses still need manual intervention.

**December 30 full routes.** Four [fresh journeys](proofs/expedition-bloom-JuBOLfgI/journeys.csv) on 522ee3699 reached level 20, returned and reloaded. Solo and trio respectively took 83.3 and 80.7 simulated minutes on Lightship and 89.9 and 90.2 on Orchard. Across 422 encounters nobody went down. All four retained over 1,100 gold and bought no equipment. The Lightship trio used no food or water. These are scripted runs with route knowledge. First-time player duration remains unknown.

**December 30 road choices.** [Eight scripted returns](proofs/expedition-relay-YBmCg3XC/returns.csv) from an earned level 15 Mint save cover both roads and solo or preset parties. Splitting the tow attackers and keeping a flask for the scavengers helped solo heroes survive. On a separate crossing, Rook wore the Kingfisher tread for 928 simulated seconds through the return and reload. The party still completed both roads without drinking or eating. Verify the value of crafted protection on each road and compare supply use with players who need time to read and act. The regular cap stays at 15.

**December 30 release evidence.** [All 38 legal founders on both roads](proofs/expedition-matrix-8nT7OjVf/founders.csv) completed the level 20 ending and reloaded on 9cbae1bc6. These 76 scripted journeys cover nine origins and twelve classes. Together they took 107.37 simulated hours. Median time for one hero from creation to the end was 79.3 minutes on Lightship and 86.6 on Orchard. No founder went down in 6,945 encounters. The pilots know the answers and dodge warnings immediately. Keep the first-time timing and challenge checks open. The 34-hour design budget is per hero.

[Ten matched departures from the Mint](proofs/expedition-matrix-8nT7OjVf/mint.csv) tested solo, default followers, default party automation, edited orders and manual switches before the receipt wording change. With an active leader and default followers, the party took 562 damage on the required Lightship route and 802 on Orchard. Edited orders brought those totals down to 167 and 229. Measure how a less practiced leader fares before changing every enemy. For a first session, record where the player loses the route, what causes their first recovery stop, and which upgrade they keep. Record the time spent playing separately from any scripted runs.

[The solo baseline](proofs/expedition-crossing-ggCk2PGw/solo.csv) used copies of the same earned level 15 save with no mount. Lightship took 21.8 simulated minutes and left the hero at 16% health at the lowest point. Orchard took 28.6 minutes and reached 38%. Both included 18 required fights. On Lightship the default trio could pass four consecutive fights without taking any damage. Test what happens to the next fight if the party ignores the wire, and preserve a viable solo response. On Orchard verify who actually wore the rewards before changing drops. Confirm that players can find the crossing and use the rewards in a first-time session before deciding on the cap.

**December 30 pacing check.** [Four fresh runs](proofs/expedition-return-20-qp8xnfvm/journeys.csv) reached 20 and came home in 81–90 simulated minutes. They logged [55–69 distinct hand-in receipts per route](proofs/expedition-return-20-qp8xnfvm/receipts.csv), close to the planning example of 64 completions. The receipt list covers the standard hand-in path only. That path paid 9,950–11,592 XP. Before adjusting rewards, compare a first-time player’s reading, navigation, recovery and crafting with these pilots, which already know the paths and answers. Keep the 34-hour budget through 20 open. Count a new quest toward play depth only when a player makes a decision, learns a mechanic or sees a consequence.

**December 30 party controls.** [Ten earned Mint departures](proofs/expedition-party-control-dxbwl98d/roads.csv) completed the two roads in 3.98 simulated hours combined, with 201 encounters and no downs. All five controls had an active pilot. The party-auto rows use Shift+T with the original plans, auto uses edited plans, and handoffs adds two manual takeovers. Preset keeps the basic companion tactics. Solo starts from its own earned save. With the original Auto plans the trio took 189 damage on the required Lightship route and 383 in Orchard. With custom plans those figures fell to 170 and 306. Optional encounters are counted separately. These runs used fixed gear recipients. Recheck the results when players follow the game’s own upgrade suggestions.

**December 30 crossing decision.** The [last four uninterrupted level 20 trials](proofs/expedition-two-shores-dzvOigMf/fresh.csv) on 56bcbec7b recorded 434 encounters, zero downs and 81.0–90.4 simulated minutes per founder. The Orchard trio brought 2,989 XP above the threshold for 20. The Lightship solo hero brought 617. Test from both the minimum and a surplus when opening the next road. Preserve earned XP. Measure the time people spend finding their own way before changing the curve.

**Private levels 21–26, December 30.** The three crossings now assign fixed levels to 87 jobs and 41 patrols. A solo Orchard founder reached the second Basin rescue and reloaded at 26 after 8,306.8 simulated seconds with 2,251 gold. A separate fresh Lightship trio bought three sets of [workshop equipment](proofs/expedition-work-orders-J8Nny9bz/fittings.webp), took the same rescue through reload in 7,916.5 simulated seconds and retained 953 gold. Different routes and party sizes make this a coverage check. Compare the same route with and without purchases before changing prices.

Both journeys used scripted inputs. Neither establishes how long a new player will take. At the [basket punt](proofs/expedition-basket-punt-646IcqKq/punt.webp), check that a player can find work on the return shore, then come back for the second passenger. The shorter earned routes through levels 24–26 still spend three quarters of their time walking. Check the grain convoy with and without the decoy, verify supplies and local crafting without a prepared bag, and measure the effects of party orders before raising either cap.

**Mint return swing, December 29.** [Four uninterrupted runs](proofs/expedition-mint-brake-kk55z_7q/journeys.csv) reached 20 with no downs across 387 encounters. Solo and trio took 82.8 and 76.7 simulated minutes on Lightship, 88.7 and 85.6 on Orchard. This snapshot preceded the on-screen shortcut label. No new human time was measured. Compare optional expeditions with the same heroes taking the direct route. Keep the 34-hour human target through 20 separate from automated time.

**Lightship repeat, December 29.** [All 38 legal solo founders](proofs/expedition-lightship-exl4r3gf/runs.csv) finished the same road and reloaded at level 20, with no downs. Median time to return was 77.2 simulated minutes. From 15 to 20 the median trip included 779 seconds traveling and 147 in combat. The script never bought anything in that stretch. Thirty-four founders used supplies. The run began before the newer ferry and Orchard changes. Check that a player can see a good reason to spend gold before assuming a skipped purchase means a bad price.

**December 29 with carried supplies.** [Four blank rosters](proofs/expedition-supplies-mknnfbf_/journeys.csv) bypassed roadside bunks after leaving the Mint. Orchard solo used six meals and three drinks. The trio drank twice. Both rested back at camp. Lightship solo used three meals and two drinks, the trio none. Minimum health on Lightship reached 11% solo and 18% in the party. All four finished without a down in 75.1–84.7 simulated minutes each. A scripted stop shows where the pilot chose to recover, regardless of need. Compare the stretch between departure and return separately from the earlier level crossings. To repeat, set KITHLANDS_CARRY_SUPPLIES=1 with KITHLANDS_FRESH_TWENTY=orchard or 1 and run TestFreshTwenty.

**December 29 after the running launch.** [Four uninterrupted blank rosters](proofs/expedition-crossings-8wAvoePP/fresh.csv) finished both roads on the integrated bridge and Lightship build. Time from creation through return was 74.8–85.7 simulated minutes, with no downs. Between the level 15 and 20 crossings, Orchard recorded 21 solo rests and 22 party rests. The Lightship solo used one meal and three drinks with one rest. The Lightship trio rested four times without spending supplies. Compare recovery opportunities before changing healer costs. These scripted runs cannot establish first-play hours.

**December 29 release check.** Three of the first four [new recovery runs](proofs/expedition-tow-7pRlYBPv/fresh.csv) finished. The solo Lightship hero died when the loft hound and barrel slug attacked together. Approaching from the ferry and waiting for the patrol to separate worked on the same earned departure and then from character creation. The four successful routes lasted 76–85 simulated minutes and finished with 1,170–1,340 gold. That includes three runs before the exposed silver encounter. Recheck both roads on the same build before comparing route difficulty. The [caster comparisons](proofs/expedition-casters-9pGzYCr3/caster-runs.csv) include the cost of stopping for supplies. The first clear by an unassisted player is still unmeasured.

The [16 talent journeys](proofs/expedition-builds-enzvraee/mint.csv) all reached level 20 and reloaded without a down. In [91 separate fight replays](proofs/expedition-builds-enzvraee/controls36.csv), a leader limited to basic attacks and closing on ranged enemies survived 0 of 27 ordinary solo fights. With companions using Auto the group cleared 25 of 25 ordinary fights but only four of seven optional fights. Preserve solo counterplay. Test linked threats on the two rescues before increasing general damage. Compare ordinary and optional encounters separately against the [eight continuous journeys](proofs/expedition-builds-enzvraee/mint36.csv). These three samples use different controls and overlap in story content.

**Release measure, December 29.** Keep the two complete Mint journeys as the unit of work. The [four blank rosters](proofs/expedition-fresh-hzf13pug/runs.csv) took 75–84 simulated minutes to reach 20 and finish. Each trio spent less than 2% of the gold it earned. These scripted times omit human reading, navigation mistakes and deliberation. We still lack a first-time human clock for the 34-hour budget. Report regular and trial availability separately.

In [twelve matched journeys](proofs/expedition-crossings-FJFYj0rN/sustained-pairs.csv), the configured Orchard crew fell to 65% health at the new inlet fight, down from 97%. It needed 49 points of active healing there. The healer still began 86 of 87 subsequent pulls across the six revised journeys at full mana. The next comparison should show whether crews stop to recover, pay for supplies or change tactics after a fight and whether they equip the rewards. Keep the cautious solo road open.

The [38 Lightship runs](proofs/expedition-journeys-CfjBxk4s/runs.csv) put median time to level 20 at 75.6 simulated minutes. From 15 to 20, median travel was 804 seconds and fighting took 149 seconds. Nobody spent gold during that stretch. The budget through 20 is 34 hours. The immediate work is to give crews linked objectives with fewer return trips, reasons to prepare, and enemies that can pressure a second party member. Compare supplies and travel on the same two routes before changing XP.

**[Eight uninterrupted journeys on 64c611064](proofs/expedition-routes-8BX7CCJi/journeys.csv)** covered the same four controls on both roads. Each crew reached 20 and reloaded. A solo founder used a meal and water on Lightship and two meals on Orchard. No trio needed supplies. The two handoff runs each returned control to automation twice. Next compare the cost of sounding the signal against the walk back to town. This baseline predates the Chain chewer and Stinging fry changes.

| Road | Solo minutes | Preset minutes | Configured minutes | Handoff minutes | Minimum HP in required fights, preset → configured |
|---|---:|---:|---:|---:|---:|
| Lightship | 18.6 | 17.5 | 17.8 | 17.7 | 41% → 74% |
| Orchard | 25.3 | 24.6 | 24.9 | 24.9 | 51% → 85% |

The level 18 Cod’s End crossing now tests handling a loaded launch. In two fresh scripted Tidemarks runs the crossing took 42.6 and 49.3 seconds. The solo run reached 20 in 4,713.6 simulated seconds with 81 kills and the trio in 4,525.5 with 82. Neither had a down. Test whether players recognize the spray and the stretcher warning, recover a damaged load and notice the change on the next shift. Combat took only 533.4 seconds in the trio against 843.1 solo. Party pressure and first-play pacing remain open.

[Audit and measurements](EXPEDITION_CLASSIC_AUDIT.md) · [Nine homelands](EXPEDITION_HOMELAND_PLAN.md) · [Twelve classes](EXPEDITION_CLASS_PLAN.md) · [Thirteen trades](EXPEDITION_TRADE_PLAN.md) · [Shared regions and bosses](EXPEDITION_REGION_PLAN.md)

**Next release decision — levels 15–20.** Keep 15 in the regular game while players test the [separate campaign](../README.md#play-a-private-level-20-copy). Start with an earned party at the Mint handoff. Can a new player discover the crossing, survive by adapting tactics and use the rewards through the lightship or Orchard roof? Focus parallel work on route guidance, required fights and party pressure, input and performance, and integrated playthroughs. Defer unrelated side quests and expansion above 20.

**Evidence for the decision.** Compare uninterrupted solo, basic trio, configured trio and manual switches from comparable earned saves on both routes. Track missed objectives, supplies, deaths, upgrades still worn, and the quests left when 20 arrives. Compare against first-time play before tuning XP. Verify that an ordinary save survives conversion and reload, then exercise the campaign on Mac and browser. Report the playable build, outstanding blockers, and observed human minutes separately from simulation. Commits and brief counts do not measure playable depth.

**What holds up the release, December 29.** In the [first 28 solo crossings](https://github.com/digitaldrywood/kithlands/issues/354#issuecomment-8199041844), travel accounted for a median 68% of the time between reaching levels 15 and 20 on the Lightship route. Combat took 12%. All 28 scripted heroes spent zero gold in that interval. In a separate sample of 35 earned Mint saves, 30 heroes still relied on their class starter weapon. Check the mirror backtrack, main-hand upgrades and healer recovery before adding more jobs. Human playtime is still unmeasured.

**Same earned Mint trio, both endings.** TestEarnedProfileRoads and TestEarnedControlRoutes passed on ea29332dc. The pilot actively controls the leader in all modes. Handoffs include switching during combat and resuming automation. The pilots use different tactics and stops, so the time difference alone cannot rank the profiles.

| Route | Controls | Simulated minutes | Combat minutes | Lowest HP | Downs |
|---|---|---:|---:|---:|---:|
| Lightship | Preset | 18.0 | 1.6 | 38% | 0 |
| Lightship | Auto | 18.4 | 2.0 | 68% | 0 |
| Lightship | Manual handoffs | 20.3 | 2.1 | 68% | 0 |
| Orchard | Preset | 24.5 | 2.4 | 30% | 0 |
| Orchard | Auto | 24.7 | 2.6 | 45% | 0 |
| Orchard | Manual handoffs | 27.1 | 2.9 | 65% | 0 |

**Fresh level 1–20 on both roads, December 29.** All four uninterrupted runs on e8b4600f4 reached the ending and reloaded. Each began with a blank roster. The Orchard route includes the Meadow jobs and the party takes on Orr. Lightship crews can fight Haul. These are scripted solutions before the sailing chapter. No one fell. The gap between a practiced 75–84 minutes and the cumulative 34-hour design budget calls for more playable decisions and first-time observation before any XP change.

| Road | Party | Simulated minutes | Combat minutes | Kills | Final XP |
|---|---|---:|---:|---:|---:|
| Lightship | Solo | 78.2 | 14.0 | 78 | 13,632 |
| Lightship | Trio | 75.0 | 9.2 | 81 | 14,936 |
| Orchard | Solo | 84.0 | 12.7 | 80 | 14,692 |
| Orchard | Trio | 83.7 | 9.6 | 87 | 16,041 |

[Eight scripted crossings](proofs/expedition-matched-CTmX07ew/journeys.csv) finished and reloaded at 20. The same earned trio tried preset orders, configured automation and manual handoffs on each road with the same fittings and optional encounters. No trio used supplies. On Orchard, configuring the party lifted the lowest health in required fights from 51% to 85% and reduced fights needing Mend from nine to one of thirteen. Solo used a separate earned save, skipped optional fights and ate three meals on the islands and two in Orchard. These known routes took 17–25 simulated minutes. Test pressure in group encounters before changing solo enemies or XP. First-time human pacing remains unknown.

The [production ledger](EXPEDITION_PROGRESS.md) records the pilot, nine homeland openings and returns, earned level 10 class paths, trade lessons, the Far Roads, Saltglass Reach and the Coal Orchard crossing. Later trade orders and the 16–20 progression rehearsal stay above the production cap. The [existing goal](EXPEDITION_GOAL.md) remains the reference for input, rendering, platform and art requirements. The three-person party, active character switching, authored fixed-level encounters, automatic companion profiles and manual quest acceptance stay central.

**Fresh solo coverage, December 29.** [All 38 legal combinations](proofs/expedition-founder-coverage-Any343xh/results.csv) completed a scripted level 1 to 20 run across revisions. Each row gives one successful run. The last column flags later failures and cases covered only by a separate pilot. Median time was 76.1 simulated minutes. The 49 hours across characters do not measure the length of a single campaign. Vara’s Frostblade subsequently wiped at White Howl after running out of meals. Keep repeatability, both regional choices and actual first-time play as separate release checks.

**Level 20 release check, December 29.** [Eight private routes](proofs/expedition-crossing-PhkVCUrd/crossing.csv) from earned post-Mint saves reached 20 in 18–27 simulated minutes each. They start at different levels with different reserves. The direct Orchard route needs the roof payout. Doing the Meadow jobs first can leave two main quests unplayed at 20. [Fitting gear](proofs/expedition-recipients-zvQGD40T/recipients.csv) fills three more companion slots on each route, but the healer never went below 77% mana in these four comparisons. These measurements precede the new counter at Cod’s End. Keep 15 public. Check later fights with the same equipment, compare a first-time player with these rehearsed paths, and measure choices to stop for supplies before changing XP.

**[First level 1 to 20 crossings](proofs/expedition-fresh20-Ars83BN7/crossings.csv).** With the new trial talent schedule, Alden reached 20 after 4,562.0 seconds solo and 4,462.2 seconds with recruits. Both completed the lightship and reloaded without a death. A separate Brin Oathkeeper finished solo in 5,104.4 seconds, including 1,362.4 seconds of combat against Alden’s 692.9. These scripted routes establish how fast a prepared player can bypass content. The 34-hour target concerns a first journey. Measure unassisted play and which stories players pursue before changing the cost of a level.

**[Fast solo route](EXPEDITION_PROGRESS.md#december-28--dry-court-provisions).** A fresh founder reached 15 in 55 minutes 18 seconds of simulated play using the Dry Court larder. Log first-time player time separately. Measure how much of each route a player can bypass, which encounters require a decision and which rewards remain useful before changing the XP curve.

**[Original baseline](EXPEDITION_PROGRESS.md#december-28--level-60-planning-baseline).** The prepared route finished at level 15 in 2 hours 7 minutes of simulated play with no downs. The grand route wiped on the Queen. Both reached the bells at the same level and XP. Six attempts from one save isolated the biggest difference. The original party, spread formation alone and healer tactics alone wiped. Equipping upgrades from the bags, combining all changes or taking Elin’s fitting quest each won. The production cap and combat rules are unchanged.

**[First eight assignments](EXPEDITION_PROGRESS.md#first-eight-assignments).** P01–P03 are integrated. [All four P04 input routes](EXPEDITION_PROGRESS.md#december-28--four-pilot-routes) passed headless. P04 also passed the [return and supply checks](EXPEDITION_PROGRESS.md#december-28--pilot-handoff). [P05–P08 return routes](EXPEDITION_PROGRESS.md#december-28--return-to-town) passed both crew and claimant paths in headless play. [B02](EXPEDITION_PROGRESS.md#december-28--ashfall-orchard) tested Rook, Ember Mage and Blacksmithing together. [B03](EXPEDITION_PROGRESS.md#december-28--briarwell-garden) covers Mira, Fen Druid and Herbalism. [B04](EXPEDITION_PROGRESS.md#december-28--splitstone-council) covers Brin, Stonebreaker and Mining. [B05](EXPEDITION_PROGRESS.md#december-28--cliff-market) covers Kest, Ironbound and Leatherworking. [B06](EXPEDITION_PROGRESS.md#december-28--old-concert-court) covers Fenn, Field Alchemist and Fishing. [B07](EXPEDITION_PROGRESS.md#december-28--the-speaking-mirror) covers Vara, Frostblade and Enchanting. [B08](EXPEDITION_PROGRESS.md#december-28--wicker-bend) covers Oren, Skald and Logging. [B09](EXPEDITION_PROGRESS.md#december-28--the-abandoned-mint) covers Sol, Dusk Knight and Alchemy. [B10](EXPEDITION_PROGRESS.md#december-28--oathkeeper-and-workshop-orders) checks four Oathkeeper starts plus Weaving, Tailoring and Farming. [Return journeys](EXPEDITION_PROGRESS.md#december-28--eight-return-journeys) extend the other eight homelands through their sixth assignment. Optional local work, regional depth and level-band validation remain open. Keep the cap at 15.

## Where this leaves us

| After this step | Player-visible result | Evidence required to advance |
|---|---|---|
| Baseline | Current 1–15 game with the same balance. Compare actual fresh heroes against the original demo fixture. | Current measurements and a named owner for each red check. Preserve failed evidence. |
| First playable increment | Three linked watch quests, one lesson for each of three classes, Cooking and First Aid introductions. Eight independent assignments in the catalog. One founder can play six of them, including both trades. | Finish on Alden as Warden, Hunter and Springkeeper. Repeat the common route as Oathkeeper without needing the other lessons. Verify both learnable and purchased supplies. |
| First return trip | The watch dispute changes the town. Kingfisher Vale has a three-quest arrival with two outcomes. A new player knows when to eat and when to bring a companion. | Return after a save and find the same workers, services and quest state. Compare a solo and trio encounter. |
| Breadth pass | Every origin gets a local three-quest chain, every class a first lesson, every trade an entry job. | 27 + 12 + 13 = 52 briefs accepted across the catalog, including the first eight. All 38 legal origin/class starts checked. |
| Depth pass | Six core quests per homeland, side jobs, class utility at 10, two routes through the Vale and Far Roads, optional group challenges. | A solo noncrafter and a self-found trio can each reach the current cap. No origin or profession is required to leave a band. |
| First expansion | Saltglass Reach and Coal Orchard take the game through 20 when the XP, gear and save gates below pass. | A veteran can migrate and a fresh hero can cross 15 without grinding expired quests. |
| Later bands | Alternate regions, expeditions, class decisions and masterworks continue to 60. | One band at a time. Measure the previous exit and the new entry together before opening the next one. |

## What the numbers mean

The proposal is **one founder’s first journey to 60**. The clock counts active play including local travel, mistakes, recovery, decisions and reading. Exclude AFK time, waiting for offline bonuses, repeat character creation and optional prestige play after 60. At eight active hours per week, 240 hours is 30 weeks. Allow faster and slower players. These are play budgets, never deadlines, mandatory waiting or production estimates.

| Journey | Quest hours | Hunts and contracts | Expeditions | Trades | Exploration and training | Total | Cumulative | Example quest completions |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| 1 → 10 | 5 | 2 | 0.5 | 1 | 1.5 | 10 | 10 | 20 |
| 10 → 20 | 11 | 5 | 2 | 3 | 3 | 24 | 34 | 44 |
| 20 → 30 | 14 | 7 | 5 | 4 | 4 | 34 | 68 | 56 |
| 30 → 40 | 17 | 10 | 7 | 6 | 4 | 44 | 112 | 68 |
| 40 → 50 | 20 | 14 | 9 | 7 | 6 | 56 | 168 | 80 |
| 50 → 60 | 23 | 22 | 12.5 | 9 | 5.5 | 72 | 240 | 92 |
| Total | 90 | 60 | 36 | 30 | 24 | 240 | 240 | 360 |

Count one minute in one place. A battle on the way to a quest is quest time. A camp deliberately farmed for XP is hunt time. Gathering materials for a commission belongs to trades. Time inside a dungeon belongs to expeditions even if a quest finishes there. Quest completions in the last column model dedicated questing at a blended 15 minutes each, excluding commissions counted under trades. If actual durations differ, recalculate the route. A player skipping expeditions can take a parallel road, a town contract or a trade path for equivalent progression.

**Example for one hero.** Six core homeland quests + four class lessons before 60 + 350 shared assignments = 360. One possible split of shared completions is 12 / 43 / 56 / 67 / 80 / 92. The first band includes the level-10 lesson, the second includes the level-20 lesson and the fourth includes the level-40 lesson. The level-60 mastery trial is optional. A switched companion can learn from the party’s already-cleared routes and earn a personal field trial. No player should need to finish nine home campaigns for XP.

| Catalog segment | Planning rule | Briefs today | Upper planning count |
|---|---|---:|---:|
| H01–H09 | 6 core + 4 optional per origin, plus the kiln, bell inquiry, lantern moth, night kitchen, egg exchange, reef rescue, ticket inquiry, mudfish run and watch rescue | 99 | 90 |
| CL01–CL12 | Lessons at 3, 10, 20, 40 and an optional mastery at 60 | 60 | 60 |
| TR01–TR13 | First useful result, field decision, optional mastery | 39 | 39 |
| Z01–Z18 | 26 assignments per shared region on average | 272 | 468 |
| Total | Named or described work versus reserved capacity | 470 | 657 |

**196 regional assignments have no individual brief yet.** Nine extra homeland briefs put the overall catalog 187 below the planning target. The regional and overall gaps overlap. The regional count includes 46 briefs in Kingfisher Vale, 35 in the Far Roads, 68 in Saltglass Reach, 36 in Coal Orchard, 35 in the Walking Wood, 35 in Lantern Shelf and 17 in White Reed Basin. Each remaining region has a conflict, side activity, boss or challenge and a packet structure. Author its first three only when the preceding route is understood. These totals include redesigns of existing content. Never add the current journal count on top. Give an overlapping activity like the infirmary and First Aid lesson a single primary ID or genuinely different objectives. Count a choice, its alternate solution and its reload as one assignment.

## First parallel dispatch

Three workers plus one integrator. Start each lane from the same verified game revision. The integrator owns shared catalogs, save changes, reward rules and final acceptance. Workers return isolated changes, fixtures and evidence. Use separate linked worktrees for concurrent implementation. Keep existing active work, retire merged temporary trees and builds, run headless against fresh saves, and keep the playable preview undisturbed during validation.

| Job | Owner and scope | Depends on | Acceptance and stop condition |
|---|---|---|---|
| B01 | Integrator · baseline, journal IDs, event logging and migration fixtures | Current build | Name the existing quests each brief extends. Resolve duplicate rewards. Agree the quest state contract and record the starting combat benchmark. |
| P01 | Story agent · H01.01–.03 only | B01 | Two Knots for One House → The Knot Still Green → A False All-Clear. Public solution for every class. Save during the rescue, resume and turn in once. |
| P02 | Combat agent · CL01.1, CL06.1, CL09.1 | B01 | Demonstrate facing, distance and triage in separate lessons. Verify usable rewards and no unwinnable spec. Return solo/trio timings, health and mana. |
| P03 | Trade agent · TR12.A and TR13.A | B01 | Train at an eligible station. Source food and flax, cook, bandage and compare to vendor stock. Prove no primary slot consumed and no free duplicate grant. |
| P04 | Integrator · combined journey and platform review | P01–P03 | One continuous no-shortcut playthrough per pilot class, plus the Oathkeeper fallback. Confirm both save versions, NPC hit targets, bag overflow, sound, frame times and quest clarity. Only then label the increment playable. |
| P05 | Story agent · H01.04–.06 | P04 | The watch decision determines who takes the next shift. Check the two mutually exclusive outcomes before building return hooks. |
| P06 | World agent · Z01.01–.03 | P04 | Prove the second toll mystery works with and without H01 decisions. No auto-travel. Verify both claimant outcomes. |
| P07 | Encounter agent · one linked camp and an optional Belfry preparation lead | P04 | Fix a specific cause of confusion or triviality using the comparison below. No global stat change. Check retreat, death and re-entry. |
| P08 | Integrator · return to town | P05–P07 | Follow the consequences through a save, play with tracking off and check party handoff. Publish the result and select the weakest measured area for the next dispatch. |

### First-session test card

Run P04 from empty saves. Keep the current starting rations and water visible in the log so a starting stack cannot masquerade as a craft. Try the watch chain once with tracking off. Repeat with a full pack, with a leader swap during the rescue and after closing the game mid-quest. Capture the following independently for each route.

| Founder | Distinct task | Passing observation |
|---|---|---|
| Alden, Mill Warden | H01.01–.03 + CL01.1 + both common jobs | The courier is protected by facing. An ignored warning has a consequence. The cuffs equip and the new bandage is consumed exactly once. |
| Alden, Pine Hunter | Same chain + CL06.1 + both common jobs | Pull one predator with a ranged attack, avoid a second, then deliberately recover from a linked pull. Hunter tracking does not reveal unrelated resources. |
| Alden, Springkeeper | Same chain + CL09.1 + both common jobs | Triage the injured tender with the starting kit, recover mana with purchased water and rescue the watchman without a tank. |
| Alden, Oathkeeper | H01.01–.03 only | No missing class lesson or profession blocks the handoff. Buy supplies, keep the primary slots empty and reach the same safe exit. |

Record attempts, minutes to first control and first independent turn-in, unexplained stalls, forced hints, effective healing, gold before and after resupply, reward IDs and save/reload outcomes. No lost input, double credit, mandatory profession, orphaned objective or missing return path is acceptable. If two unfamiliar players stall at the same clue, revise it before recording voices. Report the sample size. Do not count one simulated run as several player observations.

**Then expand sideways.** In each batch send one origin, one class and one trade to separate owners. Complete the three arrival quests, first class lesson and first useful craft, then combine them into a coherent test route. A batch groups production work only. Any allowed pairing must work and every trade remains optional.

| Batch | Homeland jobs | Class lessons | Trade jobs |
|---|---|---|---|
| B02 | H02 Rook | CL05 Ember Mage | TR02 Blacksmithing |
| B03 | H03 Mira | CL11 Fen Druid | TR08 Herbalism |
| B04 | H04 Brin | CL02 Stonebreaker | TR07 Mining |
| B05 | H05 Kest | CL04 Ironbound | TR06 Leatherworking |
| B06 | H06 Fenn | CL10 Field Alchemist | TR10 Fishing |
| B07 | H07 Vara | CL07 Frostblade | TR05 Enchanting |
| B08 | H08 Oren | CL08 Skald | TR09 Logging |
| B09 | H09 Sol | CL03 Dusk Knight | TR01 Alchemy |
| B10 | Cross-origin return tests | CL12 Oathkeeper on Alden, Rook, Brin and Sol | TR03 Weaving, TR04 Tailoring and TR11 Farming, one at a time |

For a future worker, give the job ID and the matching briefs below. Require a file ownership list before editing. No two agents write the same shared JSON, localization table, Go dispatcher or Godot HUD script. A content author supplies the proposed record and a focused test when a shared file is owned by the integrator. A gameplay branch only closes after reload, proof and regression checks. A report of “brief written” never increments playable counts.

## Progression and system gates

1. **Measure first.** Log hero, role, class, quest ID, level, inventory source, party size, profile, elapsed active seconds, travel, fights, deaths, XP, cost and result locally. Compare a fresh run, ordinary solo, basic trio, configured trio and manual handoff. Observe someone playing without a walkthrough. An automated route sets a repeatable baseline, never a human playtime target.
2. **Protect combat.** Keep levels 1–2 gentle. At 3+, test a solo chain of 2–4 pulls, two simultaneous enemies, retreat, a missed interrupt and a ranged target around a corner. A trio needs linked group camps where two enemies compete for attention. Keep easy return trips easy. Make elite tells readable and retain a no-elite road.
3. **Protect rewards.** Measure all sources, including heirlooms, quests, contracts, corpses, purchases and crafts. Record hours worn before replacement and gold after restocking. Fix short-lived upgrades before cutting drop rates. Test direct corpse clicks with auto-loot, full bags, mail, vault transfers and no accidental deletion of shared gear.
4. **Keep builds alive.** Prototype one talent point at each level 10–60 for new campaigns, with meaningful early actions before level 10. Measure all three paths and a hybrid per class. Before changing XP, snapshot legacy levels 1, 9, 10, 14 and capped 15 with overflow, spent points, alternate heroes and rested credit. Preserve earned progress and offer an explicit free rebuild. Never silently demote a hero or unlock unwritten levels.
5. **Earn the next band.** Add a fixed-level enemy roster, both entry routes, a non-elite conclusion, trade supply chain, ordinary equipment tiers, an optional dungeon, a boss with a counter and a return trip. Validate gains from first clears versus repeated easy tasks. Check the fastest profitable farm and median self-found route. Reopen story or combat if pacing relies on mandatory empty travel, trivial loops or login delays.
6. **Make it feel finished.** After the mechanics pass, check character and mount movement, armor silhouettes, vegetation, landmarks, NPC schedules, voice performance and sound mix on the actual route. Verify zoom, input recovery, accessible tells, party icons, bag and quest controls on native Mac, browser and a tablet. Keep frame stalls and lost controls ahead of more content. Record voice lines only after dialogue survives playtesting.

## Work list and handoff

Use Python 3.10+ from the checkout. The Markdown briefs are the source. The exporter validates IDs, current class eligibility, talent tree names and trade coverage before producing CSV. It never reads player saves. Empty or misspelled prefixes fail rather than silently producing an empty handoff.

```sh
python3 scripts/expedition_plan.py --check
python3 scripts/expedition_plan.py H01.01 H01.02 H01.03 CL01.1 CL06.1 CL09.1 TR12.A TR13.A Z02.06 Z02.14
python3 scripts/expedition_plan.py > /tmp/kithlands-briefs.csv
```

Record each completed packet in the [progress ledger](EXPEDITION_PROGRESS.md) with IDs, branch and commit, evidence, numbers before and after, failures, migration result and next dependency. Report three separate totals for briefs, integrated assignments and independently playtested assignments. Track XP bands by the highest level reached through ordinary play with a working save. The target of 657 is a planning budget, not a completion denominator.
