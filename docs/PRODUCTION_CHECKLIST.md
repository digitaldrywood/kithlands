# Kithlands production checklist

The complete assignment and completion rules are in [the original goal](KITHLANDS_PRODUCTION_GOAL.txt). Mark a requirement complete only after verifying the full line in a running build. Open lines include partial implementations.

## Current work

Personal equipment kits, homeland architecture, armor construction and optional combat difficulty. The 2048 Bonds simulation lasted 8,220.9 seconds across 387 encounters and 29 cold loads. Automated play verifies reachability and elapsed in-game time. It cannot measure whether the pacing remains enjoyable over a full play session. Reserve equipment, fighting difficulty and repetition remain open.

## Verification ledger

- adb42be introduced optional Tempest for full active trios at camp. Four campaign runs with 81 cold reloads, including wipe and retry. 2048 prepared party low 50% on Normal and 1% on Tempest. Second seed Tempest low 45%. See [Pilgrimage](PILGRIMAGE.md) and Mac `client/tmp/atelier-1797042248734/storm-{1797048967.90056,1797049009.49273}-{before,active,away}.png`.
- 12117e4 fixed missing Dew Touch on Pine Hunters. TestEveryCareerPassive reproduced it first. Ran TestEveryCareerPassive, TestFieldClass, TestArmorProficiency, TestFieldAncestry and TestFieldCombat. All 27 careers exercised in solo sessions with all armor limits, matching professions, combat stats and healing. See creation and gear visual matrices below.
- 62c55cb tailored the four wardrobe families and animated hems. Imported size down 82 KB. Extreme poses may still intersect. Mac 27 careers `client/tmp/clothing-1797048365980/fit-1797048964767-plain-1797048985910.jpg`, Chrome four preview families, Brin running and equipment in `wear-1797048964767-grid-{1797049028068,1797049046662}.jpg` in the same folder.
- 3a683ee reviewed pack exchange. TestPackedKit and TestPersonalPacks, vet, lint and full mill_preview passed. Chrome `client/tmp/kitbuild-1797048871506/switch2-1797048933950-{gear,review,applied,reverse,restored}.png` demonstrated two pieces and both stat changes restored. Personal packs hold equipment. Trade supplies remain pooled.

- a86e9bc added twelve original habitat models and a submerged sky. Metal and Chrome checks of Fenn, Rook and Oren in `client/tmp/stead/grid-{1797048890065,1797048832947,1797048847504,1797048860469}.jpg`. All ten web packs and 127 models validated.
- 7d4ac3b added two class techniques for each career through the nine homeland residents. TestHomelandTraining, TestResidents, TestTalent, vet, lint, data validation, balance simulation and full Go tests passed. Chrome `client/tmp/instructors-1797048574150/schoolQA-1797048607924-{council,trainer,first,second,reloaded}.png` and `mentorQA-1797048740591-{trained,reloaded}.png` in the same directory. A fetch failed on the first reload, both restored Rain Dance. Second run with network logging showed no failures.
- 85f4b05 improved treasure and comparisons. On the same full 2048 campaign, incompatible gear fell from 63/161 to 14/161. All 45 role/slot combinations covered. See [Pilgrimage](PILGRIMAGE.md). Mac `client/tmp/atelier-1797042248734/outfit-{1797048407.26014,1797048520.91703}-{bag,mail,preview,weapon}.png`.
- 47c4934 added atomic copy into an unused company slot. TestCopyAdventure and TestIndependentCompanies, full Go run. Chrome `client/tmp/chronicles-1797048324667/copy1-1797048358787-{choose,new,playing,second,tall}.png`.
- 73cec75 cut gzipped initial game data from 41.88 to 37.86 MB, combat network samples from 26 to 11 KB compressed. Chrome 86.7 FPS, p95 16.9 ms, one 96 ms stall. Metal 61.6 FPS and 369 MB GPU usage. Startup regressed from 3074 to 3322 ms. See [world packs](EXPEDITION_WORLD_PACKS.md).
- 3a23a64 improved touch quest routing and settings return. Chrome `client/tmp/guidance-1797048198685/guidedQA-1797048227056-{f9,returned,route,bat,companies,fromCompanies}.png`.

