# Transform Kithlands into a visually exceptional, substantial, polished,
playable 3D fantasy RPG with professional-quality rendering, immersive
environments, detailed characters, deep equipment progression and engaging
real-time party combat.

[Play and review the current build](EXPEDITION_DELIVERY.md). [Progress and validation](EXPEDITION_PROGRESS.md) track current work and local evidence. An open box can include partial work.

Keep the desktop usable during unattended work. All agents must run Godot tests, imports and exports with --headless and use isolated headless browsers for visual checks. Run heavy jobs one at a time at low priority. Leave the player’s game and browser tabs alone. Ask before opening any visible test window and record pending native rendering checks.

Treat this as a multi-hour autonomous game development initiative. Continue
working through all phases until the acceptance criteria are satisfied.
Do not stop after completing an individual milestone, producing a plan,
implementing scaffolding, or demonstrating a single feature.

Use parallel sub-agents extensively throughout the project. Coordinate their
work, review their output, integrate changes, resolve conflicts, continuously
playtest and assign additional work as agents finish.

Take ownership of both implementation and visual quality. Be critical of
your own work. If something looks mediocre, improve it before considering
it complete.

## December 17 priority · Gameplay and story first

Choose work by its effect on play. Fix lost progress, blockers and confusing outcomes first. Prioritize the first session, clear objectives, consequential story decisions, satisfying encounters, party recruitment and control, progression and rewards. Play through connected quest lines and verify what the player can see and do at each handoff. Keep visual and technical work focused on these needs while pursuing the full acceptance criteria. Leave slash emotes and other optional social features on the low-priority backlog.

## December 15 priority · Fixed regions and manual questing

- [x] Give regions, monsters, hunts and quests fixed levels. Show danger in the journal, tracker, atlas and target panel. Reduce XP as heroes outgrow content and give no kill XP for gray enemies. [Regional and rare hunt checks](EXPEDITION_PROGRESS.md#december-16--fixed-regional-difficulty-audit).
- [x] Keep defeated quarries on the [pickup route](proofs/expedition-trophy-hQqxLGK2/map.webp) until the trophy is collected. Protect repeat call ingredients in the Vale and all nine homelands.
- [x] Migrate older boosted hunts to authored difficulty, preserve partial damage and keep unclaimed trophies at the regional level. Compare [Aurik at company level 15](proofs/expedition-aurik-jpO3HRMK/hunt.webp) on Mac and Chrome.
- [x] Compare all 180 contract spawns across company levels 6–15. Verify both enemy slots in every wave, all three tiers and all nine homelands. [Contract levels](EXPEDITION_DELIVERY.md#december-16--choosing-a-region).
- [x] Calculate each active hero’s [quest training](EXPEDITION_PROGRESS.md#december-16--quest-training-in-mixed-parties) from their level and preserve the company reward shown at turn-in.
- [x] Keep quest travel manual. Show bearings, distance and a map when the player selects a tracked destination. Require a local interaction for acceptance and turn-in.
- [x] Replace the nine homeland errand popups with a side panel that keeps the world visible. Give Kit a harvest, milling, baking and delivery loop. Add local hunts with earned gear in the Vale and wilderness.
- [x] Give the four Vale hosts and four wilderness hunters selectable offers, local turn-ins and status markers. Count new Night Watch kills only after acceptance at the two assigned sites. Preserve credit from older saves.
- [x] Require both hunting grounds for Vale patrols and both species for wilderness hunts. Gate regional guardians on story progress and fix treasure levels before any new patrol spawns. Check partial saves and prevent remote quest commands in live play.
- [x] Give Lio, Sable, Brann, Iria and Fen explicit offers, objective checks and reward conversations. Keep heroes still when they speak within range. Preserve prior story steps, completed ferries and pending rewards.
- [x] Require in-person acceptance for all 36 companion chapters, count local patrols with the companion present, preserve partial progress, identify the next speaker and let the player track a lead without starting it. Play both pledge branches through the third contracts. [Open the next quest from the recruit card](EXPEDITION_PROGRESS.md#december-19--from-recruitment-to-a-companion-quest) and keep the pin through a reload.
- [x] Require local acceptance for the 17 Vale quests and Homecoming. Replace visit credit with two [Vale patrols](proofs/expedition-vale-L8Srxix9/vale.webp), count commissioned crafts and local treasure, and preserve earned credit from older saves.
- [x] Follow [The blue bottles from a fresh solo save](EXPEDITION_PROGRESS.md#december-16--from-the-riverbank-to-tess). Check gathering, a manual sale, commission, turn-in and reloading. [Alchemist orders](proofs/expedition-bottles-RmFoZcB1/README.md) reserve the promised bottles and keep surplus batches.
- [x] Replace automatic station and merchant trips with [temporary map directions](EXPEDITION_PROGRESS.md#december-16--directions-from-a-recipe). Check desktop and touch, retained recipes, quest pins and unexplored terrain. [Finding a seller](EXPEDITION_PROGRESS.md#december-21--finding-a-seller).
- [x] Credit [one order per crafted batch](EXPEDITION_PROGRESS.md#december-16--one-batch-per-order). Respect quest pins, preserve credit across saves and show the next recipient at the station.
- [x] Account for [spare catches and reserved ingredients](EXPEDITION_PROGRESS.md#december-16--selling-spare-fish) when funding commissions. Check Alden and Brin from character creation through payment.
- [x] Preserve [watch chest credit](SAVE_MIGRATION_SOAK.md#december-17-watch-chest-credit) when a save from before explicit offers has both a chest total and known locations.
- [x] Require a local interaction at all six watch chests during the investigation, including alternatives to the tracked chest. [Hinged lids and Tor’s seal](proofs/expedition-watchseal-mvN88bzh/README.md) distinguish a fresh reward from an empty chest to inspect.
- [x] Show [crafting costs, commissions and fishing income](proofs/expedition-budget-aSqMWfvz/web.webp) in the journal. Exclude ingredients the active character can gather from the shopping cost. [Count planted ingredients](EXPEDITION_PROGRESS.md#december-17--using-the-garden-for-crafting-orders) when estimating the next batch and verify manual harvest.
- [x] Compare workshop funding through mining, contracts, gathering and crafted sales. [Show the gold shortfall and a local order](proofs/expedition-orders-iJK4wcxX/funding.webp). On seed 2048 the Grand party could buy all five tools with collected loot and surplus sales, skipping all 52 extra mining laps.
- [x] Extend parchment conversations to [origin choices](proofs/expedition-council-yVrdDfv9/pledge.webp), training, [local challenges and dungeon decisions](proofs/expedition-council-yVrdDfv9/voices.webp). Verify resident picking, decision previews, separate confirmation and [touch replies](proofs/expedition-council-yVrdDfv9/ulla.webp). [Active techniques](EXPEDITION_PROGRESS.md#december-20--active-techniques).
- [x] Require all three stations on fresh vent and mirror errands. Check all saved configurations for a playable solution.
- [x] Require local choices at Tidemark, the Last Mooring, Ys, Senn and the final station in all nine origins. Check the interaction prompt at both sides of the range limit.
- [x] Require a [local harvest or recovered supply](proofs/expedition-supply-KRfsfyOt/reed.webp) on new Far Roads journeys. Preserve stored supplies on earlier accepted routes and test spending, reloading and manual pickup.
- [x] Test untrained heroes on the four Far Roads supply steps, Sunwash, both nettle deliveries and the four village and companion commissions. Preserve the trained routes and separate payment from turn-in.
- [x] Play through [both reward choices on all nine starter errands](EXPEDITION_PROGRESS.md#december-17--both-starter-rewards) with the server driver. Verify payment and replay protection after reload.
- [x] Walk all nine starter errands from fresh saves with manual movement and reload during each. Check [Kit at range and nearby](proofs/expedition-ecology-60D37F0O/distance.webp), guild lessons and town assignments on Mac and Chrome.
- [x] Resume [856 prior saves and 64 distinct story checkpoints](SAVE_MIGRATION_SOAK.md#december-15-quest-and-movement-checks), [compare loot, bags, vault and graveyard state](SAVE_MIGRATION_SOAK.md#december-17-loot-and-recovery-checks) and test all 38 current combinations as founders and recruits.
- [x] Provide a local [quest loot route](proofs/expedition-leads-xZaz2cUH/crystal.webp) for all 12 gathering-dependent companion deliveries. Verify manual pickup and auto-loot.
- [x] Require fresh [dungeon victories](proofs/expedition-hunts-tY5OMq8M/queen.webp) and [local witness replies](proofs/expedition-roll-AJHOXuWQ/tor.webp) for the two roll calls. Check all 178 initial patrols across 15 levels and reload affected historical saves.
- [x] Match the level-eight nettle route to Sunwash and check both ways to collect it. Give equipment quests a fixed slot and rarity, preview the [class reward](proofs/expedition-rewards-WS5wUPDY/gloves.webp) and check the resulting item. · [Gear from completed quests](EXPEDITION_PROGRESS.md#december-22--gear-from-completed-quests) · [Who earned the gloves](EXPEDITION_PROGRESS.md#december-22--who-earned-the-gloves)
- [x] Move Brin and Oren’s second hunts to level-five routes. Measure travel and downtime, verify the [local countdown](proofs/expedition-patrols-FftKPe8x/relief.webp) and preserve both site counts on reload.
- [x] Open the [selected quest](proofs/expedition-talk-zafssBMJ/topic.webp) from the local tracker and journal without accepting or paying it. Test [touch](proofs/expedition-talk-zafssBMJ/touch.webp) in portrait.
- [x] [Reopen the final starter reward](EXPEDITION_PROGRESS.md#december-17--returning-to-a-starter-reward) from the local tracker after closing or reloading. Verify the marker clears on confirmation for all nine origins.
- [x] Require explicit acceptance for both starter conversations. [Return to either speaker after acceptance](EXPEDITION_PROGRESS.md#december-21--returning-to-the-first-speaker). Check [Alden on Mac and Vara in Chrome](proofs/expedition-opening-CGsNXewa/first.webp), all 38 founder paths and 64 archived story checkpoints.
- [x] Give the four homeland puzzles clues and optional hints. Keep unexplored stations hidden and [mark explored stations equally](proofs/expedition-stations-eqpGWPHX/stations.webp). Verify every saved light pattern remains solvable.
- [x] Show [light across the shell font](proofs/expedition-font-FqKmwPj9/metal.webp) after floating the night reed. Verify reload and [manual continuation in Chrome](proofs/expedition-font-FqKmwPj9/web.webp).
- [x] Tie the [wreck of the Cricket](proofs/expedition-cricket-iSdTeUtf/cricket.webp) to the Pearl Cut clue. Check its lamp, sail and manual continuation on Metal and Chrome.
- [x] Give night reeds a distinct silhouette beside ordinary rushes. Update the guide illustration and verify [harvesting in Candlefen](proofs/expedition-reedbed-uu1EC8e9/harvest.webp) on Mac and Chrome.
- [x] Repair [old duplicate sprigs on reload](proofs/expedition-reload-bwmqs6O6/web.webp) while preserving uncollected sources and single turn-in rewards.
- [x] Remove [redundant quest sprigs](proofs/expedition-sprig-Ersc4Jsx/mac-after.webp) when the matching patch is harvested. Retain ordinary loot and release empty bodies.
- [x] Direct trained gatherers to [local patrols while a node regrows](proofs/expedition-regrowth-1V1sQ5D2/tracker.webp). Keep already dropped quest items ahead of both options.
- [x] Give both Bell Diver routes [time to read the riddle](EXPEDITION_PROGRESS.md#december-16--time-to-read-the-bells) without losing the false note penalty.
- [x] Keep Lockjaw defeated until the [Sunwash grate opens](proofs/expedition-sluice-979rXfXu/metal.webp), protect old drops, and separate [loot from quest interactions](proofs/expedition-sluice-979rXfXu/touch.webp) on portrait screens.
- [x] Restore the choir’s [five stars](proofs/expedition-cloudbreak-jupiCeAT/metal.webp) on the lens and stair. Check [three local interactions](proofs/expedition-cloudbreak-jupiCeAT/chrome.webp) for single cues and manual travel.
- [x] Walk Sootscar without Mining. Verify [the pipe and furnace](proofs/expedition-sootscar-lorrGO4Y/chrome.webp) and the restored glass column after turn-in and reload. Compare the Cloudbreak solo route before and after equipping earned gear.
- [x] Walk Hartwood’s hive quest from Candlefen, gather the lining, defeat the Hart and turn in to Sable. Check [the petals and oak](proofs/expedition-hartwood-z2w99YxN/chrome.webp) before and after interaction.
- [x] Restore [the seventh light](proofs/expedition-lio-vVmg4PSp/window.webp) on the quay and check the turn-in and reload on Chrome.
- [x] Keep guardian credit through delayed returns and reloads across all four regional stories. Check the [manual bell interaction](proofs/expedition-bell-AC7vYlK2/chrome.webp) after Saltmaw.
- [x] Cover all 20 Far Roads hunting grounds with local search guidance, [respawn timing](proofs/expedition-stations-eqpGWPHX/grounds.webp) and guardian and patrol level checks.
- [x] Show the [rolled item and equipped stat changes](proofs/expedition-comparison-UfThXdy4/metal.webp) before claiming gear in quest host conversations. Verify an upgrade and an equivalent item against actual equipment.
- [x] Let players compare and [choose one of two pieces of equipment](proofs/expedition-prize-Yd8tsI4b/prize.webp) on all nine homeland errands. Check all 38 starting careers and [portrait touch controls](proofs/expedition-prize-Yd8tsI4b/touch.webp).
- [x] Give [Tal and Vael’s surveys](proofs/expedition-survey-yUHj67Q8/refuges.webp) six planting outcomes. Let the player choose which sites to visit and preview the result before committing. [Keep the planting rank visible on the way back](EXPEDITION_PROGRESS.md#december-20--farming-rank-on-the-return-journey).
- [x] Show [cloth ribbons and working lanterns](proofs/expedition-lamps-8DLXbGul/signals.webp) on the selected survey sites. Verify darkness at the spared gate and restore both selected sites after loading.
- [x] Replace repeated brush strokes with [three observations and collection decisions](proofs/expedition-garden-SrNrVw7F/blooms.webp). Verify wrong answers, interruptions, partial saves, animated moths and [portrait touch input](proofs/expedition-garden-SrNrVw7F/dawn.webp).
- [x] Let Oren [refill the cup at awakened trees](proofs/expedition-springs-BzAa4dHP/springs.webp). Check saved refills, [herbalist harvests](proofs/expedition-springs-BzAa4dHP/herbs.webp) and regrowth after turn-in.
- [x] Match the target’s color and personal kill XP to [the controlled hero](proofs/expedition-training-Eq8w2aIN/target.webp). Check mixed parties with rest, swaps and reloads. Keep homeland damage fixed across visits and show the quarry’s actual level on the hunt.
- [x] Retain [completed quest payouts](proofs/expedition-receipts-cwYkDpl5/earnings.webp) after leveling, unloading gear, rotating the recent list and reopening a save. Recover surviving receipts on older saves without guessing missing XP.
- [x] Keep the final contact visible on [ready quests](proofs/expedition-handoff-XEvfhwL9/roads.webp) while tracking the next local passage. Check the route from the Vale to Sunwash and back, including hunts and the final mooring.
- [x] Check 87 journal levels and XP previews at every hero level. Round fractional quest XP up. Verify fixed level, health and power for 178 patrols.
- [x] Separate [review, acceptance and riding the Ninth Lock lift](proofs/expedition-lift-oKZczAGZ/lift.webp). Verify [declining on touch](proofs/expedition-lift-oKZczAGZ/touch.webp), reloading before descent and returning to an existing rescue.
- [x] Require [local turn-in on all nine contracts](proofs/expedition-contracts-dmRgIaHI/return.webp). Check [touch controls](proofs/expedition-contracts-dmRgIaHI/touch.webp), saved rewards, [exit protection](proofs/expedition-contracts-dmRgIaHI/gate.webp) and uncollected champion loot.
- [x] Require an explicit claim at the [Return beacon](proofs/expedition-tide-HYoS3hZx/beacon.webp) and on all three return voyages. Save pending rewards and show the exact ring stats on [Mac and Chrome](proofs/expedition-tide-HYoS3hZx/rings.webp) and [portrait touch emulation](proofs/expedition-tide-HYoS3hZx/touch.webp).
- [x] Separate [acceptance from travel for all nine contracts](proofs/expedition-depart-ZK9U12xl/contract.webp). Show the level and accepted status, preserve one pending trip per company and recheck departure eligibility at camp.
- [x] Offer every origin story before progress. Verify the seven opening clues on [Mac](proofs/expedition-openings-vFvPQGdj/native.webp) and [Chrome](proofs/expedition-openings-vFvPQGdj/browser.webp), including dismissal and acceptance.
- [x] Award [kill XP in contract fights](proofs/expedition-contract-xp-9aogRSzu/rested.webp) using the regional XP curve and rested reserves. Verify patrols and guardians at fixed levels 6, 8 and 10 and keep the turn-in reward separate.
- [x] Walk all 18 guide routes from the solo spawn. Require [route confirmation](proofs/expedition-guides-KbDpFpME/choice.webp) and [in-person turn-in](proofs/expedition-guides-KbDpFpME/rewards.webp), apply level-one XP and preserve earlier completions.
- [x] Keep the party at camp during [rescue and return voyage acceptance](proofs/expedition-departure-k0lg3MCy/rescue.webp). Move accepted trips from [Offers to Active](proofs/expedition-departure-k0lg3MCy/journal.webp), remember them on reload and resume existing runs at their checkpoint.
- [x] [Walk the Vale ferry route from creation](EXPEDITION_PROGRESS.md#december-17--the-vale-ferry). Show the next prerequisite and destination on explored ferry pins and verify both crossings after reload.
- [x] Offer [Two bells at the landing](EXPEDITION_PROGRESS.md#december-26--two-bells-at-the-landing) to early parties alongside the solo route. Verify split pulls, a paired win, a passive defeat and a saved turn-in.
- [x] [Connect the party route to the toll road](EXPEDITION_PROGRESS.md#december-26--from-the-ferry-to-the-toll-road). Keep the solo route, let players fight the guards together, and require a separate pickup for the seal.
- [x] [Let either crossing open the quarry](EXPEDITION_PROGRESS.md#december-26--from-the-ferry-to-the-quarry). Verify both completion orders, the saved lead and a party playthrough without the bridge patrol.
- [x] Test the [Ferry Landing fight](EXPEDITION_PROGRESS.md#december-26--ferry-landing) with one hero and a trio, including an isolated pull and overlapping attacks.
- [x] Give Tess a level 4 follow-up hunt with separate local quotas and a permanent [two-way ferry](proofs/expedition-ferry-8nmbBez7/passage.webp). Require in-person acceptance, turn-in and boarding.
- [x] Require [fresh work after early exploration](proofs/expedition-revisit-5cwbhFga/inspections.webp) in the Sunken Vault, Amber Court and watch chests. Preserve accepted saves and keep gates open. Show [available supplies](proofs/expedition-revisit-5cwbhFga/ingredients.webp) for untrained companion deliveries and focus the right shop item.
- [x] Order [local offers by difficulty](proofs/expedition-leads-qKr8HYxr/difficulty.webp), keep turn-ins and pins accessible, and suggest [optional follow-ups](proofs/expedition-leads-qKr8HYxr/routes.webp) after Night Watch and in both directions across four wilderness districts. Keep search markers separate from physical landmarks.
- [x] Connect Elin’s level 7 turn-in to the [level 8 rescue](proofs/expedition-lock-liiFkbKd/lift.webp). Check missing roles, [Senn’s dock turn-in](proofs/expedition-lock-liiFkbKd/dock.webp), the three returned crews and manual exit before tracking Linn.
- [x] Require [three fresh Sunwash tips](proofs/expedition-sunwash-2XhHjU5x/light.webp) for new orders. Check both [gathering and loot](proofs/expedition-sunwash-2XhHjU5x/river.webp), late arrival, duplicate attempts, mixed methods, saves and the previous one-nettle turn-in.
- [x] Make [lighting the boats](proofs/expedition-river-DD8FtwNq/river.webp) an explicit action at the bridge. Verify witnesses, waiting families, permanent lights, [Elin’s local reward](proofs/expedition-river-DD8FtwNq/elin.webp), recovery before and after lighting, and the original two-witness turn-in.
- [x] Make Kit’s wheat, flour, bread and delivery steps visible in the tracker and at the workstations. Check [native poses and stock](proofs/expedition-quay-1JFMSvOL/work.webp) and [browser interactions](proofs/expedition-quay-1JFMSvOL/bread.webp).
- [x] Check arrival safety at 44 destinations. [Lantern Descent](proofs/expedition-landing-KTxPiJOx/descent.webp) gives solo heroes and parties room to regroup while the level 5 patrol guards the gate.
- [x] Record successful steps in [Nell’s mine and Inne’s reef](proofs/expedition-sequence-h0lz0o14/journal.webp). Verify repeat notes, reloads, incorrect moves and the host’s recollection.
- [x] Compare all nine level 1 errands against [travel, work and bonus materials](EXPEDITION_PROGRESS.md#december-15--homeland-rewards). Rebalance four payouts, verify historical receipts and compare actual rewards with offers on all 38 starting builds.
- [x] Check browser glyphs for arrows in crafting, trails, trade, class selection and bag upgrades.
- [x] Weave two flax into a [patch at the camp workbench](proofs/expedition-awning-vS6N5cNd/bench.webp) without a profession. Verify stored and bought flax, [older orders](proofs/expedition-awning-vS6N5cNd/orders.webp) and the [ferry follow-up](proofs/expedition-awning-vS6N5cNd/paid.webp). [Flax tracking](EXPEDITION_PROGRESS.md#december-17--finding-flax-for-tess) checked from harvest through weaving, including occupied beds, partial supplies and reload.
- [x] Walk all 18 fellowship routes from fresh solo starts with explicit ground input and local interactions. Check turn-in, [contract bonuses and original payments](proofs/expedition-guides-mbyU0QDL/bren.webp) after recent history clears and after loading older saves.
- [x] List all nine optional guide offers in the journal. [Preview both supplies and pin a guide](proofs/expedition-offers-UaeXLneF/guides.webp) before choosing a route in person. Restore the Vale pin on return and confirm completed entries show the original payout.
- [x] Keep [paused guide quests in Active](proofs/expedition-resume-D6PHKIhZ/escort.webp). [Click the guide for current directions](EXPEDITION_PROGRESS.md#december-22--clicking-a-waiting-guide). [Find the guide where you paused](EXPEDITION_PROGRESS.md#december-20--finding-a-paused-guide) after returning with a party. Resume the tracker and preserve [parcel recovery and unpaid turn-ins](proofs/expedition-resume-D6PHKIhZ/parcel.webp) through reloads.
- [x] Give all nine guides a [longer gathering route](proofs/expedition-supplies-JZC8S8Ed/routes.webp) and a shorter alternative. Check [manual pickup](proofs/expedition-supplies-JZC8S8Ed/quay.webp), either collection order, interruption, save recovery and payment.
- [x] Let players [switch between both quest supplies](proofs/expedition-bearings-sNkoslgm/map.webp) without moving. Keep unexplored alternatives off the map and remember the selected supply on reload.
- [x] Show [local patrol and species quotas](proofs/expedition-targets-zeNbaNAz/patrol.webp) on eligible selected enemies. Keep travel manual and respect hidden objectives.
- [x] Distinguish [quest drops](proofs/expedition-nettle-SWMjwKcP/target.webp) from kill credit and [identify the item](proofs/expedition-nettle-SWMjwKcP/pickup.webp) in the loot window before pickup.
- [x] Mark [needed drops in the world](proofs/expedition-loot-uJmMmlch/touch.webp) and prioritize reachable quest loot without changing explicit picks or cycling order.
- [x] Compare fixed patrol levels on [explored district tabs](proofs/expedition-districts-2lojWQVM/survey.webp) and [coach routes](proofs/expedition-districts-2lojWQVM/coach.webp) before choosing to travel.
- [x] Keep [district previews](proofs/expedition-preview-tVYP07Rc/desktop.webp) read-only and let [touch players](proofs/expedition-preview-tVYP07Rc/touch.webp) return to their local chart without traveling.
- [x] Walk all 38 founder starts and a fresh company through four Far Roads stories, their hunts, caches and Sunwash with local interaction checks. Resume nine distinct archived starter checkpoints.
- [x] Show [recovery progress](proofs/expedition-reed-eIhIMupJ/native.webp) on local Far Roads patrols and label the resulting quest item until pickup.
- [x] Check all 27 contract routes at their fixed tiers and show [actual roster bonuses](proofs/expedition-bonus-rrPTepqD/browser.webp), including Tempest and the artifact cap.
- [x] Preview the fitted gear, recipient and wear level in the [quest journal](proofs/expedition-prize-j6X107Z1/portrait.webp). Match [shortcuts](proofs/expedition-prize-j6X107Z1/crossing-web.webp) and [packet boats](proofs/expedition-prize-j6X107Z1/river-mac.webp) to their travel rewards on completion.
- [x] Require both wheat plots for Kit’s nine sheaves. Check [cut rows and stubble](proofs/expedition-wheat-pDIU7DmE/native.webp), depletion, interrupted work, saved stock and tracker handoff.
- [x] Keep the spared survey site visible after turn-in for Kest and Sol. [All six outcomes](proofs/expedition-roost-PxrtIqRe/stations.webp)
- [x] Preview [rare hunt costs, levels and paid leads](proofs/expedition-homecoming-HfyfMcG8/hunts.webp) before travel. Verify [both survey homecomings](proofs/expedition-homecoming-HfyfMcG8/return.webp) with full parties after recruitment and reload.
- [x] Keep [rare hunt leads](proofs/expedition-trophy-Q1ViorDE/pin.webp) local to the visit and [recover unclaimed trophies](proofs/expedition-trophy-Q1ViorDE/return.webp) after a return to camp and reload. Verify all nine homelands and preserve Vale pins.
- [x] Extend [hunt tracking from Crafting](proofs/expedition-quarry-y663pG6g/craft.webp) to both Vale quarries and three Far Roads quarries. Verify [crossings, search grounds and trophy recovery](proofs/expedition-quarry-y663pG6g/route.webp).
- [x] Give Old Tor’s [level 3 lamp quest](proofs/expedition-abbey-C7JH4vpV/web.webp) two fresh sources. Check the solo route from level 1, both harvest orders, loot, mid-quest reload and [older single-sprig orders](proofs/expedition-abbey-C7JH4vpV/old.webp).
- [x] Mark the [actual unclaimed quest item](proofs/expedition-unclaimed-qRj2Qs7B/click.webp) in the current district. Check twelve companion deliveries, both nettle quests and four Far Roads recovery routes. Preserve travel directions abroad and [remove the marker on item pickup](proofs/expedition-unclaimed-qRj2Qs7B/item.webp).
- [x] Show [road patrol warnings](EXPEDITION_PROGRESS.md#december-17--patrol-warnings-at-turn-in) before choosing a follow-up. Check level 2 through 4 and preserve optional tracking.
- [x] Let players choose between [all three leads after The night watch](proofs/expedition-fork-54KhzHPp/roads.webp). Save and resume a lead before acceptance and walk the solo drover and quarry contracts through The second toll.
- [x] Compare solo and recruited routes to [the Queen and Vesper](EXPEDITION_PROGRESS.md#december-16--preparing-for-the-queen-and-vesper). Recommend missing roles for all five quests involving these bosses while preserving solo attempts.
- [x] Route old quest commands through the resident’s conversation and verify [explicit acceptance and payment](EXPEDITION_PROGRESS.md#december-16--elins-hand-in) on archived Elin saves, the Vale campaign, homecomings and the first companion route.
- [x] Exclude all 18 companion keepsake choices from bulk sale and salvage. [Extend protection to homecoming heirlooms and starter errands.](EXPEDITION_PROGRESS.md#december-19--keeping-the-first-rewards) Verify [individual sale review](proofs/expedition-candlefen-E1r8XyKd/sale.webp) remains available.
- [x] Give each companion finale a named trinket and a choice of stats. [Both paths through all nine stories](EXPEDITION_PROGRESS.md#december-16--companion-keepsakes) reached Black Flood. Verify selected gear by mouse, touch and keyboard, including a mailed item after reload.
- [x] Match the nine companion trinkets to individual inventory icons and [worn models on Mac and Chrome](EXPEDITION_PROGRESS.md#december-16--nine-belt-trinkets). Preserve old trinkets and normal role medals.
- [x] Preview the exact gear roll and wearer at [Senn and nine homeland contract hosts](EXPEDITION_PROGRESS.md#december-16--reading-the-reward-before-claiming). Check roster changes, extra supplies and portrait layout.
- [x] Verify the Ninth Lock approach on foot across 60 layouts. Give unlearned regional techniques [directions at the workshop](proofs/expedition-turnin-5vgwOUHF/workshop.webp) and let players [read the clue at the entrance](proofs/expedition-turnin-5vgwOUHF/clue.webp).
- [x] Match turn-in icons to the equipment slot, material or named keepsake. Show both [available affixes](proofs/expedition-prizes-Rm4rwajG/journal-web.webp) in the journal and verify [touch selection](proofs/expedition-prizes-Rm4rwajG/selected.webp) before payment.
- [x] Support [one-time loot collection](proofs/expedition-quickloot-feP3y2uH/both.webp) without changing Auto-loot. Compare [three pickup strategies on the same campaign](EXPEDITION_PROGRESS.md#december-16--one-pile-at-a-time) through all workshop tools and third contracts.
- [x] Require a field investigation after collecting supplies for each of the 18 companion openings. Check [the depleted mint bed](proofs/expedition-inquiries-CR3qkcVL/mac-before.webp), [the finding](proofs/expedition-inquiries-CR3qkcVL/web-found.webp) and the saved hand-in.
- [x] Require fresh, local evidence for all 22 companion delivery quests. Compare [both pledges for every founder](EXPEDITION_PROGRESS.md#december-16--the-road-to-old-tor) solo and with journal advice. Check both full pledge routes through Black Flood.
- [x] Offer trained gatherers a local hunt during cooldowns. Prioritize existing drops, the pinned job and the earlier return. Compare [54 fresh starts](EXPEDITION_PROGRESS.md#december-16--harvest-and-hunt) across both pledges.
- [x] Keep [Honeyhill](proofs/expedition-honeyhill-C8csmP5r/mac-empty.webp) visible between harvests and show the [active hive](proofs/expedition-honeyhill-C8csmP5r/web-full.webp) at the existing interaction point.
- [x] Require local examination at all 26 wayside clues. Preserve partial sets, correct answers and trade bonuses. Check [keyboard](proofs/expedition-examine-7iJMsRP8/mac-before.webp), [journal](proofs/expedition-examine-7iJMsRP8/web-inside.webp), [mouse](proofs/expedition-examine-7iJMsRP8/shoal.webp) and [touch](proofs/expedition-examine-7iJMsRP8/touch-before.webp).
- [x] Guide the three Vale and five companion crafting orders through missing materials, practice, crafting or commission and local return. Check the [shop](proofs/expedition-orders-TkSQOSjW/shop-after.webp) and [kitchen](proofs/expedition-orders-TkSQOSjW/web-station.webp) with the quest tracked.
- [x] Walk [all 38 starting combinations](EXPEDITION_PROGRESS.md#december-16--local-recruitment-and-quest-travel) as both founders and recruits. Check the return to camp after reloading.
- [x] Keep [Mira and Rook in command](EXPEDITION_PROGRESS.md#december-17--starting-with-a-healer-or-damage-dealer) through recruitment, reloading and the first guardian.
- [x] Let the tracker offer [nearby work and deliveries](EXPEDITION_PROGRESS.md#december-16--working-from-the-tracker) and show the map outside interaction range. Check all four bakery actions on Mac and Chrome.
- [x] Show [personal training and remaining mastery](EXPEDITION_PROGRESS.md#december-16--training-on-quest-receipts) when the party earns different amounts. Check the saved receipt and a portrait touch acceptance.
- [x] Complete [every companion opening](EXPEDITION_PROGRESS.md#december-16--supplies-without-a-trade) without buying quest materials or learning a primary profession. Check shop and gathering alternatives.
- [x] Mark three supply patrols with [local cargo](EXPEDITION_PROGRESS.md#december-16--signs-of-a-lost-shipment) and compare the scenery on Metal and WebGL.
- [x] Check [homeland training previews](EXPEDITION_PROGRESS.md#december-16--homeland-training-previews) against personal and company payments at Kit and Bren.
- [x] Verify first [homecoming rewards](EXPEDITION_PROGRESS.md#december-16--first-homecoming) on all 38 founder routes and [champion loot](EXPEDITION_PROGRESS.md#december-16--champion-pouches-after-reinforcements) across all nine contract regions. [Wearing the first heirloom after a reload](EXPEDITION_PROGRESS.md#december-20--wearing-the-first-heirloom-after-a-reload).
- [x] Show the exact heirloom and stat changes at [homecoming](EXPEDITION_PROGRESS.md#december-16--return-to-camp), keep Escape reversible and let the first movement input work on return.
- [x] Track [nearby flowers and trees](EXPEDITION_PROGRESS.md#december-17--nearby-flowers-and-trees) through pollen collection and refilling, including visits out of order.
- [x] Track [out-of-order bread deliveries](EXPEDITION_PROGRESS.md#december-17--out-of-order-bread-deliveries) at the island the player chose and keep delivery progress visible during preparation.
- [x] Make [Kit’s bakery directions](EXPEDITION_PROGRESS.md#december-17--kits-bakery-directions) follow the work and verify the first three cuts in Chrome.
- [x] Give [starter quest markers](EXPEDITION_PROGRESS.md#december-17--starter-quest-markers) a separate click target and distinct offer, progress and turn-in states. [Keep untracked offers visible](EXPEDITION_PROGRESS.md#december-22--finding-an-untracked-story-offer).
- [x] Dismiss the tutorial on [first quest acceptance](EXPEDITION_PROGRESS.md#december-17--first-quest-acceptance) and recover older saves that still prompt the player to find a quest giver.
- [x] Match the [first Vale offer](EXPEDITION_PROGRESS.md#december-16--first-vale-leads) in the tracker and at the quest giver after returning from a level 2 starter story.
- [x] Match district kill messages to the [pinned supply quest or hunt](EXPEDITION_PROGRESS.md#december-16--shared-patrol-credit). Preserve credit, XP and loot with tracking hidden.
- [x] Keep [quest captions clear of the tracker](EXPEDITION_PROGRESS.md#december-17--quest-captions) and preserve the marker when the name cannot fit.
- [x] Show [local kill credit](EXPEDITION_PROGRESS.md#december-16--patrol-credit-after-combat) for split patrols, respect hidden tracking and direct players to the remaining ground or the quest giver.
- [x] Show [when an early kill returns](proofs/expedition-early-Vj4DgynT/README.md) in every starter story. Preserve loot, require a fresh kill and distinguish object inspection from conversation.
- [x] Show [guardian rewards](proofs/expedition-rescue-CKsWmxdt/README.md) for both resolutions in all nine starter campaigns. Preview rescue XP and distinguish guided completion from earned mastery.
- [x] [Direct a heal](EXPEDITION_PROGRESS.md#december-17--choosing-a-patient) from party portraits or the keyboard without switching heroes. Check the forecast and cast through a leadership change. [Choosing a heal](EXPEDITION_PROGRESS.md#december-21--choosing-a-heal). [Reading the next basic heal](EXPEDITION_PROGRESS.md#december-20--reading-the-next-basic-heal)
- [x] [Compare reserve heroes before swapping](EXPEDITION_PROGRESS.md#december-17--comparing-reserve-heroes) and verify predicted health, power, armor and order mode against the resulting lineup.
- [x] [Show where a new recruit went](EXPEDITION_PROGRESS.md#december-17--where-a-new-recruit-went) at camp, keep the notice across reloads and open that hero’s roster entry without changing the party. [Review an open role and keep both heroes](EXPEDITION_PROGRESS.md#december-19--keeping-both-heroes-after-homecoming) confirmed by mouse and touch. [Brin returns to a veteran company](EXPEDITION_PROGRESS.md#december-20--brin-returns-to-a-veteran-company).
- [x] [Award solo story training to the recruit](proofs/expedition-training-1HV0roDe/README.md) even when the home party is full. Check the preview, journal and repeat turn-in after reload.
- [x] [Keep the chosen path in the journal](proofs/expedition-promise-jgmxMcYe/README.md) through fieldwork, guardian encounters and second chances. Keep the next action independent of the preview.
- [x] [Preserve an accepted companion opening](proofs/expedition-replay-lsdGj09V/README.md) if a player makes their first pledge during a replay. Check partial delivery, legacy progress, reload and completion.
- [x] Require a local conversation before choosing a guide route. [Guide opt-in](EXPEDITION_PROGRESS.md#december-17--local-guide-conversations) covered all nine origins and both routes per guide. [Walking up and stepping away](EXPEDITION_PROGRESS.md#december-17--stepping-away-from-a-guide) checks distance and stale replies at both acceptance and payout.
- [x] Require an active conversation for permanent pledges, guardian decisions and vow hearings. [Dismiss and reopen a pledge](EXPEDITION_PROGRESS.md#december-17--closing-a-story-choice) and reject late replies across all nine origins.
- [x] Reopen [resident lessons on return visits](EXPEDITION_PROGRESS.md#december-17--returning-to-a-teacher) across all nine origins. Keep first-time rewards in the original conversation. Preserve pending recruitment across reloads and require a fresh conversation to confirm it.
- [x] Keep an [unanswered choice visible](EXPEDITION_PROGRESS.md#december-17--finding-an-unanswered-choice) at its original site without changing the tracked quest. Remove the marker once the player decides. Check all nine origins and play through mouse, keyboard and touch examples.
- [x] [Retain the last guardian decision on replay](EXPEDITION_PROGRESS.md#december-17--keeping-a-guardian-agreement) and change the contract bonus only on resolution.
- [x] Compare [trial and combat bonuses](EXPEDITION_PROGRESS.md#december-17--planning-a-guardian-encounter) before confirming a guardian approach. Verify dismissal, switching, the trial instructions and a single material bonus at contract turn-in in every homeland.
- [x] Let players [locate an unanswered decision from the journal](EXPEDITION_PROGRESS.md#december-17--finding-a-decision-on-the-map) while preserving the active objective and fog. Keep the selected contract bonus alongside later pledge evidence. [Review nearby options from the journal](EXPEDITION_PROGRESS.md#december-21--reopening-an-unanswered-choice).
- [x] Keep [all three Night Watch follow-ups](EXPEDITION_PROGRESS.md#december-17--three-roads-after-the-night-watch) available from the completed journal page. Check level ordering, mouse and touch without travel or acceptance.
- [x] Give [resource investigations](EXPEDITION_PROGRESS.md#december-17--search-districts) a district clue without exposing exact nodes or offering a blank map.
- [x] Report all three [vent and mirror states](EXPEDITION_PROGRESS.md#december-17--vents-and-mirrors) across reloads without giving away the solution.
- [x] Track [individual survey sites](EXPEDITION_PROGRESS.md#december-17--survey-journals) and surface the turn-in contact after scrolling through seed choices.
- [x] Show [the spared refuge and seed](EXPEDITION_PROGRESS.md#december-17--the-last-survey-choice) before committing to the second site, including after split visits and reloads.
- [x] [Show patrol levels](EXPEDITION_PROGRESS.md#december-17--patrol-levels) at both sites, [keep counts above rewards](EXPEDITION_PROGRESS.md#december-17--patrol-journal) and recommend an accessible fight first without requiring a particular order.
- [x] Connect the [active roster to the current Bond quest](EXPEDITION_PROGRESS.md#december-17--from-a-homeland-to-a-personal-quest), preserve the story and task for all 18 offers and link earlier chapters during a party swap.
- [x] Show [remaining stops and their story outcomes](EXPEDITION_PROGRESS.md#december-17--island-deliveries-and-unfinished-work) for Kit’s bread, Mira’s blooms and Oren’s trees across visits.
- [x] Keep [unfinished errands accessible from camp](EXPEDITION_PROGRESS.md#december-17--returning-to-unfinished-errands) without replacing the Vale pin. Check the preview and arrival objective across all nine homelands.
- [x] [Explain bakery handoffs and who takes each finished starter errand](EXPEDITION_PROGRESS.md#december-18--finding-the-next-delivery)
- [x] [Reopen starter errand gear from the original host](EXPEDITION_PROGRESS.md#december-17--returning-to-kit) and verify all 18 choices across reloads.
- [x] [Revisit an unresolved pledge or guardian decision from the tracker](EXPEDITION_PROGRESS.md#december-17--revisiting-decisions) without replacing the main objective, walking automatically or making a choice.
- [x] [Explain the council deadline](EXPEDITION_PROGRESS.md#december-17--council-deadlines) and preview rewards and rescue allies before committing. Warn before skipping the pledge.
- [x] [Start or resume a nearby trial from the tracker](EXPEDITION_PROGRESS.md#december-17--returning-to-a-trial) and retain move count and guide status.
- [x] [Identify the selected story enemy and contract wave](EXPEDITION_PROGRESS.md#december-17--the-first-fight) and verify the next objective after melee and ranged victories.
- [x] [Guide new players to the actual speaker or clue](EXPEDITION_PROGRESS.md#december-17--finding-the-first-clue) and wait for interaction range before suggesting F or touch.
- [x] [Connect the siblings’ homecoming to the saved crews](EXPEDITION_PROGRESS.md#december-17--ned-and-nell) and show hunting grounds when gathering is unavailable.
- [x] [Preserve the rescue count and unfinished task at the lift](EXPEDITION_PROGRESS.md#december-17--picking-up-the-rescue) and guide players through rejected answers at the Roll Call.
- [x] [Give the Iron Steward three distinct attacks](EXPEDITION_PROGRESS.md#december-17--the-steward-collects) with named warnings and ways to avoid losing mana.
- [x] [Preview pilot consequences before dispatch](EXPEDITION_PROGRESS.md#december-17--choosing-a-pilot) and keep the reward fixed across saved roster changes.
- [x] [Honor late pledges at the Ninth Lock](EXPEDITION_PROGRESS.md#december-18--late-pledges-at-the-ninth-lock) while preserving earlier errands and dispatched crews.
- [x] [Recover interrupted rescues at the Ninth Lock](EXPEDITION_PROGRESS.md#december-17--the-towline-and-the-winch) with a barge bearing and winch instructions after switching leaders or returning.
- [x] [Restore the Vale waterwheel](EXPEDITION_PROGRESS.md#december-17--water-on-the-paddles) after the first Queen victory, including returning saves.
- [x] [Give the Belfry Queen distinct phase attacks](EXPEDITION_PROGRESS.md#december-17--fighting-the-belfry-queen) with readable warnings and results on the first visit.
- [x] [Keep the speaker’s next offer in the conversation](EXPEDITION_PROGRESS.md#december-17--linn-and-the-stolen-lamp) without accepting it automatically.
- [x] [Guide the party through the shuffled vault](EXPEDITION_PROGRESS.md#december-17--a-chord-of-brass) and make both bell strikes and the door opening clear.
- [x] [Respect zero percent automatic healing during blast warnings](EXPEDITION_PROGRESS.md#december-20--healer-damage-during-warnings) after returning control to the tank.
- [x] [Show which companions will dodge](EXPEDITION_PROGRESS.md#december-26--who-will-dodge) during recruitment and in Party orders.
- [x] [Enable blast avoidance in new Normal profiles](EXPEDITION_PROGRESS.md#december-17--dodging-rockfall) and show the saved Dodge setting for both profiles in Party Orders.
- [x] [Let companions return fire against ranged attackers](EXPEDITION_PROGRESS.md#december-17--return-fire-at-slate-pass) while respecting the player’s threat settings and manual pursuit.
- [x] [Recover optional evidence from Copper Thieves](EXPEDITION_PROGRESS.md#december-17--evidence-on-the-ore-road) for additional pay and a different hand-in.
- [x] [Connect Vale side quests to unfinished stories](EXPEDITION_PROGRESS.md#december-17--the-cut-cable) with optional conversations and map pins that respect prerequisites.
- [x] [Use the same trained companion for a resource click and the nearby interaction prompt](EXPEDITION_PROGRESS.md#december-18--gathering-with-a-companion)
- [x] [Keep the selected resource ahead of nearby interactions after switching to a trained companion](EXPEDITION_PROGRESS.md#december-18--two-presses-for-river-mint)
- [x] [Preview the actual crop and timber amounts on shared woodland sites](EXPEDITION_PROGRESS.md#december-18--what-a-logger-collects)
- [x] [Show fallen wood where plants also yield timber](EXPEDITION_PROGRESS.md#december-18--fallen-wood-at-the-roots)
- [x] [Offer a trained companion for quest supplies and commissions](EXPEDITION_PROGRESS.md#december-17--a-sharper-edge) and keep gathering and forging under player control.
- [x] [Keep adventure cards and field guidance consistent](EXPEDITION_PROGRESS.md#december-17--the-next-quest-after-a-reload) ([save card layout](EXPEDITION_PROGRESS.md#december-21--quest-steps-on-save-cards)) through automatic recommendations, explicit pins and reopening a save.
- [x] [Review the party before changing class](EXPEDITION_PROGRESS.md#december-17--class-changes-at-camp) when someone would join or move to reserve. Show the next leader and any open roles.
- [x] [Restore an in-flight Recall after a leadership change](EXPEDITION_PROGRESS.md#december-17--recall-across-a-handoff) and prevent losing a paid cast when replacing its owner at camp.
- [x] [Resume unfinished recruitments from the roster](EXPEDITION_PROGRESS.md#december-17--returning-to-a-story) with a chapter recap. Prevent carrying timed parcels through camp while switching heroes. [Find pending decisions after camp](EXPEDITION_PROGRESS.md#december-21--finding-a-choice-after-camp).
- [x] [Cancel a portrait click when the ally falls, revives or needs a different rescue](EXPEDITION_PROGRESS.md#december-20--party-portraits-during-a-rescue). Keep ordinary handoffs responsive through damage.
- [x] [Show attackers on every party portrait](EXPEDITION_PROGRESS.md#december-17--party-attackers) and keep the open tooltip current through target changes and handoffs. · [Distant attackers](EXPEDITION_PROGRESS.md#december-23--reading-a-second-strike)
- [x] [Pick story objects using the placed mesh bounds](EXPEDITION_PROGRESS.md#december-17--story-object-clicks) with mouse and touch. Keep distant inspection manual.
- [x] [Start the first companion on automatic orders](EXPEDITION_PROGRESS.md#december-17--first-companion-orders) and preserve explicit hero orders during recruitment and handoff.
- [x] [Explain each pledge mistake and preserve recovery history](EXPEDITION_PROGRESS.md#december-17--pledge-consequences) across all nine origins. Verify Alden’s cistern repair, bell and return to camp.
- [x] [Keep town projects tracked through arrival](EXPEDITION_PROGRESS.md#december-17--town-hall-routes) and let F open the assignment while retaining ordinary conversation.
- [x] [Compare guardian rewards](EXPEDITION_PROGRESS.md#december-17--guardian-rewards) before choosing rescue or combat in all nine origin stories.
- [x] [Record discoveries and choices in the active story journal](EXPEDITION_PROGRESS.md#december-17--story-so-far) across all nine origins. Connect the cut rope to the floodgate, tower signals and rescue in Alden’s story.
- [x] [Protect trial mastery and flag dead ends](EXPEDITION_PROGRESS.md#december-17--trial-guidance-and-recovery) with keyboard and pointer checks on the millstone and trolley.
- [x] [Play through Elin’s first fight](EXPEDITION_PROGRESS.md#december-17--the-first-fight), preserve conversation distance at origin NPCs and show the narrative outcome of early patrols with tracking enabled.
- [x] [Connect starter errands to the opening story](EXPEDITION_PROGRESS.md#december-17--from-the-quay-to-the-mill) in conversation and journal while the first step is still available.
- [x] [Give Kit’s rewards distinct stats](EXPEDITION_PROGRESS.md#december-17--kits-reward-choice) and check both offers for every starting class and errand.
- [x] [Keep room to talk](EXPEDITION_PROGRESS.md#december-17--room-to-talk) at all nine starter errand hosts. Check ground clicks, direct interaction, keyboard movement and escape from overlapping saves.
- [x] [Inspect awarded gear from the NPC receipt](EXPEDITION_PROGRESS.md#december-17--from-reward-to-equipment) and verify the bag destination, overflow and separate equip action.
- [x] [Compare both keepsakes against the recipient’s current equipment](EXPEDITION_PROGRESS.md#december-17--comparing-keepsakes) in the journal and check the turn-in receipt.
- [x] [Carry each companion’s opening clue into the next chapter and ending](EXPEDITION_PROGRESS.md#december-17--a-clue-that-carries-through). Verify both openings for all nine companions, including reserve history.
- [x] [Limit downtime on repeated supply hunts](EXPEDITION_PROGRESS.md#december-17--hunting-for-supplies) while requiring each pickup and preserving the final patrol timer.
- [x] [Keep the free quest route visible](EXPEDITION_PROGRESS.md#december-17--when-the-purse-runs-short) when a companion’s remaining supplies cost more than the party has.
- [x] [Explain Manual and Auto](EXPEDITION_PROGRESS.md#december-17--companion-skills) and verify the player can automate one companion independently.
- [x] [Keep automatic orders through recruitment](EXPEDITION_PROGRESS.md#december-17--auto-orders-after-recruitment), reserve swaps and class changes while honoring saved manual and custom orders.
- [x] Compare [defensive skill timing across all nine homeland hunts](EXPEDITION_PROGRESS.md#december-17--countering-homeland-rares) with matched level-five and level-six parties.
- [x] [Resume paid hunts and recover unclaimed trophies](EXPEDITION_PROGRESS.md#december-17--returning-for-a-trophy) without paying again, revealing terrain or collecting remotely. [Resume from Homelands](EXPEDITION_PROGRESS.md#december-23--resume-a-paid-hunt) after saving at the bench or before looting.
- [x] [Warn before all 18 timed guide runs](EXPEDITION_PROGRESS.md#december-17--grain-or-iron) and give each missed deadline a recovery action tied to its story. Test restarting each route and inspect the grain route in Chrome.
- [x] [Restart all 18 timed routes from their workbenches](EXPEDITION_PROGRESS.md#december-18--guide-workbenches) using mouse and simulated touch. Keep guides clear of the pickup and retry messages clear of the countdown.
- [x] [Preserve movement and unrelated interactions when a delivery expires](EXPEDITION_PROGRESS.md#december-18--missed-deliveries). Clear only the stale delivery order.
- [x] [Keep each guide story’s final action and lasting outcome visible](EXPEDITION_PROGRESS.md#december-18--guide-endings) at reward time and in later conversations and completed journal entries.
- [x] [Carry guide choices into later contract conversations](EXPEDITION_PROGRESS.md#december-18--news-from-home). Match supply quantities in previews, active objectives, receipts and inventory across all 18 choices.
- [ ] Approach the workbenches in motion on native Mac and physical tablets. Check visibility near slopes and buildings and tap in portrait orientation. [Nine native approaches and Sol in portrait](EXPEDITION_PROGRESS.md#december-23--steering-and-supply-benches) passed at close range. [Tracker clearance and approach hints](EXPEDITION_PROGRESS.md#december-23--reading-the-wick-in-portrait) passed in portrait Chrome. Verify movement and tapping on physical tablets.
- [x] [Keep the guide objective separate](EXPEDITION_PROGRESS.md#december-17--pausing-an-escort) from origin decisions and restore the earlier side quest pin when the guide pauses. Verify both decision points in all nine regions.
- [x] [Resume unfinished guide quests from camp](EXPEDITION_PROGRESS.md#december-17--returning-to-a-guide) even after recruitment. Verify a saved turn-in and party restoration in all nine homelands.
- [x] [Carry kept pledges into all nine homecomings and acknowledge early boss victories](EXPEDITION_PROGRESS.md#december-18--what-changed-before-the-quest) through turn-in and the completed journal.
- [x] [Protect pending contract rewards from Recall and show the effect of each guardian decision at homecoming.](EXPEDITION_PROGRESS.md#december-18--guardian-choices-and-contract-rewards)
- [x] [Review the payout in the journal and confirm abandonment before leaving through the gate or journal.](EXPEDITION_PROGRESS.md#december-18--leaving-a-contract) [Out-of-combat Recall](EXPEDITION_PROGRESS.md#december-19--recalling-a-party-during-a-contract) also asks before ending the run.
- [x] [Open awarded gear from recent journal receipts, including items routed into personal bags.](EXPEDITION_PROGRESS.md#december-18--finding-awarded-gear)
- [x] [Show pledge practice, link it to the correct hero’s profession and preview saved progress before enrollment.](EXPEDITION_PROGRESS.md#december-18--pledge-practice)
- [x] [Give early smiths a manual iron route and track supplies alongside a quest through crafting and equipping.](EXPEDITION_PROGRESS.md#december-18--first-forge-trip)
- [x] [Let a crafter keep a personal batch while an order is open](EXPEDITION_PROGRESS.md#december-18--a-blade-for-alden) without granting delivery credit or consuming the same materials twice.
- [x] [Choose a nearby source for crafting orders](EXPEDITION_PROGRESS.md#december-18--roadside-iron-for-linn) by travel and refill time while keeping gathering manual.
- [x] [Recover side quest leads from the completed journal](EXPEDITION_PROGRESS.md#december-18--following-the-brass) after leaving the conversation or reloading. Keep acceptance and movement manual.
- [x] [Retire old quest-only drops after hand-in and reload](EXPEDITION_PROGRESS.md#december-18--reserved-sage) while keeping ordinary items and gold on the body.
- [x] [Make discoveries optional loot in all six companion patrols](EXPEDITION_PROGRESS.md#december-18--the-kitchen-ledger) with a different hand-in, a bonus and a lead in the next chapter where one remains.
- [x] [Locate optional clues after a patrol](EXPEDITION_PROGRESS.md#december-18--tracking-unclaimed-clues) without redirecting the hand-in or collecting anything automatically.
- [x] [Put the story before gear comparisons in the journal](EXPEDITION_PROGRESS.md#december-18--reading-a-quest-offer) and keep the selection visible when rotating the display.
- [x] [Read the watch seals](EXPEDITION_PROGRESS.md#december-18--the-missing-payroll) in any order, including opened chests. Preserve discoveries and give Tor a response to the final clue.
- [x] [Keep guardian rescues and the journal in sync when leaving and resuming a hero story.](EXPEDITION_PROGRESS.md#december-18--returning-to-a-rescue)
- [x] [Mark the council speaker when all pledge evidence is ready.](EXPEDITION_PROGRESS.md#december-18--reporting-the-evidence)
- [x] [Keep late pledge previews consistent with Ninth Lock dispatches.](EXPEDITION_PROGRESS.md#december-18--crews-already-underway)
- [x] [Show practice earned from pledges and what a second chance pays.](EXPEDITION_PROGRESS.md#december-18--practice-earned-from-a-pledge)
- [x] [Keep Tor’s clues in the completed journal after reload.](EXPEDITION_PROGRESS.md#december-18--the-watch-ledger)
- [x] [Show the actual bag cost before handing supplies to a quest giver.](EXPEDITION_PROGRESS.md#december-18--supplies-at-handoff)
- [x] [Keep renamed heroes consistent through companion endings.](EXPEDITION_PROGRESS.md#december-18--a-founders-chosen-name)
- [x] [Locate unclaimed evidence at turn-in and make the choice to skip it explicit.](EXPEDITION_PROGRESS.md#december-18--optional-clues-at-turn-in)
- [x] [Protect materials needed by companions at camp when suggesting sales and pricing bulk offers.](EXPEDITION_PROGRESS.md#december-18--supplies-for-a-reserve-hero)
- [x] [Protect other quest ingredients during bulk crafting and open the selected quest recipe at its workbench.](EXPEDITION_PROGRESS.md#december-18--the-ferrymans-patch)
- [x] [Give Elin’s three leads distinct voices and show each reply in the journal](EXPEDITION_PROGRESS.md#december-18--three-letters-from-the-vale)
- [x] [Direct unfinished patrols toward nearby live enemies during respawns](EXPEDITION_PROGRESS.md#december-18--a-live-patrol-on-the-ore-road)
- [x] [Warn of the Queen’s level at the door and teach each attack through the bell that triggers it](EXPEDITION_PROGRESS.md#december-18--reading-the-bells-before-the-queen)
- [x] [Warn before leaving boss loot behind and show when each boss will return](EXPEDITION_PROGRESS.md#december-18--returning-for-boss-loot) · [Before leaving the battlefield](EXPEDITION_PROGRESS.md#december-20--before-leaving-the-battlefield)
- [x] [Let players discover Vesper’s history and counters by reading the three Amber Court trees](EXPEDITION_PROGRESS.md#december-18--tors-daughter-and-the-orchard-trees)
- [x] [Replace stale instructions on the way back from seven patrols and four dungeon quests](EXPEDITION_PROGRESS.md#december-18--returning-from-the-belfry)
- [x] [Offer banner tracking at the Queen’s handoff and the Ninth Lock lift](EXPEDITION_PROGRESS.md#december-18--recruiting-for-the-ninth-lock)
- [x] [Show later boat requirements and remaining pilot matches before dispatch](EXPEDITION_PROGRESS.md#december-18--planning-the-three-crossings)
- [x] [Record the dispatched pilot, pledged crew, aid, dock supplies and escort consequences in the Ninth Lock journal](EXPEDITION_PROGRESS.md#december-18--keeping-track-of-the-rescue)
- [x] [Explain missing ingredients and depleted beds when a player clicks nearby starter workstations](EXPEDITION_PROGRESS.md#december-18--hints-at-starter-workstations)
- [x] [Let players choose the next delivery or gathering stop in Alden, Mira and Oren’s journals](EXPEDITION_PROGRESS.md#december-18--choosing-the-next-island)
- [x] [Choose a patrol camp by level and remaining kills, or resume suggested directions.](EXPEDITION_PROGRESS.md#december-18--choosing-a-patrol-camp)
- [x] [Choose which rescued crew helps with the Queen by ringing Dawn or Dusk first](EXPEDITION_PROGRESS.md#december-18--the-first-bell)
- [x] [Let players track either bell before committing to a rescue](EXPEDITION_PROGRESS.md#december-18--vault-directions)
- [x] [Keep healers and ranged attackers in range when dodging and restore formation after impact](EXPEDITION_PROGRESS.md#december-18--ranged-companions-under-fire)
- [x] [Give automatic tanks a healer-first target priority and let players pin or edit it](EXPEDITION_PROGRESS.md#december-18--protect-party)
- [x] [Show separate companion targets and keep melee attacks facing the recipient through contact](EXPEDITION_PROGRESS.md#december-18--companion-target-markers)
- [x] [Keep carving clues through turn-in and give the early Amber Court route a distinct discovery](EXPEDITION_PROGRESS.md#december-18--tor-and-the-yew)
- [x] [Prepare a discovered carving and use its lesson to stun Vesper](EXPEDITION_PROGRESS.md#december-18--lessons-from-the-carvings)
- [x] [Track an unread carving without replacing the prepared lesson or starting travel](EXPEDITION_PROGRESS.md#december-18--finding-missed-carvings)
- [x] [Prioritize a lethal cast over an earlier survivable hit when the tank has one interrupt](EXPEDITION_PROGRESS.md#december-18--interrupting-a-lethal-cast)
- [x] [Steer emergency dodges away from idle patrols when time allows](EXPEDITION_PROGRESS.md#december-18--dodging-near-a-patrol)
- [x] [Keep ranged companions clear of unselected patrols when a safe firing lane exists](EXPEDITION_PROGRESS.md#december-18--changing-leaders-near-a-patrol)
- [x] [Place companions in formation on arrival by ferry and coach](EXPEDITION_PROGRESS.md#december-18--arriving-together) [Check coach purchases with mouse and touch](EXPEDITION_PROGRESS.md#december-19--paying-for-the-coach).
- [x] [Allow explicit travel from the tracker at an unlocked crossing](EXPEDITION_PROGRESS.md#december-18--boarding-at-the-crossing)
- [x] [Show the return crossing before distant Vale objectives](EXPEDITION_PROGRESS.md#december-18--finding-the-return-ferry)
- [x] [Reward returning the stolen toll seal with lower coach fares](EXPEDITION_PROGRESS.md#december-18--the-price-of-the-second-toll)
- [x] [Retain collected evidence in completed patrol entries](EXPEDITION_PROGRESS.md#december-18--evidence-after-turn-in)
- [x] [Show story clues when collecting patrol evidence](EXPEDITION_PROGRESS.md#december-18--reading-evidence-on-pickup)
- [x] [Select an enemy directly by its raised name](EXPEDITION_PROGRESS.md#december-18--picking-stacked-enemies)
- [x] [Separate overlapping enemy names while keeping the target marker and cast warnings readable](EXPEDITION_PROGRESS.md#december-18--crowded-enemy-names)
- [x] [Apply threat to follow-up damage and honor companion limits when choosing extra targets](EXPEDITION_PROGRESS.md#december-18--threat-from-follow-up-attacks)
- [x] [Flag the next lethal marked strike on the party frame until healing or movement changes the risk](EXPEDITION_PROGRESS.md#december-18--lethal-impact-warnings)
- [x] [Prevent a lethal marked hit with a companion’s basic heal while Mend is unavailable](EXPEDITION_PROGRESS.md#december-18--basic-heal-rescue)
- [x] [Use Mend or Intercede to prevent a knockout when the next marked strike would be lethal](EXPEDITION_PROGRESS.md#december-18--healing-before-impact)
- [x] [Keep Amber Court journal actions from blocking homeland trainers](EXPEDITION_PROGRESS.md#december-18--restoring-homeland-training)
- [x] [Open a new companion’s saved orders from the welcome card and keep recruitment visible over recipe pins](EXPEDITION_PROGRESS.md#december-18--orders-on-recruitment)
- [x] [Bring a companion back from the Bonds tab without replaying their origin](EXPEDITION_PROGRESS.md#december-18--resuming-a-companion-story)
- [x] [Preserve wounds and mana across roster changes, class changes and reloads](EXPEDITION_PROGRESS.md#december-18--reserve-health-and-mana)
- [x] [Recover stale Tide saves and keep caster effects and attack timers with the right heroes](EXPEDITION_PROGRESS.md#december-18--keeping-combat-effects-with-their-caster)
- [x] [Keep investigated clues and optional evidence in completed companion chapters, including in reserve](EXPEDITION_PROGRESS.md#december-18--brins-memorial-rubbing)
- [x] [Show optional clue locations from the journal independently of quest and recipe pins](EXPEDITION_PROGRESS.md#december-18--locating-an-overlooked-clue)
- [x] [Link available companion finales and regional quests for the same boss before departure](EXPEDITION_PROGRESS.md#december-18--shared-boss-hunts)
- [x] [Show who must rejoin for an accepted companion boss quest and link the swap preview](EXPEDITION_PROGRESS.md#december-18--reserve-boss-credit)
- [x] [Explain competing party slots before the Vesper fight and suggest a compatible class](EXPEDITION_PROGRESS.md#december-18--vesper-party-roles)
- [x] [Review a single sale that would leave an active or paused quest short of supplies](EXPEDITION_PROGRESS.md#december-18--quest-sale-review)
- [x] [Review single batches that would spend ingredients for an active or paused quest](EXPEDITION_PROGRESS.md#december-18--crafting-with-quest-supplies) · [Show joint costs before approval](EXPEDITION_PROGRESS.md#december-21--the-price-of-a-joint-craft)
- [x] [Keep Mira’s whispered name and the moths’ warning intact when starting Briarwell through Lume’s garden](EXPEDITION_PROGRESS.md#december-18--the-speckled-petals)
- [x] [Keep the accepted opening and the council’s question in Story so far without lengthening the roster recap](EXPEDITION_PROGRESS.md#december-18--remembering-the-first-clue)
- [x] [Read completed hero stories in Journal → Done and return to an active contract without abandoning it](EXPEDITION_PROGRESS.md#december-18--completed-hero-stories)
- [x] [Preserve the last completed story during a replay until the new homecoming](EXPEDITION_PROGRESS.md#december-18--keeping-the-last-ending) · [Remember the first delivery](EXPEDITION_PROGRESS.md#december-21--remembering-the-first-delivery).
- [x] [Count the remaining harvest, milling and baking after each bread delivery](EXPEDITION_PROGRESS.md#december-18--the-final-basket)
- [x] [Keep completed local quests and their outcomes readable away from home](EXPEDITION_PROGRESS.md#december-18--home-from-the-islands)
- [x] [Show the companion quest and level each pledge leads to, including the fallback and locked outcomes](EXPEDITION_PROGRESS.md#december-18--before-the-pledge)
- [x] [Name fallen heroes before a replacement or contract departure and preserve the booking through recovery](EXPEDITION_PROGRESS.md#december-18--recover-before-departure)
- [x] [Count down incoming waves and explain who guardians mark and when Aftershock can trigger](EXPEDITION_PROGRESS.md#december-18--the-second-flight)
- [x] [Recover at the local graveyard after a contract wipe without losing the current wave](EXPEDITION_PROGRESS.md#december-18--retrying-a-contract)
- [x] [Recover during both voyages and keep the crew’s assignment](EXPEDITION_PROGRESS.md#december-18--back-to-the-ford)
- [x] [Replay Crownwater through the Archivist, both recovery choices and final payment](EXPEDITION_PROGRESS.md#december-18--the-archivist-after-a-wipe)
- [x] [Show compass activation at the archive and separate the return voyage offer from departure](EXPEDITION_PROGRESS.md#december-18--the-compass-points-home)
- [x] [Compare the return rings against the wearer’s equipment and retry the Nameless Pilot](EXPEDITION_PROGRESS.md#december-18--rings-on-the-return-voyage)
- [x] [Give High Water and Black Flood distinct stories and a permanent ending](EXPEDITION_PROGRESS.md#december-18--counting-the-pilot-home)
- [x] [Count guards and show what to do after a voyage fight](EXPEDITION_PROGRESS.md#december-18--after-the-ward-breaks)
- [x] [Bring the rescued Pilot and tenth bell into the playable finale](EXPEDITION_PROGRESS.md#december-18--edrin-walks-to-the-landing)
- [x] [Direct Sunwash ferries for Candlefen and Hartwood quests](EXPEDITION_PROGRESS.md#december-18--fens-return-ferries)
- [x] [Preserve the next quest action across a camp break](EXPEDITION_PROGRESS.md#december-18--leaving-and-resuming-a-rescue)
- [x] [Keep heroes separate on rescue departures, checkpoints, return to camp and unlocked crossings](EXPEDITION_PROGRESS.md#december-18--party-spacing-at-landings)
- [x] [Explain the recommended companion’s role and how to recruit them](EXPEDITION_PROGRESS.md#december-18--a-first-companion)
- [x] [Try a new companion and switch back from the camp review](EXPEDITION_PROGRESS.md#december-18--control-a-new-recruit)
- [x] [Preview a reserve hero’s alternative class and join without replacing the leader](EXPEDITION_PROGRESS.md#december-18--a-reserve-hero-fills-an-open-role)
- [x] [Show what a roster swap pauses and resume a companion quest with its tracking intact](EXPEDITION_PROGRESS.md#december-18--returning-to-a-companion-quest)
- [x] [Restore the shorter supply wait when a companion rejoins](EXPEDITION_PROGRESS.md#december-18--returning-to-silver-saddle)
- [x] [Show companion supply totals on pickup and landmark clues for inspections](EXPEDITION_PROGRESS.md#december-18--from-ore-to-the-memorial)
- [x] [Offer local inspection on the tracker and verify continuous travel from the last ore to Linn](EXPEDITION_PROGRESS.md#december-18--at-the-silver-vein)
- [x] [Keep the chosen story after collecting evidence and resume only unfinished patrols](EXPEDITION_PROGRESS.md#december-18--the-bell-and-the-memorial)
- [x] [Update Brin, Rook and Vara’s boss missions after puzzle progress and give each a personal return scene](EXPEDITION_PROGRESS.md#december-18--returning-to-the-belfry)
- [x] [Prioritize the pinned turn-in and identify companion chapters in shared conversations](EXPEDITION_PROGRESS.md#december-18--two-keepsakes-at-old-tor)
- [x] [Show incompatible gear and bag capacity before a class switch](EXPEDITION_PROGRESS.md#december-18--review-gear-before-changing-class)
- [x] [Restore patrol timers when the company returns](EXPEDITION_PROGRESS.md#december-18--returning-to-unfinished-patrols)
- [x] [Keep accepted errands in the journal before the first story chapter](EXPEDITION_PROGRESS.md#december-18--back-to-west-wheat)
- [x] [Resume or claim a paused guide quest directly from the NPC](EXPEDITION_PROGRESS.md#december-18--meeting-a-paused-guide)
- [x] [Give all 18 guide decisions a follow-up conversation on party visits](EXPEDITION_PROGRESS.md#december-18--what-the-guides-remember)
- [x] [Review the bonus hero and replace a party member from Contracts](EXPEDITION_PROGRESS.md#december-18--choosing-the-contract-party)
- [x] [Separate unaccepted errand rewards from saved recruit previews](EXPEDITION_PROGRESS.md#december-18--company-and-recruit-xp)
- [x] [Give each of nine contracts a second and third story tied to its earlier outcome](EXPEDITION_PROGRESS.md#december-18--returning-to-the-orchard)
- [x] [Claim completed solo guide work during party visits without starting a replay](EXPEDITION_PROGRESS.md#december-18--collecting-a-guide-reward-together)
- [x] [Keep the chosen guide on the arrival panel and tracker through turn-in](EXPEDITION_PROGRESS.md#december-18--from-camp-to-lockhand-bren)
- [x] [Remember requested clues through reload until the next attempt](EXPEDITION_PROGRESS.md#december-18--one-puzzle-hint-at-a-time) · [Reading the switches and keeping the clue](EXPEDITION_PROGRESS.md#december-20--reading-the-switches-and-keeping-the-clue)
- [x] [Explain active and reserve roles before starting and flag collected rewards on replay](EXPEDITION_PROGRESS.md#december-18--recruitment-at-the-opening-offer)
- [x] [Preview a reserve companion’s next quest and make joining the primary action](EXPEDITION_PROGRESS.md#december-18--a-companions-next-quest)
- [x] [Show turn-in status and the returning hero’s rewards for paused companion stories](EXPEDITION_PROGRESS.md#december-18--rewards-while-a-companion-waits)
- [x] [Keep the loot shortcut tied to its prompt and cancel the walk with Escape](EXPEDITION_PROGRESS.md#december-18--stop-on-reaching-loot)
- [x] [Let Tab inspect without pulling from weapon range and prompt for an attack](EXPEDITION_PROGRESS.md#december-18--scout-before-the-pull)
- [x] [Highlight nearby enemies that may join a pull](EXPEDITION_PROGRESS.md#december-18--read-a-patrol)
- [x] [Offer the first story objective when a starter errand ends](EXPEDITION_PROGRESS.md#december-18--from-the-quay-to-the-wheel)
- [x] [Keep unfinished errands and home pins when accepting a starter story](EXPEDITION_PROGRESS.md#december-18--change-focus-at-the-opening)
- [x] [Preserve the story clue while collecting a defeated enemy’s loot](EXPEDITION_PROGRESS.md#december-18--read-the-clue-after-looting)
- [x] [Click a friendly guardian or its name and keep the rescue directions legible](EXPEDITION_PROGRESS.md#december-19--finding-a-friendly-guardian).
- [x] [Show board progress and unavailable moves in starter trials](EXPEDITION_PROGRESS.md#december-18--progress-in-the-starter-trials)
- [x] [Keep early number keys out of combat while a trial opens](EXPEDITION_PROGRESS.md#december-18--resume-with-fast-input)
- [x] [Separate the immediate objective from work promised after the guardian](EXPEDITION_PROGRESS.md#december-18--the-promise-and-the-next-task)
- [x] [Warn before a guardian victory closes the rescue route and show the story clue after combat](EXPEDITION_PROGRESS.md#december-18--before-fighting-the-guardian)
- [x] [Review a pledge answer before risking the reward](EXPEDITION_PROGRESS.md#december-18--review-the-evidence)
- [x] [Show gathering and restoration practice in recent rewards](EXPEDITION_PROGRESS.md#december-18--practice-from-story-work)
- [x] [Inspect a founder’s first heirloom before recruiting](EXPEDITION_PROGRESS.md#december-18--first-heirloom-at-camp)
- [x] [Guide two heroes to their missing party role after companion review](EXPEDITION_PROGRESS.md#december-18--last-party-slot)
- [x] [Track remaining enemies through casts and reinforcements without a selected target](EXPEDITION_PROGRESS.md#december-18--holding-the-sluice)
- [x] [Disturb silt and scatter cinders at foot and hoof contact](EXPEDITION_PROGRESS.md#december-19--footsteps-in-silt-and-ash)
- [x] [Show the level and rewards before accepting a bell contract](EXPEDITION_PROGRESS.md#december-19--the-bell-divers-offer)
- [x] [Distinguish orchard harvests from scattered embers](EXPEDITION_PROGRESS.md#december-19--charcoal-and-orchard-baskets)
- [x] [Align reef fish and orchard insects with their turns and carry surface light onto scales](EXPEDITION_PROGRESS.md#december-19--banking-over-the-reef-and-orchard)
- [x] [Warn when a second hero approaches the selected enemy’s threat leader](EXPEDITION_PROGRESS.md#december-19--watching-the-tanks-lead)
- [x] [Keep the next hunt and its level visible when loot is waiting at camp](EXPEDITION_PROGRESS.md#december-19--the-next-hunt-and-the-pouch)
- [x] [Compare level-one stats and actual starter weapons before choosing a class](EXPEDITION_PROGRESS.md#december-19--the-first-character-sheet) [Starter shields](EXPEDITION_PROGRESS.md#december-19--the-first-shield) follow the selected career.
- [x] [Show solo players where to recruit their first companion](EXPEDITION_PROGRESS.md#december-19--recruiting-from-the-field)
- [x] [Warn when moving into attack range may draw another patrol](EXPEDITION_PROGRESS.md#december-19--before-a-linked-pull)
- [x] [Remember a conversation while updating the next lead](EXPEDITION_PROGRESS.md#december-19--linns-original-clue)
- [x] [Refresh open comparisons as items change](EXPEDITION_PROGRESS.md#december-19--live-inventory-comparisons)
- [x] [Distinguish fleece, bristles, hide and plumage in the stable](EXPEDITION_PROGRESS.md#december-19--the-nine-stable-coats) · [Coats in daylight](EXPEDITION_PROGRESS.md#december-22--coats-in-daylight)
- [x] [Let mounted riders support their weight in the stirrups](EXPEDITION_PROGRESS.md#december-18--riding-through-the-stride)
- [x] [Keep the healing preview clear of the leader](EXPEDITION_PROGRESS.md#december-18--reading-a-skill-during-combat)
- [x] [Show dodge behavior in Party Orders](EXPEDITION_PROGRESS.md#december-18--when-companions-dodge)
- [x] [Keep a slow curved walk out of the stationary pivot pose](EXPEDITION_PROGRESS.md#december-18--turning-while-walking-slowly)
- [x] [Light the orchard grates and their stone surrounds](EXPEDITION_PROGRESS.md#december-18--light-from-the-kiln)
- [x] [Clear the view between fights and ease camera zoom](EXPEDITION_PROGRESS.md#december-18--scouting-and-travel-zoom)
- [x] [Earn an ally’s help by countering a guardian](EXPEDITION_PROGRESS.md#december-18--aid-from-a-town-ally)
- [x] [Keep next hunts separate from reserve gear comparisons](EXPEDITION_PROGRESS.md#december-18--comparing-a-reserve-relic)
- [x] [Show the result of a kept pledge in Ashfall Orchard and Glasshouse Hollow](EXPEDITION_PROGRESS.md#december-18--what-the-town-kept)
- [x] [Keep the speaker portrait visible when the camera hides a nearby resident](EXPEDITION_PROGRESS.md#december-18--keep-the-speaker-visible)
- [x] [Choose a relic to change the next paired patrol in all nine homelands](EXPEDITION_PROGRESS.md#december-18--relics-change-the-next-patrol)
- [x] [Return to the landmarks from all 18 kept pledges](EXPEDITION_PROGRESS.md#december-18--the-first-contract-remembers-a-pledge)
- [x] [Offer the quarry rescue alongside the toll investigation after the wolf hunt](EXPEDITION_PROGRESS.md#december-18--two-receipts-from-tess)
- [x] [Keep Kit’s work instructions and local hand-in locations in the journal](EXPEDITION_PROGRESS.md#december-19--finding-the-way-back)
- [x] Check all 18 pledge reports against the displayed answers and actual inventory awards. [Rook’s winter jars](proofs/expedition-jars-DLNAyT/report.webp) now count pairs of hands. TestPledgeReportMarker checks every gathered clue and both gifts for each right answer.
- [x] [Connect each origin’s fifth objective to its council choice](EXPEDITION_PROGRESS.md#december-19--clues-before-the-council) and check the result across nine journals in Chrome.
- [x] [Give all nine instructors specific responses to both wrong answers](EXPEDITION_PROGRESS.md#december-19--a-lesson-from-the-ferryman)
- [x] [Play town projects at their work sites with role assignments, 27 distinct retries and workshop payments](EXPEDITION_PROGRESS.md#december-19--town-projects-at-the-work-site)
- [x] [Track the next job from the result or choose another party role’s assignment without auto-travel](EXPEDITION_PROGRESS.md#december-19--tracking-a-town-assignment)
- [x] [Save puzzle retry clues and show seed requirements before accepting](EXPEDITION_PROGRESS.md#december-19--puzzle-retries-and-seed-choices)
- [x] [Keep early local harvests across the two clues in all four mainland regions and name Tor’s map destination](EXPEDITION_PROGRESS.md#december-19--gathering-before-the-clues)
- [x] Verify guardian quest credit and interaction timing on all four wilderness routes. Keep the objective visible on the map, show the active enemy on the target panel, and offer the local interaction after victory. Check early kills and respawns.
- [x] Clarify the difference between the nearby camp landmark and a [clicked fishing spot](proofs/expedition-banks-PGL7AUpo/bank.webp) during a commission. Preserve visual discovery of unselected shoals. [Finding the fishing bank](EXPEDITION_PROGRESS.md#december-22--finding-the-fishing-bank)
- [x] Audit every story and side quest for meaningful work, clear opt-in, regional pacing, return visits and appropriate rewards. [Work and rewards across the campaign](EXPEDITION_PROGRESS.md#december-22--work-and-rewards-across-the-campaign) · [Checking homeland errands](EXPEDITION_PROGRESS.md#december-22--checking-homeland-errands) · [Two voices in the water](EXPEDITION_PROGRESS.md#december-22--two-voices-in-the-water) · [The price of a false note](EXPEDITION_PROGRESS.md#december-22--the-price-of-a-false-note) · [Who earns the rescue](EXPEDITION_PROGRESS.md#december-22--who-earns-the-rescue) · [First basket at the oven](EXPEDITION_PROGRESS.md#december-22--first-basket-at-the-oven) · [Patrols on both banks](EXPEDITION_PROGRESS.md#december-22--patrols-on-both-banks) · [Either nettle patch first](EXPEDITION_PROGRESS.md#december-22--either-nettle-patch-first) · [Recruitment before the first checkpoint](EXPEDITION_PROGRESS.md#december-22--recruitment-before-the-first-checkpoint) · [Bringing the bell crew home](EXPEDITION_PROGRESS.md#december-22--bringing-the-bell-crew-home) · [Returning to a pledge after camp](EXPEDITION_PROGRESS.md#december-22--returning-to-a-pledge-after-camp) · [Asking about an unfinished pledge](EXPEDITION_PROGRESS.md#december-22--asking-about-an-unfinished-pledge) · [Guardian combat objectives](EXPEDITION_PROGRESS.md#december-22--guardian-combat-objectives) · [Frog Ferry Steps](EXPEDITION_PROGRESS.md#december-22--frog-ferry-steps) · [The two crossings](EXPEDITION_PROGRESS.md#december-22--the-two-crossings) · [Brin’s bell rescue](EXPEDITION_PROGRESS.md#december-22--calling-the-night-shift-home) · [Comparing Old Tor’s offers](EXPEDITION_PROGRESS.md#december-22--comparing-old-tors-offers) · [Finding the first clue](EXPEDITION_PROGRESS.md#december-22--finding-the-first-clue) · [Map labels after a choice](EXPEDITION_PROGRESS.md#december-22--map-labels-after-a-choice) · [Reminders after choosing aid](EXPEDITION_PROGRESS.md#december-22--returning-after-a-rescue-choice) · [Following a moving patrol](EXPEDITION_PROGRESS.md#december-21--following-a-moving-patrol). [Landmarks after the council](EXPEDITION_PROGRESS.md#december-21--landmarks-after-the-council). [From the council to the worksite](EXPEDITION_PROGRESS.md#december-21--from-the-council-to-the-worksite). [Nine second trials](EXPEDITION_PROGRESS.md#december-21--nine-second-trials). [Leaving the council undecided](EXPEDITION_PROGRESS.md#december-21--leaving-the-council-undecided). [Reading the next patrol](EXPEDITION_PROGRESS.md#december-21--reading-the-next-patrol). [Counting the trees in Amber Court](EXPEDITION_PROGRESS.md#december-21--counting-the-trees-in-amber-court). [Reading the first attack](EXPEDITION_PROGRESS.md#december-21--reading-the-first-attack). [Restarting a broken sequence](EXPEDITION_PROGRESS.md#december-21--restarting-a-broken-sequence). [First instructions](EXPEDITION_PROGRESS.md#december-21--first-instructions-in-the-field) · [Meeting the quest giver](EXPEDITION_PROGRESS.md#december-21--meeting-the-quest-giver) · [Tracking a homeland offer](EXPEDITION_PROGRESS.md#december-21--tracking-a-homeland-offer) · [Finding the story speaker](EXPEDITION_PROGRESS.md#december-21--finding-the-story-speaker) · [Resident reminders](EXPEDITION_PROGRESS.md#december-21--asking-a-resident-for-a-reminder) · [Lantern Ruins patrol](EXPEDITION_PROGRESS.md#december-21--lantern-ruins-patrol) · [Patrol returns](EXPEDITION_PROGRESS.md#december-21--patrol-returns) · [Keeping the chosen objective](EXPEDITION_PROGRESS.md#december-21--keeping-the-chosen-objective-at-camp) · [Resume a paused story](EXPEDITION_PROGRESS.md#december-21--resuming-a-solo-chapter) · [Returning to Mo](EXPEDITION_PROGRESS.md#december-21--returning-to-mo) · [Reading the evidence](EXPEDITION_PROGRESS.md#december-21--reading-the-evidence) · [Return to Miner Linn](EXPEDITION_PROGRESS.md#december-21--return-to-miner-linn) · [Bells and escorts](EXPEDITION_PROGRESS.md#december-21--bells-and-escorts) · [Crownwater actions](EXPEDITION_PROGRESS.md#december-21--crownwater-actions) · [Finishing timed objectives](EXPEDITION_PROGRESS.md#december-21--finishing-timed-objectives) · [Guardian loot at camp](EXPEDITION_PROGRESS.md#december-21--guardian-loot-at-camp) · [The Quarry Howler](EXPEDITION_PROGRESS.md#december-21--the-quarry-howler) · [A trail under the fern](EXPEDITION_PROGRESS.md#december-21--a-trail-under-the-fern) · [Trout at the riverbank](EXPEDITION_PROGRESS.md#december-21--trout-at-the-riverbank) · [Lifting the nets](EXPEDITION_PROGRESS.md#december-21--lifting-the-nets) · [Nine first puzzles](EXPEDITION_PROGRESS.md#december-21--nine-first-puzzles) · [Puzzles in the starter worlds](EXPEDITION_PROGRESS.md#december-21--puzzles-in-the-starter-worlds) · [Reading the first victory](EXPEDITION_PROGRESS.md#december-21--reading-the-first-victory) · [Why the first hunt matters](EXPEDITION_PROGRESS.md#december-21--why-the-first-hunt-matters) · [Choosing a road at the mill](EXPEDITION_PROGRESS.md#december-21--choosing-a-road-at-the-mill) · [Linn’s repair instructions](EXPEDITION_PROGRESS.md#december-21--linns-repair-instructions). [Choosing a party crafter](EXPEDITION_PROGRESS.md#december-21--choosing-a-party-crafter). [Freeing the quarry cart](EXPEDITION_PROGRESS.md#december-21--freeing-the-quarry-cart). [Two speakers across 18 chapters](EXPEDITION_PROGRESS.md#december-21--potion-targets-and-chapter-reminders). [Quest rewards and joint projects](EXPEDITION_PROGRESS.md#december-21--quest-rewards-and-joint-projects). [Supper at the bridge](EXPEDITION_PROGRESS.md#december-21--supper-at-the-bridge). [Keeping the seal and the keepsake](EXPEDITION_PROGRESS.md#december-21--keeping-the-seal-and-the-keepsake). [Rook and Vara’s carving links](EXPEDITION_PROGRESS.md#december-20--turning-toward-a-quest). [Waiting for a promise](EXPEDITION_PROGRESS.md#december-20--waiting-for-a-promise). [Repairing the ferry](EXPEDITION_PROGRESS.md#december-20--repairing-the-ferry). [Tess’s returning flock](EXPEDITION_PROGRESS.md#december-20--the-flock-returns-to-sunspool). [Following the watch seals](EXPEDITION_PROGRESS.md#december-20--following-the-watch-seals) · [Returning completed orders](EXPEDITION_PROGRESS.md#december-20--returning-completed-orders) · [Choosing a guide supply](EXPEDITION_PROGRESS.md#december-20--choosing-a-guide-supply) · [Continuing older saves](EXPEDITION_PROGRESS.md#december-20--returning-at-the-council) checked through all nine homecomings. [Choosing who eats first](EXPEDITION_PROGRESS.md#december-20--choosing-who-eats-first) · [Delivering away from the pin](EXPEDITION_PROGRESS.md#december-20--delivering-away-from-the-pin) · [Finding a planted ingredient](EXPEDITION_PROGRESS.md#december-20--finding-a-planted-ingredient) · [Commission quotes](EXPEDITION_PROGRESS.md#december-20--paying-for-the-missing-ingredients) · [Flax and fishing](EXPEDITION_PROGRESS.md#december-20--planning-harvests-and-fish-sales) · [Tor remembers the crossing](EXPEDITION_PROGRESS.md#december-20--tor-remembers-the-crossing) · [Second survey choice](EXPEDITION_PROGRESS.md#december-20--choosing-the-second-survey-stop) · [Tracking the main story](EXPEDITION_PROGRESS.md#december-20--tracking-the-main-story-again) · [Keepsake history](EXPEDITION_PROGRESS.md#december-20--keepsake-history) · [Returns from camp](EXPEDITION_PROGRESS.md#december-20--returning-with-a-keepsake-from-camp) · [Taking a keepsake home](EXPEDITION_PROGRESS.md#december-20--taking-a-keepsake-home) · [The second verse](EXPEDITION_PROGRESS.md#december-20--the-second-verse) · [Guide training](EXPEDITION_PROGRESS.md#december-20--training-on-a-paused-guide-route) · [Forge supplies](EXPEDITION_PROGRESS.md#december-20--keeping-the-last-ore) · [Sunwash repairs](EXPEDITION_PROGRESS.md#december-20--silver-for-the-spring-or-the-lens) · [Sharing supplies on the Far Roads](EXPEDITION_PROGRESS.md#december-20--sharing-supplies-on-the-far-roads) · [Returning for a promised keepsake](EXPEDITION_PROGRESS.md#december-20--returning-for-a-promised-keepsake) · [Dungeon offer locations](EXPEDITION_PROGRESS.md#december-20--finding-the-dungeon-quest-giver) · [Far Roads pins in dungeons](EXPEDITION_PROGRESS.md#december-20--keeping-a-far-roads-quest-pinned-underground) retain the correct turn-in. [Linn’s toll seal](EXPEDITION_PROGRESS.md#december-20--recovering-linns-toll-seal) explains the discount before turn-in. [Sunwash packet boats](EXPEDITION_PROGRESS.md#december-20--taking-a-packet-boat-to-turn-in-a-quest) checked for two regional turn-ins. [Pledging after the first contract](EXPEDITION_PROGRESS.md#december-20--pledging-after-the-first-contract) checked for all 18 choices. [Returning to a kept pledge](EXPEDITION_PROGRESS.md#december-20--returning-to-a-kept-pledge) checked for all 18 choices. [Pledge consequences and local conversations](EXPEDITION_PROGRESS.md#december-20--choosing-a-pledge-and-a-conversation) checked for all nine origins, Tess and the Ninth Lock. [Guardian fights and return visits](EXPEDITION_PROGRESS.md#december-20--wilderness-guardians-and-the-interact-key) checked at six sites. [Story combat prompts](EXPEDITION_PROGRESS.md#december-20--story-enemies-and-the-interact-key) checked across all nine origins. [Bag upgrades](EXPEDITION_PROGRESS.md#december-20--quest-supplies-at-bag-upgrades) now flag quest ingredients before spending. [Shared handoff materials](EXPEDITION_PROGRESS.md#december-20--quest-supplies-at-turn-in) checked across eight conflicts. [Homeland workshops](EXPEDITION_PROGRESS.md#december-20--preserving-quest-ingredients-at-homeland-benches) warn before spending quest ingredients. [Chapter selection](EXPEDITION_PROGRESS.md#december-19--resume-the-chosen-chapter) retains the errand and guide checkpoints. [Unclaimed trophies](EXPEDITION_PROGRESS.md#december-19--returning-for-a-fallen-quarry) take priority over an invitation to call another hunt. [Crownwater departures](EXPEDITION_PROGRESS.md#december-19--returning-to-camp-for-crownwater) remain pinnable after acceptance. [Seed 19073](EXPEDITION_PROGRESS.md#december-19--manual-loot-through-the-third-contracts) covered all third contracts with manual pickups. [Boss door warnings](EXPEDITION_PROGRESS.md#december-19--before-the-first-boss-win) identify early victories that won’t count toward a hunt. [Nine solo founders through six Vale quests](EXPEDITION_PROGRESS.md#december-19--six-vale-quests-with-nine-solo-founders) reached level 7 on the same seed. [Choose a watch chest](EXPEDITION_PROGRESS.md#december-19--choosing-the-next-watch-seal) by its patrol and whether it still holds loot. [Paused companion rewards](EXPEDITION_PROGRESS.md#december-19--training-while-a-companion-is-away) now show the required hero’s training. [Both council outcomes](EXPEDITION_PROGRESS.md#december-19--both-endings-at-every-council) checked across 36 fresh starts. [Council gifts](EXPEDITION_PROGRESS.md#december-19--remembering-council-gifts) stay in the story after the receipt expires. [Simultaneous guide and chapter saves](EXPEDITION_PROGRESS.md#december-19--two-checkpoints-for-one-hero) now resume separately. [Paused stories](EXPEDITION_PROGRESS.md#december-19--finding-a-paused-story) are reachable from the journal. [Mixed party rewards](EXPEDITION_PROGRESS.md#december-19--training-in-the-journal) show personal XP. [Guardian trial previews](EXPEDITION_PROGRESS.md#december-19--training-on-a-replay) show the current hero’s XP. [Portable kits](EXPEDITION_PROGRESS.md#december-19--building-a-portable-kit-with-quest-ore) check reserved quest supplies. [Trade Orders](EXPEDITION_PROGRESS.md#december-19--reviewing-trade-orders) warn before using quest supplies. [Wilderness quest supplies](EXPEDITION_PROGRESS.md#december-19--protecting-the-split-anvil-supply) now count toward workshop, commission and sale warnings. [Camp quest discovery](EXPEDITION_PROGRESS.md#december-19--finding-a-guide-from-camp) covers new and paused guide routes. [All 18 guide routes](EXPEDITION_PROGRESS.md#december-19--bringing-the-party-back-to-a-guide) support party visits after recruitment. [Opening objectives and completion rewards](EXPEDITION_PROGRESS.md#december-19--opening-objectives-and-rewards) checked across nine stories. Play through each route from a fresh save and check older saves. [Manual campaign through Black Flood](EXPEDITION_PROGRESS.md#december-17--manual-campaign-through-black-flood) covers one fresh seed with explicit loot commands. [Alternate pledges and Black Flood](EXPEDITION_PROGRESS.md#december-17--alternate-pledges-and-black-flood) covers another seed with all nine alternate pledge routes, cooperative workshops and 45 reloads.

## December 15 priority · Make the first session playable

- [x] [Keep questing solo or recruit after homecoming](EXPEDITION_PROGRESS.md#december-19--leaving-camp-alone) with the current quest selection preserved.

Finish and verify the following in ordinary play before expanding content. Keep the local browser preview at http://127.0.0.1:19728/ current as integrated changes pass testing. [Both saves resumed on the updated build](EXPEDITION_PROGRESS.md#december-20--returning-to-both-saved-companies). Use a separate development save and preserve it between updates. Preserve existing saves, Mac and browser support, touch access and the remaining goals below. Use an original Kithlands interface and encounters.

- [x] [Check return gates at close zoom across all nine homelands](EXPEDITION_PROGRESS.md#december-19--return-gates-at-close-zoom)
- [x] [Stop unintended movement when switching between mouse and touch](EXPEDITION_PROGRESS.md#december-19--switching-input-devices)
- [x] Use familiar MMO defaults. W/S move, A/D turn, Q/E strafe, right drag steers and enables A/D strafing, left drag looks without changing course, both buttons run forward. Support wheel zoom and easy camera reset. [Stay on course during reset](EXPEDITION_PROGRESS.md#december-21--reset-while-looking-back). Keep clicks separate from drags and prevent world input through menus. Test on Mac and in the browser.
- [x] Separate Bags (B), character gear, journal, map, crafting and party controls. Match key hints to the actual bindings and keep secondary actions out of the main bag view.
- [x] Make [delivery items](proofs/expedition-cargo-YCi6pUoo/carry.webp) visible between pickup and handoff. Allow direct interaction with available errand fixtures.
- [x] Give all nine homeland errand hosts [repeat conversations](proofs/expedition-quest-FbQ9Wdth/talk.webp), visible quest status and explicit acceptance and turn-in. Keep the current delivery on reload and let the player ask for directions.
- [x] Let players click an NPC's body or label. [Bram at the counter](EXPEDITION_PROGRESS.md#december-21--bram-at-the-counter) · [Talking to residents](EXPEDITION_PROGRESS.md#december-21--talking-to-residents) · [Shopping at the workshop](EXPEDITION_PROGRESS.md#december-20--shopping-at-the-workshop) · Make the first harvest discoverable without permanent resource labels, including the required trade, learning it, gathering and receiving the item. [Walk up to mint and review Herbalism](proofs/expedition-mint-VXvN2WKo/trade.webp) from outside reach, reopen the [trained field guide](proofs/expedition-mint-VXvN2WKo/field-guide.webp) and [collect the herb](proofs/expedition-mint-VXvN2WKo/done.webp).
- [x] [Inspect newly crafted gear](EXPEDITION_PROGRESS.md#december-17--inspecting-crafted-gear) directly from the workbench and equip the exact item.
- [x] Keep [pickup notifications](EXPEDITION_PROGRESS.md#december-17--one-pickup-notice) from peeking out behind Crafting and Bags.
- [x] [Search the current crafting tab](EXPEDITION_PROGRESS.md#december-17--searching-the-workbench) by name, ingredient, trade and station. Check desktop and portrait layouts, empty results and input isolation.
- [x] Make crafting show known recipes, materials on hand, missing ingredients, required stations and the next useful action. Verify a fresh character can make and equip an upgrade unaided.
- [x] Keep ordinary patrol armor protection consistent across party sizes. Check [Bulwark in the marsh](proofs/expedition-patrol-MNmX6LCH/guard.webp) in both clients and compare veteran encounters with and without evasive orders.
- [x] Check the [Lantern Ruins linked pull](EXPEDITION_PROGRESS.md#december-17--lantern-ruins) for warning, escape, split pulls and active defense. [Briar ambush and Caustic bloom](EXPEDITION_PROGRESS.md#december-19--briar-ambush-at-lantern-ruins) add a committed lunge and a preventable second ring.
- [x] Keep levels 1 and 2 gentle. Tune level 3 onward using passive and active play. Distinguish melee and ranged threats, dangerous linked pulls, avoidable damage and interrupts. Test solo, mixed parties, leader swaps and recovery.
- [x] Restore companions in formation at both revival points. Check all leaders and formations on open ground and inspect [the Belfry regroup](EXPEDITION_PROGRESS.md#december-16--regroup-after-revival) on Mac and in Chrome.
- [x] Guide the spirit around obstacles and show [manual retreat after reclaiming](EXPEDITION_PROGRESS.md#december-16--retreat-after-reclaiming). Verify both boss exits without another pull.
- [x] Show [distance inside each blast and guard status](EXPEDITION_PROGRESS.md#december-17--distance-from-safety) and check guardian retries after release and reload across all nine origins.
- [x] Show the [final hits before a wipe](EXPEDITION_PROGRESS.md#december-16--last-hits-before-a-wipe) and keep active dungeon quests through both forms of recovery.
- [x] On a full wipe, offer release at a regional graveyard and a clear route back to the body. Offer instant graveyard revival with temporary weakness as an alternative to the spirit run. Verify saving, reloading, party recovery and no lost or duplicated items. [Six saved Vesper defeats](proofs/expedition-wildfire-9KGReY4T/README.md#recovery-after-defeat) now exercise both routes through victory.
- [x] Place shared vaults in major kingdoms. Add instant item mail between characters via town mailboxes. [Sending gear from Trade](EXPEDITION_PROGRESS.md#december-20--sending-gear-from-trade). Verify both transfer methods, including full bags, equipment restrictions and save recovery.
- [x] Let Space jump during travel with a distinct takeoff, airborne pose and landing for each of the nine races. Preserve steering and normal collision, menu prompts and reduced motion. Verify on Mac and browser.
- [x] Repeat a clean first session and a returning player's session on both platforms. Record where players get lost and fix blocking friction before further expansion.

[December 15 verification and open gaps](EXPEDITION_PROGRESS.md#december-15--first-session-and-recovery)

## 1. RESEARCH AND TECHNOLOGY

Research current best practices for high-quality, performant 3D game
development using freely available and open-source technology.

Investigate Theo's T3 Slopwater / Fishslop Astra 6.3 demonstration and
published game, particularly its procedural shaders, terrain, atmospheric
lighting, bloom, underwater effects and exceptional visual presentation.

Use those techniques as inspiration for original Kithlands rendering.

Retain Godot, Blender and the authoritative Go backend unless concrete
visual and performance experiments demonstrate a compelling reason
to change technologies.

Research, evaluate and install appropriate trustworthy free tools, plugins,
MCP integrations and Codex skills for:

- [x] Godot development
- [x] Blender automation · [Smaller Blender staging folders](EXPEDITION_PROGRESS.md#december-20--smaller-blender-staging-folders). [Keep mismatches and retire identical copies](EXPEDITION_PROGRESS.md#december-20--matching-blender-rebuilds).
- [x] Procedural 3D modeling
- [x] Character modeling and rigging
- [x] Skeletal animation
- [x] GLSL and Godot shaders
- [x] Physically based rendering
- [x] Procedural terrain
- [x] Vegetation generation
- [x] Texture generation and processing
- [x] Asset optimization and compression
- [x] Visual benchmarking
- [x] Automated gameplay testing · [December 20 build verification](EXPEDITION_PROGRESS.md#december-20--december-20-build-verification).
- [x] Game UI and UX
- [x] Performance profiling

Use AI-assisted asset creation and procedural generation wherever they
improve quality.

Use properly licensed free assets and scanned materials from sources
such as Poly Haven and ambientCG where appropriate.

Maintain an asset provenance and licensing manifest.

Do not introduce paid subscriptions, mandatory cloud dependencies,
unauthorized copyrighted assets or unnecessary proprietary dependencies.

## 2. ESTABLISH AN EXCEPTIONAL VISUAL BENCHMARK

Before expanding the number of worlds, establish two exceptional,
fully playable visual benchmark environments.

FIRST BENCHMARK — GLASSHOUSE HOLLOW

Create a breathtaking aquatic fantasy environment featuring:

- [x] Detailed underwater terrain
- [x] Procedurally blended sand, rock, coral and sediment
- [x] [Carry surface light onto the glasshouse and keep orchard roots clear of the walks](EXPEDITION_PROGRESS.md#december-18--water-light-and-orchard-roots)
- [x] Animated water caustics
- [x] Bioluminescent vegetation
- [x] Schools of moving fish · [Paired Metal and Chrome](EXPEDITION_PROGRESS.md#december-22--background-metal-and-chrome) · [Vary spacing through a turn](EXPEDITION_PROGRESS.md#december-19--reef-schools-and-kiln-bridges) and pitch up as the school clears a hero. [Keep the raised fish out of the lens](EXPEDITION_PROGRESS.md#december-20--close-passes-by-reef-fish). [Check shadows beneath the school](EXPEDITION_PROGRESS.md#december-21--shadows-beneath-the-school).
- [x] Keep [three fishing pools](EXPEDITION_PROGRESS.md#december-16--fishing-in-clear-water) clear of ferries and foreground trees. Check each catch by clicking the ripples in Chrome. [Casting from the path](EXPEDITION_PROGRESS.md#december-22--casting-from-the-path).
- [x] Floating organic particles
- [x] Light shafts penetrating the water
- [x] Atmospheric depth and underwater scattering
- [x] Flowing aquatic vegetation [Tube sponges at the reef doors](EXPEDITION_PROGRESS.md#december-22--tube-sponges-at-the-reef-doors).
- [x] Ancient submerged architecture · [Leaded glass over the reef doors](EXPEDITION_PROGRESS.md#december-20--leaded-glass-over-the-reef-doors)
- [x] Glowing magical artifacts
- [x] Detailed aquatic inhabitants and enemies
- [x] Environmental storytelling
- [x] A visually impressive combat encounter · [Tideglass surge and splash](proofs/expedition-rupture/README.md)
- [x] [Prevent nearby residents from obscuring the hero](EXPEDITION_PROGRESS.md#december-17--landing-near-residents) after a jump and keep hidden hosts out of picking.
- [x] [Clear shop awnings during jumps](EXPEDITION_PROGRESS.md#december-17--shop-awnings) at the low camera angle in Mira, Kest and Oren’s starter settlements.
- [x] [Clear dungeon walls around party members](EXPEDITION_PROGRESS.md#december-24--clearing-the-arena-edge) during Snap of Winter and Shattered Chime.
- [x] [Clear obstructing Heartwood trunks](EXPEDITION_PROGRESS.md#december-17--heartwood-camera-clearance) at a low camera angle during Vesper’s cast, stagger and recovery.
- [x] [Keep pearls solid on close passes without changing party sightlines](EXPEDITION_PROGRESS.md#december-18--whale-nursery-pearls) · [Glasshouse pearl beds](EXPEDITION_PROGRESS.md#december-20--glasshouse-pearl-beds)
- [x] An adjustable cinematic gameplay camera. [Keep close attacks visible over companions](EXPEDITION_PROGRESS.md#december-26--over-the-healers-shoulder). Verify [foreground fountain clearance](EXPEDITION_PROGRESS.md#december-17--hearthvale-fountain) with the same mounted position and camera drag.
- [x] A compelling starting quest

SECOND BENCHMARK — ASHFALL ORCHARD

Create a dramatic volcanic fantasy environment featuring:

- [x] [Support low fruiting branches and preserve leaves when looking away from the party.](EXPEDITION_PROGRESS.md#december-20--ashfall-fruiting-branches)

- [x] [Follow the Cinderling’s ash prints from the jar across the bridge](EXPEDITION_PROGRESS.md#december-19--the-cinderlings-trail) in the browser. Check the worn approaches and keep the drains clear.
- [x] [Recess the heat channels at bridge crossings](EXPEDITION_PROGRESS.md#december-19--reef-schools-and-kiln-bridges) and preserve the rails and their lights.
- [x] Flowing molten lava
- [x] [The Last Bloom planter](EXPEDITION_PROGRESS.md#december-21--the-last-bloom-planter)
- [x] Procedural volcanic rock and obsidian · [fractured columns and reef shelves](proofs/expedition-geology-oQpIUqFI/README.md)
- [x] [Clear kelp from the reef shelves and vary the hot fissures](EXPEDITION_PROGRESS.md#december-17--kelp-clearance-and-reflected-lava). Review both benchmark arrivals, clean views and three close-ups in Chrome.
- [x] [Restore solid reef shelves and clear nearby coral](EXPEDITION_PROGRESS.md#december-17--reef-visibility) in the browser. Inspect both regions from four camera angles.
- [x] [Move the browser camera through the coral fade](EXPEDITION_PROGRESS.md#december-17--camera-motion-through-the-reef) and inspect 16 samples.
- [x] [Branch the basalt seams](EXPEDITION_PROGRESS.md#december-17--branching-basalt-seams) within the existing triangle budget and verify closed edges and surface normals.
- [x] [Measure reflected lava in headless Chrome](EXPEDITION_PROGRESS.md#december-17--reflected-lava-timing) with paired captures and WebGL GPU queries.
- [x] [Fit the glass panes, tile the kiln and clear its doorway](EXPEDITION_PROGRESS.md#december-18--the-kiln-and-glasshouse-roofs) · [Firebrick arch](EXPEDITION_PROGRESS.md#december-22--the-ashfall-firebrick-arch) · [Firebrick under the grate](EXPEDITION_PROGRESS.md#december-20--firebrick-under-the-grate)
- [x] [Keep fallen leaves clear of kiln vents and break up the sand along reef paths](EXPEDITION_PROGRESS.md#december-18--orchard-paving-and-reef-sand)
- [x] [Grow linked sea fans and taper the hot seams in basalt](EXPEDITION_PROGRESS.md#december-18--sea-fans-and-cooled-seams)
- [x] [Inspect the nursery, basalt and vent camera arcs in Chrome](EXPEDITION_PROGRESS.md#december-19--pearl-layers-and-molten-vents) including 27 moving frames and the seven fixed views.
- [x] Compare the same seven geology views and continuous camera motion on native Metal. [Paired Metal and Chrome](EXPEDITION_PROGRESS.md#december-22--background-metal-and-chrome) · [Every frame along the coast](EXPEDITION_PROGRESS.md#december-22--every-frame-along-the-coast) · [Paving the five landings](EXPEDITION_PROGRESS.md#december-22--paving-the-five-landings) · [Closing the Ashfall vent](EXPEDITION_PROGRESS.md#december-22--closing-the-ashfall-vent) · [Latest Chrome comparison](EXPEDITION_PROGRESS.md#december-22--matching-the-live-browser-route) · [December 22 browser route](EXPEDITION_PROGRESS.md#december-22--two-regions-and-nine-weather-cycles) · [Matching fog to the camera](EXPEDITION_PROGRESS.md#december-21--matching-fog-to-the-camera) · [Browser path checks](EXPEDITION_PROGRESS.md#december-21--checking-the-camera-paths) · Include the [nine matched building views](EXPEDITION_PROGRESS.md#december-20--glasshouse-doors-and-foundations) from Chrome. [Two Chrome runs](EXPEDITION_PROGRESS.md#december-20--matching-coastal-camera-positions) matched all 34 poses. [Matched browser arrivals and nursery](EXPEDITION_PROGRESS.md#december-20--glasshouse-rib-nursery) inspected. Measure the cost of reflected lava on Metal. [GPU timing is instrumented](EXPEDITION_PROGRESS.md#december-19--ashfall-gpu-timing), awaiting the native run.
- [x] Emissive cracks and cooling lava
- [x] Dynamic illumination from lava
- [x] Drifting embers and ash
- [x] Heat distortion
- [x] Smoke and atmospheric scattering
- [x] Volcanic vegetation · [Emberfruit leaves](EXPEDITION_PROGRESS.md#december-21--emberfruit-leaves)
- [x] Distinctive architecture
- [x] Detailed volcanic inhabitants and enemies
- [x] Environmental storytelling
- [x] A visually impressive combat encounter · [Cinderling vent and returning pulse](proofs/expedition-rupture/README.md)
- [x] A compelling starting quest

Capture identical before-and-after camera views with and without the HUD.

Inspect the screenshots yourself at full resolution.

Iterate repeatedly on composition, materials, lighting, geometry,
atmosphere and performance.

Compare native Mac and browser rendering.

These environments must demonstrate a substantial visual improvement
over the existing game before applying the rendering pipeline to the
remaining regions.

Do not accept recoloring, additional primitive geometry, increased
saturation or excessive glow as sufficient visual improvement.

## 3. ADVANCED RENDERING ENGINE

Develop a reusable rendering and shader library covering the following capabilities. [Library evidence](EXPEDITION_PROGRESS.md#december-23--rendering-library-coverage) documents the renderer and quality settings. Section 16 tracks rollout across the world.

- [x] Physically based materials
- [x] Albedo, normal, roughness and ambient occlusion maps · [Confluence brightness](EXPEDITION_PROGRESS.md#december-23--confluence-brightness) · [Nine mount coats](EXPEDITION_PROGRESS.md#december-23--nine-mount-coats) · [Fur on six creatures](EXPEDITION_PROGRESS.md#december-23--fur-on-six-creatures) · [Roads across nine districts](EXPEDITION_PROGRESS.md#december-23--roads-across-nine-districts) · [Shell and basalt fragments](proofs/expedition-talus-X8pBf6Z4/README.md) use packed normals, cavity shading and coverage in both benchmarks. Other surfaces still need review.
- [x] Procedural surface variation
- [x] Terrain splat mapping and material blending
- [x] Macro and micro texture detail
- [x] Triplanar mapping where appropriate
- [x] Height and slope-based material transitions
- [x] Check [Vale roadside growth, wheel tracks and rain pools](EXPEDITION_PROGRESS.md#december-16--vale-wheel-tracks) on Metal and in Chrome. Verify distances survive terrain export.
- [x] Wetness, weathering, erosion and surface accumulation · [Boot tracks in snow](EXPEDITION_PROGRESS.md#december-23--boot-tracks-in-snow) · [District paving](EXPEDITION_PROGRESS.md#december-23--district-paving) · [Banks and beacon light](EXPEDITION_PROGRESS.md#december-23--banks-and-beacon-light) · [Inlays and cave walls](EXPEDITION_PROGRESS.md#december-23--inlays-and-cave-walls) · [Far Roads landings](EXPEDITION_PROGRESS.md#december-23--far-roads-landings) · [Exposed paving and timber](EXPEDITION_PROGRESS.md#december-23--exposed-paving-and-timber) · [Weather on buildings](EXPEDITION_PROGRESS.md#december-23--weather-on-buildings) · [Roads across nine districts](EXPEDITION_PROGRESS.md#december-23--roads-across-nine-districts) · [Sheltered surfaces in 27 buildings](EXPEDITION_PROGRESS.md#december-23--shelter-across-nine-homelands) · [Firing the orchard kilns](EXPEDITION_PROGRESS.md#december-21--firing-the-orchard-kilns) · [Ash on sheltered lava columns](EXPEDITION_PROGRESS.md#december-20--reading-basalt-in-shadow) checked at matched positions. [Shell grit and cool ash pockets](proofs/expedition-kiln-8nIMRtfA/README.md) inspected in both benchmarks. [Ashfall kiln](proofs/expedition-kiln-hHPq2mw9/README.md) checked on Metal and Chrome. Other regions remain open.
- [x] Dynamic lighting
- [x] Check the [washed-out Yew light](proofs/expedition-carvings-HB80jb6A/i-nearby.webp) and retain the distinct lit and dormant shapes across all three trees.
- [x] Selective bloom and emissive materials · [Crossing the Confluence](EXPEDITION_PROGRESS.md#december-23--crossing-the-confluence) · [Light behind the glass](EXPEDITION_PROGRESS.md#december-23--light-behind-the-glass) · [Cavern walls in three arenas](EXPEDITION_PROGRESS.md#december-23--cavern-walls-in-three-arenas) · [Fire beneath the vaults](EXPEDITION_PROGRESS.md#december-22--fire-beneath-the-vaults) · [Iron baskets in Ashfall](EXPEDITION_PROGRESS.md#december-21--iron-baskets-in-ashfall) · [Charcoal at the kiln](EXPEDITION_PROGRESS.md#december-21--charcoal-at-the-kiln) · [Fire at the orchard gates](EXPEDITION_PROGRESS.md#december-21--fire-at-the-orchard-gates) · [Coals at the bread stall](EXPEDITION_PROGRESS.md#december-21--coals-at-the-bread-stall) · [Amber Court torch detail](EXPEDITION_PROGRESS.md#december-20--amber-court-torch-detail) · [Depth-tested bridge halos](proofs/expedition-lights-g714VZux/README.md) verified in both benchmarks. Other sources need review.
- [x] [Bake light beneath kiln grates and reef lanterns and inspect three browser views](EXPEDITION_PROGRESS.md#december-19--light-on-the-doorstep)
- [x] Local illumination from magical objects and environmental sources · [Reef lamps](EXPEDITION_PROGRESS.md#december-23--reef-lamps) · [Banks and beacon light](EXPEDITION_PROGRESS.md#december-23--banks-and-beacon-light) · [Armor in sun and moonlight](EXPEDITION_PROGRESS.md#december-23--armor-in-sun-and-moonlight) · [Light on a turning hero](EXPEDITION_PROGRESS.md#december-23--light-on-a-turning-hero) · [Ten doorways](EXPEDITION_PROGRESS.md#december-23--ten-doorways) · [Light on passing armor](EXPEDITION_PROGRESS.md#december-23--light-on-passing-armor) · [Kest’s roost](EXPEDITION_PROGRESS.md#december-23--kests-roost) · [Streetlights in the browser](EXPEDITION_PROGRESS.md#december-23--streetlights-in-the-browser) · [Market nights](EXPEDITION_PROGRESS.md#december-23--market-nights) · [Lamplight on mounts and residents](EXPEDITION_PROGRESS.md#december-23--lamplight-on-mounts-and-residents) · [Reefglass](EXPEDITION_PROGRESS.md#december-23--the-archivists-broken-shelf) · [Light and routes below ground](EXPEDITION_PROGRESS.md#december-23--light-and-routes-below-ground) [Volcanic banks](EXPEDITION_PROGRESS.md#december-23--volcanic-banks) · [Sol’s bridge](proofs/expedition-slopes-xm922Euy/lanterns.webp) · [Vault targeting and reflected light](EXPEDITION_PROGRESS.md#december-22--vault-targeting-and-reflected-light) · [Fire beneath the vaults](EXPEDITION_PROGRESS.md#december-22--fire-beneath-the-vaults) · [Reading the opening clues](EXPEDITION_PROGRESS.md#december-22--reading-the-opening-clues) · [Light on shells and scales](EXPEDITION_PROGRESS.md#december-22--light-on-shells-and-scales) ·  · [The orchard kiln vent](EXPEDITION_PROGRESS.md#december-21--the-orchard-kiln-vent). [Light inside the reef beacons](EXPEDITION_PROGRESS.md#december-21--light-inside-the-reef-beacons) · [Light on a passing hero](EXPEDITION_PROGRESS.md#december-20--light-on-a-passing-hero) · [Lanterns at the reef doors](EXPEDITION_PROGRESS.md#december-20--lanterns-at-the-reef-doors) · [Light inside the vent](EXPEDITION_PROGRESS.md#december-20--light-inside-the-vent) · [Space around the vents](EXPEDITION_PROGRESS.md#december-20--space-around-the-vents) · [Chest interiors](proofs/expedition-coffer-x3QnmvrG/coins.webp) and [wilderness caches](proofs/expedition-coffer-x3QnmvrG/cache.webp) briefly light nearby surfaces on successful pickup. [Bakehouse windows](EXPEDITION_PROGRESS.md#december-17--light-at-gull-oven) brighten the sill as each family opens its shutters. [Sol’s gate lamps](proofs/expedition-lamps-8DLXbGul/signals.webp) illuminate the arch and stone path when lit. [Pearls, basalt bands and rail lamps](proofs/expedition-lights-g714VZux/README.md) light fixed terrain and crossings. [Bridge lamps](proofs/expedition-lamplight-K39q6Y8r/README.md) also light field characters in both benchmarks. [Vara’s mirrors](proofs/expedition-clockwork-TUZOJhso/mirrors.webp) cast warm light when they turn toward the sun. Other regions and magical objects remain open.
- [x] [Clear foreground whale ribs and distinguish wooden doors, metalwork and stone courses](EXPEDITION_PROGRESS.md#december-20--glasshouse-doors-and-foundations) at the Glasshouse and Dispensary in Chrome.
- [x] [Separate the Glasshouse and Dispensary glazing and bronze from masonry](EXPEDITION_PROGRESS.md#december-17--reef-glass) and check both entrances and roofs in the browser.
- [x] Contact shadows · [Crossing the Confluence](EXPEDITION_PROGRESS.md#december-23--crossing-the-confluence) · [Market nights](EXPEDITION_PROGRESS.md#december-23--market-nights) · [Crossing into the grove](EXPEDITION_PROGRESS.md#december-23--crossing-into-the-grove) · [Resident shadows on slopes](EXPEDITION_PROGRESS.md#december-23--resident-shadows-on-slopes) · [Daylight on the doorstep](EXPEDITION_PROGRESS.md#december-23--daylight-on-the-doorstep) · [Where walls meet the ground](EXPEDITION_PROGRESS.md#december-22--where-walls-meet-the-ground) · [Shadows under the first clues](EXPEDITION_PROGRESS.md#december-22--shadows-under-the-first-clues) · [Airborne shading and three camera angles](EXPEDITION_PROGRESS.md#december-19--shadows-during-flight). [Animated boots, fins and sloped decks](proofs/expedition-contacts-nVP5wAZU/README.md) verified for heroes. [Reef mantis and kiln newt](proofs/expedition-tracks-uNxoUIJ6/README.md) now have independent foot shadows. [Eight more enemy rigs](proofs/expedition-footfall-eJcLNDfP/README.md) now follow paws, soles, stilts, wings and body height. [Gathering nodes and caches](proofs/expedition-roots-lJnFbfMn/README.md) follow harvest visibility and shelf elevation. [Raised beds](proofs/expedition-croplight-RQENFIt1/README.md) · [Garden gestures and close camera](proofs/expedition-canopy-fsQfRq66/README.md) follow crop growth and harvest. [Residents’ shoes, roots and fins](proofs/expedition-residents-xBmXw4RT/contact.webp) follow the nearby ground. Other scenery and abrupt ledges remain open.
- [x] Ambient occlusion · [Market nights](EXPEDITION_PROGRESS.md#december-23--market-nights) · [Sand troughs and basalt fissures](proofs/expedition-relief-Iw40VgBu/README.md) verified in both benchmarks. Other regions and dynamic objects still need review.
- [x] Atmospheric perspective
- [x] Volumetric effects and efficient browser approximations · [Splitstone mist](EXPEDITION_PROGRESS.md#december-23--splitstone-mist) · [Turning the Ashfall valves](EXPEDITION_PROGRESS.md#december-21--turning-the-ashfall-valves) · [Projected reef light and camera-relative smoke](proofs/expedition-shafts-a54hbH4E/README.md) checked in both benchmarks. [Reef light and vent smoke from above](proofs/expedition-columns-SphbuLIG/README.md) now retain visible area when the camera aligns with the effect. [The distant reef](proofs/expedition-shelf-tiWuJxEL/README.md) now blends into the water on WebGL and Metal through a swell. Other climates and volume shadows remain open.
- [x] Light shafts
- [x] [Water reflections and refraction](proofs/expedition-millrace/README.md) at the Old Mill. [Regional water](EXPEDITION_PROGRESS.md#december-23--reflections-under-the-arches) uses local bank, tree and pillar silhouettes.
- [x] Animated caustics
- [x] Wind-responsive vegetation
- [x] Environmental particles
- [x] Cinematic tone mapping and color grading · [Roads and dungeon lighting](EXPEDITION_PROGRESS.md#december-22--roads-and-dungeon-lighting) · [Daylight across nine homelands](EXPEDITION_PROGRESS.md#december-22--daylight-across-nine-homelands) · [Dye on town clothing](EXPEDITION_PROGRESS.md#december-22--dye-on-town-clothing) · [Shaded entrances and snow](EXPEDITION_PROGRESS.md#december-22--shaded-entrances-and-snow) · [Reading the trail after sunset](EXPEDITION_PROGRESS.md#december-22--reading-the-trail-after-sunset) · [Reef and kiln grades, reflections and weather comparisons](proofs/expedition-grade-9dE5o5Hk/README.md) inspected on Mac and Chrome.
- [x] Day and night transitions
- [x] Region-specific weather
- [x] Rain, snow, fog, ash and storms
- [x] Distance-based detail reduction

Ensure emissive objects affect their surroundings convincingly.

Make the world feel alive, grounded, atmospheric and cohesive.

Avoid flat surfaces, repetitive textures, excessively saturated colors,
plastic materials, obvious procedural repetition and primitive-looking
geometry.

Develop at least three configurable graphics profiles:

- [x] Ultra — native Mac
- [x] High — browser and capable tablets
- [x] Performance — lower-powered devices

Preserve a consistent art direction across all profiles.

## 4. CHARACTER AND CREATURE PRODUCTION

Bring all playable races and enemy families to a substantially higher
visual standard.

Use Blender and appropriate procedural modeling workflows to create
original, detailed, production-quality 3D assets.

Improve:

- [x] Anatomy and proportions · [Turning without stretching](EXPEDITION_PROGRESS.md#december-23--turning-without-stretching)
- [x] Facial structure · [Alden in profile](EXPEDITION_PROGRESS.md#december-26--alden-in-profile) · [Showing the upper canines](EXPEDITION_PROGRESS.md#december-24--showing-the-upper-canines) · [Nasal wings, lips, brows and glances](proofs/expedition-faces-U44OHObQ/README.md) checked for seven humanoid rigs. [Kest and Oren](proofs/expedition-wood-VrufGAfJ/README.md) have curved irises, revised plumage and mouth detail. [Three custom contours](proofs/expedition-contour-HtGu7aEY/README.md) compared across all nine races in Chrome. The overall portrait quality review remains open.
- [x] Eyes, hair, beards and expressions · [Horn clearance and character review](EXPEDITION_PROGRESS.md#december-26--horn-clearance-and-character-review) · [Hair above and below the crown](EXPEDITION_PROGRESS.md#december-26--hair-above-and-below-the-crown) · [Matching the party portraits](EXPEDITION_PROGRESS.md#december-26--matching-the-party-portraits) · [Kest in conversation](EXPEDITION_PROGRESS.md#december-26--kest-in-conversation) · [Sol’s jaw](EXPEDITION_PROGRESS.md#december-26--sols-jaw) · [Alden’s beard](EXPEDITION_PROGRESS.md#december-25--aldens-beard) · [Showing the upper canines](EXPEDITION_PROGRESS.md#december-24--showing-the-upper-canines) · [Kiln newt blink](EXPEDITION_PROGRESS.md#december-24--kiln-newt-blink) · [Pauses in conversation](EXPEDITION_PROGRESS.md#december-24--pauses-in-conversation) · [Chrome creator views](proofs/expedition-shore-OmSVy2Hm/creator.webp) · [Hair and beard highlights](EXPEDITION_PROGRESS.md#december-23--hair-and-beard-highlights) · [Reversing a sidestep](EXPEDITION_PROGRESS.md#december-23--reversing-a-sidestep) · [Enemy eyes in motion](EXPEDITION_PROGRESS.md#december-23--enemy-eyes-in-motion) · [A speaking portrait](EXPEDITION_PROGRESS.md#december-23--a-speaking-portrait) · [A face behind the reply](EXPEDITION_PROGRESS.md#december-23--a-face-behind-the-reply) · [Reef and forge conversations](EXPEDITION_PROGRESS.md#december-22--reef-and-forge-conversations) · [Guardian irises](EXPEDITION_PROGRESS.md#december-21--guardian-irises) · [Kit accepts the stamp](EXPEDITION_PROGRESS.md#december-20--a-nod-at-the-quay) · [Lip attachment during combat](EXPEDITION_PROGRESS.md#december-20--anchored-facial-expressions) checked on seven humanoid rigs. [Gaze and blink timing](proofs/expedition-gaze-TsuN2Om5/README.md) checked for all nine playable rigs. [Brin’s beard and Mira and Vara’s temple braids](proofs/expedition-groom-frZL4fIF/README.md) reviewed on Metal and Chrome. [Council portraits](proofs/expedition-speaker-nJqTUBaI/README.md) now react to confirmed choices. Expression range, silhouette refinement and enemy faces remain open.
- [x] Hands, feet and extremities · [Rising from the ground](EXPEDITION_PROGRESS.md#december-26--rising-from-the-ground) · [Turning on a raised deck](EXPEDITION_PROGRESS.md#december-26--turning-on-a-raised-deck) · [Clearance behind the shield](EXPEDITION_PROGRESS.md#december-26--clearance-behind-the-shield) · [Fitting gloves around rings](EXPEDITION_PROGRESS.md#december-26--fitting-gloves-around-rings) · [Airborne ankles](EXPEDITION_PROGRESS.md#december-24--airborne-ankles) · [Guard while stepping down](EXPEDITION_PROGRESS.md#december-24--guard-while-stepping-down) · [Stepping down from the saddle](EXPEDITION_PROGRESS.md#december-24--stepping-down-from-the-saddle) · [Releasing the reins](EXPEDITION_PROGRESS.md#december-24--releasing-the-reins) · [Walking onto the ferry](EXPEDITION_PROGRESS.md#december-24--walking-onto-the-ferry) · [Losing the ground under a jump](EXPEDITION_PROGRESS.md#december-24--losing-the-ground-under-a-jump) · [Boarding deck contact](EXPEDITION_PROGRESS.md#december-24--boarding-deck-contact) · [Falling across a ramp](EXPEDITION_PROGRESS.md#december-24--falling-across-a-ramp) · [Fitted toe guards](EXPEDITION_PROGRESS.md#december-24--fitted-toe-guards) · [Equipped ankle movement](EXPEDITION_PROGRESS.md#december-24--equipped-ankle-movement) · [Footing on repaired crossings](EXPEDITION_PROGRESS.md#december-24--footing-on-repaired-crossings) · [Rounded wrist guards](EXPEDITION_PROGRESS.md#december-24--rounded-wrist-guards) · [Fenn’s reef fins](EXPEDITION_PROGRESS.md#december-24--fenns-reef-fins) · [Opening the throwing hand](EXPEDITION_PROGRESS.md#december-23--opening-the-throwing-hand) · [Turning without stretching](EXPEDITION_PROGRESS.md#december-23--turning-without-stretching) · [Closing a hand around a shield](EXPEDITION_PROGRESS.md#december-23--closing-a-hand-around-a-shield) · [Keeping the thumb extended](EXPEDITION_PROGRESS.md#december-23--keeping-the-thumb-extended) · [Knuckle seams](EXPEDITION_PROGRESS.md#december-23--knuckle-seams) · [Opening the right hand](EXPEDITION_PROGRESS.md#december-23--opening-the-right-hand) · [Hands during conversation](EXPEDITION_PROGRESS.md#december-23--hands-during-conversation) · [Bracer fit](EXPEDITION_PROGRESS.md#december-23--bracer-fit) · [Gloves and bracers in motion](EXPEDITION_PROGRESS.md#december-23--gloves-and-bracers-in-motion) · [Opening the empty hand](EXPEDITION_PROGRESS.md#december-22--opening-the-empty-hand) · [Holding a moving blade](EXPEDITION_PROGRESS.md#december-22--holding-a-moving-blade) · [Drawing the bow](EXPEDITION_PROGRESS.md#december-22--drawing-the-bow) · [Resident greetings](EXPEDITION_PROGRESS.md#december-17--resident-greetings) · [Palm and webbing studies](proofs/expedition-joint-lM2T5hBO/README.md#hero-close-ups)
- [x] Skin, scales, bark, fur and other organic materials · [Bark on the hands and face](EXPEDITION_PROGRESS.md#december-26--bark-on-the-hands-and-face) · [Kiln skin in Chrome](EXPEDITION_PROGRESS.md#december-24--kiln-skin-in-chrome) · [Shaded horn](EXPEDITION_PROGRESS.md#december-24--shaded-horn) · [Armor in sun and moonlight](EXPEDITION_PROGRESS.md#december-23--armor-in-sun-and-moonlight) · [Portrait lighting](EXPEDITION_PROGRESS.md#december-23--portrait-lighting) · [Complexions beyond the face](EXPEDITION_PROGRESS.md#december-23--complexions-beyond-the-face) · [Nine mount coats](EXPEDITION_PROGRESS.md#december-23--nine-mount-coats) · [Fur on six creatures](EXPEDITION_PROGRESS.md#december-23--fur-on-six-creatures) · [Surface lighting in Chrome](proofs/expedition-hide-suDwczOX/README.md). [Shell growth bands and newt scales](proofs/expedition-tracks-uNxoUIJ6/README.md) checked in both renderers. Other families still need review.
- [x] Anatomically appropriate joints · [Chasing across a step](EXPEDITION_PROGRESS.md#december-26--chasing-across-a-step) · [Riding over a deck edge](EXPEDITION_PROGRESS.md#december-26--riding-over-a-deck-edge) · [Crossing a raised deck](EXPEDITION_PROGRESS.md#december-26--crossing-a-raised-deck) · [A quieter landing](EXPEDITION_PROGRESS.md#december-26--a-quieter-landing) · [Casting over the shoulder](EXPEDITION_PROGRESS.md#december-26--casting-over-the-shoulder) · [Clearing the ground](EXPEDITION_PROGRESS.md#december-26--clearing-the-ground) · [Mount knees and hocks](EXPEDITION_PROGRESS.md#december-24--mount-knees-and-hocks) · [Bat wrist motion](EXPEDITION_PROGRESS.md#december-24--bat-wrist-motion) · [Wolf elbows and wrists](EXPEDITION_PROGRESS.md#december-24--wolf-elbows-and-wrists) · [Enemy landings at ramp edges](EXPEDITION_PROGRESS.md#december-24--enemy-landings-at-ramp-edges) · [Kiln newt knees](EXPEDITION_PROGRESS.md#december-24--kiln-newt-knees) · [Canter steering](EXPEDITION_PROGRESS.md#december-24--canter-steering) · [A guide turning back](EXPEDITION_PROGRESS.md#december-23--a-guide-turning-back) · [Braking into a rear shot](EXPEDITION_PROGRESS.md#december-23--braking-into-a-rear-shot) · [Knees and boots on a turn](EXPEDITION_PROGRESS.md#december-23--knees-and-boots-on-a-turn) · [Landing from the saddle](EXPEDITION_PROGRESS.md#december-21--landing-from-the-saddle) · [Independent mount foot placement](EXPEDITION_PROGRESS.md#december-15--riding-across-sailcloth-quay) verified at a ferry and on a stepped test surface.
- [x] Character silhouettes · [The Collector and fourteen rare hunts](EXPEDITION_PROGRESS.md#december-26--the-collector-and-fourteen-rare-hunts) · [Dismount fades](EXPEDITION_PROGRESS.md#december-24--keeping-the-legs-attached-during-fades) · [Picking a wing in flight](EXPEDITION_PROGRESS.md#december-24--picking-a-wing-in-flight) · [River guardian phases](EXPEDITION_PROGRESS.md#december-23--river-guardian-phases) · [Boss label clearance](EXPEDITION_PROGRESS.md#december-23--boss-label-clearance) · [Seeing Silt surge](EXPEDITION_PROGRESS.md#december-22--seeing-silt-surge) · [Portrait combat framing](EXPEDITION_PROGRESS.md#december-22--portrait-combat-framing) · [Enemy silhouettes and boss phases](EXPEDITION_PROGRESS.md#december-22--crownwater-eyes-and-goblin-turns) · [Keeping helmets below the leader crown](EXPEDITION_PROGRESS.md#december-22--keeping-helmets-below-the-leader-crown) · [Helmets in party portraits](EXPEDITION_PROGRESS.md#december-22--helmets-in-party-portraits) · [Regional armor shapes](EXPEDITION_PROGRESS.md#december-22--regional-armor-shapes) · [Shoulder lighting on all 38 outfits](EXPEDITION_PROGRESS.md#december-17--shoulder-plates-and-wings). [38 starting outfits and 10 hybrid fits](proofs/expedition-sunrise-ZcLCBZSr/README.md#compare-outfits) checked in Chrome and native Godot. [Aurik and the Walking Kiln](proofs/expedition-quarry-art-FmjAJqPR/browser.webp) now have distinct silhouettes. The [Archivist check](EXPEDITION_PROGRESS.md#december-22--an-undertow-that-survives-a-drain) raised roster coverage to 103 forms. The live phase comparison covers the nine contract champions, Steward, Collector and fourteen rare hunts at gameplay distance. Closely grouped party members can still overlap.
- [x] Race-specific anatomy · [Front and side views of all nine founders in 27 outfits](proofs/expedition-mantle-4eVFQWgr/outfits.jpg) show Kest’s beak, Sol’s tusks and Oren’s branching crown above the fitted collars. [The palm study](proofs/expedition-joint-lM2T5hBO/palms.webp) shows webbing between Fenn’s fingers. [All five of Fenn’s starting outfits](proofs/expedition-sunrise-ZcLCBZSr/creator.webp) leave the tail and fluke exposed.
- [x] Skeletal rigging · [A traveling curl below the book](EXPEDITION_PROGRESS.md#december-26--a-traveling-curl-below-the-book) · [Restoring limbs on Mac OpenGL](EXPEDITION_PROGRESS.md#december-26--restoring-limbs-on-mac-opengl) · [Wolf elbows and wrists](EXPEDITION_PROGRESS.md#december-24--wolf-elbows-and-wrists) · [Kiln newt knees](EXPEDITION_PROGRESS.md#december-24--kiln-newt-knees) · [Wolf stride and swimming speakers](EXPEDITION_PROGRESS.md#december-23--wolf-stride-and-swimming-speakers) · [Goblin knees](EXPEDITION_PROGRESS.md#december-23--goblin-knees) · [Lockjaw’s tail](EXPEDITION_PROGRESS.md#december-22--lockjaws-tail) · [Kiln newt tail](EXPEDITION_PROGRESS.md#december-22--kiln-newt-tail) · [Founder skeletons](EXPEDITION_PROGRESS.md#december-22--founder-skeletons) verified across 38 builds. Enemy joint checks in 34c757de cover 238 attachments on 18 forms across ten families. Run `godot --headless --path godot --script "$PWD/scripts/field_creature_contact_test.gd" --quit-after 600 -- --rigs`. The [wolf legs](EXPEDITION_PROGRESS.md#december-22--wolf-shoulders-under-load) and [goblin elbows](EXPEDITION_PROGRESS.md#december-22--a-stone-leaves-the-hand) now use weighted skinning. Other joints still use rigid mesh pivots. Full skin deformation and visual review remain open.
- [x] Skin weighting · [Rigid cuffs during a swing](EXPEDITION_PROGRESS.md#december-26--rigid-cuffs-during-a-swing) · [Mount knees and hocks](EXPEDITION_PROGRESS.md#december-24--mount-knees-and-hocks) · [Wolf elbows and wrists](EXPEDITION_PROGRESS.md#december-24--wolf-elbows-and-wrists) · [Kiln newt knees](EXPEDITION_PROGRESS.md#december-24--kiln-newt-knees) · [Wolf stride and swimming speakers](EXPEDITION_PROGRESS.md#december-23--wolf-stride-and-swimming-speakers) · [Goblin knees](EXPEDITION_PROGRESS.md#december-23--goblin-knees) · [Lockjaw’s tail](EXPEDITION_PROGRESS.md#december-22--lockjaws-tail) · [Kiln newt tail](EXPEDITION_PROGRESS.md#december-22--kiln-newt-tail) · [Paired Metal and Chrome](EXPEDITION_PROGRESS.md#december-22--background-metal-and-chrome) · [A stone leaves the hand](EXPEDITION_PROGRESS.md#december-22--a-stone-leaves-the-hand) · [Wolf shoulders under load](EXPEDITION_PROGRESS.md#december-22--wolf-shoulders-under-load) · [Fenn turns and Brin comes home](EXPEDITION_PROGRESS.md#december-22--fenn-turns-and-brin-comes-home) · [Flexible boot cuffs on the eight walking rigs](EXPEDITION_PROGRESS.md#december-17--knee-bends) checked with both robe cuts. [Fitted leg armor](EXPEDITION_PROGRESS.md#december-17--fitted-leg-armor) checked at two angles on Alden with motion tests across 38 outfits.
- [x] Clothing deformation · [Jumping in leather and plate](EXPEDITION_PROGRESS.md#december-25--jumping-in-leather-and-plate) · [Folding the mail coat](EXPEDITION_PROGRESS.md#december-24--folding-the-mail-coat) · [Airborne ankles](EXPEDITION_PROGRESS.md#december-24--airborne-ankles) · [Robes in the saddle](EXPEDITION_PROGRESS.md#december-24--robes-in-the-saddle) · [Falling across a ramp](EXPEDITION_PROGRESS.md#december-24--falling-across-a-ramp) · [Shoulder inspection](EXPEDITION_PROGRESS.md#december-24--shoulder-inspection) · [Fitted sleeve folds](EXPEDITION_PROGRESS.md#december-23--fitted-sleeve-folds) · [Sleeves after a shoulder upgrade](EXPEDITION_PROGRESS.md#december-22--sleeves-after-a-shoulder-upgrade) · [Knee clearance](EXPEDITION_PROGRESS.md#december-22--knee-clearance) · [Robes on the ground](EXPEDITION_PROGRESS.md#december-22--robes-on-the-ground) · [Stitching the leaves](EXPEDITION_PROGRESS.md#december-20--stitching-the-leaves-into-the-robe) · [Following the heel](EXPEDITION_PROGRESS.md#december-20--following-the-heel-through-a-stride) · [Nine mantle fits, turns and sprint recovery](proofs/expedition-drape-pZ6PBEwn/README.md)
- [x] [Layered leather coat and strap fittings](EXPEDITION_PROGRESS.md#december-25--fitting-the-leather-coat)
- [x] [Mill Warden forged shoulder caps and replacement checks](proofs/expedition-metal-bn1hl8WZ/README.md)
- [x] Equipment attachment · [Carrying a shield](EXPEDITION_PROGRESS.md#december-23--carrying-a-shield)
- [x] Character customization · Reviewed [three face contours across nine races](proofs/expedition-contour-HtGu7aEY/README.md) and [reset and undo on a phone layout](proofs/expedition-portraits-Bu5COM1Y/appearance.webp). [Class comparisons and per-hero drafts](proofs/expedition-drafts-tqwhz058/README.md) preserve the chosen appearance. [Rook’s high crown and Fenn’s swept fins](EXPEDITION_PROGRESS.md#december-19--volcanic-and-aquatic-crests) survived save and reload in Chrome with mouse and emulated touch.
- [x] Visible individuality between characters · [Reading the Toll Archer](EXPEDITION_PROGRESS.md#december-26--reading-the-toll-archer) · [Vault Ringer](EXPEDITION_PROGRESS.md#december-26--vault-ringer) · [Dye and woven edges](EXPEDITION_PROGRESS.md#december-26--dye-and-woven-edges) · [Isel in the snow](EXPEDITION_PROGRESS.md#december-24--snowfield-weaving) · [Guild instructors and Ninth Lock speakers](EXPEDITION_PROGRESS.md#december-24--recognizing-the-guild-instructors) · [Preparing town residents](EXPEDITION_PROGRESS.md#december-23--preparing-town-residents) · [Complexions beyond the face](EXPEDITION_PROGRESS.md#december-23--complexions-beyond-the-face) · [Pip and Pella](EXPEDITION_PROGRESS.md#december-23--recognizing-the-trainers) · [Eight homeland shields](EXPEDITION_PROGRESS.md#december-22--shields-and-carrying-poses) · [Class-specific quiver fittings](EXPEDITION_PROGRESS.md#december-19--a-free-hand-for-the-bowstring). [Harpstring longbow and Ironbound maul](EXPEDITION_PROGRESS.md#december-19--harp-strings-and-a-hooked-maul). [The opening portrait](EXPEDITION_PROGRESS.md#december-19--rowan-in-the-opening-scene) reflects the saved appearance. [Nine quest givers](proofs/expedition-residents-xBmXw4RT/hosts.webp) keep their field faces, headwear and clothing in dialogue. Wider cast review remains open.

Maintain a diverse set of original playable societies including aquatic,
volcanic, treant, human, dwarven, elven, ogre and frost-oriented peoples,
along with other established races.

Each race must have distinctive:

- [x] Physical characteristics · Compare [all 38 starting outfits](proofs/expedition-sunrise-ZcLCBZSr/creator.webp) and [nine close portraits](proofs/expedition-gaze-TsuN2Om5/front.webp). Brin’s compact build and Sol’s broad shoulders read at full length. The portraits distinguish Alden’s cropped beard, Mira’s long ears and braids, Vara’s cheek markings, Kest’s hooked bill, Oren’s bark, Rook’s basalt spires and Fenn’s cheek fins.
- [x] Movement · [Three Pine Hunters at the same speed](EXPEDITION_PROGRESS.md#december-24--three-pine-hunters-at-the-same-speed) · [Nine browser runs and stops](proofs/expedition-gaits-3chdsdJE/browser.webp) · [Braking in the saddle](EXPEDITION_PROGRESS.md#december-24--braking-in-the-saddle) · [Nightfin after a short pause](EXPEDITION_PROGRESS.md#december-23--nightfin-after-a-short-pause) · [Facing the harvest](EXPEDITION_PROGRESS.md#december-23--facing-the-harvest) · [Switching targets](EXPEDITION_PROGRESS.md#december-23--switching-targets-during-a-swing) · [Hushwing and the mill bats](EXPEDITION_PROGRESS.md#december-23--hushwing-and-the-mill-bats) · [Opening the archive](EXPEDITION_PROGRESS.md#december-23--opening-the-archive) · [Reading a cast in motion](EXPEDITION_PROGRESS.md#december-23--reading-a-cast-in-motion) · [Goblins coming to a stop](EXPEDITION_PROGRESS.md#december-23--goblins-coming-to-a-stop) · [Lockjaw’s aim and recovery](EXPEDITION_PROGRESS.md#december-23--biting-across-a-ramp) · [Reef mantis melee reach](EXPEDITION_PROGRESS.md#december-22--reef-mantis-melee-reach) · [Glasshouse residents in motion](EXPEDITION_PROGRESS.md#december-22--glasshouse-residents-in-motion) · [Fenn’s swim stroke](EXPEDITION_PROGRESS.md#december-22--following-the-tail-beat)
- [x] Posture · [Nine resting poses](proofs/expedition-contact-dEW69LnA/poses.webp) and [release into movement](EXPEDITION_PROGRESS.md#december-22--frostblades-at-rest)
- [x] Cultural identity · [Nine homeland customs](proofs/expedition-homes-iqw0sfvs/natives.jpg), [town decisions and exchanges](proofs/expedition-rewards-wV4RRPuL/towns.md)
- [x] Architecture · [Nine homeland plazas](EXPEDITION_PROGRESS.md#december-23--nine-homeland-plazas) · [Shell and clay roofs](EXPEDITION_PROGRESS.md#december-22--shell-and-clay-roofs) · [A pearl and a kelp frond](EXPEDITION_PROGRESS.md#december-21--a-pearl-and-a-kelp-frond) · [Finding the return stones](EXPEDITION_PROGRESS.md#december-22--finding-the-return-stones)
- [x] Clothing · [Tail, feather and winter cuts](proofs/expedition-contact-dEW69LnA/frost.webp), [kiln, foundry and highland robes](proofs/expedition-contact-dEW69LnA/poses.webp) and [regional guard fittings](proofs/expedition-strikes-B4JQU0RB/blade.webp)
- [x] Equipment design · [Weapons after a class change](EXPEDITION_PROGRESS.md#december-23--weapons-after-a-class-change) · [Quiver accessories and alternate renderer issue](EXPEDITION_PROGRESS.md#december-23--quiver-accessories) · [Frostblade swords and shoulders](proofs/expedition-contact-dEW69LnA/frost.webp) for Kest, Fenn and Vara and [shields and shoulders](proofs/expedition-strikes-B4JQU0RB/blade.webp) for Alden, Brin, Mira, Oren, Rook and Sol. These cover a distinctive kit per race. Some classes still share weapons.
- [x] Starting environment · [Nine homeland plazas](EXPEDITION_PROGRESS.md#december-23--nine-homeland-plazas) · [The drowned ledger](EXPEDITION_PROGRESS.md#december-22--the-drowned-ledger) · [Kest’s raided nest](EXPEDITION_PROGRESS.md#december-21--the-raided-nest)
- [x] Racial traits
- [x] Available classes
- [x] Gathering or combat advantages

Preserve meaningful race and class restrictions.

Improve enemies with anatomically convincing models, distinct silhouettes,
behavior, animations and regional variations.

Include elite enemies, uncommon creatures and memorable bosses.

## 5. ANIMATION AND MOVEMENT

### December 16 priority · Movement realism

Use the weight, responsiveness and coordination of classic fantasy MMO movement as a quality reference. Compare original Kithlands animation with real gait and jumping footage. Judge the result in motion at normal play speed as well as frame by frame.

- [x] [Blend push-off into flight and plant a mount’s feet when stopping after touchdown](EXPEDITION_PROGRESS.md#december-18--carrying-speed-through-jump-contact)
- [x] [Keep trainer names clear of jumping heroes](EXPEDITION_PROGRESS.md#december-18--jumping-past-a-trainer)
- [x] [Clear nearby carried objects when looking back at a hero](EXPEDITION_PROGRESS.md#december-18--keeping-vara-visible-beside-a-vendor)
- [x] [Check sideways steps on homeland slopes](EXPEDITION_PROGRESS.md#december-17--talons-at-ramp-edges) in both directions with a stop and a brief reversal. Include Kest’s outer talons at the start of a grade.
- [x] [Shorten sideways steps](EXPEDITION_PROGRESS.md#december-17--sideways-steps) and check planted ankles through [direction changes](EXPEDITION_PROGRESS.md#december-23--reversing-a-sidestep) and braking at 30, 60 and 120 Hz across the eight walking races.
- [x] [Reverse the arm swing when backpedaling](EXPEDITION_PROGRESS.md#december-17--arm-swing-while-backing-up) across eight walking races and verify forward motion at two speeds.
- [x] Review walking and running for every race. [Nine real-time browser routes](proofs/expedition-bucklers-61HmLzkG/strides.webp) cover both speeds, stops and reversals, including Fenn’s swimming gait. Across [96 support measurements](proofs/expedition-stance-PiYexxy5/support.csv) at 30, 60 and 120 Hz, all 48 walking trials had double support and no airborne frames. Native and uneven terrain comparisons remain in the movement checks below. [Walking over the planted foot](EXPEDITION_PROGRESS.md#december-20--walking-over-the-planted-foot) · [A steadier walking stride](EXPEDITION_PROGRESS.md#december-20--a-steadier-walking-stride) · [Fenn changes direction](EXPEDITION_PROGRESS.md#december-20--fenn-changes-direction) · [Keeping pace through quick commands](EXPEDITION_PROGRESS.md#december-20--keeping-pace-through-quick-commands) · [Springkeeper grip and robe](EXPEDITION_PROGRESS.md#december-19--the-crook-and-the-knee-guard) checked during travel. [Nine full-width browser routes](EXPEDITION_PROGRESS.md#december-19--nine-movement-routes) include jumps, stops and reverse steps. [Hip motion and foot roll](EXPEDITION_PROGRESS.md#december-19--weight-transfer-on-foot) checked in Chrome and headless tests. Check heel strike, roll through the foot, toe push-off, hip weight transfer, opposing arm swing and head stability. Keep planted feet fixed across turns, slopes, strafing, acceleration and braking. [First turns](EXPEDITION_PROGRESS.md#december-17--turning-before-the-first-step) checked in both directions for all eight walking races. [Manual stops](EXPEDITION_PROGRESS.md#december-17--facing-after-a-strafe) tested on all nine races, with browser comparisons for Alden and Fenn.
- [x] [Preserve jump arcs when casting or harvesting and keep paused guides facing the visitor](EXPEDITION_PROGRESS.md#december-19--landing-into-a-harvest-and-stopping-to-talk)
- [x] Review standing and moving jumps for every race. [Metal views of all nine founders](EXPEDITION_PROGRESS.md#december-22--standing-and-running-jumps-on-metal) · [Nine jumps at contact](EXPEDITION_PROGRESS.md#december-22--nine-jumps-at-contact) · [Turning after touchdown](EXPEDITION_PROGRESS.md#december-22--turning-after-touchdown) · [Jumping during a switch](EXPEDITION_PROGRESS.md#december-21--jumping-during-a-switch) · [Turning during a standing jump](EXPEDITION_PROGRESS.md#december-21--turning-during-a-standing-jump) · [Standing turn contact](EXPEDITION_PROGRESS.md#december-20--turning-in-a-standing-jump-and-looking-back) checked on all nine mounts. [Front and rear views](EXPEDITION_PROGRESS.md#december-19--front-and-rear-jump-review) reviewed for all nine in Chrome. [Fenn’s bridge crossing](EXPEDITION_PROGRESS.md#december-19--fenn-over-a-raised-deck) now passes alongside all eight walkers. [Check Fenn’s airborne hip and fin motion](EXPEDITION_PROGRESS.md#december-19--fenns-airborne-tail). Show anticipation, extension, a continuous arc, landing compression and a smooth return to stride. Preserve steering and the race’s own gestures. [Running landings](proofs/expedition-landing-k6BXaxGI/README.md) checked at the contact event on flat ground for eight walking races. [Running takeoff](proofs/expedition-takeoff-eJRHy4yI/README.md) checked with regular and staggered input. [Turns and stops on slopes](proofs/expedition-hillside-osLtueWx/README.md) checked across 288 jumps on homeland grades. [Last-second steering](proofs/expedition-steering-PVikOa6G/README.md) checked at three frame rates. [Uneven frame timing](EXPEDITION_PROGRESS.md#december-16--uneven-frames-on-slopes) checked in both orders. [Close camera response](EXPEDITION_PROGRESS.md#december-17--smoother-jump-camera) measured for all nine races on foot and mounted. The [standing](proofs/expedition-riders-W1v5xIzj/standing.webp) and [moving](proofs/expedition-riders-W1v5xIzj/moving.webp) browser sequences cover all nine heroes. The [Metal poses](proofs/expedition-first-Xlwdq7iT/poses.webp) show normal and reduced motion in midair. Native takeoff through recovery remains open for both jump types on all nine heroes.
- [x] [Ease the guide’s waving or working arm into the first walking stride](EXPEDITION_PROGRESS.md#december-18--lowering-a-greeting-on-departure) · [Hands, gaze and stepping aside](EXPEDITION_PROGRESS.md#december-22--speaking-at-close-range)
- [x] [Check trade and festival steps](EXPEDITION_PROGRESS.md#december-17--workers-in-the-square) across nine races at three frame rates and on a slope with variable frame intervals.
- [x] [Plant a moving jelly during compression](EXPEDITION_PROGRESS.md#december-25--jelly-landings) through turns at both sizes.
- [x] [Ground stunned bats](EXPEDITION_PROGRESS.md#december-26--grounding-a-stunned-bat) through the counterattack window and check the return to flight.
- [x] [Give stunned wolves a grounded recovery](EXPEDITION_PROGRESS.md#december-17--wolf-stagger) with planted paws at both sizes.
- [x] [Reduce wolf animation cost](EXPEDITION_PROGRESS.md#december-17--wolf-animation-cost) and compare the sampled poses against the previous build.
- [x] [Preserve wolf paw placement offscreen](EXPEDITION_PROGRESS.md#december-17--paws-on-reentry) through stops, turns and defeat without updating the hidden paw meshes.
- [x] [Separate stationary wolf howls from traveling leaps](EXPEDITION_PROGRESS.md#december-26--raising-the-muzzle) and check paw contact and reduced motion.
- [x] [Signal the cart drop](EXPEDITION_PROGRESS.md#december-25--quarry-hoist) with a planted two-handed pull and distinct ground markings.
- [x] [Throw stones from the animated hand](EXPEDITION_PROGRESS.md#december-17--throwing-a-stone) and cancel unreleased shots on interruption, defeat or hiding.
- [x] [Nock a physical arrow on the longbow](EXPEDITION_PROGRESS.md#december-17--nocking-a-longbow) and check the draw, handoff and weapon change for seven hunter and Skald combinations. [Match the full arrow to the launch arc](EXPEDITION_PROGRESS.md#december-20--aiming-along-the-arrow-arc).
- [x] [Give residents room during mounted conversations](EXPEDITION_PROGRESS.md#december-17--room-at-the-bridle) and test both shoulders and a frontal approach on all nine mounts.
- [x] [Turn the controlled hero toward the speaker](EXPEDITION_PROGRESS.md#december-17--listening-to-residents) on foot and in the saddle, check the first turn from rest and release the pose on combat.
- [x] [Talk to quest givers while mounted](EXPEDITION_PROGRESS.md#december-17--talking-from-the-saddle) in the Vale and check wilderness hunt acceptance. Keep combat, trade, loot and gathering dismounts.
- [x] [Aim the speaking resident’s head and eyes at the controlled hero](EXPEDITION_PROGRESS.md#december-17--eye-contact) across changes in height. Check farewell and combat interruption.
- [x] [Shift courier weight onto the supporting leg](EXPEDITION_PROGRESS.md#december-17--courier-weight-transfer) across eight walking lineages, checking head sway, boot contact and pivots on slopes.
- [x] [Aim courier glances at the visitor blocking the lane](EXPEDITION_PROGRESS.md#december-17--couriers-yielding-to-visitors) and anchor the beads exposed by the turn.
- [x] [Ease courier pace at dusk](EXPEDITION_PROGRESS.md#december-17--courier-pace-at-dusk) and through rainfall while yielding to visitors.
- [x] Ease the courier’s arm and light through the [lantern handoff](EXPEDITION_PROGRESS.md#december-17--lantern-handoff) at dusk and dawn.
- [x] [Place residents on raised paths](EXPEDITION_PROGRESS.md#december-17--residents-on-raised-paths) and check stone seams, deck edges and unloading for nine courier models.
- [x] Check [courier boots at both ends of ramps](EXPEDITION_PROGRESS.md#december-17--courier-boots-on-ramps) in both directions at four stride offsets for all eight walking lineages.
- [x] [Handle a full second between guide positions](EXPEDITION_PROGRESS.md#december-17--longer-gaps-between-guide-positions) during reversals for all nine lineages and preserve the separate relocation check.
- [x] [Keep guides moving through delayed position updates](EXPEDITION_PROGRESS.md#december-17--delayed-guide-updates) while preserving real relocations.
- [x] [Check sideways travel through escort reversals](EXPEDITION_PROGRESS.md#december-23--escort-footing) including 170° turns in both directions and a full reversal with delayed updates.
- [x] [Turn before running back](EXPEDITION_PROGRESS.md#december-17--escort-reversals) on sudden escort reversals. Measure all nine guides at 30, 60 and 120 Hz and inspect walking and swimming guides in Chrome.
- [x] [Instructors returning to view](EXPEDITION_PROGRESS.md#december-25--instructors-returning-to-view) · [Match traveling instructor steps to distance](proofs/expedition-stride-owCkQesD/steps.webp). At 2.25 m/s the eight walking lineages now take about 169 steps per minute instead of 270. Fenn retains the swimming cycle. Run field_civic_test.gd with -- --instructors for the slope, stop, turn and return at 30, 60 and 120 Hz. The largest steady drift of the quieter heel was 0.042 m/s and the largest contact gap was 0.0035 local units. In each Chrome pair the prior Alden walk is on the left. The right shows the revised stride at the same instant. The bottom row shows braking and turning to a visitor.
- [x] Check instructors crossing a parked mount and a companion during a shift. Preserve the server interaction radius, planted feet and return to the route. [Passing the party](EXPEDITION_PROGRESS.md#december-21--passing-the-party)
- [x] Apply the same movement standard to NPCs, including residents, quest givers, vendors, workers, patrols and companions. [Crossing an escape route](EXPEDITION_PROGRESS.md#december-24--crossing-an-escape-route) · [Looking up from work](EXPEDITION_PROGRESS.md#december-24--looking-up-from-work) · [Workshop signs and guide clearance](EXPEDITION_PROGRESS.md#december-23--workshop-signs-and-guide-clearance) · [Sunwash greetings](EXPEDITION_PROGRESS.md#december-23--sunwash-greetings) · [Room for regional hosts](EXPEDITION_PROGRESS.md#december-23--room-for-regional-hosts) · [Facing a visitor](EXPEDITION_PROGRESS.md#december-23--facing-a-visitor) · [Room for the rescue crew](EXPEDITION_PROGRESS.md#december-23--room-for-the-rescue-crew) · [Crew landings](EXPEDITION_PROGRESS.md#december-23--crew-landings) · [Wolf stride and swimming speakers](EXPEDITION_PROGRESS.md#december-23--wolf-stride-and-swimming-speakers) · [Street lamps and night watch](EXPEDITION_PROGRESS.md#december-23--street-lamps-and-night-watch) · [A visitor blocks a speaker](EXPEDITION_PROGRESS.md#december-23--a-visitor-blocks-a-speaker) · [A clear path after dialogue](EXPEDITION_PROGRESS.md#december-23--a-clear-path-after-dialogue) · [Passing a courier head-on](EXPEDITION_PROGRESS.md#december-23--passing-a-courier-head-on) · [Passing an escort](EXPEDITION_PROGRESS.md#december-23--passing-an-escort) · [Two visitors at a delivery stop](EXPEDITION_PROGRESS.md#december-23--two-visitors-at-a-delivery-stop) · [Pausing work](EXPEDITION_PROGRESS.md#december-23--pausing-work-to-greet-a-visitor) · [Kingfisher Bridge](EXPEDITION_PROGRESS.md#december-23--the-memorial-at-kingfisher-bridge) · [Couriers at a blocked turnaround](EXPEDITION_PROGRESS.md#december-23--couriers-at-a-blocked-turnaround) · [Turning to greet a rider](EXPEDITION_PROGRESS.md#december-22--turning-to-greet-a-rider) · [Goblin turns](EXPEDITION_PROGRESS.md#december-22--crownwater-eyes-and-goblin-turns) · [Room for passing couriers](EXPEDITION_PROGRESS.md#december-22--room-for-passing-couriers) · [Workers changing jobs](EXPEDITION_PROGRESS.md#december-22--the-toll-collector-reaches-rook) · [Making room at the stall](EXPEDITION_PROGRESS.md#december-22--making-room-at-the-stall). [Returning to a patrol](EXPEDITION_PROGRESS.md#december-21--returning-to-a-patrol). [Greeting a mounted visitor](EXPEDITION_PROGRESS.md#december-21--greeting-a-mounted-visitor) · [Weight over the planted foot](EXPEDITION_PROGRESS.md#december-20--weight-over-the-planted-foot) · [Glasshouse workers](EXPEDITION_PROGRESS.md#december-20--working-across-the-glasshouse-counter) · [Room at the quay](EXPEDITION_PROGRESS.md#december-20--making-room-at-the-quay) · [Walking around the party after a lesson](EXPEDITION_PROGRESS.md#december-20--walking-around-the-party-after-a-lesson). [Instructors between watches](EXPEDITION_PROGRESS.md#december-20--instructors-between-watches) walk back after late lessons. [Traders on uneven paving](EXPEDITION_PROGRESS.md#december-20--trader-foot-placement-at-paving-seams) checked on arrival and after turning. [Party spacing around five residents](EXPEDITION_PROGRESS.md#december-19--room-at-the-farm) checked across 120 approaches. [Raised and recessed paving](EXPEDITION_PROGRESS.md#december-19--boots-on-uneven-paving) checked with eight walking rigs. [Pausing on the trail](EXPEDITION_PROGRESS.md#december-19--pausing-on-the-trail) keeps the guide selectable where they stopped. Check believable idle shifts, start and stop transitions, gaze and torso turns toward the player, planted feet during dialogue, tool and prop contact during work, route following, avoidance and resuming an interrupted task without snapping. Review humanoid and nonhuman examples in every region. [Load all three region scripts](EXPEDITION_PROGRESS.md#december-17--loading-the-travel-camera) with the same visitor bounds. [Courier stops](proofs/expedition-dispatch-dSriHFLd/README.md) checked in Chrome and at three frame rates. [Courier foot placement](proofs/expedition-footfalls-ZDr7UDhh/README.md) checked on level ground for eight walking races. [Courier slope contact](proofs/expedition-grade-vPCcoEGG/README.md) checked on two opposing grades for the same eight rigs. [Courier turns](proofs/expedition-pivot-RIn5uf9D/README.md) checked at both ends of the route at ordinary and rainy morning speeds. [Standing conversations](proofs/expedition-listening-2cuBK6nB/README.md) checked for six roles, including pausing and resuming work. [Turning toward visitors](proofs/expedition-visitor-eY8JQpPD/README.md) checked on level ground, including departure as a guide. [Swimming residents](proofs/expedition-fluke-SyrdElqX/README.md) checked for tail follow-through during visitor and courier turns. [Traveling instructors](proofs/expedition-instructors-QblQmeQP/README.md) tested on a grade with 10 Hz position updates for all nine lineages. [Departure turns](proofs/expedition-return-puOIbOOO/README.md) checked at uneven update intervals with route headings verified for all 40 shifts. [Active escorts](EXPEDITION_PROGRESS.md#december-17--walking-with-a-guide) checked on a uniform slope through a right-angle turn, stopping and restarting with uneven reports. [Escort turns and stops](EXPEDITION_PROGRESS.md#december-17--escort-turns-and-stops) measured on all eight walking rigs. [Companions at corners](EXPEDITION_PROGRESS.md#december-17--companions-at-corners) checked against navigation obstacles and all 18 routes. [Post-reward arrivals](EXPEDITION_PROGRESS.md#december-17--returning-after-a-reward) checked through save and reload with Brin and in headless motion tests for all nine lineages. [Return clearance](EXPEDITION_PROGRESS.md#december-17--leaving-room-at-the-stall) checked at a blocked station and around a visitor. [Yielding to a visitor](EXPEDITION_PROGRESS.md#december-17--yielding-to-a-visitor) checked on three parts of the courier route. [Late crossings and party members](EXPEDITION_PROGRESS.md#december-17--crossing-a-courier-route) tested for all nine courier models. [Mounted visitors](EXPEDITION_PROGRESS.md#december-17--room-for-mounts) checked from both directions with nine mounts. [First stance and turn](EXPEDITION_PROGRESS.md#december-17--a-trader-on-a-slope) checked on level ground and two slopes. [Confluence rescues, irregular ground, crowds and tool checks](EXPEDITION_PROGRESS.md#december-23--calling-for-help). [Mixed party movement beside workers in all 15 markets](EXPEDITION_PROGRESS.md#december-24--room-for-market-workers).
- [x] [Mounted walking turns](EXPEDITION_PROGRESS.md#december-17--mounted-walking-turns) at 10 Hz snapshot cadence across nine mounts, including the approaches and exits. Inspected straight walking profiles of all nine riders in Chrome. [Changing the canter lead](EXPEDITION_PROGRESS.md#december-21--changing-the-canter-lead). [Looking through a turn](EXPEDITION_PROGRESS.md#december-21--looking-through-a-turn). [Mounted turns on uneven frames](EXPEDITION_PROGRESS.md#december-22--mounted-turns-on-uneven-frames).
- [x] [Four-beat mounted walk](EXPEDITION_PROGRESS.md#december-17--walking-in-the-saddle) with level-ground support, saddle travel and hoofbeat tests across nine mounts.
- [x] [Complete patrol turns on short steps](EXPEDITION_PROGRESS.md#december-19--ground-patrol-turns) and check retargeting for ten enemy rigs. Inspect reef mantis and kiln newt foot placement in both benchmark worlds.
- [x] Review wildlife, animal enemies and every mount family. [Interrupted turns across all nine mounts, wildlife and enemies](EXPEDITION_PROGRESS.md#december-23--stopping-halfway-through-a-turn) · [Following the turn](EXPEDITION_PROGRESS.md#december-23--following-the-turn) · [Reversing a mounted turn](EXPEDITION_PROGRESS.md#december-23--reversing-a-mounted-turn) · [Jumping from the saddle](EXPEDITION_PROGRESS.md#december-23--jumping-from-the-saddle) · [Wolf stride and swimming speakers](EXPEDITION_PROGRESS.md#december-23--wolf-stride-and-swimming-speakers) · [Landing after a stop](EXPEDITION_PROGRESS.md#december-23--landing-after-a-stop) · [Taking the saddle](EXPEDITION_PROGRESS.md#december-23--taking-the-saddle) · [Short steps in a tight turn](EXPEDITION_PROGRESS.md#december-23--short-steps-in-a-tight-turn) · [A fox turns to flee](EXPEDITION_PROGRESS.md#december-23--a-fox-turns-to-flee) · [Landing on sloping banks](EXPEDITION_PROGRESS.md#december-23--lamps-and-sloping-banks) · [Leaping over paving](EXPEDITION_PROGRESS.md#december-23--leaping-over-paving) · [Backing a mount](EXPEDITION_PROGRESS.md#december-23--backing-a-mount) · [Slopes and flight paths](EXPEDITION_PROGRESS.md#december-23--wildlife-on-a-slope-and-in-flight) · [Moths in the rain](EXPEDITION_PROGRESS.md#december-23--moths-in-the-rain) · [Turning into the roost](EXPEDITION_PROGRESS.md#december-23--turning-into-the-roost) · [Eight legs on the tide flats](EXPEDITION_PROGRESS.md#december-23--eight-legs-on-the-tide-flats) · [Four trails at ground level](EXPEDITION_PROGRESS.md#december-23--four-trails-at-ground-level) · [Fox paw contact](EXPEDITION_PROGRESS.md#december-23--fox-paw-contact) · [Feet on both sides of a step](EXPEDITION_PROGRESS.md#december-23--feet-on-both-sides-of-a-step) · [A visitor on the path](EXPEDITION_PROGRESS.md#december-22--a-visitor-on-the-path) · [Over the Glasshouse workshop](EXPEDITION_PROGRESS.md#december-22--over-the-glasshouse-workshop) · [When wildlife scatters](EXPEDITION_PROGRESS.md#december-22--when-wildlife-scatters) · [Bites and rider balance](EXPEDITION_PROGRESS.md#december-22--bites-and-rider-balance) · [Bites and wing beats](EXPEDITION_PROGRESS.md#december-22--bites-and-wing-beats) · [Ore newt footing](EXPEDITION_PROGRESS.md#december-22--ore-newt-footing) · [Between bounds](EXPEDITION_PROGRESS.md#december-22--between-bounds) · [From a turn into pursuit](EXPEDITION_PROGRESS.md#december-22--from-a-turn-into-pursuit) · [Planted feet in slow turns](EXPEDITION_PROGRESS.md#december-22--planted-feet-in-slow-turns) · [Looking into the turn](EXPEDITION_PROGRESS.md#december-22--looking-into-the-turn) · [Reading the newt before it erupts](EXPEDITION_PROGRESS.md#december-22--reading-the-newt-before-it-erupts) · [Shorter sidesteps](EXPEDITION_PROGRESS.md#december-22--shorter-sidesteps-in-the-saddle) · [Sideways reversals](EXPEDITION_PROGRESS.md#december-22--hoof-placement-on-sideways-reversals) · [Leaving room for a lunge](EXPEDITION_PROGRESS.md#december-21--leaving-room-for-a-lunge). [Pectoral fin movement](EXPEDITION_PROGRESS.md#december-21--pectoral-fin-movement) · [Predators coming to rest](EXPEDITION_PROGRESS.md#december-21--predators-coming-to-rest) · [Glassback and the Tollman](EXPEDITION_PROGRESS.md#december-21--glassback-and-the-tollman) · [After a missed strike](EXPEDITION_PROGRESS.md#december-21--after-a-missed-strike) · [Bracing through a strike](EXPEDITION_PROGRESS.md#december-21--bracing-through-a-strike) · [Turning to face a moving hero](EXPEDITION_PROGRESS.md#december-21--turning-to-face-a-moving-hero) · [Footing through guardian turns](EXPEDITION_PROGRESS.md#december-21--footing-through-guardian-turns) · [Guardian foot contact](EXPEDITION_PROGRESS.md#december-21--guardian-foot-contact) [Wings against the mill](EXPEDITION_PROGRESS.md#december-21--wings-against-the-mill) [Reading ground spells](EXPEDITION_PROGRESS.md#december-21--reading-ground-spells) [Tunnel rush](EXPEDITION_PROGRESS.md#december-21--tunnel-rush). [Reading a dive](EXPEDITION_PROGRESS.md#december-21--reading-a-dive). [Crossing plank seams](EXPEDITION_PROGRESS.md#december-20--crossing-plank-seams) · [The first mounted step](EXPEDITION_PROGRESS.md#december-20--the-first-mounted-step) · [Raised deck contact](EXPEDITION_PROGRESS.md#december-20--paws-and-boots-on-raised-decks) · [Wolf bites](EXPEDITION_PROGRESS.md#december-20--wolves-follow-a-sidestep) · [Swift banking](EXPEDITION_PROGRESS.md#december-20--swifts-in-flight) checked over three courts. [First-step contact](EXPEDITION_PROGRESS.md#december-19--the-first-mounted-step) checked on all nine walking mounts. [Turning in flight](EXPEDITION_PROGRESS.md#december-17--turning-in-flight) checked on three rigs at four frame rates. [Stationary mount turns](EXPEDITION_PROGRESS.md#december-17--mounts-turn-in-place) measured across nine mounts and three surfaces. [Rapid reversals](EXPEDITION_PROGRESS.md#december-17--changing-direction-on-a-mount) checked with uneven frame times. Match footfall order, stride length, suspension, shoulder and hip motion, neck balance and tail follow-through to the creature’s anatomy. Blend walks, faster gaits, corners and stops without skating or snapping. [Enemy facing and contact](proofs/expedition-aggro-FLxWN8CE/README.md) checked during party handoffs. [Planted wolf pivots](proofs/expedition-aggro-FLxWN8CE/pivot.webp) checked from rest at three frame rates. [Wolf recovery after retargeting](proofs/expedition-aggro-FLxWN8CE/recovery.webp) checked at both sizes. [Wolf paw contact](proofs/expedition-paw-VcdUtn6l/README.md) verified through a level bend at two scales. [Wolf recovery and braking](proofs/expedition-lunge-nvwvW1XM/README.md) tested with a lunge during acceleration. [Tight reversals and repeated attacks](proofs/expedition-chase-uwcpPlhV/README.md) checked at two scales. [Wolf jaw alignment](EXPEDITION_PROGRESS.md#december-17--wolf-bite-alignment) checked at contact during straight attacks and sudden reversals. [Bite height and moving targets](EXPEDITION_PROGRESS.md#december-23--wolf-bite-height) verified on three elevations. [Uphill and downhill bites across nine grade transitions](EXPEDITION_PROGRESS.md#december-23--biting-across-a-ramp) include rear paw drift and forepaw lift. [Directional mount travel](proofs/expedition-sidestep-vug2dM4D/README.md) covers steady reverse, sideways and diagonal motion on all nine mounts at three frame rates. [Incline transitions](proofs/expedition-crest-Y0Uebt7c/README.md) checked at both ends of each home grade. [Hoof placement during turns](proofs/expedition-bend-diLpZigA/README.md) measured in both directions for all nine mounts. [Braking and restarting](proofs/expedition-braking-qxAIRVau/README.md) checked across four stop phases and three frame rates on level ground.
- [x] [Steer in flight](EXPEDITION_PROGRESS.md#december-17--steering-in-flight) across nine mounts. Check foot slide, joint displacement and rider pitch during reversals.
- [x] [Keep planted feet steady through mounted turns on touchdown](proofs/expedition-yaw-UqDuLc4k/turns.csv) on nine mounts at three frame rates.
- [x] [Land into a sidestep](EXPEDITION_PROGRESS.md#december-17--landing-into-a-sidestep) at seven walking and transition speeds across nine mounts. Check paired foot clearance, stance slip, contact order and the following turns.
- [x] Review mount takeoff and landing. [Nine standing jumps](EXPEDITION_PROGRESS.md#december-22--nine-standing-jumps). [Landing into a turn](EXPEDITION_PROGRESS.md#december-21--landing-into-a-turn). [Two front feet before the hind pair](EXPEDITION_PROGRESS.md#december-21--two-front-feet-before-the-hind-pair). [Changing mounts after landing](EXPEDITION_PROGRESS.md#december-20--changing-mounts-after-landing). [Rider support through touchdown](EXPEDITION_PROGRESS.md#december-20--rider-support-through-touchdown) · [Running landings](EXPEDITION_PROGRESS.md#december-20--running-landings-on-four-feet) checked on nine rigs and the bay in Chrome. [Neck extension and landing brace](proofs/expedition-field-wTBBFae4/jump.webp) checked on the bay. [Jumping during a stop](EXPEDITION_PROGRESS.md#december-17--jumping-during-a-stop) checked across 486 combinations. [Standing jumps](EXPEDITION_PROGRESS.md#december-17--standing-mount-jumps) checked on nine mounts with 63 contact traces. Show hindquarter drive, foreleg tuck, early foreleg reach before touchdown, staggered contacts and weight absorption through the legs and spine. [Moving landings](proofs/expedition-touchdown-a2FF47ho/README.md) checked in eight directions at three frame rates, along with downhill braking.
- [x] Keep the [bay’s head clear of Hearthvale houses](EXPEDITION_PROGRESS.md#december-17--riding-past-hearthvale-houses) while riding and turning. Verify narrow paths and interactions on other mounts.
- [x] [Check running jumps and midair stops on both bridge edges](EXPEDITION_PROGRESS.md#december-19--jumping-on-foot-across-a-raised-span) for the eight bipedal heroes.
- [x] [Ease the saddle toward the landing slope and check braking on uneven frames](EXPEDITION_PROGRESS.md#december-18--banking-across-a-bridge)
- [x] [Check mounted jumps over a raised bridge](EXPEDITION_PROGRESS.md#december-17--jumping-across-bridge-edges) at both ends, in both directions, at speed and with a midair stop across nine mounts.
- [x] [Counterbalance the saddle on slopes](EXPEDITION_PROGRESS.md#december-17--rider-balance-on-slopes) with world-space head, torso, seat, boot and rein checks across all nine mount families and four rider builds.
- [x] [Stabilize the rider’s gaze](proofs/expedition-gaze-pykE4NE8/pitch.csv) through a running jump without reducing the forward fold. Check both hands during conversations.
- [x] Review rider and mount together. [Fitted riders and phone orders](EXPEDITION_PROGRESS.md#december-22--fitted-riders-and-phone-orders) · [Clearance at the hall windows](EXPEDITION_PROGRESS.md#december-22--clearance-at-the-hall-windows) · [Turning over a raised crossing](EXPEDITION_PROGRESS.md#december-22--turning-over-a-raised-crossing) · [Eight more mounted patrol encounters](EXPEDITION_PROGRESS.md#december-21--eight-more-mounted-patrol-encounters). [Riding into a patrol](EXPEDITION_PROGRESS.md#december-21--riding-into-a-patrol). [Bracers and reins](EXPEDITION_PROGRESS.md#december-20--keeping-bracers-clear-of-the-reins) · [Drake clearance and eight running landings](EXPEDITION_PROGRESS.md#december-20--room-for-the-drake-rider) checked in Chrome and headless tests. [Continuous landings](EXPEDITION_PROGRESS.md#december-19--continuous-mounted-landing-views) captured for Nightfin, Groveback and Moonclaw. [Three more side views](EXPEDITION_PROGRESS.md#december-19--three-unusual-steeds-at-rest-and-in-flight) inspected in Chrome. [Uneven frames](EXPEDITION_PROGRESS.md#december-19--rider-contact-during-uneven-frames) tested on all nine mounts. [Braking into a turn](EXPEDITION_PROGRESS.md#december-19--turning-as-the-mount-stops) checked on all nine mounts. [Banking into a turn](EXPEDITION_PROGRESS.md#december-19--riding-and-running-through-bends) checked on all nine models headlessly and the bay in Chrome. [Rise in the stirrups](EXPEDITION_PROGRESS.md#december-17--rising-in-the-stirrups) checked on eight booted riders and the seated swimmer. Keep the seat aligned with the saddle, allow the pelvis to follow the gait, stabilize torso and head, maintain hand and foot contact, lean through turns and rise and settle with the jump. Check different rider builds, gear and exotic mounts. [Rider balance](proofs/expedition-riding-PGKNfIoB/README.md) covers pitch and turn response across nine pairs and a browser side view of Alden on the bay. [Rein contact](EXPEDITION_PROGRESS.md#december-17--holding-the-reins) tested on all nine mounts at three frame rates. [Stirrup and seat checks](EXPEDITION_PROGRESS.md#december-17--boots-and-saddle-contact) cover all 36 rider builds on level ground.
- [x] Inspect matched before and after motion sequences from the side, rear and normal play camera. [Mounted landings on Metal](EXPEDITION_PROGRESS.md#december-23--mounted-landings-on-metal) · [First steps after arrival](EXPEDITION_PROGRESS.md#december-23--first-steps-after-arrival) · [Four trails at ground level](EXPEDITION_PROGRESS.md#december-23--four-trails-at-ground-level) · [Turning across a slope](EXPEDITION_PROGRESS.md#december-22--turning-across-a-slope) · [Nine mounted landings](EXPEDITION_PROGRESS.md#december-22--nine-mounted-landings-and-a-clear-market) · [Foot placement through a bow reversal](EXPEDITION_PROGRESS.md#december-20--foot-placement-through-a-bow-reversal). [Kest turns into a rear shot](EXPEDITION_PROGRESS.md#december-20--turning-into-a-rear-shot). [Vara turns before a rear strike](EXPEDITION_PROGRESS.md#december-20--turning-before-a-rear-strike). [Mounted turns and sidesteps](EXPEDITION_PROGRESS.md#december-20--sharp-turns-on-landing) cover the browser views. [Moving stops on touchdown](EXPEDITION_PROGRESS.md#december-19--stopping-on-the-landing-frame) cover three browser views and nine simulated grades. Check variable frame times and uneven terrain. Record contact slip, saddle separation, clipping and abrupt pose changes. Require headless browser proof and native comparisons when they can run without disrupting the desktop.

Implement convincing, smoothly blended animations for:

- [x] Idle breathing and looking around
- [x] Walking · [Nine founders on Metal](EXPEDITION_PROGRESS.md#december-22--turning-with-a-target) · [Walking along a raised paving edge](EXPEDITION_PROGRESS.md#december-22--walking-along-a-raised-paving-edge) · [Slow analog and Shift movement](proofs/expedition-walk-Yeo7jA5K/README.md) checked across eight rigs. [32 slope crossings](EXPEDITION_PROGRESS.md#december-16--turning-on-a-hillside) checked against boot vertices. [All 38 starter outfits on homeland slopes](EXPEDITION_PROGRESS.md#december-22--crossing-all-nine-homeland-slopes).
- [x] Running · [Nine founders on Metal](EXPEDITION_PROGRESS.md#december-22--turning-with-a-target) · [Uneven updates](proofs/expedition-tempo-GZph7wIz/README.md) checked at four speeds. [All 38 fitted outfits](EXPEDITION_PROGRESS.md#december-19--fitted-boots-and-fins-on-grades) passed uphill and downhill jumps, turns and braking under uneven frame times. [All 38 starter outfits on homeland slopes](EXPEDITION_PROGRESS.md#december-22--crossing-all-nine-homeland-slopes).
- [x] Turning · [Target lock and manual steering](proofs/expedition-canopy-yXxawRHM/steering.webp) · [Nine founders on Metal](EXPEDITION_PROGRESS.md#december-22--turning-with-a-target) · [Lockjaw settles after turning](EXPEDITION_PROGRESS.md#december-22--lockjaw-settles-after-turning) · [Planting the heel at a stop](EXPEDITION_PROGRESS.md#december-21--planting-the-heel-at-a-stop) · [Short steps on a mount](EXPEDITION_PROGRESS.md#december-21--short-steps-on-a-mount) · [Turning into a strike](EXPEDITION_PROGRESS.md#december-21--turning-into-a-strike) ·  [Reversing under uneven updates](EXPEDITION_PROGRESS.md#december-20--reversing-under-uneven-updates) · [Turning in place and strafing](EXPEDITION_PROGRESS.md#december-20--turning-in-place-and-strafing) · [Right-angle cadence](EXPEDITION_PROGRESS.md#december-19--riding-and-running-through-bends) checked across 72 bends. [One-step reversals](proofs/expedition-turn-GiQJiIiw/README.md) reviewed on Mac and Chrome. [All 38 starter outfits on homeland slopes](EXPEDITION_PROGRESS.md#december-22--crossing-all-nine-homeland-slopes).
- [x] Starting and stopping · [Nine founders on Metal](EXPEDITION_PROGRESS.md#december-22--turning-with-a-target) · [Braking into a predator turn](EXPEDITION_PROGRESS.md#december-22--braking-into-a-predator-turn) · [Braking into a turn](EXPEDITION_PROGRESS.md#december-21--braking-into-a-turn) · [Slow departures and arrival](proofs/expedition-walk-Yeo7jA5K/README.md) measured at four speeds. [Variable timing and changes of pace on diagonal turns](EXPEDITION_PROGRESS.md#december-17--changing-pace-on-a-bend) tested on all nine party rigs. [Braking on slopes](EXPEDITION_PROGRESS.md#december-22--crossing-all-nine-homeland-slopes) reviewed across 38 outfits. [Restarting through a bend](EXPEDITION_PROGRESS.md#december-22--restarting-through-a-bend) checked on all nine founders in Metal.
- [x] Basic attacks
- [x] Class-specific attacks
- [x] Spellcasting
- [x] Blocking
- [x] Dodging · [Moving through hidden markers](EXPEDITION_PROGRESS.md#december-21--moving-through-hidden-markers) · [Claws before the lunge](EXPEDITION_PROGRESS.md#december-21--claws-before-the-lunge) · [Switching during Coal spit](EXPEDITION_PROGRESS.md#december-21--switching-during-coal-spit) · [Two blasts at the orchard](EXPEDITION_PROGRESS.md#december-21--two-blasts-at-the-orchard) · [One cue for a successful dodge](EXPEDITION_PROGRESS.md#december-21--one-cue-for-a-successful-dodge)
- [x] Taking damage
- [x] Healing
- [x] Death · [Picking a fallen wolf](EXPEDITION_PROGRESS.md#december-22--picking-a-fallen-wolf) · [Airborne knockdowns](EXPEDITION_PROGRESS.md#december-22--airborne-knockdowns) · [Free arm and cloak](EXPEDITION_PROGRESS.md#december-19--shoulder-and-cloak-during-a-fall) settle during the roll. [Fitted coats](EXPEDITION_PROGRESS.md#december-19--landing-in-fitted-armor) now use visible surfaces. [Starter and equipped falls on three slopes](proofs/expedition-sunrise-ZcLCBZSr/README.md#compare-outfits) now include the new combinations. [Held loot poses](proofs/expedition-fallen-SX2uFAaF/README.md) reviewed on ten enemy rigs and live on Mac and Chrome for the bat and jelly. [Party pickups](EXPEDITION_PROGRESS.md#december-22--loot-on-a-slope) confirmed on Mac and Chrome for the wolf and archer. [The remaining six families](EXPEDITION_PROGRESS.md#december-22--picking-up-loot-from-six-more-creatures) passed live fall and pickup checks in both renderers.
- [x] Revival
- [x] Gathering
- [x] Mining · [A pick against the seam](EXPEDITION_PROGRESS.md#december-21--a-pick-against-the-seam)
- [x] Fishing · [Releasing a fishing net](EXPEDITION_PROGRESS.md#december-22--releasing-a-fishing-net) · [Hauling a net](EXPEDITION_PROGRESS.md#december-21--hauling-a-net)
- [x] Crafting
- [x] Interacting with objects
- [x] Equipment inspection
- [x] Party-wide Bow and Cheer through Party orders.
- [x] Low priority · Add player-triggered social animations for the controlled hero. [Gestures in the field](EXPEDITION_PROGRESS.md#december-22--gestures-in-the-field) Start with /sit, /stand and /laugh. Include /wave, /bow, /cheer and /dance, with a discoverable /emotes list and a touch picker.
- [x] Let / open command entry and keep ? for the Field guide. Update the guide hints and automated tour. Prevent typed commands from firing movement, skills or menus. Escape cancels input.
- [x] [Ending a gesture](EXPEDITION_PROGRESS.md#december-26--ending-a-gesture) · [Rising from the ground](EXPEDITION_PROGRESS.md#december-26--rising-from-the-ground) · [Boots at a slope break](EXPEDITION_PROGRESS.md#december-24--boots-at-a-slope-break) · Blend into a seated idle until /stand or movement. Play a distinct laugh with face, shoulder and torso motion. Adapt poses to each race, including Fenn’s tail. Keep feet, clothing, weapons and capes clear of the ground. [Rising into the first step](EXPEDITION_PROGRESS.md#december-23--rising-into-the-first-step)
- [x] Verify that movement, jumps, combat and switching heroes interrupt emotes cleanly. [Movement and character review](EXPEDITION_PROGRESS.md#december-26--movement-and-character-review) · [Getting control back in combat](EXPEDITION_PROGRESS.md#december-26--getting-control-back-in-combat) · Check mounted and downed states, slopes, reduced motion, keyboard and tablet controls. Inspect native and browser playback across all nine races. [From the ground to the saddle](EXPEDITION_PROGRESS.md#december-26--from-the-ground-to-the-saddle) · [A clear view of Fenn](EXPEDITION_PROGRESS.md#december-24--a-clear-view-of-fenn) · [Leaving a seated pose](EXPEDITION_PROGRESS.md#december-24--leaving-a-seated-pose) · [Interruption checks and all nine races](EXPEDITION_PROGRESS.md#december-23--rising-into-the-first-step)

Address sliding feet, clipping, stiffness, floating equipment,
unconvincing transitions and incorrect attachment positions.

Make movement feel weighted, responsive and physically grounded.

Develop appropriate movement for nonhuman races and creatures.

## 6. DEEP EQUIPMENT AND ITEMIZATION

Build a meaningful RPG equipment system with independent visible slots.

Include:

- [x] Head
- [x] Shoulders
- [x] Chest
- [x] Back and cloak
- [x] Wrists
- [x] Hands
- [x] Waist
- [x] Legs
- [x] Feet
- [x] Main hand
- [x] Off hand
- [x] Neck
- [x] Rings
- [x] Trinkets

Create physically distinct armor categories:

- [x] Cloth
- [x] Leather
- [x] Mail
- [x] Plate

These must have genuinely different geometry, construction, silhouettes,
materials, thickness and movement.

Changing classes on the same race must immediately and obviously change
the character's physical appearance.

- [x] [Give the equipped Ironbound bulwark its own silhouette and check class swaps](EXPEDITION_PROGRESS.md#december-23--ironbound-bulwark)

Build modular equipment that visibly changes the character in gameplay,
character creation and the equipment inspection screen.

Develop:

- [x] Fit [quivers to all seven longbow outfits](EXPEDITION_PROGRESS.md#december-17--longbow-quivers) and remove them when changing weapons.
- [x] Class-specific armor proficiency
- [x] Level requirements
- [x] Item rarity
- [x] Item levels
- [x] Primary and secondary attributes
- [x] Meaningful stat comparisons
- [x] [Compare contract gear against the intended wearer’s saved equipment](EXPEDITION_PROGRESS.md#december-17--contract-gear-on-the-bench) when they sit out the mission.
- [x] Equipment set bonuses
- [x] Magical properties
- [x] Crafted equipment
- [x] Regional equipment styles
- [x] Unique boss rewards
- [x] Upgrade paths
- [x] Enchantments
- [x] Salvaging
- [x] Appearance customization · [Equipment portrait and return to cloak](proofs/expedition-mirror-izUmP0KE/choices.webp)
- [x] Equipment tooltips
- [x] [Give quest conversations more reach and prioritize tracked speakers beside workbenches](EXPEDITION_PROGRESS.md#december-18--talking-beside-emberforge) while preserving explicit crafting and reward selection. [Keeping quest markers above hats](EXPEDITION_PROGRESS.md#december-21--keeping-quest-markers-above-hats).
- [x] [Make evidence matter in Elin’s and Linn’s follow-up conversations](EXPEDITION_PROGRESS.md#december-18--the-bell-rim) and give directions to unclaimed clues without requiring pickup.
- [x] [Connect all nine local errands to their main story openings](EXPEDITION_PROGRESS.md#december-18--from-the-quay-to-the-mill) and identify all 18 early combat targets by name.
- [x] [Match all five rare hunt clues and trophies to their map labels](EXPEDITION_PROGRESS.md#december-18--calling-a-rare-hunt) and check a paid summon through reload in the browser.
- [x] [Open matching recipes from a bag stack](EXPEDITION_PROGRESS.md#december-18--from-loot-to-recipes), search by hunt or trophy and locate the crafting station without automatic travel.
- [x] [Separate champion pouches at camp and explain how to use unclaimed Bell ash](EXPEDITION_PROGRESS.md#december-18--champion-pouches-at-camp). Preserve individual pickup and avoid promising previously collected loot.
- [x] [Preview the remaining loot and recover a champion’s pouch after automatic travel](proofs/expedition-aidline-9rRsU4JI/README.md). Keep manual pickup as the default and remember Auto-loot per adventure.
- [x] [Loot a glowing fallen enemy](proofs/expedition-fallen-SX2uFAaF/README.md) with a pouch fallback for respawn, travel and older saves.
- [x] [Keep loot visible across party switches](EXPEDITION_PROGRESS.md#december-17--loot-during-a-party-switch) without resetting the timer or losing item inspection.
- [x] [Pause a pickup receipt while covered](EXPEDITION_PROGRESS.md#december-17--reading-loot-after-a-map-check) and show the page count on narrow and wide screens.
- [x] Keep [wilderness caches](EXPEDITION_PROGRESS.md#december-17--hidden-wilderness-caches) hidden until the clue, then show the glints and opening animation.
- [x] Replay the most recent pickup from [Bags](proofs/expedition-review-L4qBmRS2/desk2328.webp) after the notice expires. Clear it on world load.
- [x] [Sparkle before chest interaction and list the actual rewards](EXPEDITION_PROGRESS.md#december-17--opening-a-chest) with either Auto-loot setting.
- [x] Require selection even with Auto-loot on. [Picking up a drop](EXPEDITION_PROGRESS.md#december-22--picking-up-a-drop) · [Interrupt a ground route](EXPEDITION_PROGRESS.md#december-20--reading-loot-during-a-ground-route). [Stop to inspect a nearby body](EXPEDITION_PROGRESS.md#december-20--stopping-to-inspect-a-corpse). [Cancel the old press when another body moves into focus](EXPEDITION_PROGRESS.md#december-20--changing-targets-during-pickup). [Click a corpse or pouch](proofs/expedition-click-oljAbAzB/README.md) to collect that drop and briefly list the items and gold. Walking past, killing and toggling Auto-loot leave all drops untouched. [Consecutive pickups](proofs/expedition-pickups-shJ7znhf/README.md) keep the earlier items visible.
- [x] [Enemy loot inspection, partial pickup and optional Auto-loot](proofs/expedition-loot-vDg2eOYN/README.md) · [Proximity and visible remaining contents](proofs/expedition-loot-kZsY9G/README.md) · [Gold pickup indicator](proofs/expedition-coins-L1RA5Vpg/README.md)
- [x] [Choosing among fallen enemies](proofs/expedition-piles-93bGkiGj/README.md) with Y or Next, including partial pickup and overlapping drops.
- [x] Inventory sorting and filtering

Make acquiring new equipment exciting and visibly rewarding.

Ensure starter characters begin at level one with genuinely basic,
appropriate equipment.

## 7. WORLD DEVELOPMENT

- [x] [Riverfolk Bay](proofs/expedition-first-Xlwdq7iT/riverfolk.webp) for Alden. Verified Trade, F4, preview, confirmation, mounted travel, jumping, dismount and cold resume. See the production ledger for pricing and restrictions.
- [x] [Cragborn Ram](proofs/expedition-first-Xlwdq7iT/cragborn.webp) for Brin. Verified separate ownership, shorter steps, the mounted camera and rider fit.
- [x] Add Rook’s Ashfall Boar and Mira’s Brightleaf Stag. Check the [mounted takeoff and landing](proofs/expedition-first-Xlwdq7iT/landing.mp4), front legs reaching first and hind legs following, at 30, 60 and 120 Hz.
- [x] Give exotic lineages [mythical creatures](proofs/expedition-first-Xlwdq7iT/mythical.webp) with moving anatomy, including a tentacled reef panther for Fenn and a scorpion-tailed behemoth for Sol. Verify rider fit, turning, takeoff, landing, price, purchase and ownership after reloading.
- [x] [Try running and jumping before purchase](proofs/expedition-stable-IeDwSbby/stables.webp). Verify that previewing spends no gold and the player can [retry a failed download](proofs/expedition-stable-IeDwSbby/preview.webp).
- [x] Add a distinct purchasable mount for each race after the first-session pass. [Nine races](EXPEDITION_PROGRESS.md#december-15--nine-racial-mounts) now have separate models and ownership. Price mounts against actual quest and crafting income so players have a reason to save. Show previews and prices before purchase, persist ownership across saves, and test faster long-distance travel, dismounting, combat, indoor areas and insufficient funds. Keep pace and purchase checks on the server.

Apply the approved benchmark rendering quality to every existing
starter region.

Each region must feel like a distinct civilization with its own:

- [x] Geography · [Bridges and eastern ridges](EXPEDITION_PROGRESS.md#december-22--bridges-and-eastern-ridges)
- [x] [Check weather and ground material state for all 72 starter weather slots](EXPEDITION_PROGRESS.md#december-22--two-regions-and-nine-weather-cycles) in both headless rendering modes.
- [x] Resolve the [Alden riverbank exposure gap](EXPEDITION_PROGRESS.md#december-26--river-bridge-light) and repeat the 27 matched outcrop views.
- [x] Climate · [Nine starter climates](EXPEDITION_PROGRESS.md#december-22--nine-starter-climates) · [Sun, rain and moonlight](proofs/expedition-horizon-QarEUsVA/skies.webp) compared at five Far Roads stops.
- [x] Lighting · [Reading the trail after sunset](EXPEDITION_PROGRESS.md#december-22--reading-the-trail-after-sunset) · [The siding and the snare](EXPEDITION_PROGRESS.md#december-22--the-siding-and-the-snare)
- [x] Architecture · [Nine homeland plazas](EXPEDITION_PROGRESS.md#december-23--nine-homeland-plazas) · [Barley Narrows bakehouses](proofs/expedition-cargo-YCi6pUoo/ovens.webp) now open painted shutters over warm panes as each delivery arrives. The regional review includes exterior models, workshop roofs and town activities.
- [x] Show the three pollen clues on [Mothveil’s flowers](EXPEDITION_PROGRESS.md#december-17--mothveil-in-bloom) and keep harvested flowers distinct after reload.
- [x] Vegetation · [Nine homeland plazas](EXPEDITION_PROGRESS.md#december-23--nine-homeland-plazas) · [Wind on the verge](EXPEDITION_PROGRESS.md#december-23--wind-on-the-verge) · [Clearing the garden walk](EXPEDITION_PROGRESS.md#december-23--clearing-the-garden-walk) · [Roots on slopes](EXPEDITION_PROGRESS.md#december-23--roots-on-slopes) · [Clear bridge decks](EXPEDITION_PROGRESS.md#december-23--clear-bridge-decks) · [Stone and sightlines](EXPEDITION_PROGRESS.md#december-22--stone-and-sightlines) · [Bridges and eastern ridges](EXPEDITION_PROGRESS.md#december-22--bridges-and-eastern-ridges) · [New growth on the reef](EXPEDITION_PROGRESS.md#december-22--new-growth-on-the-reef) · [Ashfall vent clearance](EXPEDITION_PROGRESS.md#december-21--ashfall-vent-clearance) · [Under the emberfruit trees](EXPEDITION_PROGRESS.md#december-21--under-the-emberfruit-trees) · [Reef and orchard comparisons](proofs/expedition-botany-93bGkiGj/README.md) cover the first two homelands.
- [x] Wildlife · [Nine homeland plazas](EXPEDITION_PROGRESS.md#december-23--nine-homeland-plazas) · [The bridge and the pine fox](EXPEDITION_PROGRESS.md#december-22--the-bridge-and-the-pine-fox) · [Landing without reversing](EXPEDITION_PROGRESS.md#december-22--landing-without-reversing) · [Swimming across sightlines](EXPEDITION_PROGRESS.md#december-21--swimming-across-sightlines) · [Glasshouse plaza fish](EXPEDITION_PROGRESS.md#december-20--fish-at-the-glasshouse-plaza) · [Close camera flight paths](EXPEDITION_PROGRESS.md#december-19--keeping-wildlife-out-of-the-lens) checked in all nine starter zones headlessly and two in Chrome. [Wing lighting in flight and at rest](EXPEDITION_PROGRESS.md#december-17--shoulder-plates-and-wings). [Kest and Sol’s nesting sites](proofs/expedition-roost-PxrtIqRe/stations.webp), [Glasshouse pennantfish and school spacing](proofs/expedition-pennant-XYZcws7V/README.md) and [Ashfall silkmoths responding to the party](proofs/expedition-silk-7moOeHik/README.md)
- [x] Resources
- [x] Economy · [What the towns trade](EXPEDITION_PROGRESS.md#december-22--what-the-towns-trade) ·  [Protect workshop supplies](EXPEDITION_PROGRESS.md#december-20--workshop-quest-supplies). [Check full commission costs](EXPEDITION_PROGRESS.md#december-19--pricing-a-whole-commission) before accepting. · [Local offers](EXPEDITION_PROGRESS.md#december-19--merchant-offers-and-commissions) match sale proceeds in nine homelands.
- [x] Settlements · [Nine homeland plazas](EXPEDITION_PROGRESS.md#december-23--nine-homeland-plazas) · [Walking up to Io](EXPEDITION_PROGRESS.md#december-22--walking-up-to-io) · [The reed landing and the road home](EXPEDITION_PROGRESS.md#december-22--the-reed-landing-and-the-road-home) · [The siding and the snare](EXPEDITION_PROGRESS.md#december-22--the-siding-and-the-snare) · [Vara’s winter dial](EXPEDITION_PROGRESS.md#december-22--varas-winter-dial)
- [x] History
- [x] Customs · [Both choices and exchanges across the nine homelands](EXPEDITION_PROGRESS.md#december-22--what-the-towns-trade)
- [x] NPCs
- [x] Enemies · [Nine return hunts and 36 target portraits](EXPEDITION_PROGRESS.md#december-23--returning-hunters) · [All 27 starter encounters](EXPEDITION_PROGRESS.md#december-23--starter-enemy-silhouettes) · [Clues on the hatchlings](EXPEDITION_PROGRESS.md#december-21--clues-on-the-hatchlings) · [Eight Far Roads patrol forms on Mac and Chrome](EXPEDITION_PROGRESS.md#december-15--far-roads-patrols).
- [x] Music and environmental sound · [Nine homeland plazas](EXPEDITION_PROGRESS.md#december-23--nine-homeland-plazas) · [Keeping the shore audible](EXPEDITION_PROGRESS.md#december-22--keeping-the-shore-audible) · [Listening across nine arrivals](EXPEDITION_PROGRESS.md#december-22--listening-across-nine-arrivals) · [Nine daytime sequences](EXPEDITION_PROGRESS.md#december-19--nine-daytime-scores) reuse the synchronized recordings.
- [x] Quest themes
- [x] [Regional crafting specializations](proofs/expedition-techniques/README.md)

Develop substantial, explorable regions containing:

- [x] [Show the repaired line and the optional lamp after rescue](EXPEDITION_PROGRESS.md#december-26--the-bell-at-the-shaft) across hand-in and reload.
- [x] [Ground the Starfall rails and model the cut hoist line](EXPEDITION_PROGRESS.md#december-26--starfall-shaft) at Miner Linn’s post.
- [x] Villages and settlements · [Settlement and landmark review](EXPEDITION_PROGRESS.md#december-26--settlement-and-landmark-review) · [Post at the workshop](EXPEDITION_PROGRESS.md#december-26--post-at-the-workshop) · [Coming up from the quarry](EXPEDITION_PROGRESS.md#december-26--coming-up-from-the-quarry) · [Palms above Saffron Quay](EXPEDITION_PROGRESS.md#december-26--palms-above-saffron-quay) · [Cattails beside the crossings](EXPEDITION_PROGRESS.md#december-26--cattails-beside-the-crossings) · [Piles at the Ropewalk](EXPEDITION_PROGRESS.md#december-26--piles-at-the-ropewalk) · [Five roadside hearths](EXPEDITION_PROGRESS.md#december-24--five-roadside-hearths) · [Nine gallery floors](EXPEDITION_PROGRESS.md#december-24--nine-gallery-floors) · [Hearthvale foothills](EXPEDITION_PROGRESS.md#december-24--hearthvale-foothills) · [Clear paths to homecoming stands](EXPEDITION_PROGRESS.md#december-24--clear-paths-to-homecoming-stands) · [Floors beneath the market](EXPEDITION_PROGRESS.md#december-24--floors-beneath-the-market) · [Workshop cloth and glass](EXPEDITION_PROGRESS.md#december-23--reading-the-workshop-in-sun-and-shade) · [Workshop signs and guide clearance](EXPEDITION_PROGRESS.md#december-23--workshop-signs-and-guide-clearance) · [Weather on exposed planks](EXPEDITION_PROGRESS.md#december-23--weather-on-exposed-planks) · [Saltwind light falloff](EXPEDITION_PROGRESS.md#december-23--saltwind-light-falloff) · [Timber lodge and quarry entrance](EXPEDITION_PROGRESS.md#december-23--timber-lodge-and-quarry-entrance) · [Street lamps and night watch](EXPEDITION_PROGRESS.md#december-23--street-lamps-and-night-watch) · [Nine market landmarks](EXPEDITION_PROGRESS.md#december-23--nine-market-landmarks) · [Sixteen islands](EXPEDITION_PROGRESS.md#december-23--sixteen-islands) · [Reading the workshop skyline](EXPEDITION_PROGRESS.md#december-23--reading-the-workshop-skyline) · [Room at the rail](EXPEDITION_PROGRESS.md#december-23--room-at-the-rail) · [Where walls meet the ground](EXPEDITION_PROGRESS.md#december-22--where-walls-meet-the-ground) · [Hearthvale timber braces](EXPEDITION_PROGRESS.md#december-22--hearthvale-timber-braces) · [Nursery Shoal mosaic](EXPEDITION_PROGRESS.md#december-20--nursery-shoal-mosaic) · [Orchard paths meet both courtyards](EXPEDITION_PROGRESS.md#december-20--ashfall-orchard-lanes) · [Ashfall’s kiln approaches](proofs/expedition-field-wTBBFae4/ashfall.webp) have uneven leaf and clinker deposits.
- [x] Roads and trails · [Walking up to Io](EXPEDITION_PROGRESS.md#december-22--walking-up-to-io) · [Bridges and eastern ridges](EXPEDITION_PROGRESS.md#december-22--bridges-and-eastern-ridges) · [18 map shortcuts and nine level-one journeys](proofs/expedition-trails-ff7XRNb4/README.md).
- [x] Rivers and lakes · [Reflections under the arches](EXPEDITION_PROGRESS.md#december-23--reflections-under-the-arches) · [Far Roads shallows](EXPEDITION_PROGRESS.md#december-23--far-roads-shallows) · [Water and lava edges](proofs/expedition-daylight-bbIWqL81/paired-548.webp) · [Mill current and spray](proofs/expedition-foam-5SV2cHV4/README.md) reviewed on Mac and Chrome.
- [x] Mountains and valleys · [Foothills and bridge lanterns](EXPEDITION_PROGRESS.md#december-23--foothills-and-bridge-lanterns) · [Stone and sightlines](EXPEDITION_PROGRESS.md#december-22--stone-and-sightlines) · [Bridges and eastern ridges](EXPEDITION_PROGRESS.md#december-22--bridges-and-eastern-ridges) · [Terrain edges and ridgelines](proofs/expedition-horizon-QarEUsVA/README.md) checked in the Far Roads. [A softer edge beyond Hearthvale](EXPEDITION_PROGRESS.md#december-21--a-softer-edge-beyond-hearthvale).
- [x] Caves · [Three Far Roads crossings](proofs/expedition-passages-neq8lQu8/entrances.webp) have distinct forest, mining and glacier entrances. Each now leads to a [hidden chamber with a clue and treasure](EXPEDITION_PROGRESS.md#december-23--three-hidden-chambers).
- [x] Ruins · [Amber Court tree shrines](proofs/expedition-shrines-ZZM7iS2Z/trees.webp) and [switch interactions](proofs/expedition-shrines-ZZM7iS2Z/turn.webp) reviewed. [Heartwood Den](proofs/expedition-crest-z4BuikK6/README.md#heartwood-den) has roots breaking through the two rear walls. [High Pines roost and Splitstone lift](proofs/expedition-roost-jjXJabki/README.md) reviewed at the chest on Mac and Chrome. [Ten Sunken Vault chambers](EXPEDITION_PROGRESS.md#december-23--reading-the-sunken-vault) have distinct landmarks, with matching Mac and Chrome views and a playable route through the Silent Door.
- [x] Hidden paths
- [x] Treasure
- [x] Gathering locations
- [x] [Farms](proofs/expedition-crofts/README.md)
- [x] Workshops
- [x] Environmental puzzles
- [x] [Rare encounters](proofs/expedition-homeland-hunts/README.md) · nine opt-in quarry trails
- [x] Regional bosses
- [x] Restore [four district workshops](proofs/expedition-workshops-jfrqmDX8/README.md) on local hunt turn-in and retain the changes after reloading in Chrome.
- [x] Replace the repeated encounter discs with [27 local patrol scenes](proofs/expedition-patrols-PPtVjMuH/README.md) across the nine homelands. Check grade, patrol clearance and Chrome views.
- [x] Interesting landmarks · [Settlement and landmark review](EXPEDITION_PROGRESS.md#december-26--settlement-and-landmark-review) · [Bells of the Fifth Crossing](EXPEDITION_PROGRESS.md#december-26--bells-of-the-fifth-crossing) · [Recognizing the crossings](EXPEDITION_PROGRESS.md#december-26--recognizing-the-crossings) · [Raising the cage](EXPEDITION_PROGRESS.md#december-26--raising-the-cage) · [The torn pennants](EXPEDITION_PROGRESS.md#december-26--the-torn-pennants) · [Answering the ferry](EXPEDITION_PROGRESS.md#december-26--answering-the-ferry) · [Five roadside hearths](EXPEDITION_PROGRESS.md#december-24--five-roadside-hearths) · [Nine gallery floors](EXPEDITION_PROGRESS.md#december-24--nine-gallery-floors) · [Freestanding machines](EXPEDITION_PROGRESS.md#december-24--supporting-the-machines-when-the-wall-disappears) · [Reaching the Supper Lift](EXPEDITION_PROGRESS.md#december-24--reaching-the-supper-lift) · [Turning the gallery wheels](EXPEDITION_PROGRESS.md#december-24--turning-the-gallery-wheels) · [Workshop signs and guide clearance](EXPEDITION_PROGRESS.md#december-23--workshop-signs-and-guide-clearance) · [The winch and the sluice](EXPEDITION_PROGRESS.md#december-23--the-winch-and-the-sluice) · [Walking up to a landmark](EXPEDITION_PROGRESS.md#december-23--walking-up-to-a-landmark) · [Nine market landmarks](EXPEDITION_PROGRESS.md#december-23--nine-market-landmarks) · [The ribbon on the elm](EXPEDITION_PROGRESS.md#december-23--the-ribbon-on-the-elm) · [Light and routes below ground](EXPEDITION_PROGRESS.md#december-23--light-and-routes-below-ground) · [Reading the workshop skyline](EXPEDITION_PROGRESS.md#december-23--reading-the-workshop-skyline) · [Brokenwatch toll crossing](proofs/expedition-watch-TEp2JUWE/README.md). [Ice reader and bell founder](proofs/expedition-frost-Gex7W2kC/README.md) reviewed alongside all nine homeland caches in Mac and Chrome. [Nine browser trips to the chests and nine server journeys through crafting](proofs/expedition-trails-ff7XRNb4/README.md) verified. Unaided discovery still needs player feedback.

Use handcrafted world composition combined with controlled procedural
variation.

Develop replayable dungeons with seeded layouts, meaningful room
variation, encounters, puzzles, treasure and bosses.

Prevent procedural generation from producing empty, repetitive or
incoherent environments.

Provide meaningful travel between regions and eventually a connected
world.

## 8. CHARACTER CREATION AND PROGRESSION

Create a polished zero-state experience for completely new players.

Support:

- [x] New game
- [x] Character creation
- [x] Race selection
- [x] Class selection
- [x] Character naming
- [x] Appearance customization
- [x] Rotatable, zoomable 3D character preview
- [x] Class-specific equipment previews
- [x] Racial trait explanations
- [x] Class difficulty and playstyle descriptions
- [x] Character management
- [x] Multiple characters
- [x] Save and continue
- [x] Clear, deliberate reset options

All new characters begin at level one.

Characters start with minimal basic abilities and progressively earn
additional attacks, spells, talents and utility abilities.

Area-of-effect abilities and advanced combat mechanics should become
available later as encounter complexity increases.

Develop meaningful talent choices, class specializations and progression.

- [x] [A point at level five](EXPEDITION_PROGRESS.md#december-24--a-point-at-level-five) · [Spellbook and class tree](proofs/expedition-spellbook-k9k7nnmK/README.md) for every playable class. Show each hero’s level unlocks, party requirements, ability replacements, personal training thresholds, council lessons and signature branches. Preview a technique before spending points. [Combined talent bonuses](EXPEDITION_PROGRESS.md#december-24--combined-talent-bonuses) · [Spellbook and talent layouts](EXPEDITION_PROGRESS.md#december-23--the-new-spellbook). [Checks and controls](EXPEDITION_PROGRESS.md#december-23--reading-a-class-tree). [Show new powers and talent points by hero after battle](EXPEDITION_PROGRESS.md#december-23--party-unlocks). [Automatic attack speed, healing and equipped interrupts](EXPEDITION_PROGRESS.md#december-23--speed-and-interrupt-bonuses).

Each starter campaign should introduce its race, culture, class mechanics
and homeland before unlocking that character for the broader party.

Allow players to recruit and combine characters from completed starter
campaigns.

## 9. REAL-TIME COMBAT AND PARTY MANAGEMENT

Develop responsive, satisfying real-time combat inspired by established
fantasy RPG mechanics.

Include:

- [x] Automatic engagement within appropriate range · [Basic action countdown](EXPEDITION_PROGRESS.md#december-20--reading-the-next-automatic-action)
- [x] [Save a single-target cooldown for the next enemy](EXPEDITION_PROGRESS.md#december-18--rooks-finishing-shot) when a ready basic attack can finish this one. Check healing priority, mana reserves, tank contact and graveyard weakness.
- [x] [Keep the current fight on hero switches and leader death](EXPEDITION_PROGRESS.md#december-18--switching-heroes-in-combat). Cycle attackers during battle and keep ranged companions clear of an inspected patrol when space permits.
- [x] Clear enemy targeting. [Show a companion casting at a second enemy](EXPEDITION_PROGRESS.md#december-17--casting-at-a-second-enemy) without changing the player's selection. Check [the actual HUD node](EXPEDITION_PROGRESS.md#december-17--native-cast-markers) as well as simulated state.
- [x] Target selection indicators · [Selecting a wing in flight](EXPEDITION_PROGRESS.md#december-20--selecting-a-wing-in-flight)
- [x] Intelligent movement into attack range
- [x] Visible movement paths
- [x] Obstacle-aware pathfinding
- [x] Threat and aggro · [Threat while switching heroes](EXPEDITION_PROGRESS.md#december-20--threat-while-switching-heroes) · [Switching behind cover](EXPEDITION_PROGRESS.md#december-20--switching-behind-cover)
- [x] Distinguish target distance from skill range. Check [manual approach](proofs/expedition-approach-WGykVc8v/web-short.webp) and patrol credit on Mac and Chrome.
- [x] Enemy awareness and pursuit
- [x] Enemy leashing
- [x] Preserve [enemy health and incoming attacks](EXPEDITION_PROGRESS.md#december-17--pursuit-during-a-handoff) when switching to a distant healer while the tank is still fighting. Keep patrol boundaries intact.
- [x] Melee and ranged combat · [Aiming a blade](EXPEDITION_PROGRESS.md#december-22--aiming-a-blade) · [Where the blade ends](EXPEDITION_PROGRESS.md#december-22--where-the-blade-ends) · [Back-line movement and portrait handoffs](proofs/expedition-crossing-xvjHXmqz/README.md)
- [x] Interruptible abilities
- [x] Check [automatic interrupt priorities](EXPEDITION_PROGRESS.md#december-17--overlapping-casts-and-guard) when guard protects only the first attacker’s target, expires during a second cast or cannot prevent a knockdown. Preserve manual targeting.
- [x] Cast times
- [x] Cooldowns
- [x] Global cooldowns where appropriate
- [x] Buffs and debuffs · [Guardian wounds and recovery](proofs/expedition-wounds-xnB84o82/README.md)
- [x] Status effects
- [x] Damage over time
- [x] Healing over time
- [x] Area-of-effect attacks
- [x] Telegraphs for dangerous abilities · [Reading a cast in motion](EXPEDITION_PROGRESS.md#december-23--reading-a-cast-in-motion) · [Health at risk during casts](EXPEDITION_PROGRESS.md#december-20--health-at-risk-during-casts)
- [x] [Show the remaining stun time after an interrupt](EXPEDITION_PROGRESS.md#december-17--enemy-stun-countdown) and restore the targeting alert on recovery.
- [x] Meaningful movement during combat
- [x] Check [overlapping attacks with different deadlines](EXPEDITION_PROGRESS.md#december-17--staggered-attacks) at full movement speed and while casting.
- [x] Show [companion movement orders](proofs/expedition-post-YlfGhsaD/tablet2334.webp) in the party frames and explain when dodging is suspended.
- [x] Clear a new leader’s old post [after a death](proofs/expedition-survivor-0eOMRyjC/switch.webp) and use current movement input on a switch.
- [x] Hold safe positions when [switching heroes](proofs/expedition-handoff-jqFm9RbN/positions.webp) during combat. Respond to pursuit, retreat, hazards and flankers.
- [x] Keep ranged allies outside melee when the tank [sidesteps](EXPEDITION_PROGRESS.md#december-16--strafing-under-pressure). Hold flanks on reversals and recall the front line during a retreat. [Healer sidesteps](EXPEDITION_PROGRESS.md#december-21--holding-the-line-during-a-sidestep).
- [x] Check both impact phases of the [four wilderness guardians](EXPEDITION_PROGRESS.md#december-16--wilderness-guardian-impacts) on Metal and Chrome and distinguish Runaway swarm from Stag Rush.
- [x] [Give Diving strike and Howling leap directional impacts](EXPEDITION_PROGRESS.md#december-17--diving-strike-and-howling-leap) on hit and dodge. Check reduced motion, sound, interruption and reload.
- [x] [Show Rockfall on the marked ground](EXPEDITION_PROGRESS.md#december-17--copper-thief-rockfall) and verify hits, dodges, interruption, reload, sound and reduced motion.
- [x] [Show where Acid surge lands](EXPEDITION_PROGRESS.md#december-17--moss-jelly-acid-surge) on a hit or dodge. Check reduced motion, sound, interruption and reload.
- [x] Give both early patrols in the seven remaining homelands a declared opening attack and reward dodges with a [counterattack window](proofs/expedition-openers-G5MrVilT/opening.webp). [Live dodge feedback](EXPEDITION_PROGRESS.md#december-19--reading-a-dodge-before-impact) covers all nine homelands.
- [x] Visually satisfying spell effects · [Seeing the hit through scenery](EXPEDITION_PROGRESS.md#december-26--seeing-the-hit-through-scenery) · [The Collector and fourteen rare hunts](EXPEDITION_PROGRESS.md#december-26--the-collector-and-fourteen-rare-hunts) · [Healer attacks at the bridge](EXPEDITION_PROGRESS.md#december-26--healer-attacks-at-the-bridge) · [Calling across the jetty](EXPEDITION_PROGRESS.md#december-26--calling-across-the-jetty) · [Reading the toll volleys](EXPEDITION_PROGRESS.md#december-26--reading-the-toll-volleys) · [Stopping a cast](EXPEDITION_PROGRESS.md#december-26--stopping-a-cast) · [Full blocks](EXPEDITION_PROGRESS.md#december-24--when-the-shield-stops-everything) · [Claws and wings above the boards](EXPEDITION_PROGRESS.md#december-24--claws-and-wings-above-the-boards) · [Lantern volley](EXPEDITION_PROGRESS.md#december-24--the-wick-thief) · [Heart of the Kiln](EXPEDITION_PROGRESS.md#december-24--heart-of-the-kiln) · [Seeing a blocked hit](EXPEDITION_PROGRESS.md#december-24--seeing-a-blocked-hit) · [Arrows and Mirror Ward](EXPEDITION_PROGRESS.md#december-24--arrows-and-mirror-ward) · [Reading the court and belfry](EXPEDITION_PROGRESS.md#december-24--reading-the-court-and-belfry) · [Reading guardian warnings](EXPEDITION_PROGRESS.md#december-24--reading-guardian-warnings) · [Automatic healing effects](EXPEDITION_PROGRESS.md#december-24--automatic-healing-effects) · [Guardian impacts](EXPEDITION_PROGRESS.md#december-24--guardian-impacts) · [Cooling crust](EXPEDITION_PROGRESS.md#december-24--cooling-crust) · [Rook’s first flame](EXPEDITION_PROGRESS.md#december-24--rooks-first-flame) · [Seeing the wave](EXPEDITION_PROGRESS.md#december-24--seeing-the-wave) · [Seeing a basic melee hit](EXPEDITION_PROGRESS.md#december-23--seeing-a-basic-melee-hit) · [Reading the escape arrow in portrait](EXPEDITION_PROGRESS.md#december-23--reading-the-escape-arrow-in-portrait) · [Making room for a dodge](EXPEDITION_PROGRESS.md#december-23--making-room-for-a-dodge) · [Showing who received a talent bonus](EXPEDITION_PROGRESS.md#december-23--showing-who-received-a-talent-bonus) · [Seeing secondary attackers](EXPEDITION_PROGRESS.md#december-23--seeing-secondary-attackers) · [Cinder Rain](EXPEDITION_PROGRESS.md#december-23--cinder-rain) · [Returning stolen health](EXPEDITION_PROGRESS.md#december-23--returning-stolen-health) · [Reading a ricochet](EXPEDITION_PROGRESS.md#december-23--reading-a-ricochet) · [Recognizing a final talent in combat](EXPEDITION_PROGRESS.md#december-23--recognizing-a-final-talent-in-combat) · [Four frontline strikes](EXPEDITION_PROGRESS.md#december-23--four-frontline-strikes) · [A Skald’s chord](EXPEDITION_PROGRESS.md#december-23--a-skalds-chord) · [Four healing spells](EXPEDITION_PROGRESS.md#december-23--four-healing-spells) · [Point-blank arrows](EXPEDITION_PROGRESS.md#december-23--point-blank-arrows) · [Wings around a dive](EXPEDITION_PROGRESS.md#december-23--wings-around-a-dive) · [Undertow and Memory drain](EXPEDITION_PROGRESS.md#december-22--an-undertow-that-survives-a-drain) · [A way out of the blast](EXPEDITION_PROGRESS.md#december-22--a-way-out-of-the-blast) · [Seeing the second blast](EXPEDITION_PROGRESS.md#december-21--seeing-the-second-blast) · [Reading Rockfall before impact](EXPEDITION_PROGRESS.md#december-21--reading-rockfall-before-impact) · [One impact for Rockfall](EXPEDITION_PROGRESS.md#december-21--one-impact-for-rockfall) · [Moving recipients, quiet heals and directional hits](proofs/expedition-flight-Rubey3Ao/README.md) verified. [The Oathkeeper releases a gold crest](proofs/expedition-sunrise-ZcLCBZSr/README.md) from the animated palm or shield. [The first reef and orchard releases](proofs/expedition-crest-z4BuikK6/README.md#first-enemy-releases) now break into foam and hot ash against the terrain. [Nine heritage powers](proofs/expedition-handoff-gJd9L4TP/README.md#reading-the-floor-through-two-spells) checked against a warning disc on a slope and two overlapping casts in the Ninth Lock. [Reckoning releases](proofs/expedition-chorus-ixr3OeXN/README.md) checked for all three return bosses on Mac and Chrome, including overlapping warnings and movement out of aftershocks. [Vesper’s three phases](proofs/expedition-briar-xMuNZd7w/README.md) verified on Mac and Chrome with interrupt, reduced motion and room boundaries. [Belfry Queen](EXPEDITION_PROGRESS.md#december-16--bells-in-the-inverted-belfry) checked across all three phases with separate pitches and a reduced-motion setting. [Undertow Archivist](EXPEDITION_PROGRESS.md#december-16--the-undertow-archivist) checked across three phases and the aftershock on Mac and Chrome. All configured release families reviewed. · [Spreading acid](EXPEDITION_PROGRESS.md#december-23--reading-a-second-strike)
- [x] [Follow crossing targets during enemy throws](EXPEDITION_PROGRESS.md#december-17--turning-into-a-throw) and preserve release timing. [Check the stone through impact](EXPEDITION_PROGRESS.md#december-22--from-fist-to-impact).
- [x] [Turn into a moving bow shot](EXPEDITION_PROGRESS.md#december-17--aiming-on-the-move) and check shaft direction, turn rate and release time across seven bow builds.
- [x] [Find a safe Ricochet target](EXPEDITION_PROGRESS.md#december-17--safe-ricochet-targets) when the first bounce would pull threat. Recheck at impact and preserve the paid primary hit.
- [x] [Carry the nocked arrow through flight](EXPEDITION_PROGRESS.md#december-17--rigid-arrows-in-flight) and check its point against moving targets on each bounce.
- [x] [Follow Ricochet from enemy to enemy](EXPEDITION_PROGRESS.md#december-17--following-the-hunters-arrow) including Third flight, directional impacts, returning shots and cancellation on despawn.
- [x] Distinct impact feedback
- [x] [Appropriate combat audio](proofs/expedition-rupture/README.md#hearing-a-dodge) · distinct windup, release, contact and score cues

Provide a configurable action bar with visible, animated cooldowns,
hotkeys, tooltips and unlock requirements.

Implement intelligent party members with distinct roles:

- [x] Tank
- [x] Melee damage
- [x] Ranged damage
- [x] Healer
- [x] Hunter
- [x] Support
- [x] Hybrid

Support party selection, group movement, individual commands,
formations, focus targeting, defensive behavior and tactical control.

Make difficult areas require meaningful party composition and coordination.

Investigate and correct the current balance issue where automated
campaigns can complete hundreds of encounters without a character
being knocked down.

Do not artificially inflate difficulty through health increases alone.

- [x] Trace zero aftershocks · [Boss profile comparison](proofs/expedition-guardian-gdhV6vq2/README.md) identified both companions leaving the mark on every resolved primary across two Auto routes. Disabling Dodge blasts produced 86 aftershocks.
- [x] [Prefer a clear melee flank before a player takes control](EXPEDITION_PROGRESS.md#december-18--safer-melee-handoff)
- [x] [Give melee companions room to fight on a shared flank](EXPEDITION_PROGRESS.md#december-18--room-for-a-second-blade)
- [x] [Use an instant heal when a delayed Mend would miss a lethal hit](EXPEDITION_PROGRESS.md#december-18--beat-the-impact) · [Healing under Haste](EXPEDITION_PROGRESS.md#december-24--healing-under-haste) · [Two hits before a heal](EXPEDITION_PROGRESS.md#december-24--two-hits-before-a-heal)
- [x] [Wait for a basic heal that will recover before lethal damage](EXPEDITION_PROGRESS.md#december-18--heal-between-attacks)
- [x] [Combine simultaneous enemy damage for warnings, healing and interrupts](EXPEDITION_PROGRESS.md#december-18--two-strikes-at-once)
- [x] [Prioritize the interrupt that saves the most allies](EXPEDITION_PROGRESS.md#december-18--choose-the-lifesaving-interrupt)
- [x] [Respect Guard-first orders across combat ticks](EXPEDITION_PROGRESS.md#december-18--guard-before-daze)
- [x] [Explain tank responses and basic healing in Party Orders](EXPEDITION_PROGRESS.md#december-18--reading-companion-orders)
- [x] [Explain blocked exits without losing story progress](EXPEDITION_PROGRESS.md#december-18--leaving-a-solo-story)
- [x] [Show saved pledge progress and the next action at camp](EXPEDITION_PROGRESS.md#december-18--picking-up-a-pledge)
- [x] [Open menus on the first keypress during chapter and contract introductions](EXPEDITION_PROGRESS.md#december-18--menus-during-story-arrivals)
- [x] [Explain blocked guide quest controls and restore them after combat](EXPEDITION_PROGRESS.md#december-18--guide-quests-during-combat)
- [x] [Show guide timers and preserve time across menu and load gaps](EXPEDITION_PROGRESS.md#december-18--delivery-and-signal-clocks)
- [x] [Keep combat results and story text clear of the loot prompt](EXPEDITION_PROGRESS.md#december-18--reading-results-above-loot)
- [x] [Keep completed guide decisions and original rewards in the journal across regions](EXPEDITION_PROGRESS.md#december-18--guide-decisions-at-camp)
- [x] [Match the acceptance message to the first hunt in all nine openings.](EXPEDITION_PROGRESS.md#december-18--first-hunt-confirmation)
- [x] [Explain empty target selection and connect the first hunt, puzzle and second patrol.](EXPEDITION_PROGRESS.md#december-18--from-hunt-to-puzzle)
- [x] [Require an explicit choice before fieldwork closes an unanswered pledge in all nine stories.](EXPEDITION_PROGRESS.md#december-18--keeping-a-pledge-open)
- [x] [Show a saved trial’s next move, guidance status, dead ends and unresolved decisions at camp.](EXPEDITION_PROGRESS.md#december-18--remembering-the-next-move)
- [x] [Keep ranged allies back when the tank sidesteps just beyond melee range.](EXPEDITION_PROGRESS.md#december-18--strafing-outside-melee-reach)
- [x] [Let the frontliner intercept threats across the party when Protect Party is enabled.](EXPEDITION_PROGRESS.md#december-18--protecting-the-healer-after-a-switch)
- [x] [Prioritize allies facing a lethal sequence of announced hits](EXPEDITION_PROGRESS.md#december-18--rescue-before-a-lethal-follow-up)
- [x] [Connect Alden’s first delivery to the mill and a crafted necklace](EXPEDITION_PROGRESS.md#december-18--the-first-basket)
- [x] [Track lessons, supplies and workshop access on pinned patterns](EXPEDITION_PROGRESS.md#december-18--from-pattern-to-workbench)
- [x] [Verify a crafted piece changes a returning founder’s fight](EXPEDITION_PROGRESS.md#december-18--a-necklace-at-the-sluice)
- [x] [Order a heal during a companion’s damage spell without losing either cast](EXPEDITION_PROGRESS.md#december-18--healing-during-wildfire)
- [x] [Choose a patient on touch screens, keep the target through handoffs and preserve Wildfire warnings](EXPEDITION_PROGRESS.md#december-18--choosing-who-to-heal-under-fire)
- [x] [Return lost keepsakes in nine homelands and hear how each pledge affected a neighbour](EXPEDITION_PROGRESS.md#december-18--what-the-neighbours-remember)
- [x] [Learn to spread, guard and recover from Vesper’s second circle at level seven](EXPEDITION_PROGRESS.md#december-18--spreading-out-in-the-heartwood-den)
- [x] [Interrupt the Hoist Rigger or dodge the falling cart on Quarry Road](EXPEDITION_PROGRESS.md#december-18--the-hoist-on-quarry-road)
- [x] [Reserve Oren’s healing cooldown for predictable boss hits](EXPEDITION_PROGRESS.md#december-18--saving-bloom-for-the-next-hit)
- [x] [Warn from the marked ground before impact, even on a dodge](EXPEDITION_PROGRESS.md#december-18--hearing-danger-before-impact)
- [x] [Name exposed heroes and suggest a reachable counter for the selected attack](EXPEDITION_PROGRESS.md#december-18--who-needs-protection) · [Five heritage counters](EXPEDITION_PROGRESS.md#december-20--five-heritage-counters)
- [x] [Distinguish heroes with the same name in combat and control prompts](EXPEDITION_PROGRESS.md#december-18--two-heroes-with-one-name)
- [x] [Finish both pledge routes and check every founder and recruit combination](EXPEDITION_PROGRESS.md#december-18--two-complete-journeys-through-black-flood)
- [x] [Keep the second ground warning legible under spent Wildfire](EXPEDITION_PROGRESS.md#december-18--clearing-the-second-circle)
- [x] [Keep the party warning when a guarded hit can still kill](EXPEDITION_PROGRESS.md#december-18--lethal-hits-through-shields)
- [x] [Keep the foreground healer above the action bar and mark closed arena edges](EXPEDITION_PROGRESS.md#december-18--the-wall-behind-the-healer)
- [x] [Replay both full campaigns with slower decisions and skipped interrupts](EXPEDITION_PROGRESS.md#december-18--missed-interrupts-across-two-campaigns)
- [x] [Remove the extra 1.5 seconds of idle time after Daze on level-three and higher elites](EXPEDITION_PROGRESS.md#december-18--daze-recovery-on-guardians)
- [x] [Give the nine contract guardians distinct impacts and a preventable second mark](EXPEDITION_PROGRESS.md#december-18--a-second-mark-on-the-back-line)
- [x] [Show the chosen follow-up and the contract level at every homeland finale](EXPEDITION_PROGRESS.md#december-18--from-home-to-the-vale)
- [x] [Let nine guardians threaten a retreat during their middle phase](EXPEDITION_PROGRESS.md#december-18--guardians-in-pursuit)
- [x] [Compare three approaches to all nine first contracts at level six](EXPEDITION_PROGRESS.md#december-18--decisions-at-level-six)
- [x] [Offer a level-appropriate three-hero contract at camp and separate the briefing from arrival](EXPEDITION_PROGRESS.md#december-18--a-contract-at-camp) · [Pausing a contract](EXPEDITION_PROGRESS.md#december-20--pausing-a-contract) · [The contract you chose](EXPEDITION_PROGRESS.md#december-20--the-contract-you-chose)
- [x] [Bend ribbon kelp with the current, keep both reef entrances clear and inspect moving views of both coasts](EXPEDITION_PROGRESS.md#december-18--currents-and-doorways)
- [x] [Choose between two gear slots on all 27 homeland contract visits](EXPEDITION_PROGRESS.md#december-18--your-share-of-the-contract)
- [x] [Keep ranged companions out of melee on retreat and let healers attack between warnings](EXPEDITION_PROGRESS.md#december-18--getting-the-back-line-home)
- [x] [Show the likely next target and a forked warning before a guardian can chain its attack](EXPEDITION_PROGRESS.md#december-18--read-the-second-hit)
- [x] [Give the party time to form up before all nine contract guardians arrive](EXPEDITION_PROGRESS.md#december-18--form-up-before-the-pull)
- [x] [Measure approach and guardian pressure separately and tune the Dusk Sentinel’s attacks](EXPEDITION_PROGRESS.md#december-18--the-sentinels-cadence)
- [x] [Separate guardian silhouettes from normal patrols and set wolf stance before paw planting](EXPEDITION_PROGRESS.md#december-18--seeing-the-guardian-behind-the-tank)
- [x] [Change the work and patrols on all 18 return visits](EXPEDITION_PROGRESS.md#december-18--returning-to-changed-homelands)
- [x] [Offer one companion for each missing role after the founder’s story](EXPEDITION_PROGRESS.md#december-18--choosing-the-first-companion)
- [x] [Select and cycle a party member’s attackers without taking control of that member](EXPEDITION_PROGRESS.md#december-18--targeting-a-companions-pursuer)
- [x] [Let a tank use Guard to draw pursuers off wounded companions during handoffs](EXPEDITION_PROGRESS.md#december-18--saving-a-wounded-companion)
- [x] [Interrupt a lethal pair instead of a distracting first cast](EXPEDITION_PROGRESS.md#december-18--saving-an-interrupt-for-staggered-hits)
- [x] [Check counters against three play styles and both bell signals](EXPEDITION_PROGRESS.md#december-18--belfry-counters-across-both-routes)
- [x] [Keep party target buttons available during area attacks](EXPEDITION_PROGRESS.md#december-18--finding-the-caster-behind-a-party-warning)
- [x] [Complete the Ninth Lock fight, loot one body and release the wheel](EXPEDITION_PROGRESS.md#december-18--from-the-last-escort-to-the-release-wheel)
- [x] [Compare four campaign approaches through the Archivist and recover a wiped party](EXPEDITION_PROGRESS.md#december-18--what-happens-when-the-leader-stops-using-skills)
- [x] [Show and prevent the healing penalty on both Queen rings](EXPEDITION_PROGRESS.md#december-18--the-cost-of-ignoring-the-bells)
- [x] [Approach a fallen ally with one portrait tap or function key](EXPEDITION_PROGRESS.md#december-18--walk-to-a-fallen-companion)
- [x] [Bring back a fallen party member under fire with a level 3 healer](EXPEDITION_PROGRESS.md#december-18--battle-rally)
- [x] [Show who took over after a fall and let the same portrait switch to the healer and start Rally](EXPEDITION_PROGRESS.md#december-18--rescue-under-pressure)
- [x] [Give all three two-hero role combinations a teamwork skill chain before full-party powers](EXPEDITION_PROGRESS.md#december-18--fighting-in-pairs)
- [x] [Teach the first companion combo on Elin’s patrol and keep the second lantern lit after turn-in.](EXPEDITION_PROGRESS.md#december-18--the-second-lantern)
- [x] [Compare active play, delayed decisions, skipped counters and basic attacks at identical Belfry and Amber Court checkpoints across three seeds.](EXPEDITION_PROGRESS.md#december-18--countering-two-bosses)
- [x] [Make repeated unguarded blasts a healing risk at the Belfry and Amber Court, with a separate warning for each affected hero.](EXPEDITION_PROGRESS.md#december-18--consecutive-boss-hits)
- [x] [Count Breach and Fracture when the final spell kills the wolf](EXPEDITION_PROGRESS.md#december-18--credit-on-the-killing-blow)
- [x] [Scale both damage combos with the finishing hero’s level and equipment.](EXPEDITION_PROGRESS.md#december-24--scaling-party-combos)
- [x] [Keep impossible combo prompts off the action bar](EXPEDITION_PROGRESS.md#december-18--only-show-reachable-combos)
- [x] [Keep inspected enemies peaceful on a switch and finish turning before impact](EXPEDITION_PROGRESS.md#december-18--turning-to-strike-after-a-handoff)
- [x] [Keep party notices above combo timers and clear of spell casts](EXPEDITION_PROGRESS.md#december-18--keeping-combo-timers-visible)
- [x] [Companion basic attacks in a mixed fight](proofs/expedition-priority-SuZJvi36/README.md) · Use reachable enemies within the threat cap while respecting Focus and healing priority.
- [x] [Honor Guard during overlapping attacks](EXPEDITION_PROGRESS.md#december-17--overlapping-attacks) without changing a hit whose deadline passed.
- [x] [Auto guard coverage and second-hit warnings](proofs/expedition-echo-Ld1l0lAo/README.md) · Verified solo protection versus group protection, guarded follow-up, interrupt, retry and touch escape.
- [x] [Show an eligible reserve class when no hero has the missing role selected](EXPEDITION_PROGRESS.md#december-18--a-healer-from-the-reserve). Keep class selection and party changes separate.
- [x] [Inspect a new recruit’s heirloom at camp](EXPEDITION_PROGRESS.md#december-18--brins-heirloom) and fit reserve heroes without replacing the active party.
- [x] [Resume the furthest matching recruit and show the party at camp](EXPEDITION_PROGRESS.md#december-18--the-party-at-camp) while reviewing solo classes. Keep ready reserves first.
- [x] [Select the suggested recruit when opening the roster at camp](EXPEDITION_PROGRESS.md#december-18--joining-from-the-roster), prioritize open slots and verify both joining and replacing.
- [x] [Name a reserve, recruit or class change for an open party slot](EXPEDITION_PROGRESS.md#december-18--finding-a-healer-before-the-belfry) in boss guidance. Check the advice before and after acceptance.
- [x] [Reposition the healer for a wounded ally behind cover](EXPEDITION_PROGRESS.md#december-18--healing-around-cover) while respecting Hold, profile thresholds and frontline visibility. [Healing after a dodge](EXPEDITION_PROGRESS.md#december-20--healing-after-a-dodge)
- [x] [Keep the front line engaged while a ranged leader inspects an idle patrol](EXPEDITION_PROGRESS.md#december-18--inspecting-a-second-enemy)
- [x] [Keep the tank and ranged attacker in reach during a distant healer takeover](EXPEDITION_PROGRESS.md#december-18--switching-from-a-distant-healer) and let separated allies escape blasts while respecting hold and retreat orders.
- [x] [Black Flood manual counters during companion spells](proofs/expedition-captain-jYrwE1SM/README.md) · Replayed 28 variants on a single level 14 save. Auto with only player basic attacks still wiped. Manual instant counters made a clear possible.
- [x] Check ranged pressure and [interrupts](proofs/expedition-pursuit-3QsMn2f3/counter.webp) in the three later Far Roads guardian fights. [Matched replays](EXPEDITION_PROGRESS.md#december-16--distant-guardian-attacks).
- [x] Put the Keel runner in front of the Iron Steward. Check [60 rescue layouts and five older saves](EXPEDITION_PROGRESS.md#december-16--the-stewards-vanguard), fixed defender levels and manual target changes.
- [x] [Resume the rescue after an Archivist wipe](EXPEDITION_PROGRESS.md#december-17--retrying-the-archivist) from a saved camp checkpoint and confirm the wardens stay cleared and the compass is unique.
- [x] [Prefer blast exits that keep ranged companions out of melee reach.](EXPEDITION_PROGRESS.md#december-18--dodging-past-a-flanker)
- [x] [Leave visible space outside blast warnings when a ranged companion waits for a safe return.](EXPEDITION_PROGRESS.md#december-18--clear-of-the-warning-ring)
- [x] [Free the survivor’s controls while another hero finishes a spell ordered by the fallen leader.](EXPEDITION_PROGRESS.md#december-18--taking-over-after-a-knockdown)
- [x] [Let survivors help a fallen party member up after combat without a trip to camp.](EXPEDITION_PROGRESS.md#december-18--helping-a-fallen-companion)
- [x] [Mark incoming enemies on the ground between contract waves](EXPEDITION_PROGRESS.md#december-18--where-reinforcements-land)
- [x] [Keep ranged companions clear of reinforcements while the party holds ground](EXPEDITION_PROGRESS.md#december-18--holding-the-line-between-waves)
- [x] [Vary reinforcement routes across all nine second and veteran contract visits](EXPEDITION_PROGRESS.md#december-18--a-fight-on-two-fronts)
- [x] [Offer a faster rescue for fighting both quarry guards together](EXPEDITION_PROGRESS.md#december-25--one-fight-at-the-hoist) while keeping the separated patrol route.
- [x] [Distinguish the guards and preview the paired encounter](EXPEDITION_PROGRESS.md#december-26--reading-the-quarry-patrol) while targeting either guard.
- [x] [Preview kill XP and compare two- and three-hero parties](EXPEDITION_PROGRESS.md#december-26--party-xp-on-the-vale-roads) on the six-quest starter route.
- [x] Limit ordinary [exploration caches](EXPEDITION_PROGRESS.md#december-26--exploration-caches) to uncommon or rare gear and show rarity on pickup.
- [x] Show [party recommendations](EXPEDITION_PROGRESS.md#december-26--choosing-a-party-for-vale-quests) in all 17 Vale offers, their journal details and the tracker.
- [x] [Count equipment left behind](EXPEDITION_PROGRESS.md#december-26--what-the-party-left-behind) separately from pickups and quest gear on three opening layouts.
- [x] Account for [weapons and armor already made](EXPEDITION_PROGRESS.md#december-26--gear-after-forging) before the first two random equipment rolls. Check the leader, companions and complementary slots.
- [x] Protect [opening weapon and armor rolls](EXPEDITION_PROGRESS.md#december-26--opening-gear-after-quest-rewards) from fixed rewards and check all 38 class choices.
- [x] [Reduce coin-only stops](EXPEDITION_PROGRESS.md#december-26--saving-for-the-first-mount) and check the level four mount price across six starter runs.
- [x] [Increase the cost of missing both Brokenwatch warnings](EXPEDITION_PROGRESS.md#december-26--the-second-volley) and verify late guard, movement and lethal forecasts after reload.
- [x] Distinguish the two [Brokenwatch attackers](EXPEDITION_PROGRESS.md#december-26--brokenwatch-guards) in target selection and cast warnings.
- [x] [Show the first party crossing beside solo work](EXPEDITION_PROGRESS.md#december-26--choosing-the-party-crossing) and verify return-visit XP for one, two and three heroes.
- [x] Give level 2 pairs a fixed-level combat route when the first companion joins. [The second lantern at level two](EXPEDITION_PROGRESS.md#december-26--the-second-lantern-at-level-two) covers all three role combinations, current pins and the level 3 trio introduction.
- [x] Improve fixed-level party encounter pacing. [From Wolf rise to the ferry](EXPEDITION_PROGRESS.md#december-26--from-wolf-rise-to-the-ferry) verifies the pair and trio alternatives to the short solo crossings, including all 27 default teams and the benefit of dodging.
- [ ] Balance follow-up · [Tank control through the vaults](EXPEDITION_PROGRESS.md#december-26--tank-control-through-the-vaults) · [Running clear with one press](EXPEDITION_PROGRESS.md#december-26--running-clear-with-one-press) · [Moving clear of two attacks](EXPEDITION_PROGRESS.md#december-26--moving-clear-of-two-attacks) · [Ingredients from resident lessons](EXPEDITION_PROGRESS.md#december-26--ingredients-from-resident-lessons) · [Crowding the Moss Jelly](EXPEDITION_PROGRESS.md#december-26--crowding-the-moss-jelly) · [Reading incoming attacks](EXPEDITION_PROGRESS.md#december-26--reading-incoming-attacks) · [A second interrupt in Chrome](EXPEDITION_PROGRESS.md#december-26--a-second-interrupt-in-chrome) · [Did the counter work](EXPEDITION_PROGRESS.md#december-26--did-the-counter-work) · [When the spell actually lands](EXPEDITION_PROGRESS.md#december-26--when-the-spell-actually-lands) · [Checking both loot piles](EXPEDITION_PROGRESS.md#december-26--checking-both-loot-piles) · [A second chance after Wolf rise](EXPEDITION_PROGRESS.md#december-26--a-second-chance-after-wolf-rise) · [The first pair in either order](EXPEDITION_PROGRESS.md#december-26--the-first-pair-in-either-order) · [From Wolf rise to the ferry](EXPEDITION_PROGRESS.md#december-26--from-wolf-rise-to-the-ferry) · [Healing during the first patrol](EXPEDITION_PROGRESS.md#december-26--healing-during-the-first-patrol) · [The second lantern at level two](EXPEDITION_PROGRESS.md#december-26--the-second-lantern-at-level-two) · [Leaving the second ring](EXPEDITION_PROGRESS.md#december-26--leaving-the-second-ring) · [Homeland chest rewards](EXPEDITION_PROGRESS.md#december-26--homeland-chest-rewards) · [Mining under pressure](EXPEDITION_PROGRESS.md#december-26--mining-under-pressure) · [First party replay](EXPEDITION_PROGRESS.md#december-26--first-party-replay-after-equipment-changes) · [From the solo pin to the landing](EXPEDITION_PROGRESS.md#december-26--from-the-solo-pin-to-the-landing) · [Earning the next reinforcement](EXPEDITION_PROGRESS.md#december-26--earning-the-next-reinforcement) · [Returning to a homeland](EXPEDITION_PROGRESS.md#december-26--returning-to-a-homeland) · [Fewer dungeon loot stops](EXPEDITION_PROGRESS.md#december-26--fewer-dungeon-loot-stops) · [The timber road and the high pass](EXPEDITION_PROGRESS.md#december-26--the-timber-road-and-the-high-pass) · [The first catch in Candlefen](EXPEDITION_PROGRESS.md#december-26--the-first-catch-in-candlefen) · [Comparing the crossings](EXPEDITION_PROGRESS.md#december-26--comparing-the-crossings) · [Finding a higher quality recipe](EXPEDITION_PROGRESS.md#december-26--finding-a-higher-quality-recipe) · [Guard timing at the landing](EXPEDITION_PROGRESS.md#december-26--guard-timing-at-the-landing) · [Crafting with shop supplies](EXPEDITION_PROGRESS.md#december-26--crafting-with-shop-supplies) · [Choosing Spread at the landing](EXPEDITION_PROGRESS.md#december-26--choosing-spread-at-the-landing) · [Checking gear before Crownwater](EXPEDITION_PROGRESS.md#december-26--checking-gear-before-crownwater) · [What the watch left behind](EXPEDITION_PROGRESS.md#december-26--what-the-watch-left-behind) · [Spacing at Ferry Bank](EXPEDITION_PROGRESS.md#december-26--spacing-at-ferry-bank) · [Choosing the party crossing](EXPEDITION_PROGRESS.md#december-26--choosing-the-party-crossing) · [Scarcer field equipment](EXPEDITION_PROGRESS.md#december-26--scarcer-field-equipment) · [Feet before the saddle](EXPEDITION_PROGRESS.md#december-26--feet-before-the-saddle) · [From the toll to the bells](EXPEDITION_PROGRESS.md#december-26--from-the-toll-to-the-bells) · [Coins and combat wins](EXPEDITION_PROGRESS.md#december-26--coins-and-combat-wins) · [The hoist bend](EXPEDITION_PROGRESS.md#december-26--the-hoist-bend) · [Between the toll posts](EXPEDITION_PROGRESS.md#december-26--between-the-toll-posts) · [The Queen and the two chests](EXPEDITION_PROGRESS.md#december-26--the-queen-and-the-two-chests) · [Equipment from wildlife](EXPEDITION_PROGRESS.md#december-26--equipment-from-wildlife) · [Taking the shore with a smaller party](EXPEDITION_PROGRESS.md#december-26--taking-the-shore-with-a-smaller-party) · [Healing through the rigging echo](EXPEDITION_PROGRESS.md#december-26--healing-through-the-rigging-echo) · [Spotting equipment among coins](EXPEDITION_PROGRESS.md#december-26--spotting-equipment-among-coins) · [Comparing starter enemies](EXPEDITION_PROGRESS.md#december-26--comparing-starter-enemies) · [Interrupting the ferry patrol](EXPEDITION_PROGRESS.md#december-26--interrupting-the-ferry-patrol) · [Spacing the pasture rewards](EXPEDITION_PROGRESS.md#december-26--spacing-the-pasture-rewards) · [Spacing at the ferry](EXPEDITION_PROGRESS.md#december-26--spacing-at-the-ferry) · [Preparing for sustained fights](EXPEDITION_PROGRESS.md#december-26--preparing-for-sustained-fights) · [Who takes the next hit after Guard](EXPEDITION_PROGRESS.md#december-26--who-takes-the-next-hit-after-guard) · [Dodging the rigging echo](EXPEDITION_PROGRESS.md#december-26--dodging-the-rigging-echo) · [Time until a spell is affordable](EXPEDITION_PROGRESS.md#december-26--time-until-a-spell-is-affordable) · [Holding the orchard](EXPEDITION_PROGRESS.md#december-26--holding-the-orchard) · [Keeping mana in reserve](EXPEDITION_PROGRESS.md#december-26--keeping-mana-in-reserve) · [Coins on a return visit](EXPEDITION_PROGRESS.md#december-26--coins-on-a-return-visit) · [Drawing attention with healing](EXPEDITION_PROGRESS.md#december-26--drawing-attention-with-healing) · [Ferry counter window](EXPEDITION_PROGRESS.md#december-26--ferry-counter-window) · [Room for a second attacker](EXPEDITION_PROGRESS.md#december-26--room-for-a-second-attacker) · [Seeing a companion counter](EXPEDITION_PROGRESS.md#december-26--seeing-a-companion-counter) · [Spacing tank strikes and heals](EXPEDITION_PROGRESS.md#december-26--spacing-tank-strikes-and-heals) · [At the ore cart](EXPEDITION_PROGRESS.md#december-26--at-the-ore-cart) · [Through the second toll](EXPEDITION_PROGRESS.md#december-26--through-the-second-toll) · [The torn pennants](EXPEDITION_PROGRESS.md#december-26--the-torn-pennants) · [Spacing the opening hits](EXPEDITION_PROGRESS.md#december-26--spacing-the-opening-hits) · [After the ferry dive](EXPEDITION_PROGRESS.md#december-26--after-the-ferry-dive) · [Coins at the crossing](EXPEDITION_PROGRESS.md#december-26--coins-at-the-crossing) · [The first party route](EXPEDITION_PROGRESS.md#december-26--the-first-party-route) · [Reading a recipe before spending](EXPEDITION_PROGRESS.md#december-26--reading-a-recipe-before-spending) · [First heirlooms and crafted upgrades](EXPEDITION_PROGRESS.md#december-26--first-heirlooms-and-crafted-upgrades) · [Reading the materials](EXPEDITION_PROGRESS.md#december-26--reading-the-materials) · [One promised epic](EXPEDITION_PROGRESS.md#december-26--one-promised-epic) · [Around the wolf](EXPEDITION_PROGRESS.md#december-26--around-the-wolf) · [A dive before the kill](EXPEDITION_PROGRESS.md#december-26--a-dive-before-the-kill) · [Straight to Ferry Bank](EXPEDITION_PROGRESS.md#december-26--straight-to-ferry-bank) · [Roadside dive](EXPEDITION_PROGRESS.md#december-26--roadside-dive) · [Under the rigging](EXPEDITION_PROGRESS.md#december-26--under-the-rigging) · [Weapons for two](EXPEDITION_PROGRESS.md#december-26--weapons-for-two) · [The last quarter](EXPEDITION_PROGRESS.md#december-26--the-last-quarter) · [The cracked bell](EXPEDITION_PROGRESS.md#december-26--the-cracked-bell) · [Choosing the dungeon](EXPEDITION_PROGRESS.md#december-26--choosing-the-dungeon) · [Brokenwatch guards](EXPEDITION_PROGRESS.md#december-26--brokenwatch-guards) · [One fight at both posts](EXPEDITION_PROGRESS.md#december-26--one-fight-at-both-posts) · [Choosing the ferry with a party](EXPEDITION_PROGRESS.md#december-26--choosing-the-ferry-with-a-party) · [Reed bend](EXPEDITION_PROGRESS.md#december-26--reed-bend) · [From the ferry to the toll road](EXPEDITION_PROGRESS.md#december-26--from-the-ferry-to-the-toll-road) · [Vault boss rewards](EXPEDITION_PROGRESS.md#december-26--vault-boss-rewards) · [Rewards for gathering](EXPEDITION_PROGRESS.md#december-26--rewards-for-gathering) · [Dodging at the quarry](EXPEDITION_PROGRESS.md#december-26--dodging-at-the-quarry) · [Timing the ferry patrol](EXPEDITION_PROGRESS.md#december-26--timing-the-ferry-patrol) · [Starter coin payouts](EXPEDITION_PROGRESS.md#december-26--starter-coin-payouts) · [Cinder howl](EXPEDITION_PROGRESS.md#december-26--cinder-howl) · [Escaping the rockslide](EXPEDITION_PROGRESS.md#december-26--escaping-the-rockslide) · [The inner gate](EXPEDITION_PROGRESS.md#december-26--the-inner-gate) · [Covering the toll road](EXPEDITION_PROGRESS.md#december-26--covering-the-toll-road) · [The quarry lookout](EXPEDITION_PROGRESS.md#december-25--the-quarry-lookout) · [Fewer stops for coins](EXPEDITION_PROGRESS.md#december-25--fewer-stops-for-coins) · [Cinder road ambush](EXPEDITION_PROGRESS.md#december-25--cinder-road-ambush) · [The drovers’ pay](EXPEDITION_PROGRESS.md#december-25--the-drovers-pay) · [Recruitment XP](EXPEDITION_PROGRESS.md#december-25--recruitment-and-the-first-road) · [Starter rates and party runs](EXPEDITION_PROGRESS.md#december-25--starter-equipment-and-party-difficulty) · [Choosing solo and party fights](EXPEDITION_PROGRESS.md#december-25--picking-a-patrol-for-the-party) · [Silver Reed Shrine](EXPEDITION_PROGRESS.md#december-25--silver-reed-shrine) · [Empty wildlife kills](EXPEDITION_PROGRESS.md#december-25--empty-wildlife-kills) · [Escaping staggered circles](EXPEDITION_PROGRESS.md#december-25--escaping-staggered-circles) · [Two warnings in the Undertow](EXPEDITION_PROGRESS.md#december-25--two-warnings-in-the-undertow) · [The quarry guards](EXPEDITION_PROGRESS.md#december-25--separating-the-quarry-guards) · [Brokenwatch crossfire](EXPEDITION_PROGRESS.md#december-25--brokenwatch-crossfire) · [Kill XP preview](EXPEDITION_PROGRESS.md#december-25--checking-experience-before-a-fight) · [Fixed voyage levels](EXPEDITION_PROGRESS.md#december-25--three-fixed-voyage-levels) · [Ordinary and elite loot rates](EXPEDITION_PROGRESS.md#december-25--equipment-on-ordinary-enemies) · [Guarding against small hits](EXPEDITION_PROGRESS.md#december-24--guarding-against-small-hits) · [Two guarded hits](EXPEDITION_PROGRESS.md#december-24--two-guarded-hits) · [Drain across hit sizes](EXPEDITION_PROGRESS.md#december-24--drain-across-hit-sizes) · [Healing on the pulse](EXPEDITION_PROGRESS.md#december-24--healing-on-the-pulse) · [Healing after a wound fades](EXPEDITION_PROGRESS.md#december-24--healing-after-a-wound-fades) · [Checking percentage gains at veteran levels](EXPEDITION_PROGRESS.md#december-24--checking-percentage-gains-at-veteran-levels) · [Healing through wounds](EXPEDITION_PROGRESS.md#december-24--healing-through-wounds) · [Ranged orders through recovery](EXPEDITION_PROGRESS.md#december-24--ranged-orders-through-recovery) · [Talent bonuses during resurrection weakness](EXPEDITION_PROGRESS.md#december-24--talent-bonuses-during-resurrection-weakness) · [Heart of the Kiln](EXPEDITION_PROGRESS.md#december-24--heart-of-the-kiln) · [Briarwild ambush](EXPEDITION_PROGRESS.md#december-24--briarwild-ambush) · [Escaping a passing patrol](EXPEDITION_PROGRESS.md#december-24--escaping-a-passing-patrol) · [Rose Arbour interception](EXPEDITION_PROGRESS.md#december-24--rose-arbour-interception) · [Changing crowd sizes](EXPEDITION_PROGRESS.md#december-24--changing-crowd-sizes) · [Blast Wave at impact](EXPEDITION_PROGRESS.md#december-24--blast-wave-at-impact) · [Life drain at full health](EXPEDITION_PROGRESS.md#december-24--life-drain-at-full-health) · [Covered first hit](EXPEDITION_PROGRESS.md#december-24--covered-first-hit) · [Healing between blasts](EXPEDITION_PROGRESS.md#december-24--healing-between-blasts) · [Threat at spell impact](EXPEDITION_PROGRESS.md#december-24--threat-at-spell-impact) · [Healing through a handoff](EXPEDITION_PROGRESS.md#december-24--healing-through-a-handoff) · [Opening and finishing damage](EXPEDITION_PROGRESS.md#december-24--opening-and-finishing-damage) · [Kest’s second target](EXPEDITION_PROGRESS.md#december-24--kests-second-target) · [When a heal changes the next hit](EXPEDITION_PROGRESS.md#december-23--when-a-heal-changes-the-next-hit) · [Choosing who survives a group heal](EXPEDITION_PROGRESS.md#december-23--choosing-who-survives-a-group-heal) · [Apprentice scaling](EXPEDITION_PROGRESS.md#december-23--apprentice-scaling) · [Following the second arrow](EXPEDITION_PROGRESS.md#december-23--following-the-second-arrow) · [Ranked control](EXPEDITION_PROGRESS.md#december-23--ranked-control) · [Time to respond](EXPEDITION_PROGRESS.md#december-23--time-to-respond) · [Counter results in practice](EXPEDITION_PROGRESS.md#december-23--counter-results-in-practice) · [Which hit spends Intercede](EXPEDITION_PROGRESS.md#december-23--which-hit-spends-intercede) · [Keeping a heal on time](EXPEDITION_PROGRESS.md#december-22--keeping-a-heal-on-time) · [Shield timing in a crowded fight](EXPEDITION_PROGRESS.md#december-22--shield-timing-in-a-crowded-fight) · [Timed vault counters](EXPEDITION_PROGRESS.md#december-22--timed-vault-counters) · [Replay the two vault bosses](EXPEDITION_PROGRESS.md#december-22--replay-the-two-vault-bosses) · [Turning between impacts](EXPEDITION_PROGRESS.md#december-22--turning-between-impacts) · [Protecting the healer during a switch](EXPEDITION_PROGRESS.md#december-22--protecting-the-healer-during-a-switch) · [One action before impact](EXPEDITION_PROGRESS.md#december-22--one-action-before-impact) · [How close was the fight](EXPEDITION_PROGRESS.md#december-21--how-close-was-the-fight) · [Rafter dive and rising acid](EXPEDITION_PROGRESS.md#december-19--two-linked-dungeon-patrols) checked before the first guardian. [Solo Daze through six quests](EXPEDITION_PROGRESS.md#december-19--daze-after-homecoming). [Mira at the span](EXPEDITION_PROGRESS.md#december-19--mira-at-the-span) compares two profiles in three formations. [Manual campaign and 27 Belfry teams](EXPEDITION_PROGRESS.md#december-19--manual-loot-and-the-belfry). [648 matched Wildfire fights](proofs/expedition-wildfire-9KGReY4T/README.md) compare three impact values across all 27 default trios. The [matched Vesper rematches](proofs/expedition-vesper-OGXRl91V/README.md) show an avoidable wipe. [Black Flood replays](proofs/expedition-packing-wNZkHIZi/README.md#return-voyage-follow-up) confirm recovery on two equipment rolls. [27 trios and a browser drill](proofs/expedition-crest-z4BuikK6/README.md) show four knockdowns with basic attacks and none with regular or slower skill use. [Two seeds and seven responses](proofs/expedition-grove-x3h9Zmdy/README.md) show 2 wipes with basic attacks and no knockdowns using either timed counter in 18 Oren parties. A [third seed and portrait touch run](proofs/expedition-grove-x3h9Zmdy/README.md#a-third-seed) extend the comparison through pickup. [Stormbreak replay](proofs/expedition-evasion-tpuJTD4k/README.md) covers mobile interception and includes 252 Vesper and 108 veteran trials. The [paired Archivist saves](proofs/expedition-wounds-xnB84o82/README.md) compare an unguarded healing penalty with the earlier rule. Passive play now produces a knockdown or wipe on those two saves, while active counters win both. All 27 default trios won with regular counters on both seeds. [Oren’s healing trials](proofs/expedition-bloom-Ny4EqJME/README.md) found little benefit from reserving Bloom or delaying casts for basic heals. [Warning delays](proofs/expedition-reprise-0S1ChHaj/README.md) cover 16 Archivist replays and 27 return-voyage dodges. Drill retries preserve the full opening warning. [Shield expiry and paused timers](proofs/expedition-clock-3f2dolxA/README.md) cover a delayed browser reply and a guard ending on the impact tick. [One attempt per warning](proofs/expedition-response-Ad8po01R/README.md) covers 648 scripted fights. The practice menu compares [two attempts](proofs/expedition-retry-uUUASk7W/native.webp). A [level 13 replay](proofs/expedition-retry-uUUASk7W/pilot.csv) covers seven party setups with four tactics each. [Ilyra’s span](EXPEDITION_PROGRESS.md#december-16--high-water-at-ilyras-span) compared three formations and eight responses on two seeds. Spread prevented knockdowns in all 16 of its trials. A separate seed 30 recovery run exposed a wall fallback. [The chain bridge comparison](EXPEDITION_PROGRESS.md#december-17--spread-at-the-chain-bridge) checks revised firing positions under strict deadlines. [Attack names and elapsed warning time](proofs/expedition-counter-opeIZ9q2/README.md) checked on keyboard and touch emulation. [Six Vesper parties](EXPEDITION_PROGRESS.md#december-17--vespers-wildfire-timing) survived a single counter attempt per Wildfire at 2.3 seconds and wiped at 2.7 seconds. That simulation omitted expired inputs. [Actual commands at the deadline](EXPEDITION_PROGRESS.md#december-17--wildfire-at-the-deadline) now cover 30 timing cases plus keyboard and portrait touch counters. Human reaction timing remains open.

## 10. GATHERING, CRAFTING AND ECONOMY

Build a connected, rewarding profession and economy system.

Include:

- [x] Herbalism · [Local regrowth and alternate hunts](EXPEDITION_PROGRESS.md#december-17--the-first-available-sprig)
- [x] Mining
- [x] Logging · [Track the ingredient a site yields](EXPEDITION_PROGRESS.md#december-17--timber-and-nettles) and keep shared sites in the field guide.
- [x] Fishing
- [x] Farming
- [x] Cooking
- [x] Alchemy
- [x] Blacksmithing
- [x] Leatherworking
- [x] Tailoring
- [x] Enchanting

Implement:

- [x] Profession progression
- [x] [Review profession removal](proofs/expedition-professions-wtbFvr5I/review-release.webp) before freeing a primary slot. Show which gathering skills remain and protect against repeat clicks and hero changes.
- [x] Profession-specific tools
- [x] Resource rarity
- [x] Region-specific materials
- [x] Resource respawning
- [x] Crafting recipes
- [x] Recipe discovery · [From a homeland cache to the first craft](proofs/expedition-lessons-au6Nb2m4/README.md)
- [x] Crafting quality
- [x] Rare ingredients
- [x] Crafting stations
- [x] Equipment creation
- [x] Consumables
- [x] Trading
- [x] Merchants
- [x] Selling and buying
- [x] Resource storage · [Stack count and total value](proofs/expedition-stacks-1OCOLe/README.md) · [Shared stacks and saved trade shelves](proofs/expedition-shelves-OGXRl91V/README.md)
- [x] Farming plots · [Back to the recipe](EXPEDITION_PROGRESS.md#december-21--back-to-the-recipe)
- [x] [Tend the camp plot with F](proofs/expedition-workbench-QVLRtWJQ/harvest.webp), click the workbench model and [equip the first woven upgrade](proofs/expedition-workbench-QVLRtWJQ/worn.webp) without automatic travel from the map.
- [x] Guide players by [nearby landmarks](proofs/expedition-garden-6OPtIfxr/plot-landmark.webp) and require a return to the soil for watering and harvest.
- [x] Plant growth and harvesting · [Six species and apple save test](proofs/expedition-croplight-RQENFIt1/README.md)

- [x] [Show a glint only on the gathering spot under the pointer](EXPEDITION_PROGRESS.md#december-17--pointing-at-a-gathering-spot) and clear it on departure or harvest.

Gathering resources must be visually recognizable in the world without
permanent floating text labels.

Allow players with appropriate professions to enable resource tracking
on the minimap.

Make crafted equipment and consumables genuinely useful throughout
progression.

## 11. USER INTERFACE AND EXPERIENCE

Redesign and polish the interface into a cohesive, professional fantasy
RPG experience.

Improve:

- [x] [Compare starting gear and combat stats across classes](proofs/expedition-compare-5zlbionp/compare-choice.webp) and apply material protection to damage, preview and party swaps.
- [x] [Compare the first skill, mana, cooldown and level-two upgrade before committing a class](EXPEDITION_PROGRESS.md#december-19--compare-skills-before-creation)
- [x] Character creation · [Touch editing and every starter outfit](EXPEDITION_PROGRESS.md#december-22--editing-a-hero-and-reversing-the-camera) · [Larger phone controls and homeland details](proofs/expedition-landing-aoQP8Y2L/creator.webp) tested in Chrome at 390×844 through save and reload on be2fbc3e. · [Tall phone save and return](EXPEDITION_PROGRESS.md#december-22--tall-phone-save-and-return) · [Room for five classes](EXPEDITION_PROGRESS.md#december-22--room-for-five-classes) · [Inspecting during a strike](EXPEDITION_PROGRESS.md#december-22--inspecting-during-a-strike) · [Inspecting the sleeves](EXPEDITION_PROGRESS.md#december-22--inspecting-the-sleeves) · [Skill range and casting time](EXPEDITION_PROGRESS.md#december-22--skill-range-and-casting-time) · [Returning from the class finder](EXPEDITION_PROGRESS.md#december-22--returning-from-the-class-finder) · [Finding a race by class](EXPEDITION_PROGRESS.md#december-21--finding-a-race-by-class) · [Inspecting armor after a skill](EXPEDITION_PROGRESS.md#december-21--inspecting-armor-after-a-skill) · [Turning both outfits](EXPEDITION_PROGRESS.md#december-21--turning-both-outfits) · [Comparing skills by level](EXPEDITION_PROGRESS.md#december-21--comparing-skills-by-level) · [Comparing armor up close](EXPEDITION_PROGRESS.md#december-21--comparing-armor-up-close) · [Trying two skills together](EXPEDITION_PROGRESS.md#december-21--trying-two-skills-together) · [Comparing outfits side by side](EXPEDITION_PROGRESS.md#december-21--comparing-outfits-side-by-side) · [Leaving the class list](EXPEDITION_PROGRESS.md#december-20--leaving-the-class-list) · [Ancestry skills and keyboard comparisons](EXPEDITION_PROGRESS.md#december-20--inspecting-ancestry-skills) · [Starting skill releases](EXPEDITION_PROGRESS.md#december-20--releasing-a-starting-skill) · [Holding the selected draft through a delayed reply](EXPEDITION_PROGRESS.md#december-20--waiting-for-the-chosen-hero). [Touch comparison rows](EXPEDITION_PROGRESS.md#december-20--compare-classes-on-touchscreens) show gains and losses before switching.  [Compare before selecting](EXPEDITION_PROGRESS.md#december-20--compare-before-selecting) on wide screens. [Pinch to inspect armor](EXPEDITION_PROGRESS.md#december-19--pinch-to-inspect-armor) verified in portrait Chrome. [Inspect armor on all nine races](proofs/expedition-armor-nqfKvqt4/races.webp). [Compare Alden’s four classes, armor, weapon and skills](proofs/expedition-first-Xlwdq7iT/founders.webp). [Compare all nine homelands before creating a hero](proofs/expedition-homes-iqw0sfvs/README.md). [Try a level-one skill](proofs/expedition-practice-q730d8wg/README.md) across 27 native combinations and three browser classes. Physical touch review remains open.
- [x] [Main menu](proofs/expedition-haven-6UEz4zhN/README.md) · Current leader, homeland backdrop, keyboard selection, touch recovery and handoff before save.
- [x] [Check portrait quest arrows and landscape field notes](EXPEDITION_PROGRESS.md#december-17--tablet-quest-controls) with simulated touch for Mira and portrait touch for Oren.
- [x] [Point at tracked outpost models](EXPEDITION_PROGRESS.md#december-17--pointing-at-quest-objects) and keep notices clear of the pointer during follow-up actions.
- [x] [Keep healing slots stable during touch combat](EXPEDITION_PROGRESS.md#december-18--keeping-healing-taps-off-the-ground)
- [x] [Keep skill details visible during touch inspection and preview Springwell healing before committing mana](EXPEDITION_PROGRESS.md#december-18--reading-springwell-before-casting)
- [x] [Separate combo deadlines, cooldowns and passive effects on the bar](EXPEDITION_PROGRESS.md#december-18--time-to-start-a-combo)
- [x] Turn the view toward a selected enemy without starting a fight. [Click the arrow on desktop](proofs/expedition-scout-GE72S1P7/desktop.webp) or [tap Look in portrait](proofs/expedition-scout-GE72S1P7/tablet.webp). The third frame in each sequence shows End after a reset. The three heroes stayed in place, six metres from the bat. In [Glasshouse Hollow](proofs/expedition-scout-GE72S1P7/fenn.webp) and [Ashfall Orchard](proofs/expedition-scout-GE72S1P7/rook.webp), End kept the patrol idle and Enter started combat. These Chrome runs used separate saves with patrols paused before combat. The headless field_pick_test.gd checks 144 projections across desktop and tablet layouts.
- [x] [Select a second attacker from a live warning](EXPEDITION_PROGRESS.md#december-19--interrupting-a-second-attacker) and interrupt it without giving up control of the tank.
- [x] [Keep close tracking consistent when hiding the HUD during travel](EXPEDITION_PROGRESS.md#december-19--tracking-a-runner-in-photo-mode) in Chrome.
- [x] [Clear the selected boss from the target and journal panels](EXPEDITION_PROGRESS.md#december-19--keeping-vesper-in-view) at the Heartwood Den entrance in Chrome.
- [x] [Inspect the far wall above the Heartwood Den, Inverted Belfry and Ninth Lock](EXPEDITION_PROGRESS.md#december-19--boss-room-sightlines) at the wider portrait scouting angle in Chrome.
- [x] Keep [Vesper visible in melee](EXPEDITION_PROGRESS.md#december-19--fighting-vesper-at-close-range) when the tank and effects overlap the boss. Check close and default zoom, desktop and portrait.
- [x] [Keep conversations accessible alongside town projects and show both training choices](EXPEDITION_PROGRESS.md#december-19--returning-to-an-instructor)
- [x] HUD · [Three heroes, simultaneous casts and camera reset](EXPEDITION_PROGRESS.md#december-19--reading-overlapping-attacks) checked in landscape and portrait Chrome. [Damage beside incoming heals](EXPEDITION_PROGRESS.md#december-20--damage-beside-incoming-heals). [Mounted trainer labels and photo mode](proofs/expedition-first-Xlwdq7iT/pip.webp). [Ground warnings and shields for stacked heroes](proofs/expedition-shields-q1Wd3Ecb/README.md) verified on desktop and emulated touch. [Compare protection and impact time for each hero](proofs/expedition-clock-3f2dolxA/README.md). [Match target markers to the visible quest panel](proofs/expedition-flight-Rubey3Ao/marker.webp). [Second-circle visibility on touch](proofs/expedition-echo-Ld1l0lAo/README.md) reviewed against the overlapping quest prompt. [Close interaction framing](proofs/expedition-frame-gypWeMLU/README.md) checked from eight headings in landscape and portrait. [Separate action timers and notices](proofs/expedition-hud-CGkprO4Y/README.md) verified during cooldowns and live party play.
- [x] [Action bars](proofs/expedition-actions/README.md) · [A larger touch bar](EXPEDITION_PROGRESS.md#december-22--a-larger-touch-bar) · [Keeping idle skills on screen](EXPEDITION_PROGRESS.md#december-21--keeping-idle-skills-on-screen)
- [x] Party frames [Resuming orders](EXPEDITION_PROGRESS.md#december-21--resuming-orders) · [Healing from the party list](EXPEDITION_PROGRESS.md#december-22--healing-from-the-party-list)
- [x] [Preview the first Tab or touch target](EXPEDITION_PROGRESS.md#december-19--scouting-a-patrol) with its level and distance before choosing to pursue.
- [x] [Target frames](proofs/expedition-targets/README.md)
- [x] Inventory · [Matching the weapon in hand](EXPEDITION_PROGRESS.md#december-23--matching-the-weapon-in-hand) · [Bag totals before pickup](EXPEDITION_PROGRESS.md#december-21--bag-totals-before-pickup) · [Recognizing supplies](EXPEDITION_PROGRESS.md#december-21--recognizing-supplies) · [Reserve packing at camp](proofs/expedition-reserve-HKIuxk/README.md), [per-hero filters](proofs/expedition-filters-0Gs1y6/README.md), [Stacks, sorting, pack routing and protected overflow](proofs/expedition-packs-osfp7i/README.md) and [sort order across reloads](proofs/expedition-satchel-T8ll4E/README.md) verified.
- [x] Equipment inspection
- [x] [Exclusive paths, signature effects and reset fees](EXPEDITION_PROGRESS.md#december-23--keystone-paths)
- [x] [Keep fractional bonuses across reloads and preserve HP growth on the bench](EXPEDITION_PROGRESS.md#december-23--keeping-earned-bonuses)
- [x] [Intercede at level 50](EXPEDITION_PROGRESS.md#december-24--intercede-at-level-50) · [Threat during recovery](EXPEDITION_PROGRESS.md#december-24--threat-during-recovery) · [Follow-up damage and threat](EXPEDITION_PROGRESS.md#december-24--follow-up-damage-and-threat) · [Final talent triggers](EXPEDITION_PROGRESS.md#december-23--final-talent-triggers) · [Mana returns](EXPEDITION_PROGRESS.md#december-23--mana-returns) · [Percentage bonuses and alternate routes](EXPEDITION_PROGRESS.md#december-23--talents-and-equipment) · [Branch choices and 54 talents per class](EXPEDITION_PROGRESS.md#december-23--branch-choices) · [Readable talent effects and party requirements](EXPEDITION_PROGRESS.md#december-23--reading-a-talent-before-spending) · [One talent tree at a time](EXPEDITION_PROGRESS.md#december-23--one-talent-tree-at-a-time) · [Mutually exclusive routes, final skills and reset prices](EXPEDITION_PROGRESS.md#december-23--keystone-paths) · [Three seven-row trees per class and a shared Party window](EXPEDITION_PROGRESS.md#december-23--ranked-talents) · [Earlier talent selection](proofs/expedition-talents/README.md)
- [x] [Spellbook](proofs/expedition-powers/README.md) · [Solo powers and returning companions](EXPEDITION_PROGRESS.md#december-22--solo-powers-and-returning-companions)
- [x] [Quest journal](proofs/expedition-journal/README.md)
- [x] [Crafting with an equipment preview](proofs/expedition-first-Xlwdq7iT/wrists.webp)
- [x] [Trading](proofs/expedition-trade-review/README.md) · [Clear the sale selection after a stack runs out](proofs/expedition-sales-WAQKYPqV/web-sold.webp) and verify the next purchase still requires review.
- [x] [Full item names in scrolling loot lists](proofs/expedition-panel-qIXYEKuk/README.md) at desktop and portrait sizes.
- [x] [Loot windows](proofs/expedition-finds/README.md) [Identify the drop selected by the shortcut.](EXPEDITION_PROGRESS.md#december-20--which-drop-will-i-loot)
- [x] [Dialogue](proofs/expedition-tales-LQL9IEXH/README.md) · Nine council previews, keyboard navigation, touch confirmation and Rook’s return to camp.
- [x] World map · [Directions to discovered stops](EXPEDITION_PROGRESS.md#december-21--directions-to-discovered-stops) · [Keeping camp on the nearby map](EXPEDITION_PROGRESS.md#december-21--keeping-camp-on-the-nearby-map) · [Seeing nearby landmarks](EXPEDITION_PROGRESS.md#december-21--seeing-nearby-landmarks) · [Fog of war](proofs/expedition-fog-vFVJjYVG/native.webp) follows the party leader. [Reload](proofs/expedition-fog-vFVJjYVG/return.webp), [touch](proofs/expedition-fog-vFVJjYVG/touch.webp) and [regional overview](proofs/expedition-fog-vFVJjYVG/districts.webp) verified.
- [x] [Inspect supplies and quest deliveries before pickup](EXPEDITION_PROGRESS.md#december-17--inspect-supplies) with mouse or touch in Chrome.
- [x] [Compare starter rewards in landscape](proofs/expedition-quest-layout-B2eNYOHw/landscape.webp), retain a selection through rotation and [claim by touch](proofs/expedition-quest-layout-B2eNYOHw/touch.webp). Keep other quest topics available until a reply is pending.
- [x] [Show the effect of armor on normal hits](EXPEDITION_PROGRESS.md#december-19--armor-between-breakpoints) before looting, in Bags and when comparing gear. Check set swaps and workshop forecasts against equipped stats.
- [x] [Inspect Daze without losing the party in portrait and during Springwell on desktop](EXPEDITION_PROGRESS.md#december-19--reading-a-counter-during-a-heal).
- [x] [Navigate the journal and scroll longer quests by keyboard](EXPEDITION_PROGRESS.md#december-19--reading-quests-from-the-keyboard)
- [x] [Match corpse prompts to touch and remapped controls and show potion payouts on collection](EXPEDITION_PROGRESS.md#december-19--loot-prompts-and-key-bindings)
- [x] Tooltips · [Readable hover hints](EXPEDITION_PROGRESS.md#december-22--readable-hover-hints) · [Keeping a spell in view](EXPEDITION_PROGRESS.md#december-22--keeping-a-spell-in-view) · [The cost of a party spell](EXPEDITION_PROGRESS.md#december-22--the-cost-of-a-party-spell) · [Finding a routed drop](EXPEDITION_PROGRESS.md#december-22--finding-a-routed-drop) · [Counting supplies before pickup](EXPEDITION_PROGRESS.md#december-22--counting-supplies-before-pickup) · [Checking a drop before pickup](EXPEDITION_PROGRESS.md#december-22--checking-a-drop-before-pickup) · [When a charm costs a heal](EXPEDITION_PROGRESS.md#december-22--when-a-charm-costs-a-heal) · [Inspecting a hero during a boss fight](EXPEDITION_PROGRESS.md#december-22--keep-the-boss-visible-while-inspecting) · [Checking bag space before pickup](EXPEDITION_PROGRESS.md#december-21--checking-bag-space-before-pickup). [Who gets the last potion](EXPEDITION_PROGRESS.md#december-21--who-gets-the-last-potion). [Inspecting upgrades and swapping kits](EXPEDITION_PROGRESS.md#december-21--inspecting-upgrades-and-swapping-kits) · [Finding gear after a reload](EXPEDITION_PROGRESS.md#december-21--finding-gear-after-a-reload) · [Comparing a drop with worn gear](EXPEDITION_PROGRESS.md#december-21--comparing-a-drop-with-worn-gear) · [Overlapping warnings](EXPEDITION_PROGRESS.md#december-21--overlapping-warnings) · [Threat by enemy](EXPEDITION_PROGRESS.md#december-21--threat-by-enemy) · [Potion targets](EXPEDITION_PROGRESS.md#december-21--potion-targets-and-chapter-reminders) · [Watching a second attacker](EXPEDITION_PROGRESS.md#december-21--watching-a-second-attacker) · [Choosing a foe with the mouse](EXPEDITION_PROGRESS.md#december-21--choosing-a-foe-with-the-mouse) · [Reading party health in combat](EXPEDITION_PROGRESS.md#december-20--reading-party-health-in-combat) · [Who gets the Honeyglass heal](EXPEDITION_PROGRESS.md#december-20--who-gets-the-honeyglass-heal) · [Targeted healing](EXPEDITION_PROGRESS.md#december-20--checking-a-targeted-heal) · [Recipe stock](EXPEDITION_PROGRESS.md#december-20--supplies-in-the-recipe-list) · [Portrait map pins](EXPEDITION_PROGRESS.md#december-20--reading-portrait-map-pins) identify the quest giver and workshop on tap. [Switching during an ability press](EXPEDITION_PROGRESS.md#december-20--switching-during-an-ability-press) clears stale skill details and prevents redirected casts. [Blocked riding](EXPEDITION_PROGRESS.md#december-19--why-ride-is-unavailable) explains the restriction with F4 or a tap. [Preview the HP restored by field aid](EXPEDITION_PROGRESS.md#december-19--previewing-field-recovery). [Recall](EXPEDITION_PROGRESS.md#december-19--recall-before-leaving-a-contract) warns before abandoning the current run. [Check quest gear fit before accepting](EXPEDITION_PROGRESS.md#december-19--choosing-a-quest-by-its-reward) with keyboard selection. [Bags and Party Orders](EXPEDITION_PROGRESS.md#december-19--loot-help-and-recruitment) checked with keyboard and touch emulation. [Inspect a companion during a boss cast](EXPEDITION_PROGRESS.md#december-19--inspecting-allies-under-attack) verified on portrait Chrome. [Gear comparisons before pickup](proofs/expedition-compare-rdhUX9PM/README.md) verified with mouse, touch emulation and native inspection. [Skill hover after map travel](proofs/expedition-trails-ff7XRNb4/hover.webp) checked in Chrome.
- [x] [Keep skill and loot keys separate](EXPEDITION_PROGRESS.md#december-17--skill-and-loot-keys) after assigning Y, including the shortcut for a single pile.
- [x] [Settings and action keys](proofs/expedition-settings/README.md) · [Preview, retry and recovery](proofs/expedition-options-XThaI05i/README.md)
- [x] Loading screens

Create a beautiful circular minimap with:

- [x] Adjustable transparency
- [x] Adjustable scale
- [x] High-quality icons
- [x] Party members
- [x] Direction indicators
- [x] Optional quest tracking · [Pin a pending choice](EXPEDITION_PROGRESS.md#december-22--pin-a-pending-choice)
- [x] Profession-based resource tracking · [Gathering after training](EXPEDITION_PROGRESS.md#december-24--gathering-after-training) · [Missing ingredients, ancestry and trade selection](EXPEDITION_PROGRESS.md#december-15--gathering-from-crafting)
- [x] Class-specific tracking abilities
- [x] Zoom controls
- [x] No default monster radar

Reduce visual clutter, excessive labels and oversized panels.

Allow players to appreciate the world.

Provide adjustable camera zoom, rotation, appropriate collision handling,
HUD visibility controls and a screenshot/photo mode.

Support keyboard, mouse and touch interaction.

## 12. AUDIO AND ATMOSPHERE

Develop a cohesive audio experience using appropriately licensed,
original or procedurally generated audio.

Include:

- [x] Region-specific ambient sound
- [x] Dynamic environmental audio · [Mine mechanisms](proofs/expedition-clockwork-TUZOJhso/mine.webp) and mirror chords follow puzzle state.
- [x] Footsteps appropriate to terrain · [Ankle and tail timing](proofs/expedition-turn-GiQJiIiw/README.md)
- [x] Equipment movement
- [x] Combat impacts
- [x] [Separate the sound of the shooter from the impact](EXPEDITION_PROGRESS.md#december-17--hearing-an-incoming-shot) for arrows, stones, acid and tide shots. Test both stereo directions and two simultaneous ricochet contacts.
- [x] Spell effects
- [x] Creature sounds · [Mantis and newt attack warnings](EXPEDITION_PROGRESS.md#december-20--hearing-the-second-blast)
- [x] Gathering and crafting sounds
- [x] [Match the latch, lid and reward sounds to a confirmed chest opening](EXPEDITION_PROGRESS.md#december-17--reaching-for-the-latch) and preserve camera framing.
- [x] Restore [the latest chest or corpse receipt](EXPEDITION_PROGRESS.md#december-17--pickup-history-after-reconnecting) in Bags after a reload without repeating the pickup.
- [x] Keep [loot receipts visible through skill gains](EXPEDITION_PROGRESS.md#december-17--pickup-feedback) and show crop quantities once with a live countdown while growing.
- [x] UI feedback · [Pickup sounds](EXPEDITION_PROGRESS.md#december-17--hearing-a-pickup) follow the confirmed receipt. Check mixed and item-only pickups, mute and browser output.
- [x] Exploration music
- [x] Combat music
- [x] Boss music
- [x] Smooth transitions between audio states

Provide independent volume settings and accessible audio controls.

## 13. PERFORMANCE, COMPRESSION AND DISTRIBUTION

Research and implement appropriate optimization techniques including:

- [x] Mesh optimization
- [x] Level-of-detail models
- [x] Geometry instancing
- [x] Texture atlases for equipment emblems and [local reflections](proofs/expedition-millrace/README.md)
- [x] GPU texture compression
- [x] Efficient normal maps
- [x] Shared materials
- [x] [Static terrain occlusion culling](proofs/expedition-banks-qsoJPtMG/README.md) for the four paired land and liquid grids. [Opaque proxies](proofs/expedition-motion/OCCLUSION.md) remain disabled where the camera can reveal the party through walls.
- [x] [Frustum culling](proofs/expedition-motion/README.md#patrols-outside-the-camera) for off-camera enemy poses alongside engine mesh culling
- [x] Shader optimization
- [x] [Measure Chrome process memory and split graphics allocations over 90 visits](EXPEDITION_PROGRESS.md#december-18--browser-memory-across-nine-homelands)
- [x] Asset streaming
- [x] Region-based loading · [Sunwash gateway and bounded terrain reuse](EXPEDITION_PROGRESS.md#december-15--return-trips-and-the-sunwash-gateway)
- [x] Lazy loading
- [x] Compressed web delivery
- [x] [Efficient animation storage](proofs/expedition-motion/STORAGE.md)
- [x] Reuse unchanged loot in long campaigns and verify [native](proofs/expedition-lootcache-d28LLgOL/mac-open.webp) and [browser](proofs/expedition-lootcache-d28LLgOL/web-open.webp) pickup with 888 saved drops.
- [x] Memory management · [Thirty Mac circuits in motion](EXPEDITION_PROGRESS.md#december-26--thirty-mac-circuits-in-motion) · [Letting go of unused meshes](EXPEDITION_PROGRESS.md#december-24--letting-go-of-unused-meshes) · [Shared enemy models](EXPEDITION_PROGRESS.md#december-23--shared-enemy-models) · [Mixer release on native shutdown](EXPEDITION_PROGRESS.md#december-23--waiting-for-the-mixer) · [Reusing roster rows](EXPEDITION_PROGRESS.md#december-23--party-updates-and-label-placement) · [Browser canvas memory](EXPEDITION_PROGRESS.md#december-21--browser-canvas-memory) · [Distant enemy cleanup and WebGL heap checks](proofs/expedition-tempo-bjxnkK83/README.md). [Reuse unchanged recipe tables](proofs/expedition-recipe-cache-CGkprO4Y/README.md). [Twenty travel circuits and terrain cleanup](proofs/expedition-travel-64ivS2UX/README.md). [First hero startup](proofs/expedition-arrival-MqJ3fRVV/README.md) reduced static memory at scene entry by 4.52 MiB. See [browser renderer and GPU process measurements](EXPEDITION_PROGRESS.md#december-19--thirty-browser-travel-circuits). Physical tablet residency remains open under stable memory consumption.
- [x] [Shader prewarming](proofs/expedition-shaders/README.md) for seven WebGL combat programs

Investigate KTX2, Basis Universal, mesh compression and other suitable
techniques where compatible with the actual Godot pipeline.

Measure performance instead of assuming improvements.

Target:

- [x] 60 FPS on the native Mac at an appropriate quality setting · [Live Metal travel and combat](EXPEDITION_PROGRESS.md#december-23--live-metal-travel-and-combat) exceeded 60 FPS on average at 1280 × 720 Ultra in all nine starter areas and three party fights. A 1.69 s outlier during the first fight remains unexplained.
- [x] 30–60 FPS in supported browsers · [Live Steward battle in two browsers](EXPEDITION_PROGRESS.md#december-26--live-steward-battle-in-two-browsers) · [Party markers during inspection](EXPEDITION_PROGRESS.md#december-26--party-markers-during-inspection) · [Warning layout during combat](EXPEDITION_PROGRESS.md#december-26--warning-layout-during-combat) · [Dismount fades](EXPEDITION_PROGRESS.md#december-24--keeping-the-legs-attached-during-fades) · [Guard while stepping down](EXPEDITION_PROGRESS.md#december-24--guard-while-stepping-down) · [Bubbles during Breaking Wave](EXPEDITION_PROGRESS.md#december-24--bubbles-during-breaking-wave) · [Snow and starter effects](EXPEDITION_PROGRESS.md#december-24--snow-and-starter-effects) · [Browser depth pass](EXPEDITION_PROGRESS.md#december-23--browser-depth-pass) · [Music during a dodge](EXPEDITION_PROGRESS.md#december-23--music-during-a-dodge) · [Crossing a lamp during Falling Seals](EXPEDITION_PROGRESS.md#december-23--crossing-a-lamp-during-falling-seals) · [Dodging past the kiln](EXPEDITION_PROGRESS.md#december-23--dodging-past-the-kiln) · [When the cast light fades](EXPEDITION_PROGRESS.md#december-23--when-the-cast-light-fades) · [Beyond the chapel lamp](EXPEDITION_PROGRESS.md#december-23--beyond-the-chapel-lamp) · [Fighting at the chapel](EXPEDITION_PROGRESS.md#december-23--fighting-at-the-chapel) · [Crossing the square](EXPEDITION_PROGRESS.md#december-22--crossing-the-square) · [Live movement through the starter squares](EXPEDITION_PROGRESS.md#december-21--live-movement-through-the-starter-squares)
- [ ] Playable performance on Android tablets · [A matched Android host and client](EXPEDITION_PROGRESS.md#december-26--a-matched-android-host-and-client) · [The opening seconds of Aftershock](EXPEDITION_PROGRESS.md#december-26--the-opening-seconds-of-aftershock) · [Touch cancellation in Chrome](EXPEDITION_PROGRESS.md#december-26--touch-cancellation-in-chrome) · [Short swipes during a delayed response](EXPEDITION_PROGRESS.md#december-26--short-swipes-during-a-delayed-response) · [Aftershock on Android with Godot 4.8](EXPEDITION_PROGRESS.md#december-26--aftershock-on-android-with-godot-48) · [Measuring a tablet session](EXPEDITION_PROGRESS.md#december-26--measuring-a-tablet-session) · [API 36 emulator dodge and recovery](proofs/expedition-wounds-xnB84o82/android.webp) verified. Physical tablet performance and touch input during gesture interruptions remain open.
- [x] [Compress browser game updates and compare two cold starts and reloads](EXPEDITION_PROGRESS.md#december-17--browser-game-state-compression) with tablet input and simulated network limits.
- [ ] Reasonable initial downloads · [Loading the creator before the field](EXPEDITION_PROGRESS.md#december-26--loading-the-creator-before-the-field) · [Four smaller field textures](EXPEDITION_PROGRESS.md#december-26--four-smaller-field-textures) · [Enemy models on approach](EXPEDITION_PROGRESS.md#december-26--enemy-models-on-approach) · [Guardians on approach](EXPEDITION_PROGRESS.md#december-26--guardians-on-approach) · [Approaching a boss](EXPEDITION_PROGRESS.md#december-26--approaching-a-boss) · [Vale scenery on arrival](EXPEDITION_PROGRESS.md#december-26--vale-scenery-on-arrival) · [Godot 4.8 archive reuse](EXPEDITION_PROGRESS.md#december-25--reusing-godot-48-downloads) · [Town pack measurements](EXPEDITION_PROGRESS.md#december-24--loading-towns-without-optional-artwork) · [18.88 MB with compressed scripts](EXPEDITION_PROGRESS.md#december-24--smaller-compiled-scripts) · [Smaller texture downloads](EXPEDITION_PROGRESS.md#december-24--smaller-texture-downloads) · [Lossless scene compression](EXPEDITION_PROGRESS.md#december-24--smaller-scene-downloads) · [19.81 MB and gathering illustrations on demand](EXPEDITION_PROGRESS.md#december-24--gathering-illustrations-on-demand) · [20.49 MB startup and on-demand talent artwork](EXPEDITION_PROGRESS.md#december-23--opening-talents-on-a-slow-connection) · [21.21 MB core and 13.79 MB field](EXPEDITION_PROGRESS.md#december-23--river-guardian-phases) · [21.23 MB compressed core, 13.72 MB common field](EXPEDITION_PROGRESS.md#december-23--portrait-delivery-and-first-use) · [Keeping the original talent art](EXPEDITION_PROGRESS.md#december-23--keeping-the-original-talent-art) · [Nine mount coats](EXPEDITION_PROGRESS.md#december-23--nine-mount-coats) · [Keeping downloaded models across updates](EXPEDITION_PROGRESS.md#december-21--keeping-downloaded-models-across-updates) · [Earlier core and field sizes](proofs/expedition-amber-NYl0iNOC/README.md#when-the-field-opens). Physical mobile transfer and cold loading time still need measurement.
- [x] [Keep one loading screen through the first playable draw](proofs/expedition-arrival-frZL4fIF/README.md) and expose recovery after a failed pack.
- [x] Start shared scenery downloads during engine startup for [returning players](EXPEDITION_PROGRESS.md#december-17--returning-to-a-saved-hero). Check that character creation stays lightweight and a warm reload transfers no archives.
- [ ] Short startup and region transition times · [First arrival graphics](EXPEDITION_PROGRESS.md#december-26--first-arrival-graphics) · [Travel through nine regions](EXPEDITION_PROGRESS.md#december-26--travel-through-nine-regions) · [Reading scenery while the game starts](EXPEDITION_PROGRESS.md#december-26--reading-scenery-while-the-game-starts) · [Preparing shaders on return](EXPEDITION_PROGRESS.md#december-26--preparing-shaders-on-return) · [Leaving the dungeon until the Vale](EXPEDITION_PROGRESS.md#december-26--leaving-the-dungeon-until-the-vale) · [Shader batches after decals](EXPEDITION_PROGRESS.md#december-26--shader-batches-after-decals) · [Town pack measurements](EXPEDITION_PROGRESS.md#december-24--loading-towns-without-optional-artwork) · [Compiling fewer effects for camera fades](EXPEDITION_PROGRESS.md#december-24--compiling-fewer-effects-for-camera-fades) · [Linking material variants](EXPEDITION_PROGRESS.md#december-24--linking-material-variants) · [Preparing shader variants together](EXPEDITION_PROGRESS.md#december-24--preparing-shader-variants-together) · [Preparing local attacks](EXPEDITION_PROGRESS.md#december-24--preparing-local-attacks) · [Snow and starter effects](EXPEDITION_PROGRESS.md#december-24--snow-and-starter-effects) · [Preparing town residents](EXPEDITION_PROGRESS.md#december-23--preparing-town-residents) · [Browser depth pass](EXPEDITION_PROGRESS.md#december-23--browser-depth-pass) · [Music after a slow arrival](EXPEDITION_PROGRESS.md#december-23--music-after-a-slow-arrival) · [Crossing a terrain edge](EXPEDITION_PROGRESS.md#december-23--crossing-a-terrain-edge) · [Terrain reuse in travel](EXPEDITION_PROGRESS.md#december-23--terrain-reuse-in-travel) · [Returning to all nine homelands](EXPEDITION_PROGRESS.md#december-23--returning-to-all-nine-homelands) · [The reed landing and the road home](EXPEDITION_PROGRESS.md#december-22--the-reed-landing-and-the-road-home) · [Reuse nearby roads for scenery](EXPEDITION_PROGRESS.md#december-19--scenery-placement-during-travel) across all nine homelands. · [Faster terrain generation](EXPEDITION_PROGRESS.md#december-19--faster-terrain-generation) checked on 18 visits. · [Vale woodland placement](EXPEDITION_ART.md#check-the-vale-woods) saves about 20 ms on the M1 Max. [Separate creator, field and reload checks](proofs/expedition-arrival-MqJ3fRVV/README.md) confirm less startup work. [Cache-enabled Chrome reloads](proofs/expedition-arrival-frZL4fIF/README.md#measuring-a-normal-reload) still took 6.2–6.5 seconds in two local samples. [Browser loading measurements](proofs/expedition-launch-KSgsfR59/README.md) show faster cold starts with grouped archive reads and 29.5% smaller landscapes. Multi-second startup and region loads remain open.
- [ ] Stable memory consumption · [Desktop memory after travel](EXPEDITION_PROGRESS.md#december-26--desktop-memory-after-travel) · [Thirty Mac circuits in motion](EXPEDITION_PROGRESS.md#december-26--thirty-mac-circuits-in-motion) · [Thirty attempts at Black Flood](EXPEDITION_PROGRESS.md#december-26--thirty-attempts-at-black-flood) · [Twelve circuits on Metal](EXPEDITION_PROGRESS.md#december-26--twelve-circuits-on-metal) · [Moving between live characters](EXPEDITION_PROGRESS.md#december-24--moving-between-live-characters) · [Thirty laps after terrain reuse](EXPEDITION_PROGRESS.md#december-23--thirty-laps-with-terrain-reuse) · [Returning to all nine homelands](EXPEDITION_PROGRESS.md#december-23--returning-to-all-nine-homelands) · [Chrome process memory over 270 arrivals](EXPEDITION_PROGRESS.md#december-19--thirty-browser-travel-circuits). [Chrome handle reuse and 180 visits](proofs/expedition-handles-3dv53SLp/README.md). Physical tablet measurements remain open. The Mac run showed a small rise in resident memory under concurrent load.

Maintain:

- [x] Native Apple Silicon Mac build · [Threaded Mac app and 38 launches](EXPEDITION_PROGRESS.md#december-23--live-metal-travel-and-combat) · [All 38 first quests and reloads](EXPEDITION_PROGRESS.md#december-22--every-founder-on-apple-silicon) · [Nine first quests and reloads](EXPEDITION_PROGRESS.md#december-21--reloading-the-first-quest-on-mac) · [Headless creation, entry and reload](EXPEDITION_PROGRESS.md#december-19--testing-the-packaged-mac-game-without-a-window)
- [x] Browser-playable build
- [x] Android-compatible build
- [x] Stable browser preview address
- [x] Reliable save persistence

Investigate and prevent the macOS damaged-Godot warning encountered
during temporary Android testing.

Preserve macOS security protections.

Prepare proper Mac signing and notarization support, documenting any
credentials or developer-account requirements that need my involvement.

## 14. CONTINUOUS PLAYTESTING AND QUALITY ASSURANCE

- [x] [Retire unchanged benchmark captures](EXPEDITION_PROGRESS.md#december-19--benchmark-storage) on subsequent builds, including return trips.

Actively play the game throughout development.

Use available browser automation, native Godot testing, screenshots,
visual inspection, simulations and profiling.

Test real gameplay flows including:

- [x] Starting with no characters
- [x] Creating every available race and class combination
- [x] Switching classes and inspecting physical equipment differences
- [x] Entering every starter region
- [x] Completing starter quests
- [x] Unlocking companions
- [x] Forming a party
- [x] Fighting enemies
- [x] Completing difficult encounters
- [x] Gathering
- [x] Crafting
- [x] Equipping upgrades
- [x] Exploring dungeons · [Amber Court puzzle and quest returns](proofs/expedition-return-l4VFoOmf/walk.webp), [Seeded branch symbols](proofs/expedition-inlays-xHCHBxWk/doors.webp) and [Sunken Vault navigation](proofs/expedition-inlays-xHCHBxWk/chart.webp)
- [x] Trading
- [x] Saving
- [x] Reloading · [The first simulated combat tick](EXPEDITION_PROGRESS.md#december-20--restoring-the-first-combat-tick) · [Matching contract saves to their patrols](EXPEDITION_PROGRESS.md#december-20--matching-contract-saves-to-their-patrols)
- [x] Switching characters
- [x] Recovering from defeat

Perform extended campaign simulations with multiple seeds, party
compositions and play styles.

Look for exploits, progression blockers, trivial encounters, confusing
interfaces, broken animations, visual clipping, inaccessible locations
and performance regressions.

Fix problems discovered during testing.

Capture unique before-and-after screenshots and inspect them yourself.

Automated tests passing does not establish visual quality or enjoyable
gameplay.

## 15. AUTONOMOUS DEVELOPMENT AND SUB-AGENTS

Use parallel agents for independent workstreams wherever appropriate.

Maintain active workstreams covering:

- [x] Rendering and shaders
- [x] Blender and 3D asset production
- [x] Characters and animation
- [x] Equipment and itemization
- [x] Environments and world building
- [x] Combat and party intelligence
- [x] Crafting and progression
- [x] UI and UX
- [x] Audio
- [x] Performance and distribution
- [x] Testing and visual quality assurance

Operate within available concurrency limits. Continuously assign the
next appropriate task as agents finish.

Maintain a persistent project roadmap and acceptance checklist in the
repository.

Track completed work, incomplete work, dependencies, visual evidence,
performance measurements and remaining problems.

Follow repository architecture and development requirements.

Preserve existing working functionality and user saves.

Commit and push coherent verified changes according to repository
instructions.

Do not overwrite unrelated work.

Make reasonable independent implementation decisions.

Do not repeatedly request approval for routine development decisions.

Only interrupt me for genuinely blocking decisions, paid dependencies,
required credentials, destructive operations or matters that require
my explicit authorization.

## 16. DEFINITION OF DONE

This goal is complete only when:

- [x] Both benchmark regions demonstrate exceptional visual improvement. [Original cameras, both renderers and both HUD states](EXPEDITION_PROGRESS.md#december-22--the-two-original-plaza-views) · [Coral and basalt silhouettes](EXPEDITION_PROGRESS.md#december-22--coral-and-basalt-silhouettes) · [Reviewing the ridge and reef](EXPEDITION_PROGRESS.md#december-22--reviewing-the-ridge-and-reef) · [Finding the reef dispensary](EXPEDITION_PROGRESS.md#december-21--finding-the-reef-dispensary). [The last coal](EXPEDITION_PROGRESS.md#december-21--the-last-coal) · [First quest sightlines](EXPEDITION_PROGRESS.md#december-21--first-quest-sightlines) · [A stain on the vial table](EXPEDITION_PROGRESS.md#december-21--a-stain-on-the-vial-table) · [Three coals in the road](EXPEDITION_PROGRESS.md#december-21--three-coals-in-the-road) · [Benchmark camera checks](EXPEDITION_PROGRESS.md#december-21--benchmark-camera-checks) [Inside the Glasshouse dome](EXPEDITION_PROGRESS.md#december-20--inside-the-glasshouse-dome). [The vials and the ember jar](EXPEDITION_PROGRESS.md#december-21--the-vials-and-the-ember-jar). [Orchard lanes and refuge fish](EXPEDITION_PROGRESS.md#december-21--orchard-lanes-and-refuge-fish).
- [x] The improved rendering pipeline is applied consistently across all
  playable regions. [Light through fading rocks](EXPEDITION_PROGRESS.md#december-26--light-through-fading-rocks) · [Clear sight at the pass](EXPEDITION_PROGRESS.md#december-26--clear-sight-at-the-pass) · [Light across the Far Roads](EXPEDITION_PROGRESS.md#december-26--light-across-the-far-roads) · [Reading the forest at night](EXPEDITION_PROGRESS.md#december-26--reading-the-forest-at-night) · [Rounding the bank](EXPEDITION_PROGRESS.md#december-26--rounding-the-bank) · [Limestone at the waterline](EXPEDITION_PROGRESS.md#december-26--limestone-at-the-waterline) · [Light below the quarry](EXPEDITION_PROGRESS.md#december-25--light-below-the-quarry) · [Light under moving cover](EXPEDITION_PROGRESS.md#december-24--light-under-moving-cover) · [Smoke above the rocks](EXPEDITION_PROGRESS.md#december-24--smoke-above-the-rocks) · [Saltwind paving under blue lamps](EXPEDITION_PROGRESS.md#december-24--saltwind-paving-under-blue-lamps) · [Rain on the crossings and snow on the rocks](EXPEDITION_PROGRESS.md#december-24--rain-on-the-crossings-and-snow-on-the-rocks) · [Bright sand at Saltwind](EXPEDITION_PROGRESS.md#december-24--bright-sand-at-saltwind) · [Drifting across islands](EXPEDITION_PROGRESS.md#december-24--drifting-across-islands) · [Crossing light](EXPEDITION_PROGRESS.md#december-24--crossing-light) · [Nine arrival pairs](EXPEDITION_PROGRESS.md#december-24--nine-arrival-pairs) · [Fog over the crossings](EXPEDITION_PROGRESS.md#december-24--fog-over-the-crossings) · [Kelp and lava light](EXPEDITION_PROGRESS.md#december-24--kelp-and-lava-light) · [Seeing attackers through scenery](EXPEDITION_PROGRESS.md#december-24--seeing-attackers-through-scenery) · [Crossing a crest](EXPEDITION_PROGRESS.md#december-24--crossing-a-crest) · [Contact shadows on timber](EXPEDITION_PROGRESS.md#december-24--contact-shadows-on-timber) · [Passing through reef light](EXPEDITION_PROGRESS.md#december-24--passing-through-reef-light) · [Shadows in Splitstone mist](EXPEDITION_PROGRESS.md#december-24--shadows-in-splitstone-mist) · [Bright reef lamps](EXPEDITION_PROGRESS.md#december-23--bright-reef-lamps) · [Rain on the bridge and market paving](EXPEDITION_PROGRESS.md#december-24--rain-on-the-bridge-and-market-paving) · [Sol harbor light](EXPEDITION_PROGRESS.md#december-24--sol-harbor-light) · Checked surface coverage, reef highlights, emissive spill, ledge contacts, dynamic occlusion and volume shadows described in [Rendering library coverage](EXPEDITION_PROGRESS.md#december-23--rendering-library-coverage). [Turning past the grove](EXPEDITION_PROGRESS.md#december-23--turning-past-the-grove) · [Clearing the winter grove](EXPEDITION_PROGRESS.md#december-23--clearing-the-winter-grove) · [District paving](EXPEDITION_PROGRESS.md#december-23--district-paving) · [Crossing the Confluence](EXPEDITION_PROGRESS.md#december-23--crossing-the-confluence) · [Banks and beacon light](EXPEDITION_PROGRESS.md#december-23--banks-and-beacon-light) · [Lamps and sloping banks](EXPEDITION_PROGRESS.md#december-23--lamps-and-sloping-banks)
- [x] Characters, equipment and enemies meet a cohesive visual standard, including the movement realism checks in section 5. [Movement and character review](EXPEDITION_PROGRESS.md#december-26--movement-and-character-review) · [Turning in flight](EXPEDITION_PROGRESS.md#december-26--turning-in-flight) · [Forepaws first](EXPEDITION_PROGRESS.md#december-26--forepaws-first) · [Where the charge ends](EXPEDITION_PROGRESS.md#december-26--where-the-charge-ends) · [Crossing a melee swing](EXPEDITION_PROGRESS.md#december-24--crossing-a-melee-swing) · [Holding a right click](EXPEDITION_PROGRESS.md#december-24--holding-a-right-click) · [Getting into the saddle](EXPEDITION_PROGRESS.md#december-22--getting-into-the-saddle) · [Striking in midair](EXPEDITION_PROGRESS.md#december-22--striking-in-midair) · [Rear strike footwork](EXPEDITION_PROGRESS.md#december-21--rear-strike-footwork).
- [x] Cloth, leather, mail and plate are physically distinguishable.
- [x] Character creation and progression work from a clean starting state.
- [x] Every supported starter campaign is playable.
- [x] Party recruitment and real-time combat are functional and engaging. [Potions during companion casts](EXPEDITION_PROGRESS.md#december-22--potions-during-companion-casts) · [Recruitment, rescue and boss decisions](EXPEDITION_PROGRESS.md#december-18--recruitment-and-combat-review). Human reaction timing and the wider spell art review remain open in section 9.
- [x] Equipment, gathering, crafting and exploration form a meaningful interconnected gameplay loop. [Nine homeland crafts and the necklace at the sluice](EXPEDITION_PROGRESS.md#december-18--a-necklace-at-the-sluice).
- [x] Dungeons and challenging encounters are playable.
- [x] Interface and camera controls are polished. [Interface and camera review](EXPEDITION_PROGRESS.md#december-22--interface-and-camera-review) · [From Bags to the Vale map](EXPEDITION_PROGRESS.md#december-22--from-bags-to-the-vale-map) · [Returning from the map](EXPEDITION_PROGRESS.md#december-22--returning-from-the-map) · [Which profile is running](EXPEDITION_PROGRESS.md#december-22--which-profile-is-running) · [Right-button strafing](EXPEDITION_PROGRESS.md#december-22--right-button-strafing) · [Looking across town](EXPEDITION_PROGRESS.md#december-22--looking-across-town) · [Clues at the screen edge](EXPEDITION_PROGRESS.md#december-22--clues-at-the-screen-edge) · [Phone framing](EXPEDITION_PROGRESS.md#december-22--framing-the-first-clue-on-phones) · [Talking to Tor by touch](EXPEDITION_PROGRESS.md#december-22--talking-to-tor-by-touch) · [Clear boss targets](EXPEDITION_PROGRESS.md#december-22--clear-boss-targets) · [Walking around the vials](EXPEDITION_PROGRESS.md#december-22--walking-around-the-vials) · [Looking past the wheelhouse](EXPEDITION_PROGRESS.md#december-22--looking-past-the-wheelhouse) · [Conversation camera and target warnings](EXPEDITION_PROGRESS.md#december-22--conversation-camera-and-target-warnings). [Narrow combat views](EXPEDITION_PROGRESS.md#december-22--ranged-fights-on-narrow-screens). [Keep the far wall visible behind the Iron Steward](EXPEDITION_PROGRESS.md#december-22--keeping-the-far-wall-visible). [Separating Elin and Pella](EXPEDITION_PROGRESS.md#december-21--separating-elin-and-pella) · [Looking toward a nearby offer](EXPEDITION_PROGRESS.md#december-21--looking-toward-a-nearby-offer) · [Choosing when to accept a quest](EXPEDITION_PROGRESS.md#december-21--choosing-when-to-accept-a-quest) · [Reading the countdown on water and lava](EXPEDITION_PROGRESS.md#december-21--reading-the-countdown-on-water-and-lava) · [Reading a chapter during a patrol](EXPEDITION_PROGRESS.md#december-21--reading-a-chapter-during-a-patrol) · [Scouting beside the flax bed](EXPEDITION_PROGRESS.md#december-21--scouting-beside-the-flax-bed) · [Keeping Look clear of party controls](EXPEDITION_PROGRESS.md#december-21--keeping-look-clear-of-party-controls) · [Finding the first quest in portrait](EXPEDITION_PROGRESS.md#december-21--finding-the-first-quest-in-portrait). [Reading names in a crowded fight](EXPEDITION_PROGRESS.md#december-21--reading-names-in-a-crowded-fight). [Waiting for the whole party](EXPEDITION_PROGRESS.md#december-21--waiting-for-the-whole-party). [Turning past the window edge](EXPEDITION_PROGRESS.md#december-21--turning-past-the-window-edge). [Finding puzzle stations](EXPEDITION_PROGRESS.md#december-21--finding-puzzle-stations) · [Story directions](EXPEDITION_PROGRESS.md#december-21--story-directions-in-the-journal) · [Switching from healer to damage](EXPEDITION_PROGRESS.md#december-21--switching-from-healer-to-damage) · [Rescuing several heroes](EXPEDITION_PROGRESS.md#december-21--rescuing-several-heroes) · [Surviving overlapping attacks](EXPEDITION_PROGRESS.md#december-21--surviving-overlapping-attacks) · [Interrupting the second caster](EXPEDITION_PROGRESS.md#december-21--interrupting-the-second-caster) · [Framing a quest conversation](EXPEDITION_PROGRESS.md#december-21--framing-a-quest-conversation) · [Keeping faces clickable](EXPEDITION_PROGRESS.md#december-21--keeping-faces-clickable) · [Keeping manual orbits on the hero](EXPEDITION_PROGRESS.md#december-21--keeping-manual-orbits-on-the-hero) · [Turning after a pinch](EXPEDITION_PROGRESS.md#december-21--turning-after-a-pinch) · [Movement request timing](EXPEDITION_PROGRESS.md#december-21--movement-request-timing) · [Tracked offer shield](EXPEDITION_PROGRESS.md#december-21--tracked-offer-shield) · [Timing the bridge repair](EXPEDITION_PROGRESS.md#december-21--timing-the-bridge-repair) · [Guardian plans](EXPEDITION_PROGRESS.md#december-21--guardian-plans) · [Comparing pledges](EXPEDITION_PROGRESS.md#december-21--comparing-pledges) · [The second patrol](EXPEDITION_PROGRESS.md#december-21--the-second-patrol) · [Seeing the target before engaging](EXPEDITION_PROGRESS.md#december-21--seeing-the-target-before-engaging) · [Choosing attack range](EXPEDITION_PROGRESS.md#december-21--choosing-attack-range) · [One destination for F](EXPEDITION_PROGRESS.md#december-21--one-destination-for-f) · [Looking over the distillery](EXPEDITION_PROGRESS.md#december-21--looking-over-the-distillery) · [Walking to a selected quest](EXPEDITION_PROGRESS.md#december-21--walking-to-a-selected-quest) · [The vial table at close range](EXPEDITION_PROGRESS.md#december-21--the-vial-table-at-close-range) · [Following a lead after a turn-in](EXPEDITION_PROGRESS.md#december-21--following-a-lead-after-a-turn-in) · [Keeping both speakers in view](EXPEDITION_PROGRESS.md#december-21--keeping-both-speakers-in-view) [Keeping the attacker visible](EXPEDITION_PROGRESS.md#december-21--keeping-the-attacker-visible) [Quest titles](EXPEDITION_PROGRESS.md#december-21--quest-titles-in-the-journal) [Outside the circle](EXPEDITION_PROGRESS.md#december-21--outside-the-circle) [Names at the screen edge](EXPEDITION_PROGRESS.md#december-21--names-at-the-screen-edge). [Three tree switches on a tablet](EXPEDITION_PROGRESS.md#december-20--three-tree-switches-on-a-tablet). [Learning a carving at the tree](EXPEDITION_PROGRESS.md#december-20--learning-a-carving-at-the-tree). [Turning toward a quest](EXPEDITION_PROGRESS.md#december-20--turning-toward-a-quest). [Seeing the tank through the Pilot](EXPEDITION_PROGRESS.md#december-20--seeing-the-tank-through-the-pilot). [Touch steering during recovery](EXPEDITION_PROGRESS.md#december-20--steering-a-spirit-by-touch) · [Map for the spirit walk](EXPEDITION_PROGRESS.md#december-20--map-for-the-spirit-walk) · [Resuming a spirit walk](EXPEDITION_PROGRESS.md#december-20--resuming-a-spirit-walk) · [Opening a saved story from camp](EXPEDITION_PROGRESS.md#december-20--opening-a-saved-story-from-camp) checked in Chrome. [Clear nearby building corners](EXPEDITION_PROGRESS.md#december-20--clearing-the-workshop-corner) · [Repeated pinch](EXPEDITION_PROGRESS.md#december-20--continuing-a-pinch-after-lifting-one-finger) · [Keeping companions visible during targeting](EXPEDITION_PROGRESS.md#december-20--keeping-companions-visible-during-targeting) · [Party orders during a switch](EXPEDITION_PROGRESS.md#december-20--party-orders-during-a-switch) · [Portrait conversations](EXPEDITION_PROGRESS.md#december-20--portrait-quest-hand-ins) · [Framing conversations](EXPEDITION_PROGRESS.md#december-20--keeping-the-speaker-beside-the-page) · [Stop inherited auto-run](EXPEDITION_PROGRESS.md#december-20--hold-position-when-taking-control) · [Modified arrow keys](EXPEDITION_PROGRESS.md#december-20--movement-during-keyboard-shortcuts) · [Room for the Pilot](EXPEDITION_PROGRESS.md#december-20--room-for-the-pilot) · [Holding the target through party swaps](EXPEDITION_PROGRESS.md#december-20--holding-the-target-through-party-swaps) · [Scouting through handoffs](EXPEDITION_PROGRESS.md#december-20--keeping-the-scout-in-view-through-a-handoff) · [Reduced Motion in portrait combat](EXPEDITION_PROGRESS.md#december-20--keeping-the-back-line-visible) checked across four bearings. [Guard positions on slopes](EXPEDITION_PROGRESS.md#december-20--guard-positions-on-slopes) verified across nine homelands. [Market roofs and fountain](EXPEDITION_PROGRESS.md#december-20--market-roofs-and-fountain) checked at two distances. [Keep a travel heading through Party Orders and the map](EXPEDITION_PROGRESS.md#december-20--turning-in-a-standing-jump-and-looking-back). [Targeted healing and permanent story choices](EXPEDITION_PROGRESS.md#december-20--healing-from-party-orders-and-reviewing-a-pledge) checked with keyboard shortcuts. [Keyboard equipment fitting](EXPEDITION_PROGRESS.md#december-20--keyboard-equipment-fitting) tested through preview, protection, canceled salvage and changing gear. [Bag space and receipts](EXPEDITION_PROGRESS.md#december-20--bag-space-and-receipts) checked in both browser orientations. [Equipment gestures and rapid taps](EXPEDITION_PROGRESS.md#december-20--double-taps-on-equipment) passed in Chrome. [Portrait healer handoffs](EXPEDITION_PROGRESS.md#december-20--portrait-healer-handoffs) keep the target visible in Reduced Motion. [Steering after End](EXPEDITION_PROGRESS.md#december-20--steering-after-a-target-glance) now works while running or holding Shift. [Crafting navigation](EXPEDITION_PROGRESS.md#december-19--following-a-local-hunt-recipe) preserves filtered results across ingredient links. [Movement help](EXPEDITION_PROGRESS.md#december-19--movement-help-after-rebinding) follows the preset and Q binding. [Touch camera controls](EXPEDITION_PROGRESS.md#december-19--touch-camera-controls) support a clean view and tap to return. [Out-of-range taps](EXPEDITION_PROGRESS.md#december-19--approaching-a-quest-giver) now explain how to start a conversation. [Android Back](EXPEDITION_PROGRESS.md#december-19--back-on-android) verified from the creator through the first offer. [Escape in the hero creator](EXPEDITION_PROGRESS.md#december-19--leaving-a-creator-panel) closes one layer at a time. [Field pinch and doorway visibility](EXPEDITION_PROGRESS.md#december-19--zooming-through-a-doorway) checked in two homelands. [Close zoom at a stall](EXPEDITION_PROGRESS.md#december-19--clearing-the-stall-at-boot-height) clears beams above the deck. [Browser shortcuts](EXPEDITION_PROGRESS.md#december-19--keeping-browser-shortcuts-out-of-combat) no longer cast Recall or use potions. [Map and bag shortcuts](EXPEDITION_PROGRESS.md#december-19--keeping-commands-inside-the-open-panel) no longer trigger Recall or interact through a panel. [Landscape party orders](EXPEDITION_PROGRESS.md#december-19--landscape-party-orders). [Portrait and landscape quest panels](EXPEDITION_PROGRESS.md#december-19--reading-orders-and-quests-on-small-screens). [Healer handoff by touch](EXPEDITION_PROGRESS.md#december-19--taking-control-by-touch) checked in portrait Chrome. [Formation keyboard and tooltip checks](EXPEDITION_PROGRESS.md#december-19--changing-formation). [Shared supplies and loot pages](EXPEDITION_PROGRESS.md#december-19--shared-supplies-and-loot-pages). [Keep Sol’s helmet in frame at close zoom](EXPEDITION_PROGRESS.md#december-19--nine-movement-routes). [Clear the walking path at hall and workshop doors](EXPEDITION_PROGRESS.md#december-19--clearance-at-the-house-of-reeds). [Three-hero combat](EXPEDITION_PROGRESS.md#december-19--reading-overlapping-attacks) verified with a tracked quest. [Overlapping cast selection](EXPEDITION_PROGRESS.md#december-19--two-casts-at-lantern-ruins) checked with mouse and emulated touch. [Mounted town orbit](EXPEDITION_PROGRESS.md#december-19--clearing-the-town-camera) checked in Chrome. [Scouting into melee](EXPEDITION_PROGRESS.md#december-19--scouting-into-melee) verified in two browser layouts. [Starter path choices](proofs/expedition-tablet-7EuFxc2q/README.md) checked with mouse and touch across six screen sizes. [Cloudbreak portrait](proofs/expedition-courier-nAEgFo7a/portrait627.webp) checked in Chrome. [Two-finger orbit and distant enemy selection](EXPEDITION_PROGRESS.md#december-15--inspecting-distant-enemies) verified in Chrome touch emulation. [Keep a clear view of a watch seal](proofs/expedition-watchseal-mvN88bzh/framing.webp) verified at six sites in Chrome. [Clear sightlines during travel](proofs/expedition-sight-IOoO2WL9/travel.webp) checked on Metal and Chrome.
- [x] Audio contributes meaningfully to immersion. [Travel and boss recordings, listening review and channel checks](EXPEDITION_PROGRESS.md#december-18--listening-to-the-full-mix).
- [x] Mac and browser builds are tested and playable. [The plazas on Apple silicon](EXPEDITION_PROGRESS.md#december-22--the-plazas-on-apple-silicon) · [Crownwater on Apple silicon](EXPEDITION_PROGRESS.md#december-22--crownwater-on-apple-silicon) · [Stone flight on Apple silicon](EXPEDITION_PROGRESS.md#december-22--stone-flight-on-apple-silicon) · [Reef and grip on Apple silicon](EXPEDITION_PROGRESS.md#december-22--reef-and-grip-on-apple-silicon) · [Mac pickup and footfall build](EXPEDITION_PROGRESS.md#december-22--mac-pickup-and-footfall-build) · [Founder class checks](EXPEDITION_PROGRESS.md#december-21--checking-founder-classes-on-mac) · [Private app staging](EXPEDITION_PROGRESS.md#december-20--private-mac-staging) cleans up after successful and rejected builds. [Mac launcher and browser package](EXPEDITION_PROGRESS.md#december-19--mac-and-browser-at-24a499d4) verified at 24a499d4.
- [x] Android compatibility has been validated to the extent available.
- [x] Performance and download sizes have been measured and optimized.
- [x] Extended testing demonstrates stable saves and progression.
- [x] Critical defects and progression blockers are resolved. [Linn’s inspections during a replay](EXPEDITION_PROGRESS.md#december-19--linn-and-the-optional-replay) verified on both routes. [Campaign, migration and recovery checks](proofs/expedition-party-4eLYwp/README.md) found no remaining known blocker. Reopen on a failed route, lost progress or a critical defect.
- [x] Visual evidence has been captured and personally inspected.
- [x] Remaining limitations are honestly documented.

Do not declare success based solely on feature counts, generated asset
counts, code volume, automated test counts or simulated playtime.

If an implementation is technically functional but visually poor,
continue improving it.

If a workstream becomes blocked, continue all other independent
workstreams.

Do not silently reduce scope. Keep unfinished requirements visible
in the persistent checklist.

When complete, provide:

1. A playable browser preview opened in my panel.
2. A runnable native Mac application.
3. Android build and installation instructions.
4. Before-and-after visual comparisons.
5. Screenshots of every starter region.
6. Screenshots demonstrating equipment differences.
7. Gameplay and progression validation results.
8. Performance and download-size measurements.
9. A concise guide explaining how to play.
10. An honest assessment of remaining weaknesses.
11. Recommended next development priorities.

The guiding principle throughout this goal is:

Build a fantasy RPG that I genuinely want to spend hours playing,
exploring, progressing through and discovering.

Prioritize artistry, immersion, responsiveness, depth, visual quality
and fun.

Keep working, testing, reviewing and improving until the defined
acceptance criteria are met or a genuine external blocker prevents
further progress.

## 17. Live party control and companion profiles

Added December 12 at the player's request. This work is part of the goal and must pass alongside the earlier acceptance checklist.

- [x] [Protect exposed allies during a handoff without diverting emergency heals](EXPEDITION_PROGRESS.md#december-18--intercede-during-a-handoff) · [Escaping at one hit point](EXPEDITION_PROGRESS.md#december-22--escaping-at-one-hit-point) · [Dodging with the touch stick](EXPEDITION_PROGRESS.md#december-22--dodging-with-the-touch-stick)  · [Keep the tank in position when a ranged ally withdraws](EXPEDITION_PROGRESS.md#december-20--holding-the-line-during-a-switch)
- [x] [Show a reserve’s available role change alongside a new recruitment story](EXPEDITION_PROGRESS.md#december-18--a-healer-in-reserve)
- [x] [Keep settled heroes in place when switching control at rest](EXPEDITION_PROGRESS.md#december-18--stationary-handoffs) [Cast the incoming hero’s heritage skill immediately from Party Orders](EXPEDITION_PROGRESS.md#december-19--moonwell-on-the-first-keypress).
- [x] Check [safe damage priorities](EXPEDITION_PROGRESS.md#december-17--safe-damage-priorities) against tank threat, chain attacks, Focus orders and mid-cast handoffs. [Icebreaker and tank threat](EXPEDITION_PROGRESS.md#december-20--icebreaker-and-tank-threat)
- [x] Match [automatic basic healing](EXPEDITION_PROGRESS.md#december-16--rescue-and-sustain) to the preset threshold. Verify the forecast, actual patient and manual override.
- [x] [Incoming healing](proofs/expedition-triage-t9R19hWr/README.md) follows the current patient through a leadership change and shows the caster’s remaining mana.
- [x] [Check sight when choosing a patient and when direct healing lands](proofs/expedition-aidline-9rRsU4JI/README.md#healing-across-walls).
- [x] Switch control instantly among the tank, healer and damage dealer by key or party frame. Keep fighting in real time. The newly controlled hero yields decisions to the player, and the hero relinquished resumes the saved behavior.
- [x] Offer intuitive saved profiles per hero without requiring a scripting language. [Reading a heal during an attack](EXPEDITION_PROGRESS.md#december-24--reading-a-heal-during-an-attack) · [Healing thresholds in HP](EXPEDITION_PROGRESS.md#december-21--healing-thresholds-in-hp). Start with understandable defaults. Allow prioritization, healing thresholds, mana reserves, threat safety, evasion and major cooldown rules.
- [x] Switch automatically between ordinary fights and engaged bosses, with quick player overrides. Keep long cooldowns for important fights when requested. No resets or duplicate casts on handoff. [Delayed handoffs and immediate casts](proofs/expedition-handoff-gJd9L4TP/README.md) checked on desktop and emulated touch.
- [x] Allow a healer to contribute damage when allies are safe, sufficient mana remains and the tank has established threat. [Saving mana on takeover](EXPEDITION_PROGRESS.md#december-26--saving-mana-on-takeover) · [Holding Bloom for a blocked ally](EXPEDITION_PROGRESS.md#december-24--holding-bloom-for-a-blocked-ally) [Protection through impact](EXPEDITION_PROGRESS.md#december-20--protection-through-impact). Prevent companions from initiating unnecessary pulls. Show active profile, threat and a short explanation of what the hero is doing.
- [x] Verify a tank → healer → tank emergency handoff, healing under pressure, safe damage with surplus mana, boss transitions, interrupt and cooldown behavior, save/reload and roster changes. [Keeping a retreat open](EXPEDITION_PROGRESS.md#december-21--keeping-a-retreat-open). Check desktop and touch layouts during combat.

- [x] Offer a choice to reserve offensive specials for major fights while keeping emergency heals, shields and interrupts available. Preserve the previous Boss only rule for players who want to hold every special.
- [x] Include a level-six practice party with Auto enabled and a separate replayable [boss drill](EXPEDITION_DELIVERY.md). Verify changes of control, automatic profile transitions, and isolation from normal campaign saves. Provide a [camp lesson](proofs/expedition-party/CAMP.md) for companies on presets.

Design references include the [three switchable sets in Final Fantasy XII](https://blog.playstation.com/archive/2020/04/24/final-fantasy-xii-the-zodiac-age-gets-new-update-on-ps4-today/) and [ordered party tactics in Dragon Age](https://eaassets-a.akamaihd.net/eahelp/manuals/dragon-age-origins-manuals_PC.pdf#page=16). Use original controls and presentation.

## 18. Returning players, trades and storage

Added December 12 at the player's request.

- [x] Explain the tools, skills, game structure and first experiments for young game makers in the README.
- [x] [Preview the saved location, last story beat and next objective before switching slots](EXPEDITION_PROGRESS.md#december-18--returning-to-a-saved-story)
- [x] Offer a save menu, resumable adventures and individual rested combat XP at safe lodgings. [Rest and switch to a revived ally](EXPEDITION_PROGRESS.md#december-19--rest-brings-fallen-companions-home).
- [x] Give each hero two primary trades, related gathering skills and independent ranks. Leave common skills open to all.
- [x] Limit animal and resource tracking to the controlled hero's capabilities.
- [x] Give each homeland a taught and a discoverable [pattern](EXPEDITION_PATTERNS.md).
- [x] Add [shared storage](EXPEDITION_STORAGE.md) within an adventure, personal packs, purchasable and craftable upgrades, material stacks, automatic sorting, per-hero pack filters and saved routing for new gear.
- [x] [Resolve competing pack assignments](proofs/expedition-packing-wNZkHIZi/README.md) without moving existing gear. Protect commissions above the buyer’s level and reject stale delivery quotes.
- [x] Show and sound [each hybrid specialty](proofs/expedition-cadence-vitei3pz/README.md) through party handoffs.
- [x] Offer [four or five careers per ancestry](proofs/expedition-classes-1calfDYR/README.md), including a plate healer, a support damage dealer and a control tank. Keep the three active party slots.
- [x] Keep [both sides of a ranged fight](proofs/expedition-range-tPoFbjGT/README.md) in view during class drill handoffs.
- [x] [Try both flanks](proofs/expedition-sunrise-ZcLCBZSr/README.md) before abandoning ranged positions at a wall.
- [x] [Follow the healing target through release and return to combat](EXPEDITION_PROGRESS.md#december-19--facing-the-patient)
- [x] [Step out of melee before circling back to ranged positions](EXPEDITION_PROGRESS.md#december-19--breaking-contact)
- [x] [Avoid secondary melee threats and practice a two-way ranged fight](proofs/expedition-amber-NYl0iNOC/README.md).
- [x] Position companions according to their reach, available cover and front line. [Backline in a passage](EXPEDITION_PROGRESS.md#december-21--backline-in-a-passage) · [Holding the flank through a switch](EXPEDITION_PROGRESS.md#december-21--holding-the-flank-through-a-switch). [Flanking a blocked firing position](EXPEDITION_PROGRESS.md#december-20--flanking-a-blocked-firing-position). Show incoming and outgoing ranged attacks and distinguish melee from ranged opponents on the target panel. [Healing around corners](EXPEDITION_PROGRESS.md#december-20--healing-around-corners)
