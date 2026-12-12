# Kithlands production checklist

The complete assignment and completion rules are in [the original goal](KITHLANDS_PRODUCTION_GOAL.txt). Mark a requirement complete only after verifying the full line in a running build. Open lines include partial implementations.

## Current work

Panel [19324](http://127.0.0.1:19324/) and locally signed Apple Silicon client/tmp/Kithlands.app at 2940c92d. Continue Ninth Lock homecoming, settlement depth, animation, economy and visual verification. Newer changes pending integration. Android WebView still stalls.

## Verification ledger

- c2fb0c38. Share keepsakes in 15 settlements. TestTradition, TestAlmanac and TestCircle passed including 30 variants. Inspected stead/grid-{1797067591023,1797067635175,1797067473645,1797067562113,1797067601489,1797067655262}.jpg including Metal, Chrome and touch emulation. A forced reload interrupted requests but display and cooldown returned.
- 0f9f3480. Party keyboard focus. Inspected atelier-1797042248734/boon-guide-1797067390310-preview-{entry,open,next}.png in Chrome.
- 2940c92d. Signed app verified with codesign --verify --deep --strict. Inspected macpack-1797067355059/native-1797067401534-{creation,chosen,brin-map,rook-map,fenn-arrival,fenn-map}.png. One temporary transport 4 warning, tour concluded normally. Inspected hearth-1797067354370/fireQA-1797067367357-{founder,field,bat,journal}.png. Panel canvas opened. hearth-1797067354370/gate.log passed vet, lint, data validation, balance simulator and Go tests (358.423s mill_preview). routes.log TestCareerOrigins and TestCareerContracts in 82.685s. 27 fresh starts, 81 encounters, lowest 52%, no knockouts. 27 prepared Tempest parties from the previously earned save, 117 encounters, lowest 52%, no knockouts.


- 2940c92d and b9caf78a. Hearth loaf on a Cooking 6 save took one each of pumpkin, root gold and sage. Reloaded the packed meal away from the kitchen, served it for +8 armor for 450s and watched the timer count down. Inspected atelier-1797042248734/meal-1797066785881-preview-{pack,served}.png and boon-1797067181570-preview-{effects,phone,compass,kbd}.png. Chrome emulation. TestBoonCards, TestTravelProvisions, TestProvisionSkillGate, TestFieldRecipes and GDScript lint passed.
- 9a850967, d697976b and d5b427b3. Inspected emblems2-1797066972525/proofmarks-1797066973307-journal.png and lockstep-1797067234054/story-1797067245026-{bonds,pin,return}.png. Moved from three party stories to a pinned 2/5 flax delivery on the Vale map and back to the right journal row. Fixed stale scroll position and display names used as portrait IDs. TestMemoryBranches, atlas_test.gd passed. Maps and touch previews in stead/grid-{1797066770239,1797066756227}.jpg. Prior staged Go tests passed in emblems-1797066855006/gate.log, 402.564 s for mill_preview. Rechecking integrated branch.
- 18008e5a. Inspected scale-1797066680403/montage-{1797067098872,1797067180687,1797067212615,1797067250907}.jpg. Fewer river and character primitives. 8.5 s sustained bat combat with extended QA health. Chrome 51.5 to 54.3 FPS, Metal 110.9 to 113.4. One matched pair each, shared GPU. See EXPEDITION_WORLD_PACKS.md.
- c860d418. python3 scripts/rebuild_field_art.py reproduced 42 of 42 GLBs on Blender 4.2.2 (round-1797066925439/audit.log). Vault seed now independent of the outdoor kit. Metal tour vaultproof-1797067108038/field-1797067108038-{stop-gateway-1,encounter-7,queen-1.0-0}.png inspected. Completed Queen and returned to the mine with 6,566 gold.
- f6fbc89f. Terrain-aware falls, fading, resurrection and four boss models. Inspected fallen-1797065625579/montage-{1797066642100,1797066439347,1797066597135}.jpg. Landing test covered 24 cases. Shortened Queen fight on Mac and web. At closest zoom wings can leave frame.
- 39a929d9. TestIndependentCompanies and TestCopy passed under the race detector. Six occupied slots, copy, switch and portrait in savegrid-1797066639907/cardQA-1797066641143-{inspect,new,second,tall}.png.
- 6adb6f7d. Smith affix change on a locked helm in the pack, Kingfisher to Oak, 1466 to 1306 gold. Inspected atelier-1797042248734/rework-final-1797066439111-proof-{before,offer,compare,after}.png.

- 5725c1c3. Inspected challengers-1797066168631/phase-1797066251114-*-cast.png for all nine champion windups in Chrome. Used copies of the earned save staged at phase two. The first Alden launch missed its fixture and was rerun. Inspected challengers-1797066168631/pin-1797066340802-rook-{cast,strike}.png to verify the repeat interaction prompt disappeared. TestContractGuardianPhases, TestFieldContracts, TestFieldVeteranContracts and TestReckoning passed. Tempest replay from champions-1797064957137/scenario.json passed all 27 career combinations through 117 encounters, no knockouts, minimum health 52%, 122 follow-ups. Unmodified Metal tour starlight-1797066171096/field-1797066171096-alden-trip-4-4-5-fight.png.
- 2b5421d4. Inspected stead/grid-{1797065984041,1797065991858,1797066086997,1797066064471}.jpg for nine horizons, shoals and light shafts. Mean +0.47% rendered primitives across nine Mac arrivals and ≤0.41 MiB extra reported video memory. d7bb2596. Inspected release-1797065028112/{montage-1797065228348,montage-1797065266311,proof-1797065542431}.jpg for Hunter and Druid. 27 sampled action poses, three Hunter builds tested at 24 and 60 Hz.
- b7c27f8c. Terrain batching preserves the sampled world checksum 02cd0405. Local 15-iteration restore benchmarks in earlier-1797065469944/{baseline,compact}.log show about 101k to 90k allocations. CPU load varied. Full suite passed (292.444s in mill_preview). Third tour champions-1797064957137/tour.log completed 27 homeland contracts and 8,441.63 cumulative game seconds. Includes repeated visits, 6,447 gold and no progress grants.
- dcd4b9bc. KITHLANDS_SAVE_ARCHIVE with 856 snapshots passed TestSaveArchive in 262.70 seconds (earlier-1797065469944/history.log). Four failures before migration were unscaled hunt snapshots. Invalid manually edited Rook lineup excluded. Inspected earlier-1797065469944/early-1797065493984-{reopen,bag,return}.png. Reload interrupted an outstanding network response but Aurik stayed at level 4 with 470 HP. Full Go suite passed (414.240 s). Four further hunt victories inspected in atelier-1797042248734/q4-1797065396743-*-{phase,defeat}.png. Mac and Chrome saves remain local to Go, no outside connections required.

- dac6cd04. Guardian agreements or direct combat at all nine chapter encounters with downstream effects. TestGuardianAgreements and TestGuardianPatrol passed including reloads. Inspected stead/grid-{1797065038115,1797065078977,1797065127044,1797065174019,1797065191959,1797065206595}.jpg. Verified accords-1797065254952/journeyQA-1797065266594-{founder,field,talk,bat}.png in Chrome and macpack-1797065265300/native-1797065322104-{creation,chosen,brin-map,rook-map,fenn-map,fenn-arrival}.png in signed arm64 app. App file sizes up 326 KiB, Brotli pack up 189,561 bytes.
- 4773a7e4. Five optional hunts, six trophy charms. Inspected atelier-1797042248734/hunt2-1797064982965-{before,before-after,secondphase,defeat,bench-after,charm}.png. Reran hunt separately on 19168 after QA overlap, and clarified minimum rarity in dcbfa10a. Elite cap of 12 for Aurik, two phases, Mintless coin. Enchanting produces a locked charm with +6 during windups.

- 1d8cb38b. An early copy of web-1797028526300.json rejected Goldfinch seal and its affixed variant. Resolved by the original template ID and exact legacy name with matching role and slot. TestLegacySeal, TestFieldSaves, Test.*Migration passed. Inspected Chrome heirloom-1797065093291/legacy-1797065133592-{reopen,bag,return}.png on 19300. All 30 pieces including both renamed charms persisted. 354 to 360 gold, 708 to 720 XP from a bat. First launch on 19169 reached a separate disposable hunt test and was discarded.
- 8e0cb36e. Nine rebuilt heads, 36 expressions. Inspected hairline-1797064488000/{montage-1797064869937,montage-1797064971298,gallery-1797064946392}.jpg. Hair is still stylized. f54a5f6c. Underlayers pierced Alden and Brin's shoulder fittings. Rebuilt both shells, tailored the sleeves and sagged the linked rows between straps. Inspected braid-1797064543748/fittings-1797064643.jpg, stepping-1797064626792-*.jpg and chainwork-1797064657407/ringQA-1797064675533-{model0-0,model3-0,equipped,close}.png. Mantle, gear, cut, stride, motion and drape tests passed after copying shared data into the scratch build.
- 18f8202d and 3b6ec63b. Go race TestFocus and TestFoundersRespondToProximity passed. Inspected pursued-1797064788128/pursuedQA-1797064803503-{cover,stun}.png. Vesper held Alden, switched to ground damage, then pursued him again. pursued-1797064788128/aggressor-1797064853533-clash.png showed stale distance at 1.4 m. Fixed and checked scripts/field_notice_test.gd and livegap-1797064917777/rangeQA-1797064918996-{clash,tall,guard,normal}.png. Earned Metal veterans-1797064114628/field-1797064114628-*-trip-2-home.png for all nine. 7,654.43 game seconds, level 15 and 5,457 gold. Includes repeated regions, menus and automated travel.
- f373dcae. Nine wayside mysteries, actual movement to all 26 stops in TestWaysideWalk. Clues prefilled for award UI. Inspected stead/grid-{1797064355773,1797064485168,1797064476055}.jpg. Full Go suite passed (340.466 s for mill_preview). 31f47116. Inspected creaturehill-1797064050470/montage-{1797064349116,1797064384664}.jpg. Kest controlled uphill contact drift ≤2.27 mm for wolf, goblin and fox. Does not measure pivots or lunges.

- 52d07abc. TestFieldTradeAtMastery and TestFieldSurplusLockWhileReviewing cover 23 recipes and stale bulk sales. Inspected atelier-1797042248734/five-1797063915251-{finish-*,pack-*,review,retained}.png on Metal. Five more kits, 5,240 to 4,700 gold, iron round trip cost 8 and 10 pieces sold for 181. Locked edge retained.
- b8912885 and c1b631c9. TestFoundersRespondToProximity covers 27 starters. Inspected switchback-1797064121654/switchQA-1797064132281-{founder,entered,field,route,talk,toward,bat,journal}.png, pursuit-1797064051677/chaser-1797064089689-{before,cover,stun,party}.png. Rooted bat used to stall melee at 3.37 m. Now closes to 2.03 m and strikes for 25 then 20. Tank interception, healer triage and ranged flanking tested across prior plays. Verified signed Mac build macpack-1797064120892/native-1797064176613-{creation,chosen,rook-map,brin-map,fenn-map,fenn-arrival}.png.
- Earned Mac journey blackflood-1797063105018/field-1797063105018-{rescue-journal,rescue-map,home}.png. Third clear, Pearl of Return of the Fox, 185 XP, 165 gold. 6,893.22 s, 190 victories, level 15 and 4,737 gold. Inspected veterans-1797064114628/field-1797064114628-alden-trip-2-{4-5-fight,home}.png for the next contract.
- 4fb30453. Inspected bestiary-1797063279539/montage-{1797063880770,1797063628098,1797063926676,1797063949422}.jpg. Fox and goblin stride drift at most 2.21 microns on flat terrain. 1130110e. Compared concerto-1797063504717/portrait-1797063824929-village.png with byways-1797063918468/tallfix-1797063948247-after.png for touch hint retirement.
- 0f47e09b. 26 links at 5.37 to 20.75 m, 257,262 height samples, inspected forks-1797063919396/field-1797063919396-*-map.png across nine homelands and stead/grid-{1797063857023,1797063943331}.jpg. Go suite passed in byways-1797063918468/gate.log (362.398 s for mill_preview).
- 2d10da01. Studio reflections and Web portrait exposure, window-1797063687478/compare-1797063778558.jpg and softlight-1797063770314/softQA-1797063777818-{model0-0,model0-1,model0-2,hair,equipped,close}.png. 746f631c. Six multi-trade kits, atelier-1797042248734/kits-1797063504162-{forge,second,finalweb,drilldown,return,finalpacked}.png.
- 6369e94c. Seven deferred score layers. Inspected concerto-1797063504717/orchestraQA-1797063532507-{opening,arrival,field,next,again}.png. Simulated 503, opening loop at -27.2 dBFS, successful retry, two requests across two sessions. Base Brotli PCK down 2.28 MB, deferred 2,470,190 bytes. See EXPEDITION_AUDIO.md.

- 84afd6d2. go test -race ./cmd/mill_preview -run 'TestTactics|TestMobileFiringLane' passed. Inspected isolated Chrome lanes-1797063248086/move-1797063358511-{cover,stun,party}.png and movement log, plus lanes-1797063248086/lane-1797063284195-cover.png. Rook and Mira moved to opposing lanes and returned. A manual roster substitution was invalid, so the test used an earlier earned team and staged an already engaged, rooted bat. Full Go suite at ae11f204 passed (388.386 s for mill_preview).
- 3139e91c. Inspected crafters-1797062479660/montage-{1797063234834,1797063141045,1797063158565}.jpg for 54 civilian combinations, Mac and Chrome gestures, grips and clothing. Blender repeat was byte-identical. Compressed civic model +309,718 bytes. Faces still share ancestry bases.
- a3ea5d54. Inspected all nine signage-1797063041697/field-1797063041697-*-map.png and Chrome landmark-1797063119895/courtQA-1797063129844-{open,tall,broad,walk,next}.png. Clicked the objective, reached Elin and saw the next pin at the sluice. Only available homeland destinations are drawn.
- aa302465. Garden → Mine after a harvest. TestSeam family, Husbandry and FieldGuild passed with validate-data and balance-sim. Inspected atelier-1797042248734/survey2-1797062931949-{survey,award,silver,chart}.png. 32 vein layouts, survey XP and glass, saved silver path and +2 silver.
- a7d77824. Inspected stead/grid-{1797062964317,1797062938080,1797062776772,1797062748956}.jpg. 14 Far Roads landmark paths on Metal, six on Chrome. 41,003 triangles tested against 106 walkable rectangles, +17,892 Brotli bytes.
- High Water cleared on Metal with the earned party. Inspected highwater-1797062182194/field-1797062182194-{rescue-map,rescue-journal,home}.png. Two clears, 167 victories, 5,946.16s cumulative game time and 4,164 gold at level 15. Sunken Star of the Kingfisher, 185 XP, 165 gold.

- ae11f204. TestSentinelCoversAlly and TestTactics passed. Chrome staged two-foe encounter sentinel-1797062767624/cross-1797062856432-{cover,stun,party}.png and .log. First frame retained mill_bat as target, Sol interrupted wood_wolf for 14 and hit mill_bat for 17. Diagnostic 52e74713 passed field_sections_test.gd. Fenn map reconnect message did not recur in nine-land Mac replay recon-1797062643655/field-1797062643655-{fenn,sol}-map.png.
- a730cdfb. Inspected highlands-1797062445037/plaitQA-1797062446929-model{0..8}-{0..2}.png plus field, equipped and close on Chrome. Hair fit comparisons in traces-1797061783513/montage-1797062387454.jpg. Six models +384,664 raw bytes. Local Mac app codesign --verify --deep --strict passed. Inspected macpack-1797062444155/native-1797062523383-{creation,chosen,brin-arrival,rook-map,fenn-arrival,fenn-map}.png. Android emulator API 36 host GPU Chrome WebView with 9768e61f reached creator in about 5 min, saved Pine Hunter, stalled loading region and logged GL_INVALID_OPERATION. Stopped after android-1797061399784/host22-1797062892497.png. No physical tablet verification.
- 9ef93ff4. Full Go suite passed including mill_preview in 376.723 s, vet, lint, balance_sim and validate_gamedata. 256,987 terrain checks, 477 trade contact checks and motion tests. All nine hills-1797062406680/field-1797062406680-*-arrival.png inspected. Chrome uplands-1797062389623/climber-1797062405975-{entered,route,talk,bat,journal}.png and stead/grid-{1797062038988,1797062187938}.jpg. atelier-1797042248734/labor-1797061762005-{gallery-*,mint,cast,reel,cut,cloth,shuttle}.png. Cloaks may hide the hoe from behind. Height and ray picking are client visuals, Go routes remain XZ.

- 9768e61f. Inspected tablet Chrome daylight-1797061919013/dayQA-1797061986694-{founder,field,bat}.png. Android API 36 WebView 133 with software GPU reached Pine Hunter and the village on 65b60ecf (android-1797061399784/entry-1797061970776.png). WebView stopped responding on the movement attempt. No physical Android validation.
- 5cb43c8e. The first Second Tide run beat the Nameless Pilot and hit the old global tour deadline. Resumed the saved checkpoint on Mac and claimed Breakwater Signet of Fox, 185 XP and 165 gold. Level 14, 144 victories, 3,591 gold, 5,119 game seconds. Inspected breakwater-1797061964908/field-1797061964909-{rescue-map,rescue-journal,home}.png.
- 12756ce5. TestSkillApproach, TestFocusReach and TestFieldSkillGuidance passed. Inspected clearshot-1797061704241/rangeQA-1797061716453-{enemy,pursue}.png for range prompts measured from the casting hero.
- 205d7a9d. Inspected cameos-1797060943449/{montage-1797061683441,display-review-1797061698606}.jpg for 36 face variations and 18 portrait views. Revised jaw and skin response cost roughly one percent of raw model size.
- 1691ec28. Verified 40 scheduled guild meetings including approaching the instructor within sight. Mac atelier-1797042248734/night-1797061510099-{follow,arrive,receipt}.png and Chrome atelier-1797042248734/rounds-1797061218372-{duty,pip,learn}.png inspected. Earlier 65b60ecf passed go test ./..., vet, lint, data validation and balance_sim.

- 65b60ecf. TestRescueCrew, TestFieldArchiveWard and TestFieldConfluence passed. Three new escort choices follow navigation, distance and line of sight. All three defend or haul through cold restart and reject duplicate payment. Inspected Chrome checkpoint replays crewduty-1797061062943/escort-1797061079225-{haul,cross,claim,reward}.png and riverguard-1797061222662/guard-1797061246684-{assigned,aided,protection}.png. The first returned Silver ore, the second provided protection. Support is automatic by default.
- Earned contract sequence completed on Mac. Nine single clears, 121 wins in total, 4,341.57 s of game time, 3,018 gold at level 13. Inspected homejobs-1797059865512/field-1797059865512-{kest,fenn,vara,oren,sol}-trip-1-home.png and sol-trip-1-4-5-fight. Second Tide evidence secondrun-1797060955926/field-1797060955926-{cf_tide_01_1-1.0-cast,cf_tide_03_0-3.0-cast}.png.
- 8c225eae. Verified 17 equipped Crownwater enemies, eight base families and eleven sentinels in field_motion_test.gd. Inspected stead/grid-{1797060773904,1797060908240,1797060902257}.jpg. Region archive 2,731,087 bytes. Regenerate with Blender using art/crownwater.py.
- cd9c1561. Wind, hemlines, jewelry and braids. 162 frames across all 27 builds, native drape, stride and motion tests. Inspected gust-1797060275211/{montage-1797060769845,live-1797060611074-grid-1797060707537}.jpg. Intersections still possible with procedural secondary motion.
- 97c81fe9. TestContractReceipts, TestFieldArchiveWard, TestJournal and TestFieldSectionInvalidation passed. Inspected tally-1797060553436/tallyproof-1797060699093-{done,tall}.png. Journal retains eight quest payouts, including actual rolled gear. Warden prompts now track surviving guards.

- 137b0112. FIELD_ADVENTURE with return:hero plays each homeland contract through the actual party controls. Inspected homejobs-1797059865512/field-1797059865512-{alden-trip-1-4-5-fight,rook-trip-1-home,mira-trip-1-home,brin-trip-1-home}.png. Six contracts cleared so far. A cooldown notice sometimes replaces victory text.
- 8afb99bc. KITHLANDS_PILGRIMAGE=2048/projects,7331/projects go test ./cmd/mill_preview -run '^TestPilgrimage$' -v -count=1. All 11 projects with earned materials in both cases. 9 and 10 items worn. 824 and 823.1 simulated seconds. See CRAFT_PROJECTS.md and atelier-1797042248734/joint2-1797060562134-{fit,learned,perk}.png.
- 5b70ee90. Verified the combined panel in Chrome using masterwork-1797060241435/newlead-1797060297703-{founder,field,route,talk,bat,journal}.png. Level 1 Springkeeper through first battle. Full go test ./... passed (mill_preview 401.643s) with vet, lint, validate_gamedata and balance_sim. Inspected atelier-1797042248734/guildwork2-1797060062688-{name,partner,sources}.png for crafting.
- 8557821b. Added nine optional homeland outings and 36 stops. All 27 career origins and nine detour playthroughs with reloads passed. Inspected stead/grid-1797060166974.jpg (Metal) and stead/grid-1797060076847.jpg (Chrome).
- 434f3b55. Compared independent and warm exports and single-region mutation in webboot-1797059316820. PCK Brotli 42,776,291 to 33,005,911 bytes. Regional downloads 20,822,244 to 12,736,409 bytes. No consistent FPS gain. See EXPEDITION_WORLD_PACKS.md.
- 660c82d2. Earned run crownrun-1797059667442/field-1797059667442-{rescue-map,rescue-journal,cf02,cf_boss-2.0}.png completed Crownwater with three rescues and the reefglass compass, level 13 and 2568 gold. TestFieldArchiveWard and isolated checkpoint replay wardreplay-1797060279939/field-1797060279939-{cf_right-1.0,cf_left-1.0}.png verified Ink and Echo Warden targets. Site label still needs to match the active target.
- d0043389. Reviewed keycaps-1797059989384/arccaps-1797060001650-{clash,detail,tall,guard}.png in Chrome at 1280×720 and 820×1180. Keycaps remain visible during cooldowns, darker rail and larger names, status, cast and heat warnings.

- fbc3e73f. Inspected crossroads-1797059461301/journey-1797059468931-{target,prompt,resume,resolved}.png. Resumed the interrupted floodgate journey, advanced Alden from step 3 to 4. TestInterruptedTrip and TestResumeMarch. Inspected atelier-1797042248734/supply2-1797059325569-{tooltip,dismantle,confirm,sold}.png. Compare, salvage or sell surplus from 66 earned items while protecting locks and Sol’s ring. See EQUIPMENT_QA.md. Full Go suite, vet, lint, data validator and balance smoke passed after the Brin update.
- Sunwash. Earned party defeated Lockjaw and restored the boats, level 12 with 2,210 gold. Inspected sunmac-1797059221501/field-1797059221501-{stop-sun_heart-13,encounter-10,stop-sun_gate-18}.png. Timer and skill captions need stronger contrast against pale terrain.

- a0ae922f. Local macOS app tested with FIELD_FOUNDER=1 FIELD_SHORT=1 and Brin, Rook and Fenn. Verified codesign --verify --deep --strict and included Cinzel-OFL.txt. Screenshots macpack-1797059324139/native-1797059366737-{chosen,rook-map}.png. No notarization.
- 3516a260. Sixteen authored Far Roads objects plus changed states. Inspected stead/grid-1797059133904.jpg. Chrome grid-1797059152276.jpg. Tested field_road_test.gd with source and downloaded pack. Frontier zip 3,715,111 bytes, increase 448,707. TestWildJourney 770.4 simulated seconds, 2,917 m, 33 encounters and no downs.
- da8bc777. Added jointed wolf paws, species-specific recoil, lunges and fall motion. Inspected beasts-1797058723107/montage-1797059092674.jpg. Also montage-1797059091426.jpg (ambient animals), montage-1797059247161.jpg and game-1797059062085-grid-1797059187393.jpg (Mac and Chrome). field_motion_test and field_stride_test pass. A few centimetres of soft tissue still intersect the floor on some fallen models.
- 60f82d3d. Nine distinct Blender apprentice shoulder meshes. field_mantle_test.gd verified all 27 combinations equip, replace, restore in one session. Inspected all 27 in mantles-1797059153372/fitchecks-1797059156041-model{0..8}-{0..2}.png, then entered the game as an Alden Pine Hunter. Regenerate from root with Blender -b --factory-startup --python-exit-code 1 -P art/career_mantles.py.
- 5184c23e. Full Go run found TestMemoryBranches relied on the last row. Brin's boss objective unlocks an additional journal entry. Rechecked using the memory ID and requiring both rewards. go test ./cmd/mill_preview -run 'TestMemoryBranches|TestNinthLock' passed.
- 50585ea4. Reviewed new creation on Mac and Chrome, all race and class variants, turning and expanded face, portrait and landscape. hall-1797058822455/outfits-1797058851799-{hair,right,tall,field,equipped}.png. All nine origin chapters completed in pilgrims-1797057392273. That build hit the atlas error fixed in 2d1555d. Rechecked all nine maps in allcharts-1797058824609/field-1797058824609-*-map.png on Metal after fix. [Cultivation proof](HUSBANDRY.md) includes actual irrigation, release, weave and sale. Inspected waters-1797058274408-{irrigated,release,weave,sold}.png. No paid service or cloud needed.
- 7a3a9614. Improved pose-specific timing and boot contacts. field_motion, limb, stride, gear, cut and expression checks passed. Planted ankle drift 0.00009 m on ramps. Inspected steps-1797058001820/montage-1797058541964.jpg and game-1797058504107-grid-1797058620267.jpg. Some props obscure a face in profile.
- a18e3c66. TestJournalDistrict passed through all five regions and back. Inspected orchard-1797058546323/travel-1797058557549-{start,vista,talk}.png. Automatic tracking picked Night of the Lanterns and advanced to Find the broken keel. Continued the earned game in soot-1797058705231/scenario.json. All four regional counters at six, each cache collected, sky alloy export earned 52 gold and three seals, level 12 and 1,925 gold before the Delta.
- fc1c1b96. Ninth Lock cooperative rescue, choices from 18 pledges and a new guardian. go test ./cmd/mill_preview -run 'TestNinthLock|TestJournal|TestWildRoads' passed. Inspected Chrome stead/grid-1797058320956.jpg and Mac grid-1797058236988.jpg. Other views grid-{1797058294649,1797058124408,1797058158993,1797058257234}.jpg. Tested winch orders, escort and re-entry. Map views in journeymap-1797058276209/chart-1797058328105-{local,all,tiny,lio}.png include selecting Lio on the portrait travel panel. The HUD prioritized the available Crownwater quest despite the local selection. Follow up with local automatic tracking.
- Earned Mac expedition continued the browser save from the level 10 roster. candle-1797057809580 gathered, crafted three intermediate goods, unlocked the Mining specialization, made Sky alloy, completed a commission (17 gold and a seal) and crossed at the ferry. brinemac-1797058063676 completed Candlefen and defeated Saltmaw. First cache missed after interrupted interaction. Updated FIELD_ADVENTURE to require a matching clue, a named cache reward and confirmed ferry landing. Retested in hart-1797058327398, earned Ashwing Spark gloves of the Oak and Wild sage ×2. No edited rewards.
- 94369c4a. Nine homeland views leaves-1797057036041/montage-1797057697508.jpg and WebGL mipped-1797057840036-grid-1797057942990.jpg. 152,551 terrain samples, ten remodeled objects, 11 packs. Glass uses rim shading. See [art pipeline](EXPEDITION_ART.md).
- f2f5c2c8. [Career balance](CAREER_BALANCE.md). Inspected atelier-1797042248734/careers-1797057050293-{guide,battle}.png. KITHLANDS_PILGRIMAGE=2048/careers passed both 27-career branches in 139 s. Verified go vet, golangci-lint, validate_gamedata, balance_sim -battles=10, go test ./... (mill_preview 336.475s) on the isolated integration. TestCareerRecovery, TestCareerSoloMend and TestCareerFollowThrough passed independently. This does not establish balance on every seed.
- 27c1908. Corrected macOS export when the rendering section precedes shader globals. FIELD_PORT=19052 ./scripts/expedition.command app, then FIELD_FOUNDER=1 FIELD_SHORT=1 FIELD_ORIGINS=brin,rook,fenn in an isolated QA profile. Inspected macpack-1797057754210/native-1797057790779-{creation,chosen,brin-arrival,rook-arrival,fenn-arrival}.png. Verified replacement with codesign --verify --deep --strict. 151 MB. Local signature only.
- 2d1555d. The first native playthrough exposed a missing optional prop on a homeland map pin. Inspected cartography-1797057568380/map-1797057573750-{wide,portrait,track,arrival}.png after the fix. Selected Track Objective at 820×1180, fought an ambush, reselected the objective, cleared the floodgate, received a belt and advanced to 4/10.
- 032a87b. Chrome company-1797057218902/tactics-1797057225630-{plans,lifeline,lead,guard,rally,first,millstone,wheels}.png. Switched leader to Mira, stationed Brin, regrouped, changed targets and saved three individual plans plus Spread. Verified trial footer in Kest’s trial. TestPlanGuide, TestTactics, TestCompanionOrders and go test ./... passed on the isolated build. Pilot run in pilgrims-1797057392273.
- 5032ded. Inspected nine facial profiles, new hands, class-specific gestures and improved WebGL lighting. Mac expression checks for 36 combinations, 99 poses and Chrome all nine close views in visage-1797056273804/montage-1797056985854.jpg plus game-1797056906500-grid-1797056986296.jpg. Face contact baked in neutral pose. Source growth 742,700 bytes.
- 19abb51. Reviewed [equipment evidence](EQUIPMENT_QA.md). Browser gear-1797056531807-{rank2,worn,blocked}.png in atelier-1797042248734. Fixed rank 2 and 3 quote requests carrying decimal suffixes. Completed a +3 item with a gem, enchantment, set and upgrade, verified both stats against preview, locked and blocked salvage. Sale and salvage receipts covered. Retention refinement tested on server, still needs final bulk sale in browser.
- 12eb3b7. Eighteen guided and unassisted trials across nine stories. Go tests with 7331/bonds passed. Native via isolated checkpoints, all six types in stead/grid-1797056608198.jpg. Chrome undo, exit, hints and touch mastery in grid-1797056564863.jpg, grid-1797056806431.jpg, grid-1797056829655.jpg. Full nine-hero browser route below predates these changes.
- 7bcda1c. Chrome sonata-1797056804808/monitor-1797056837033-{settings,half,quiet,mix}.png, faders2-1797056917593-{returned,tall,defaults}.png. Measured silence on mute, −36.8 dBFS restored and −27.3 dBFS after reset and return. Four values persisted across cold startup (51/32/82/54). The first reload clicked Guide by mistake, so repeated in a new QA profile. Godot isolated audio test and Go TestEncounterScore, crossing, Sunwash, preferences, vet and lint passed.
- 84e73eb. 49 props + nine beacons verified in actual landscapes using FIELD_OBJECTS=1 FIELD_SHORT=1 in native tours. Inspected journey-1797056446646/field-1797056446646-* and delivery-1797056554018/field-1797056554018-* after moving the four deliveries in front of residents. An earlier run stalled during Vara's capture. Repeated successfully through Sol. Regression tests include TestHomecomingSpace, first story, residents, lessons, chronicle, campaign, first unlocks and fellowships. Full clean archive go test ./... passed (mill_preview 396.773s), vet, lint, data and balance checks passed.

- Played the six remaining recruitment stories on copies of the previously earned save in Chrome at 18987 with ordinary clicks, journal objectives, skills and conversation choices. Fenn, Kest, Vara, Oren, Sol and Rook all joined, displayed in arcs-1797055260550/wild-1797055316790-finalroster.png. Also inspected step and decision captures in that run, including step2, decision10, reply11, step64, returned65, step79, returned86, step90 and step93. Subsequent save has 10 of 10 stops in all nine chapters, 1,086 gold, level 10 after 2,006 game seconds. This confirms the different stories in the original flow, before introducing new trials. Does not establish several hours of human play.
- c31412e. Inspected move-1797055645256/montage-1797056185495.jpg, part of 99 Metal poses. Real Chrome travel, turning and combat in game-1797056029238-grid-1797056158072.jpg. All 27 limb, gear, finish, motion and stride checks passed, including guard release. Secondary motion uses the skeleton and procedural cloth. Pose coverage is finite.
- cce85cc. Inspected all nine new return beacons in thresh-1797056103356/field-1797056103356-*-arrival.png. Chrome downloaded Glasshouse Hollow, walked to the new vial bench and completed the first step. Compared normal and close views relics-1797056075160/chemist-1797056112958-{drink,phials}.png. Initial studio review caught four final deliveries crowded against opening objects.
- bda1f61. Two runs of 40 shifts, four exports, five tools, five gear commissions and 27 cold restarts (2048, 7331). Downtime fell to 65.7/67.5 seconds, remaining funds 1422/1467. Chrome tuning-1797055669691 under atelier-1797042248734 covers purchase, both adjustments, finishing and trade. Human puzzle pacing still open.
- 8a96124. Thirty residents across 15 settlements. Circle and almanac tests on both outcomes. Chrome at Alden and Metal for Vale, four Far Roads camps and Sunwash, stead/grid-1797055725647.jpg, grid-1797055750261.jpg, grid-1797055914132.jpg, grid-1797055928209.jpg, grid-1797055810572.jpg, grid-1797055833564.jpg and grid-1797055900752.jpg. Eight origin locations need live checks of both watches.
- 7a0658a. TestResidents and TestHomelandTraining failed when walking by a new civilian. Suppressing interaction until the selected destination is reached fixed both. Tests for council, lessons, fellowships and chronicles passed, plus a clean archive go test ./... including 381.303s mill_preview and vet, lint, data and balance checks.
- 737f88f. Camera-aware visibility through buildings and greenery for allies and enemy. Confirmed formerly obscured wolf in sight-1797055191634/wolf-1797055354816-target.png and inspected 24 native views. Some dither remains near foreground boundaries. Panel launch at 19022 reached the canvas after one browser inspection timeout.
- 362d994 native. Metal creation and arrivals inspected in macpack-1797055477782/native-1797055550620-{creation,brin-arrival,rook-arrival,fenn-arrival}.png. Desktop QA profile exited, ad hoc signature verified with codesign --verify --deep --strict before and after copying. Separate desktop save. Local, not notarized.

- 362d994. Replaced overlapping impact labels and removed duplicate ally status signs. Compared arcs-1797055260550/hitproof-1797055261712-tall.png against wards-1797055414259/wardproof-1797055415301-{clash,tall,guard,normal}.png. Engaged Vesper in Chrome, struck, guarded, resized from 1280×720 to 820×1180, hit with Wildfire and zoomed out. Hazard timers visible during cast. GDScript lint and check-only passed. The isolated test used port 18989 because another test owned 18988.
- 2a1c47a. Bulk supply, sale and production reviews and commissioned gear. Pilgrimage network 2048 and 7331 each tested 40 shifts, freight, five commissions and 26 restarts. Chrome atelier-1797042248734/patronfinal-1797055173809-{review,commission,artifact,fitted}.png and fullcraft-1797055261403-{recipe,batch,done}.png. Confirmed 27 to 30 power on fitted boots. Tuning remains for endgame surplus and trading downtime.
- 05e5a12. Wolf, bat, goblin and slime model and motion changes. Native hunt-1797054558186/game-1797054960952-grid-1797055023401.jpg and Chrome wolf fight through reward. 24 poses, field motion tests and sovereign checks. Combined GLB growth 89,316 bytes.
- 32c3deb. Two civic branches per homeland, five objectives and lasting contract support. TestFellowship covered 18 paths. TestPilgrimage 7331/bonds and migration tests passed. Inspected Alden grain on Mac and tools in Chrome including reload, stead/grid-1797054872497.jpg, grid-1797054949869.jpg and grid-1797055123164.jpg. Other homelands still need visual checks. One interrupted request while navigating away, progress survived.
- Clean de63177 archive passed go test ./... (mill_preview 304.808s), vet, lint, shared data validation and ten-battle balance smoke.

- cf0562f. Chrome creation switched Alden from Mill Warden to Pine Hunter to Springkeeper. Shuffle, Reset, Undo and switching to Rook and back preserved the Springkeeper draft. Created at level 1 with appearance 010250, entered Kingfisher Weir and reopened Equipment from that save. Proof likeness-1797054858837/wiplooks-1797054882216-{mail,leather,cloth,new,default,again,rook,returned,portrait,arrived,back}.png.
- de63177. Browser engine and PCK now use independent immutable names. TestWebBuild and TestWebAssetCompression passed, as did lint after correcting an unchecked hash write. Clean and returning Chrome launch timings in [streaming](EXPEDITION_WORLD_PACKS.md). Warm transfer for the three large assets was 0 bytes.
- 18b1623. Five cooperatives, price suggestions and merchant freight. License earned through two normal campaign seeds. Chrome mills-1797054489350-{lines,freight,shore,linen}.png under atelier-1797042248734. Late-game business return and number of clicks under review. Rebuilt desktop, checked signature and ran Kithlands.app on M1 Max using its QA profile. Visited Brin, Rook and Fenn. Clean exit. See macpack-1797054628254/native-1797054662193-*.png. Locally signed, no notarization.
- 1b218f2. Allocated space for ally and survey symbols on both maps, grouped local buildings, added engine notices at F9 → Credits. Inspected tracer-1797054504087/rose-1797054511535-{bench,large,credits,library,keys,map}.png after reloading the earned company with tracking enabled.
- 2d9a8ed. Removable starter layers and physical grade differences. 1,888 mesh samples, 64 layer checks, 162 close and 486 fitting matrix captures. Inspected fitted-L8-1797054310209.jpg in the grade-1797053689238 QA set. Field visibility of small fittings and intermittent clipping remain under review.
- b285081 and 5d5e33e. In-world near and normal range pictures of 16 Vale harvests and 14 wild aliases in herbarium-1797053902847/field-*.png. Replaced similar ore clusters on a second pass. Verified 16 in-game field notebook plates, crafting and compass survey toggles. Turned on the gathering overlay, found unlabelled mint and harvested it in Chrome. See fieldnotes-1797054249061/botany-1797054256614-{veins,flower,craft,filters,local,pick}.png. TestRecipeGuide, TestSurvey, TestHeritage, TestReserve, TestPersonalPacks, full Go suite (preview 268.579 s), lint, vet, validation and balance passed.
- f5bbb81. Nine walk-in houses with 99 additional models and three restoration puzzles. All passed Go route, persistence and reward checks. Verified all three puzzle types in Chrome. Eleven streamed archives contain 306 models plus two guardian rigs. See stead/grid-{1797053951548,1797053966194,1797054097993,1797054127993,1797054151777}.jpg. Rooms share a footprint.
- f9b1ae0. Reserve companions can store, wear and return gear without changing the party. Reserve fitting, proficiency, save and equipment race tests passed. Chrome persisted two items through restart and matched stat predictions after transfer. See atelier-1797042248734/packs-1797053547092-review-1797053868060-{restored,pack,transfer,equipped}.png.
- 0435766 and 996ccd8. Staggered stops reduced combined boot travel during ground contact from 0.403 to 0.013 m worst case over eleven flat phases. All 27 stance tests passed. Native gather and combat in motion-1797052869198/valid-{harvest-1797053542584,attack-1797053543212}.jpg. Tested Vesper close on desktop and portrait in Chrome. Centering alone failed when the rear rank covered the camera. Tested automatic pullback in framing-1797053730631/guarde-1797053740854-{zoom,clash,tall,guard}.png. Reduced motion skips that adjustment. Large floating status words can still overlap.

- 7df998b and 7ffbc9a. Created a Pine Hunter by clicking through Chrome, played Alden and Mira, reloaded and recruited Brin. Continued with copies of this earned save via scripted orders in native Metal. No free items or XP. Level 8 at camp with 893 XP, 842 gold, 34 wins, 12 completed errands, Queen and Vesper dead. First coat attempt missed harvest time. Separate replay waited on ripe flax and confirmed coat and hammer recipes. Proof under client/tmp/ in spindle-1797051758061 (pine-1797051879123 and journey-1797051927018), novice-1797052261893/brin-1797052320029-regroup.png, weaving-1797052781475 (make-coat-7, make-oreblade-12), riverroad-1797052654957 (belfry-defeated) and sap-1797053336377 (stop-yew_key-5, hound-defeated, quest-cloth-18). This route used advance knowledge of puzzle solutions.
- f8da63f clears rewards from the party buttons and provides a backing for objective text. Ran real Chrome quest turn-ins at 1280×720 and 820×1180. Reviewed clearing-1797053188059/spot-1797053194367-{bench,gift,watch}.png. Godot check-only, gdlint, Go vet, lint, validation, balance and full Go suite passed (preview 205.417 s).
- 091fd02 introduced 18 career techniques. Focused race tests and two 2048 pilgrimage paths passed. All 18 activated across ordinary and alternate party rotations including the injured-party variant in atelier-1797042248734/tech-1797052263434-heal5.log. Chrome rank preview and reload in tech-1797052263434-review-1797052710393-{restored,mira}.png.
- e997c35 and 27c0039. Sunwash adds 30 sites, 20 patrols, three outposts, linked wheel locks and two packet boat routes. TestSunwashJourney covered 961 m and 11 encounters. Lockjaw and the Toll Collector have animated rigs. Ten other sentinels have individual attachments. World pack and motion tests, data checks and targeted Go tests passed. Native and Chrome proof in stead/grid-{1797052999666,1797053023305,1797053055481,1797053105002,1797053116074}.jpg and webguard-sun_lockjaw-1797053031-approach.png. Party occlusion still visible at maximum zoom.
- b68c878 and 315a5ea. Face detail, poses, blinking, five generated surface finishes, contact shading. Checked 27 outfits and 208 surfaces via field_gear, field_motion, field_stride and field_finish tests. Mac and Chrome review in gesture-1797049141506/forge-1797051288346/final-front-1797051952028.jpg and finish-1797052188316/final-starter-1797052770924.jpg. Finish data added about 454 KB to web.
- 83da874. New recruits start at personal level one, then join at company level. Existing chapters retain progress. TestRecruit and 2048/crossing,7331/bonds pilgrimage passed including 29 reloads on the 8,468 s route. This is simulated time.

- 004a294 route continuity, mobile companions, triage and concurrent casts. `go test ./cmd/mill_preview -run 'TestFormation|TestFieldOrder|TestTactics|TestResumeMarch|TestCompanion|TestTempest|TestTelegraph' -count=1 -race`, data, lint, balance and two 20-reload mobile Tempest routes in [Pilgrimage](PILGRIMAGE.md). Chrome checkpoint `client/tmp/atelier-1797042248734/mobile-1797051521910-{planned,fight2,result}.png`, leader swaps, Outrider and Skirmish and 66 XP after Keeper. Simulations reached 60% and 77% minimum HP. More difficulty tuning needed.
- 0a34b93 linked professions to recipes and intermediate materials. TestRecipeGuide, TestRecipeStockTracksConsumption, TestFieldArtisanBench and gdlint. Chrome level-two Tailoring fixture `client/tmp/notebook-1797051549767/tailor-1797051581044-{tailoring,night,linen,spun,stock,reward,worn}.png` turned two flax and mint into linen and crafted the rare Ashwing chest with night reed. A second export reloaded it and verified revised symbols in `client/tmp/spindle-1797051758061/loom-1797051782894-{mining,sky,gear,plus}.png`.

- 5b4b6e4 persistent day, weather, shifts, Almanac and ten wildlife notes. `make validate-data`, `make test`, `make balance-sim`, `go test ./cmd/mill_preview -run 'TestAlmanac|TestFieldSaves|TestWorkshopServices'` and ten pack checks. Native and Chrome `client/tmp/stead/grid-{1797051397352,1797051353205,1797051381202,1797051245771,1797051293335}.jpg`. Records use safe plaza position and time. Weather overrides do not advance time.
- 39c1b0c slot zoom and stowing, ankle and knee articulation, gear construction, gloves and hoods. Mac and Web `client/tmp/gesture-1797049141506/kit-1797050322970/{finish-1797050889574,finish-field-1797050896337,finish-rear-1797050898570,frames-1797051169427-1797051229587,web-1797050785367-grid-1797050947194}.jpg`. STUDIO_MATRIX=all covered 2,430 swaps, 486 renders including synthetic race/class combinations and 60 close-ups. Small rings can be obscured by gloves. Gear, stride and motion headless tests passed. Updated panel launched at 18918.
- 9a4ed65 Brotli web exports and negotiation. TestWebAssetCompression, vet, lint and full Go suite. Inspected Chrome `client/tmp/breeze-1797051052406/windQA-1797051205178-{founder,spring,archer,entered,powers,vertical}.png` with 46,573,984 compressed body bytes for the three main files and 300 transfer bytes each on reload. See [measurements](EXPEDITION_WORLD_PACKS.md). Gzip and raw fallbacks retained.
- 857f2cf Chrome checkpoint replay, four regions, Keeper, shortcut, audio and mute checks. `client/tmp/atelier-1797042248734/browser-1797050894633-{quest,tide,keeper2,gates,coastmap}.png`. Live WebAudio mix at the shrines −24.1, −28.1 and −29.5 dBFS, silence on mute and −30.0 on resume.

- 857f2cf Fifth Crossing. Two fresh routes with `KITHLANDS_PILGRIMAGE=2048/crossing` and `7331/crossing` using `go test ./cmd/mill_preview -run '^TestPilgrimage$|TestCrossing' -v -count=1` resolved three witnesses and the three-phase toll guardian, 214–217 simulated seconds. Native `client/tmp/atelier-1797042248734/cross-1797050681.49016-{notes,fight,released}.png`.
- 5251624 packaged Apple Silicon Mac application. Local ad hoc signature verified using `codesign --verify --deep --strict client/tmp/Kithlands.app`. Metal launch, Pine Hunter creation, roster, three more regions and clean exit with a private QA profile. Native `client/tmp/release-1797050318357/native-1797050708112-sheet1797050781945.jpg`. 140 MB locally, no notarization or Intel test. Go vet, lint and full tests passed.

- 7e96cec nine workshop and nine hall layouts. 45 meshes and 195-model regional pack test. 27 old shop positions reloaded. Workshops and council approaches, native and Chrome `client/tmp/stead/grid-{1797050494662,1797050495947,1797050514717}.jpg`. Shared outer footprint retained.
- b3f5d44 rendered the actual starter homelands for creation and equipment, adjusted foreground lighting and a stone platform. Chrome `client/tmp/vista-1797050243989/galleryQA-1797050297082-{founder,look1..8,huntsman,equipped,close}.png`. Measured Web pack increased by 171,365 compressed bytes.
- 0dc7eaf revised silhouettes and movement for 27 creatures, including five crown fittings, moving jaws, ears and wings. Staged in-world poses, not full encounters. Native and Chrome `client/tmp/gesture-1797049141506/foes-1797049730414/{live-1797050051580-grid-1797050093675,hold-1797050206916-grid-1797050245132}.jpg`.
- 43e7581 eighteen investigations following council promises. Both 7331 Bonds routes passed with 29 reloads each. See [Pilgrimage](PILGRIMAGE.md) and Mac `client/tmp/atelier-1797042248734/vow-1797050127.36783-{evidence,recover,complete}.png`.
- 7894b58 nine level-two techniques. TestApprentice and full Go suite, both fieldwork simulations. Chrome `client/tmp/apprentices-1797049746539/rankproof-1797049777037-{bat,hover,hover2}.png` advanced Quickshot to Longshot from a fixture with 23 XP. Real creation and Powers guide `client/tmp/rankup-1797049824167/nextQA-1797049872354-{founder,spring,archer,powers,vertical}.png`.

- c1cca2e improved turns, casts, gathering, portable work props and raised deck contact. All 27 rigs in Chrome and Metal. Some party occlusion in Chrome. Native and web captures in `client/tmp/gesture-1797049141506/{native-1797049653736-all-1797049675897,job2-1797049378972-labor-1797049386023,web-1797049455772-grid-1797049575322}.jpg`. Up to 14 cm on supported decks only. Portable props can intersect walls.
- 486eaab introduced crafted preparations, four new specimens, compost, 14 recipes and five commissions. Two fresh fieldwork runs, including a cold reload and trade chain. See [Pilgrimage](PILGRIMAGE.md) and native `client/tmp/atelier-1797042248734/harvest-1797049640.21595-before.png`.
- 2b65e51 remembered compass options. TestPresentationPreferences, TestAllClassLessons and TestSurveyPerCompany passed. Chrome toggled clear background and hid party and objective. Pine Hunter could track enemies after reload, Mill Warden still locked. `client/tmp/bearing2-1797049524270/northOK-1797049551083-{filters,changed,trades,again}.png` and `southOK-1797049551736-again.png`. Transient fetch error during Mill Warden reload, persisted changes verified.
- 9243add provided the other six homelands with 24 new models. All 151 models passed archive validation. Mac and Chrome `client/tmp/stead/grid-{1797049537643,1797049512349,1797049543218}.jpg`.
- 49a0e16 doubled the exploration cycle and checked all six stereo movements on a running Mac mixer and live mute in Chrome. [Mix measurements](EXPEDITION_AUDIO.md). Godot audio suite passed. Preceding adb42be combined build opened in the browser panel at 18888 with clean save. Vet, lint, data, balance simulation, full Go suite passed there.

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

- [x] Fully redesigned, polished character creation experience.
- [x] All nine existing races with genuinely distinct anatomy, proportions, faces and cultural identities.
- [x] Multiple body types, faces, hairstyles, hair colors, skin tones, facial features and race-specific customization.
- [x] Rotatable, zoomable, animated character previews.
- [x] Actual class-appropriate clothing, armor and equipment.
- [x] Race-specific passive abilities and class restrictions.
- [x] Clear explanations of starting abilities and future unlocks.
- [x] All new characters begin at level one with basic equipment.
- [x] Persistent character appearance throughout gameplay.
- [x] Character selection, creation, management and multiple saves.

## 2. Advanced Equipment And Inventory

- [x] Complete equipment interface with an interactive 3D character.
- [x] Individually replaceable head, shoulders, chest, cloak, wrists, gloves, belt, legs, boots, main hand, off-hand, necklaces, rings and trinkets.
- [x] Physically different 3D models for cloth, leather, mail and plate armor.
- [x] Actual visible equipment changes on every race.
- [x] Remove underlying armor that conflicts with equipped items.
- [x] Class-specific equipment proficiency and restrictions.
- [x] Distinct equipment models across levels and rarity tiers.
- [x] Meaningful attributes, modifiers, affixes, set bonuses, enchantments, sockets and upgrades.
- [x] Item comparisons, tooltips, sorting, filtering, selling, salvaging, crafting and inventory management.
- [x] Meaningful equipment progression through quests, exploration, crafting, bosses and rare drops.

## 3. Character And Creature Visual Quality

- [ ] Push every model toward grounded, high-quality fantasy realism.
- [x] Improve anatomy, facial detail, hands, eyes, hair, proportions, clothing construction and material response.
- [ ] Replace simplistic geometry and visibly procedural shortcuts.
- [ ] Professionally detailed enemies, bosses, NPCs and wildlife.
- [x] Distinct creature silhouettes and elite variants.
- [ ] High-quality PBR materials, normal maps, roughness, lighting, shadows, environmental effects and surface detail.
- [ ] Consistent visual quality across every playable race, equipment category and environment.

## 4. Animation And Movement

- [ ] Natural skeletal animation with convincing weight and timing.
- [ ] Class-specific idle, walking, running, turning, combat, casting, healing, gathering and crafting animations.
- [ ] Appropriate animations for each equipment category.
- [ ] Foot placement, terrain adaptation and smooth transitions.
- [x] Animated clothing, capes, hair and accessories.
- [ ] Eliminate visible clipping and floating equipment.
- [ ] Creature-specific movement, attacks, reactions and deaths.
- [ ] Movement paths, responsive controls and intelligent navigation.
- [ ] Smooth party following, formations and individual positioning.

## 5. Real-Time Combat And Class Progression

- [x] Responsive real-time combat with automatic engagement when enemies enter appropriate ranges.
- [x] Clear enemy selection, targeting indicators and movement paths.
- [x] Polished action bars, cooldown animations, resource bars, status effects and keyboard shortcuts.
- [x] Distinct tank, healer, ranged DPS, melee DPS and hybrid roles.
- [x] Meaningfully different class mechanics and playstyles.
- [x] Basic starting abilities with earned progression.
- [x] Unlock advanced spells, area attacks and combinations as characters level and form parties.
- [x] Talent trees, specialization choices and meaningful builds.
- [x] Enemy abilities, telegraphs, interrupts, bosses, threat, positioning and tactical encounters.
- [ ] Balanced solo and party combat with satisfying feedback.

## 6. Party And Character Management

- [x] Recruit additional playable characters through their own completed starter campaigns.
- [x] Persistent roster and individual character progression.
- [x] Individual equipment, inventories, skills and talents.
- [x] Party composition, formation and leadership controls.
- [x] Intelligent tank, healer and damage-dealer behavior.
- [x] Configurable companion tactics and targeting priorities.
- [x] Ability to issue individual orders or control the entire party.
- [x] Challenging encounters that reward coordinated parties.

## 7. Large, Diverse And Living Worlds

- [ ] Expand all nine starter homelands into substantial, explorable, culturally distinct regions.
- [ ] Unique architecture, settlements, vegetation, terrain, creatures, professions, resources and environmental stories.
- [ ] Particularly distinctive volcanic, underwater, ancient forest, dwarven, elven, human and other racial environments.
- [ ] Connected wilderness, roads, caves, ruins, settlements, mountains, rivers and hidden locations.
- [x] Enterable buildings and detailed interiors.
- [ ] Living settlements with merchants, trainers, quest givers, residents, schedules, activities and wildlife.
- [x] Day/night cycles, weather and atmospheric effects.
- [x] Environmental storytelling, secrets and exploration rewards.
- [x] Substantial world expansion beyond the existing starter areas.
- [ ] Avoid repetitive layouts and empty decorative environments.

## 8. Quests, Campaigns And Dungeons

- [x] Complete and substantial starter campaign for every race.
- [x] Distinct racial storylines, societies, conflicts and characters.
- [ ] Main storyline, side quests, optional discoveries and interconnected regional quest chains.
- [x] Quest tracking, journals, objectives and map integration.
- [x] Authored dungeons with controlled procedural variation.
- [x] Multiple dungeon environments, layouts, puzzles and bosses.
- [x] Elite encounters, rare creatures and meaningful treasure.
- [x] Repeatable activities and increasingly difficult content.
- [ ] Enough finished content for multiple hours of meaningful play.

## 9. Professions, Gathering And Economy

- [ ] Deep gathering, farming, mining, fishing, herbalism, blacksmithing, leatherworking, tailoring, alchemy, cooking and enchanting systems.
- [x] Profession progression, recipes, specialties and unlocks.
- [x] Visible gathering animations and recognizable resource models.
- [x] Resource nodes that can be discovered visually.
- [x] Profession-based optional resource tracking.
- [x] Farming plots, planting, growth, harvesting and processing.
- [x] Meaningful crafting chains and equipment creation.
- [ ] Merchants, trading, pricing and a balanced economy.
- [x] Rare materials and valuable exploration rewards.

## 10. User Interface And Quality Of Life

- [ ] Cohesive, attractive fantasy interface throughout the game.
- [ ] Polished HUD, action bars, inventory, equipment screen, quest journal, crafting interfaces, character sheets, party controls and settings.
- [x] Circular minimap with adjustable transparency and scale.
- [ ] Attractive, legible map icons and directional indicators.
- [x] Optional quest tracking, party tracking and resource tracking.
- [x] Enemy tracking restricted to appropriate abilities or classes.
- [x] Remove unnecessary permanent labels and visual clutter.
- [ ] Responsive desktop and tablet layouts.
- [x] Configurable graphics, audio, controls and accessibility.
- [ ] Clear onboarding and a complete fresh-game experience.

## 11. Audio And Immersion

- [x] Original or appropriately licensed environmental ambience.
- [x] Regional soundscapes, weather, wildlife and settlement sounds.
- [x] Distinct movement, equipment, ability, crafting and UI sounds.
- [x] Adaptive fantasy music for exploration, combat and bosses.
- [x] Audio controls and polished transitions.

## 12. Performance, Compression And World Streaming

- [x] Research and implement established industry practices for high-detail, low-size games.
- [ ] Optimize meshes, texture sizes, materials, geometry, draw calls and memory consumption.
- [ ] Use texture compression, normal-map baking, shared assets, instancing, LODs and appropriate visibility culling.
- [x] Implement genuine on-demand region and asset loading.
- [x] Separate downloadable world packs and efficient caching.
- [x] Avoid downloading the entire world at initial startup.
- [x] Preserve high-quality native Mac rendering.
- [x] Maintain a playable browser version wherever practical.
- [ ] Support Android and tablet compatibility where feasible.
- [x] Measure frame rate, loading times, download size and memory.
- [x] Prioritize visual quality on desktop when platform compromises are necessary.

## 13. Engineering And Production Quality

- [x] Preserve authoritative Go gameplay and save systems.
- [ ] Preserve data-driven content and existing working features.
- [x] Maintain compatibility with existing saves through migrations.
- [x] Keep the game fully playable without paid services or an LLM.
- [x] Build reusable Blender and Godot asset production pipelines.
- [ ] Research and use appropriate free AI-assisted modeling, texturing, rigging and animation tools.
- [ ] Maintain original game assets and recognizable artistic identity.
- [ ] Document asset generation, architecture and development tools.

## 14. Continuous Playtesting And Execution

- [x] Use multiple parallel sub-agents throughout the project.
- [x] Assign independent agents to art, animation, environments, combat, equipment, progression, interface and optimization.
- [x] Maintain a persistent implementation checklist covering every requirement in this goal.
- [x] Regularly launch and actually play the game.
- [x] Capture and visually inspect screenshots and animation sequences at normal gameplay distance and close-up.
- [x] Test every race, class combination and equipment category.
- [x] Test character creation through progression, recruitment, crafting, dungeons, saving and reloading.
- [x] Run automated tests, data validation, balance simulations and performance checks.
- [ ] Fix regressions, clipping, broken interactions and visual inconsistencies as they are discovered.
- [x] Commit and push coherent, verified milestones.
- [x] Keep the newest stable playable build available in the browser panel for review and annotation.