- 1899da4 enabled passing lanes during tight turns and adjusted reforming after doorways. 5927899 added planted feet on level terrain and six creature falls. No arbitrary slope adaptation. Native and Chrome `client/tmp/gait/grid-1797047985273.jpg`, `grid-1797048012817.jpg`, `grid-1797047986049.jpg`, `grid-1797047673645.jpg`. Seed 2048 pilgrimage, make test, balance-sim, lint passed.
- 04742f7 profiled field simulation with a 50-item inventory. Navigation strip search followed by frame-local bill reuse. `GOMAXPROCS=2 go test ./cmd/mill_preview -run '^$' -bench BenchmarkFieldFrame/simulate -benchmem -benchtime=600ms -count=7` plus pprof and benchstat. 3742 → 1578 allocations per frame, 264.1 → 199.1 KiB. Concurrent export and test workloads made timing noisy. Logs `client/tmp/warning-1797047751707/{before,nav,bills}.bench`. Routes, collisions, every career/slot, workbench alternatives, quotes and lifecycle tested.
- 61816d8 replaced exhausted chest requirements with renewable ingredients. Simulated both pledge choices including dungeon returns. See [pilgrimage proof](PILGRIMAGE.md) and native 1024×768 `client/tmp/atelier-1797042248734/bond-1797047775.90282-{bond_mira_3,bond_sol_2}.png`.
- f06eab6 area warning time uses the server damage radius, living members and sight test. Chrome `client/tmp/warning-1797047751707/danger3-1797047922737-{chosen,danger}.png` shows high contrast and three portraits marking Briar Circle. TestImpactWarnings and TestPresentationPreferences passed.
- 8d78291 TestPartyLinks and Chrome Vesper fight confirmed Fracture damage, Aegis protection and Haven mana, levels 5, 7 and 4. See `client/tmp/chaincast-1797047502104/chain1-1797047544585-{opening,spell,haven,heal}.png`. Server suite passed in 324.767 seconds. Opened build in panel on port 18870.
- 7c5e03c and 9b8efff verified mentoring cap, reload and XP continuity. Native Party and reserve mastery cards inspected in `client/tmp/atelier-1797042248734/mentor-1797047350.45837-{reserve,mentor,party}.png`.
- dd3bc11 rear hair and crest coverage inspected from the follow camera in `client/tmp/heads-1797045883311/webnape-1797047312933-{run,back}.png`.

- Bonds adds 18 pledge openings and 18 later chapters. TestMemoryBranches covered the 18 paths with supplied items and events. TestMemoryResume restored a pinned, partially completed fight objective. Inspected Chrome with a prepared save by Tess in `client/tmp/bonds-1797047232709/bond3-1797047338650-{bonds,claim,next}.png`. Saw the three sage delivery, 9 gold and the new zero-of-five objective. Ordinary supply and combat routes still need testing.

- 5b32b75 added trailing hair and cape motion. Metal and Chrome movement tested. A gap in an elven hairstyle is under review.
- 8f5ba74 replaced the exposed dungeon edges and added distinct machinery and root structures. Inspected Mac and Chrome in `client/tmp/buried/grid-1797047088310.jpg`, `grid-1797047130876.jpg` and `grid-1797047147660.jpg`.
- 62913ae added the [multi-seed pilgrimage](PILGRIMAGE.md). Seed 2048 reached 292 encounters in 2,041 actions with no downs. Reserve levels lagged.
- b4b4f5e centered the creation camera and compressed the game toolbar to only learned actions. Chrome portrait and desktop healer and full Vesper fight in `client/tmp/bar-1797046896272/barQA-1797046930515-{field,resumed}.png` and `barboss-1797046960848-{rook,mira}.png`.
- e3d1983 sculpted nine sets of faces. Mac 27 class fittings and 36 expression/rig variants, Chrome nine creation portraits and Fenn equipment. See `client/tmp/heads-1797045883311/finalhead-1797046531863-front-1797046563215.jpg` and `web-1797046605899-grid-1797046794042.jpg`. This build opened in the panel at port 18862.
- 455af26 fixed cold restart before the first objective. TestFounderFirstReload now advances the first chapter after reloading an empty chapter map. 177cf61 retained casts through saves and finished pending heals after combat. TestTactics and TestTacticsFinishHealAfterCombat passed.
- d87224c nine workshops, fourteen regional markets and trade specializations. Service tests in all nine interiors on Mac and Chrome. See `client/tmp/workshop/grid-1797046449402.jpg`, `grid-1797046544436.jpg` and `grid-1797046549830.jpg`. Final waterfront support beams rechecked on Mac only. Kest, Oren and Vara use general recipes. Full Go suite, data validation, balance simulation and lint passed in the combined workshop build.
- ce06173 added profession filters. Chrome tablet proof `client/tmp/atelier-1797042248734/tablet-1797046276-{active,restored}.png`.
- a83da58 companion tactics use role and training. Inspected save reload in `client/tmp/assist-1797046363741/orderQA-1797046428235-resumed.png`. Chrome Vesper fight captured Wildfire and Springwell in `client/tmp/guild-1797046641594/chorus-1797046678922-{rook,mira}.png`.

- 4e026f7 split pursuit from cycling targets. The server now reports actual leader reach and opens on selected enemies within range and line of sight. TestFocusReach, TestFieldEngageOrder and the full mill_preview suite passed. Vesper touch proof `client/tmp/focus-1797046039754/aimbar-1797046074096-{enemy,pursue,cycle}.png` shows distance closing. Chrome game pack 38,465,895 bytes plus 10,114,291 bytes engine, both gzipped.
- af8e84c expanded music and positional effects. Bus controls, peaks and Chrome audio measurements in [audio guide](EXPEDITION_AUDIO.md). Live workshop shelter still needs verification.
- a518d51 tablet browser emulation in Chrome. Created Pine Hunter, walked to Elin and rotated viewport. Inspected `client/tmp/tablet-1797045740663/zoom-1797045764759-{hunter,walk,near,close,tall}.png`. Verified a second touch on Vesper issues engage. Android launcher syntax and missing dependency handling checked. Physical hardware, adb and SDK unavailable here.
- d300f15 corrected full-charge cooldown geometry. Checked 40,004 fractions and replayed Vesper in Chrome through all phases. Local grid `client/tmp/sovereigns/grid-1797045596766.jpg`.

- Equipment → Appearance allows preview, cancel, restore and apply for any active hero. TestCompanionLooks exercised two heroes, invalid inputs, reset and a server restart. Inspected Chrome `client/tmp/tailor-1797045491792/fashion-1797045523515-{try,cancel,preview,apply,field,restored}.png`. Chrome logged one failed fetch during deliberate page reload and then loaded the correct appearance.

- 7e144c8 added separate creature fittings for 14 encounters. Checked phase changes and reset with `godot --headless --path godot --script "$PWD/art/check_sovereigns.gd"` and Vesper fight in Chrome and native `client/tmp/sovereigns/grid-1797045413715.jpg` and `grid-1797045419817.jpg`. Crowding remains possible at maximum zoom.
- 70ef4bd web startup uses a [custom Godot shell](https://docs.godotengine.org/en/stable/tutorials/platform/web/customizing_html5_shell.html) until the first frame. Desktop, portrait and save reload checked in `client/tmp/arrival-1797045323541/startQA-1797045345759-{load,founder,field,portrait,resumed}.png`.
- 16f8273 four Far Roads districts start from the Kingfisher Camp ferry. TestWildJourney traversed 2,915 metres, 33 fights and 768.6 simulated seconds from level 3. TestWildSecrets, TestWildStories, TestWildRoads, make test, make validate-data, make balance-sim, vet and lint passed. Native `client/tmp/atelier-1797042248734/wild-1797044946-a-candlefen.png` and Chrome `wildweb-1797044993-play.png`. Native and Chrome nine-homeland checks `client/tmp/verge/grid-1797044858424.jpg` and `grid-1797044880291.jpg`. Mac at 90 fps cap, mean primitives 524,407 → 505,772. Browser PCK with additional assets 36,884,346 gzip bytes. Oren remains dark under the canopy.
- d66a095 fixed incorrect disabled Craft buttons and added work, turn and combat poses. TestRecipeReadinessTracksCraftingCommand covers materials, station and combat. Inspected Chrome `client/tmp/actweb-1797045051255-grid-1797045118415.jpg`, native `client/tmp/mintfixed-1797044995100-grid-1797045021156.jpg` and creature movement `client/tmp/beasts-1797045133957-grid-1797045149453.jpg`.
- 9dc75ea F9 → Action keys supports swapping and assigning 18 keys to nine slots. Chrome captured changed bindings after reload in `client/tmp/binding-1797044974342/keyB-1797045083653-tablet.png`. Q sent the Pine Hunter action in `keyC-1797045121233.log`. TestPresentationPreferences verifies server bounds, conflict rejection and persistence.

- Removed redundant hidden geometry in staged exports, see [measurements](EXPEDITION_WORLD_PACKS.md). The 35.28 MB figure covers only the gzipped base game pack.
- 986f05f TestAllClassLessons checks all 27 combinations, new-game level, empty inventory, sole learned basic class move and upgrade gating. Caught and removed a second Frostblade naming override. Verified Chrome desktop all nine founders and portrait orientation in `client/tmp/academy-1797044591022/academyp-1797044619764-*.png`. Isolated export passed Go tests, vet, golangci-lint, validate_gamedata and ten-battle balance_sim.

- Personal packs protect spare gear from sale and salvage. Confirmed the actual Satchel → Packs filter after stowing a Pine Hunter bow in Chrome with a prepared save, `client/tmp/packhouse-1797044376109/stash2-1797044446419-{grip,unequip,stored,pack}.png`. TestPersonalPacks covers reserve swap, release, server reload and transfer. Materials remain shared. Full `cd server && go test ./...` passed.
- 707e0ac tiered harnesses, clasps, seven cloak cuts. 163 builds verified with `godot --headless --path godot --script "$PWD/scripts/field_gear_test.gd"`. Inspected native and Chrome `client/tmp/weave-1797044367672-grid-1797044428287.jpg` after correcting shader differences. Some animation combinations untested.

- aded000 brought six civilian occupations and three ambient species. Inspected Metal and browser builds in `client/tmp/civic/grid-1797044152155.jpg` and `grid-1797044250617.jpg`. Some camera angles obscure residents. Browser check preceded final wildlife shader adjustment.
- cb8b9a5 added two heritage looks per ancestry and portrait captures for HUD and save cards. Native `art/check_portraits.gd` produced 18 inspected renders. Chrome proof in `client/tmp/hearth-1797044182023/pcheck-1797044201606-{portrait,world,equipment,shelf}.png`. TestIndependentCompanies and TestFounderHTTP verified saved features after server restart. Session portraits use GPU readback once per unique look.
- 4ba6098 added the return expedition with three challenge tiers, tactical boss fights, and individual XP from levels 11–15. The first ten levels are shared. TestReturnVoyage, TestTideTactics, TestVeteranRanks, TestFieldCurveMigration, make test, make validate-data and make balance-sim passed. Native saved fight resumed and completed in `client/tmp/atelier-1797042248734/resume-1797044007-clear.png`, Chrome `tideweb-1797043946-{levels,journal,embark,map}.png`. 1,707 simulated seconds include repeating the route across three tiers. A multi-hour human playthrough has not been verified.
- 46e145c extended all nine origins to ten steps with branching dialogue and heirlooms. Go tested all origins, Alden inspected natively in `client/tmp/atelier-1797042248734/chronicle-1797043237-alden-{pledge,answer,battle-2,company}.png`. 42d9f34 faces, blinks and hands reviewed in `client/tmp/faces/grid-1797043319207.jpg`. Faces remain stylized.
- 7bf3835 class-specific hand equipment checked with TestClassRegalia, TestEveryCareerCanFillEverySlot, TestEquipmentOwnership and 108 Metal fittings in `client/tmp/discipline-1797043562180/all/`. fc66ec8 guide and quest pins. Chrome Pine Hunter proof in `client/tmp/round-1797043729912/hunter-1797043769384-{field,kit,manual,journal}.png`.

- Added Amber Court, linked to Old Tor through two quests. Three seed-dependent garden wings, linked light puzzle, chamber, Vesper and return. Verified 24 TestCourtFight runs, full Go suite, map and battle in Chrome with prepared saves `client/tmp/lantern-1797043244605-{entrance,switch,map,battle}.png`. The previous map leaked adjacent vault outlines and was fixed. Repeated visits in combat initially caused test automation to toggle a lamp twice. Both field campaign simulations now exercise Amber Court.
- Ten streamed regional archives. Inspected Chrome cache behavior, HTTP retry, native Mac fallback and isolated performance measurements in [world packs](EXPEDITION_WORLD_PACKS.md). Base PCK compressed 49.83 MB to 42.67 MB. Shared assets, engine and Vale remain startup costs.

- Three-hero browser run with existing team test fixture. Inspected `client/tmp/orders-1797042638481-{party,hold,position,set}.png` and `client/tmp/regroup-1797042689872-{hold,leader,return}.png`. T opens party orders. Posts clear on regroup and reload. Priorities and formation persist. TestCompanionOrders and TestOrdersReload passed. Talent purchase and refund inspected on Metal in `client/tmp/atelier-1797042248734/tree-1797042700-*.png`. Council house entry tested for all nine homelands, see `client/tmp/hallqa/grid-1797042722435.jpg` and `grid-1797042767097.jpg`. Other buildings still need interiors.

- Settings via F9 or Adventures. Chrome verified a second save after reload (integer normalization fix), portrait and landscape, enlarged map, game and equipment. Proof `client/tmp/verified-1797042441731-{restore,tablet,world,kit}.png`. Tested TestPresentationPreferences. Mixer verification on Mac and Chrome in `client/tmp/audio-1797042329135-mac.log` and accompanying captures. Combat and boss mix transitions used simulated encounters.
- Eleven trades, specialist rewards and seven intermediate materials, tested TestFieldRareHarvest, TestFieldArtisanBench, TestFieldGuildCatalog and native crafting views in `client/tmp/atelier-1797042248734/`. Nine elite variants inspected in `client/tmp/beastqa/grid-1797042275.jpg`. Family rigs still shared.

- Chrome 18814 export, separate QA save on 18815. Inspected `client/tmp/chronicles-1797042051532-{portrait,world,equipment}.png` after creating a customized Pine Hunter. Static HUD portraits still need work. Native fittings across 27 choices and 15 slots in `client/tmp/fittings/validated-1797041977258-grid1797042008093.jpg`, equipment interactions in `client/tmp/closet-native-1797041947487-grid-1797041964628.jpg`. Passed make test, make validate-data, make balance-sim. The latter simulates the legacy campaign.

- Nine independent company saves. F8 or Adventures opens the picker. The original save is slot one. The server checks the current save before allowing a switch. Tested isolation, invalid slots and server restart with `cd server && go test ./cmd/mill_preview -run 'TestIndependentCompanies|TestFounderHTTP'`. Local Chrome proof `shelf-179704*` included a new Kest in slot two, portrait layout, return to slot one and resuming Kest. No delete control.

- Baseline through 8d5e5ce includes nine founders and starter scenes, class poses, four costume materials, three optional headpieces and a wrist slot. These cover parts of the goal.


## 1. Character Creation And Customization

- [ ] Fully redesigned, polished character creation experience.
- [ ] All nine existing races with genuinely distinct anatomy, proportions, faces and cultural identities.
- [x] Multiple body types, faces, hairstyles, hair colors, skin tones, facial features and race-specific customization.
- [x] Rotatable, zoomable, animated character previews.
- [x] Actual class-appropriate clothing, armor and equipment.
- [x] Race-specific passive abilities and class restrictions.
- [x] Clear explanations of starting abilities and future unlocks.
- [x] All new characters begin at level one with basic equipment.
- [ ] Persistent character appearance throughout gameplay.
- [x] Character selection, creation, management and multiple saves.

## 2. Advanced Equipment And Inventory

- [x] Complete equipment interface with an interactive 3D character.
- [x] Individually replaceable head, shoulders, chest, cloak, wrists, gloves, belt, legs, boots, main hand, off-hand, necklaces, rings and trinkets.
- [x] Physically different 3D models for cloth, leather, mail and plate armor.
- [x] Actual visible equipment changes on every race.
- [ ] Remove underlying armor that conflicts with equipped items.
- [x] Class-specific equipment proficiency and restrictions.
- [ ] Distinct equipment models across levels and rarity tiers.
- [ ] Meaningful attributes, modifiers, affixes, set bonuses, enchantments, sockets and upgrades.
- [ ] Item comparisons, tooltips, sorting, filtering, selling, salvaging, crafting and inventory management.
- [ ] Meaningful equipment progression through quests, exploration, crafting, bosses and rare drops.

## 3. Character And Creature Visual Quality

- [ ] Push every model toward grounded, high-quality fantasy realism.
- [ ] Improve anatomy, facial detail, hands, eyes, hair, proportions, clothing construction and material response.
- [ ] Replace simplistic geometry and visibly procedural shortcuts.
- [ ] Professionally detailed enemies, bosses, NPCs and wildlife.
- [ ] Distinct creature silhouettes and elite variants.
- [ ] High-quality PBR materials, normal maps, roughness, lighting, shadows, environmental effects and surface detail.
- [ ] Consistent visual quality across every playable race, equipment category and environment.

## 4. Animation And Movement

- [ ] Natural skeletal animation with convincing weight and timing.
- [ ] Class-specific idle, walking, running, turning, combat, casting, healing, gathering and crafting animations.
- [ ] Appropriate animations for each equipment category.
- [ ] Foot placement, terrain adaptation and smooth transitions.
- [ ] Animated clothing, capes, hair and accessories.
- [ ] Eliminate visible clipping and floating equipment.
- [ ] Creature-specific movement, attacks, reactions and deaths.
- [ ] Movement paths, responsive controls and intelligent navigation.
- [ ] Smooth party following, formations and individual positioning.

## 5. Real-Time Combat And Class Progression

- [ ] Responsive real-time combat with automatic engagement when enemies enter appropriate ranges.
- [ ] Clear enemy selection, targeting indicators and movement paths.
- [ ] Polished action bars, cooldown animations, resource bars, status effects and keyboard shortcuts.
- [ ] Distinct tank, healer, ranged DPS, melee DPS and hybrid roles.
- [ ] Meaningfully different class mechanics and playstyles.
- [x] Basic starting abilities with earned progression.
- [x] Unlock advanced spells, area attacks and combinations as characters level and form parties.
- [ ] Talent trees, specialization choices and meaningful builds.
- [x] Enemy abilities, telegraphs, interrupts, bosses, threat, positioning and tactical encounters.
- [ ] Balanced solo and party combat with satisfying feedback.

## 6. Party And Character Management

- [x] Recruit additional playable characters through their own completed starter campaigns.
- [x] Persistent roster and individual character progression.
- [ ] Individual equipment, inventories, skills and talents.
- [x] Party composition, formation and leadership controls.
- [ ] Intelligent tank, healer and damage-dealer behavior.
- [x] Configurable companion tactics and targeting priorities.
- [x] Ability to issue individual orders or control the entire party.
- [ ] Challenging encounters that reward coordinated parties.

## 7. Large, Diverse And Living Worlds

- [ ] Expand all nine starter homelands into substantial, explorable, culturally distinct regions.
- [ ] Unique architecture, settlements, vegetation, terrain, creatures, professions, resources and environmental stories.
- [ ] Particularly distinctive volcanic, underwater, ancient forest, dwarven, elven, human and other racial environments.
- [ ] Connected wilderness, roads, caves, ruins, settlements, mountains, rivers and hidden locations.
- [x] Enterable buildings and detailed interiors.
- [ ] Living settlements with merchants, trainers, quest givers, residents, schedules, activities and wildlife.
- [ ] Day/night cycles, weather and atmospheric effects.
- [ ] Environmental storytelling, secrets and exploration rewards.
- [ ] Substantial world expansion beyond the existing starter areas.
- [ ] Avoid repetitive layouts and empty decorative environments.

## 8. Quests, Campaigns And Dungeons

- [ ] Complete and substantial starter campaign for every race.
- [ ] Distinct racial storylines, societies, conflicts and characters.
- [ ] Main storyline, side quests, optional discoveries and interconnected regional quest chains.
- [ ] Quest tracking, journals, objectives and map integration.
- [x] Authored dungeons with controlled procedural variation.
- [x] Multiple dungeon environments, layouts, puzzles and bosses.
- [ ] Elite encounters, rare creatures and meaningful treasure.
- [x] Repeatable activities and increasingly difficult content.
- [ ] Enough finished content for multiple hours of meaningful play.

## 9. Professions, Gathering And Economy

- [ ] Deep gathering, farming, mining, fishing, herbalism, blacksmithing, leatherworking, tailoring, alchemy, cooking and enchanting systems.
- [x] Profession progression, recipes, specialties and unlocks.
- [ ] Visible gathering animations and recognizable resource models.
- [ ] Resource nodes that can be discovered visually.
- [ ] Profession-based optional resource tracking.
- [ ] Farming plots, planting, growth, harvesting and processing.
- [ ] Meaningful crafting chains and equipment creation.
- [ ] Merchants, trading, pricing and a balanced economy.
- [ ] Rare materials and valuable exploration rewards.

## 10. User Interface And Quality Of Life

- [ ] Cohesive, attractive fantasy interface throughout the game.
- [ ] Polished HUD, action bars, inventory, equipment screen, quest journal, crafting interfaces, character sheets, party controls and settings.
- [x] Circular minimap with adjustable transparency and scale.
- [ ] Attractive, legible map icons and directional indicators.
- [ ] Optional quest tracking, party tracking and resource tracking.
- [ ] Enemy tracking restricted to appropriate abilities or classes.
- [ ] Remove unnecessary permanent labels and visual clutter.
- [ ] Responsive desktop and tablet layouts.
- [x] Configurable graphics, audio, controls and accessibility.
- [ ] Clear onboarding and a complete fresh-game experience.

## 11. Audio And Immersion

- [ ] Original or appropriately licensed environmental ambience.
- [ ] Regional soundscapes, weather, wildlife and settlement sounds.
- [ ] Distinct movement, equipment, ability, crafting and UI sounds.
- [ ] Adaptive fantasy music for exploration, combat and bosses.
- [ ] Audio controls and polished transitions.

## 12. Performance, Compression And World Streaming

- [ ] Research and implement established industry practices for high-detail, low-size games.
- [ ] Optimize meshes, texture sizes, materials, geometry, draw calls and memory consumption.
- [ ] Use texture compression, normal-map baking, shared assets, instancing, LODs and appropriate visibility culling.
- [x] Implement genuine on-demand region and asset loading.
- [x] Separate downloadable world packs and efficient caching.
- [x] Avoid downloading the entire world at initial startup.
- [ ] Preserve high-quality native Mac rendering.
- [ ] Maintain a playable browser version wherever practical.
- [ ] Support Android and tablet compatibility where feasible.
- [ ] Measure frame rate, loading times, download size and memory.
- [ ] Prioritize visual quality on desktop when platform compromises are necessary.

## 13. Engineering And Production Quality

- [ ] Preserve authoritative Go gameplay and save systems.
- [ ] Preserve data-driven content and existing working features.
- [ ] Maintain compatibility with existing saves through migrations.
- [ ] Keep the game fully playable without paid services or an LLM.
- [x] Build reusable Blender and Godot asset production pipelines.
- [ ] Research and use appropriate free AI-assisted modeling, texturing, rigging and animation tools.
- [ ] Maintain original game assets and recognizable artistic identity.
- [ ] Document asset generation, architecture and development tools.

## 14. Continuous Playtesting And Execution

- [ ] Use multiple parallel sub-agents throughout the project.
- [ ] Assign independent agents to art, animation, environments, combat, equipment, progression, interface and optimization.
- [x] Maintain a persistent implementation checklist covering every requirement in this goal.
- [ ] Regularly launch and actually play the game.
- [ ] Capture and visually inspect screenshots and animation sequences at normal gameplay distance and close-up.
- [ ] Test every race, class combination and equipment category.
- [ ] Test character creation through progression, recruitment, crafting, dungeons, saving and reloading.
- [x] Run automated tests, data validation, balance simulations and performance checks.
- [ ] Fix regressions, clipping, broken interactions and visual inconsistencies as they are discovered.
- [ ] Commit and push coherent, verified milestones.
- [ ] Keep the newest stable playable build available in the browser panel for review and annotation.
