# Expedition production ledger

## December 20 · Changing targets during pickup

If you hold the collection button on a wolf and move toward a bat, the button now updates to the bat but ignores the old click. Hiding the button or briefly changing targets also cancels the press. The keyboard shortcut still follows the current target.

In [Chrome before and after](proofs/expedition-pickup-Kuii8NHF/release.webp), the top row shows the old button taking 7 gold from the bat on release. The bottom row shows both drops still available. A [new click](proofs/expedition-pickup-Kuii8NHF/fresh.webp) collected exactly 7 gold and left the wolf’s gold and item. Reproduced with expedition-loot.mjs --click-loot --moving-prompt. The old code also failed six headless mouse and touch checks. The updated field_loot_select_test.gd, field_loot_window_test.gd, field_loot_order_test.gd and field_loot_pose_test.gd passed.

## December 20 · Sharp turns on landing

A mounted rider used to twist a planted foot when turning sharply on landing. The mount now slows its turn as the front feet reach the ground and takes a short recovery step when a leg runs out of reach. The movement command still takes effect immediately.

[Riverfolk Bay](proofs/expedition-yaw-UqDuLc4k/landing.mp4) shows a side view of a right-button turn, a rear view of a sidestep and the normal play camera, from left to right. [Elder Groveback](proofs/expedition-yaw-UqDuLc4k/groveback.mp4) turns beside the fountain. The original is above the revision. Both videos repeat the landing at one-third speed. The fountain partly obscures the Groveback’s feet. Chrome input arrived 943–977 ms after Space, and the sidesteps started in different positions. Use these recordings to judge the motion and the [controlled runs](proofs/expedition-yaw-UqDuLc4k/turns.csv) for measurements.

In field_jump_test.gd --yaw-landings, all nine mounts turned 90 degrees on touchdown and reversed 150 ms after touchdown in separate tests, in each direction at 30, 60 and 120 Hz. All 108 sharp turns exceeded 0.08 m/s of planted slide before the fix. All passed afterward, as did the 18 W+D and E controls at 60 Hz. Worst planted slide fell from 16.054 to 0.012 m/s. Peak foot speed including swing fell from 38.652 to 23.985 m/s, still fast in an abrupt reversal. The CSV uses m/s for slide and peak, metres for joint displacement and seat error, seconds for the longest unsupported interval, and radians for early turn and final heading error. Every mount planted all four feet during recovery.

Also passed --steer-landings, --landing-stops and --brake-turn headlessly. Chrome expedition-mount.mjs --motion-strip runs covered --landing-turn at both distances and --landing-strafe up close, including purchase, dismount, reload and remount. Native rendering still needs a visual check.

## December 20 · Switching during an ability press

Build b4270f21 is available on port 19728 and in the [Mac app](../client/tmp/expedition-22061/Kithlands.app). Checked the served pack, unchanged player save, signature, isolated headless character creation, arrival and shutdown.

Pressing slot 9 on touch, switching to a new leader before releasing, and then lifting the finger used to send an order for the incoming hero. The HUD now discards the old press and closes stale details. A fresh tap still works immediately. In headless Chrome the original failed expedition-party-battle.mjs --heritage --touch --overlap. The revised version passed with and without --overlap. With delayed responses, neither switch sent a stale order and the [fresh taps](proofs/expedition-handoff-Glox3zqP/taps.webp) each cast once. Holding a skill on landscape touch now lets its description fit beside the joystick [without covering Alden](proofs/expedition-handoff-Glox3zqP/compare.webp). Inspected at 960 × 600, 1024 × 768, 840 × 1020 and 768 × 1024. No inspection sent a cast. Headless field_action_tip_test.gd and party_lesson_test.gd passed.

## December 20 · Temporary Mac builds

Build 4f77405f was tested on port 19728 and in the local Mac app. Verified the served pack and unchanged development save, ad hoc signature, headless arrival and shutdown. For a disposable QA app, set `FIELD_TEMP_APP=1` and choose a fresh `FIELD_PORT` for `bash scripts/expedition.command app`. Standard app builds and Developer ID releases stay unmanaged. Cleanup keeps two recent inactive Mac builds and a separate browser rollback, skips running and modified folders, and waits an hour before retiring older marked exports. Verified the marker on the 152 MiB app. Eight storage tests passed. Retired five superseded local apps with matching ad hoc signatures and export logs. Preserved the previous app and browser build.

## December 20 · Reading basalt in shadow

[Ashfall columns and vent](proofs/expedition-ash-GIvU2KQB/stone.webp), previous left and revised right. Cool light picks out upward-facing ridges while ash settles on exposed surfaces. The material reuses the packed rock texture and is restricted to HotBasalt and Caldera. The same 147 × 138 patch at (489, 134) in rook-coast04 went from 6.48 to 14.80 mean gray, with standard deviation rising from 1.18 to 7.15 on a 0–255 scale. All 34 camera positions matched the baseline. Chrome measured 59.9 FPS in the short basalt view on both runs with 75 draw calls. The vent went from 60.1 to 60.0 FPS with 81 calls. These short captures do not establish sustained frame rates. Headless botany, exterior and terrain checks covered material isolation, 27 roofs and 291,741 floor and slope samples across nine origins. Native image review remains open.

## December 20 · Matching coastal camera positions

Two independent headless Chrome launches matched all 34 views at 1280 × 720. Inspected [HUD and clear arrivals](proofs/expedition-poses-qhdSKHB7/arrival.webp), [formation views on both runs](proofs/expedition-poses-qhdSKHB7/geology.webp) and [27 frames from the second pass](proofs/expedition-poses-qhdSKHB7/arcs.webp). Animated smoke and lava vary between runs. The three basalt faces nearest the hot pool still lose surface detail in shadow. FIELD_PROFILE=1 built the private export. FIELD_COAST_MOTION=1 FIELD_RETURNING=1 captured each camera after the preceding screenshot completed. Run `node client/e2e/expedition-benchmark.mjs --compare-geology docs/proofs/expedition-poses-qhdSKHB7/first.json docs/proofs/expedition-poses-qhdSKHB7/returning.json` to compare logged positions, rotations, lens, viewport and HUD. The second input can also be the console log from a Metal Forward+ run with FIELD_BENCHMARK=1 and FIELD_COAST_MOTION=1. Native captures and GPU timing remain pending.

## December 20 · Compare classes on touchscreens

Each row shows the actual starting stats followed by differences against the selected class. [Pine Hunter selected](proofs/expedition-deltas-s1NLme2C/hunter.webp) and [five dwarf classes](proofs/expedition-deltas-s1NLme2C/dwarf.webp) show changes in HP, power, armor and reach. The accessibility labels announce the comparison. Checked 124 class pairings against the available widths and ran field_class_picker_test.gd. Headless Chrome expedition-headwear.mjs --compare passed at 1280 × 720 and with --touch at 840 × 1020, including switching classes, creating a single hunter, saving and resuming.

## December 20 · Camera and paving release

Build ba86c10f was tested on port 19728. The served pack matched the local export and the player save was byte-identical before and after the restart. The keyboard hybrid drill passed in headless Chrome with Reduced Motion. The 152 MB local Mac build passed strict signature verification, creation, arrival and shutdown with a temporary home. This checks startup without a visible native window. The matched Metal comparison remains open.

## December 20 · Trader foot placement at paving seams

[Alden](proofs/expedition-ridges-88cb4ZVB/alden.webp) and [Oren](proofs/expedition-ridges-88cb4ZVB/oren.webp) in headless Chrome, original left and revision right. The rows show arrival, turning and planting on a 45 mm ridge. The previous heel and toe checks missed raised paving under the middle of the foot. The new checks use 33 positions along each planted sole. The largest measured error outside active pivots was 2.6 mm over 216 seam cases at 30, 60 and 120 Hz. The full headless field_civic_test.gd passed 54 fittings, 162 conversations, greetings, nine night shifts and ten flocks.

## December 20 · Portrait healer handoffs

In the Iron Steward fight the close lens used to leave the target offscreen after switching from Kest to Alden with Reduced Motion. [Healer at 6.2 m](proofs/expedition-framing-2oHkK0bO/hold.webp) and [side view](proofs/expedition-framing-2oHkK0bO/turn0.webp) show the original on the left and the correction on the right. A distance-based minimum keeps the exchange in view without steering the camera. Hiding the HUD restores the chosen close lens. Portrait fights clear XP and journal shortcuts but retain wave progress. Headless field_ranged_camera.gd passed four angles per motion mode and checked the return of exploration controls. field_reticle_test.gd passed. Headless Chrome at 768 × 1024 passed expedition-party-battle.mjs --hybrids --tall --reduced with all three signatures and touch handoffs.

## December 20 · December 20 build verification

Build af03c5ce was tested on port 19728 and in the local Mac app. The browser game pack matched the export and the development save matched the pre-deployment copy. The 153 MiB ad hoc signed arm64 app passed signature verification and a headless launch through creation, arrival and shutdown with an isolated home. Go vet passed for the preview server. The first `make test` hit its 25-minute timeout during the return voyage after pauses for other jobs. An uninterrupted `GOMAXPROCS=1 nice -n 19 go test -timeout=45m ./...` from server passed all 22 tested packages, including mill_preview in 1,466 seconds. The visible Metal comparison and physical tablet checks remain outstanding.

## December 20 · Swifts in flight

[Alden, Kest and Sol in Chrome](proofs/expedition-swifts-Pg3YlbcE/turns.webp) show the same two-second turn at three courts. Swifts now bank inward with the turn and pitch with the vertical speed. The lead bird’s inward lean varied from 14.4 to 22.2 degrees across seven samples. I inspected all 21 swift frames from the extended flight benchmark. Headless field_civic_test.gd -- --flight checked the heading against the direction of travel, lean against measured lateral acceleration and level posture at rest. Motion review for the other animal families remains open.

## December 20 · Matching Blender rebuilds

The rebuild script now removes the private copy when every generated GLB matches. Use `--keep` to retain it. Mismatches and errors leave the output for inspection. Seven storage tests passed. Blender re-created region_origins byte for byte and the scratch directory disappeared. A separate cleanup retired 33 old art checks, 22 staging directories and 15 verified ad hoc Mac copies in the linked worktree. Their allocated blocks totaled 5,109,542,912 bytes before removal, excluding linked and active builds. Actual free space depends on volume sharing and snapshots.

## December 20 · Healer damage during warnings

At zero percent automatic healing, the healer no longer waits through an incoming blast for a heal the profile forbids. TestProfileHealerDamageHandoff returns control to the tank and verifies an attack 0.8 seconds before impact, with separate checks for mana, threat and support-only orders. TestProfileHealerAttackWindow still reserves the turn for healing at 100 percent. The focused profile, quest supply and guild tests passed.

## December 20 · Compare before selecting

Hover or focus another class with the keyboard on a wide display. [Alden keeps his mail and sword](proofs/expedition-reed-Lv2DBqB7/classes.webp) while the class panel compares the hunter’s bow, leather armor, stat changes and Quickshot. [Three alternatives to the hunter](proofs/expedition-reed-Lv2DBqB7/other.webp) show signed changes in the reverse direction. The first version obscured the model with a tooltip. Inspected the replacement in both the hero and Compare views in headless Chrome. Measured all 124 ordered pairings from the server roster against the 338-pixel width in Godot. Headless field_class_picker_test.gd passed. Portrait keeps the side-by-side Compare controls.

## December 20 · Quest supplies at turn-in

[Tess at the archive handoff](proofs/expedition-reed-Lv2DBqB7/handoff.webp) explains the last reed is also promised to Night of the Lanterns. The warning clears after payment. A saved Vara party in headless Chrome confirmed once and collected the reward. Focused Go tests covered all eight material overlaps with wilderness routes, including Oren’s choice of keepsake, exact and spare stock, changed inventory and duplicate payment. Tess’s patch now checks both Kest’s and Vara’s flax. Headless quest_sheet_test.gd passed.

## December 20 · Workshop quest supplies

[Vale paper mill](proofs/expedition-paper-9SUG6bcO/fern.webp) shows who needs your supplies and how much you will have left. The server checks the current quote before processing or exporting. The browser run canceled with three ferns, then confirmed exactly one shift and left two. The 45-second cooldown began after confirmation. Headless field_trade_test.gd passed primary and alternate review, cancellation, changed stock and surplus paths. Go race tests covered Mira’s ferns, a reed export, blocked work and stale or repeated confirmations.

## December 20 · Glasshouse rib nursery

The [same close pass before and after](proofs/expedition-nursery-Bl57dW29/pearls.webp) shows the nine suspended pearls with bronze supports and smooth whale ribs. Only fennVista changed across 281 meshes. Its triangle count rose from 2,708 to 12,308. A second background Blender build produced identical bytes. The Glasshouse pack grew from 1,212,371 to 1,296,818 bytes. At the atoll, headless Chrome recorded 169 draw calls in both runs and 18.5 versus 18.4 ms p95. These short samples do not establish a performance gain. Inspected all 27 coast and vent frames and [the matched arrivals](proofs/expedition-nursery-Bl57dW29/views.webp) in Chrome at 1280×720. A 900 ms capture delay exceeded the old 600 ms wait. Both HUD pairs passed camera, projection and visibility checks with the new acknowledgement. Native Metal comparison remains open.

## December 20 · Preserving quest ingredients at homeland benches

Breadboat curing at the Millstone oven previously spent one of two flax needed for Cloth for the ferryman without warning. [Desktop](proofs/expedition-cloth-4ZJKvmyv/desktop.webp) and [portrait touch emulation](proofs/expedition-cloth-4ZJKvmyv/portrait.webp) show the review, cancellation with both materials unchanged, and one confirmed River hide. Each run issued only the confirmed craft. The server now uses the ordinary batch review for local methods and rare calls, rechecking inventory and claims at the current station. The regression test failed before the fix. It now covers a direct attempt, spare materials, stale and repeated confirmations. Regional techniques, guild lots, quarry and hunt tests, focused race tests and field vet passed.

## December 20 · Private Mac staging

Exporting the local Mac app now leaves the signed application and compile log. The temporary Godot project had used 212 MiB per build. Both a rejected export with a pre-existing sibling directory and a successful export cleared their private copies. The 153 MiB app from export 22035 passed deep signature verification and headless creation, arrival, reload and shutdown. Browser export 22037 passed the Chrome `--target-turn --walk` run. Six storage tests and shell syntax checks passed. No Metal frames or public notarization were tested.

## December 20 · Steering after a target glance

[Chrome movement sequence](proofs/expedition-course-KrtL7EoS/steer.webp) from left to right with W held, End, left bracket and right bracket. Top row runs with standard motion, bottom walks with Shift and reduced motion. The previous running build eased back to the original course after the first manual turn. Holding Shift also changed the bracket key codes to braces. The corrected build keeps the travel direction during End and takes the new heading on a manual turn unless free look is active. The final two movement samples differ by 0.14 radians after 700 ms each. `node client/e2e/expedition-turn.mjs PORT --target-turn` and the `--walk --reduced` variant create their own disposable Rook party. Both passed alongside headless projected picking, the scout and Tab tests, field vet and Prettier.

## December 19 · Resume the chosen chapter

[Alden after reloading three unfinished tasks](proofs/expedition-resume-QQnoWVPA/chapter.webp). Roster → Alden → Resume story was the only command in Chrome. The saved objective, arrival and tracker agree on the Sluice Bat. Before the fix a tracked errand displaced the chapter across all nine stories. After explicitly choosing a chapter, the main story has guidance, the Vale pin is intact and the saved errand and companion can each be resumed from camp. Checkpoint, guide, unfinished errand, solo hero and homeland quarry tests and field vet passed.

## December 19 · Stopping on the landing frame

[Moving Bay in Chrome](proofs/expedition-braking-qyUuTSb6/landing.mp4) at speed and in slow motion. The previous build is above the correction, with profile, rear three-quarter and gameplay views from left to right. Each run used the same stable route and released W 940–952 ms after Space. Frame gaps were at most 34 ms. Arrival positions differ with input timing, so use these for pose review only. All six purchases, rides, dismounts and reloads passed. Reproduce with `--motion-strip --landing-stop`, adding `--close` and optionally `--profile`.

In the exact-frame Godot test, the lowest forefoot could remain 60.4 mm above the floor. Of the 27 combinations of nine steeds and three rates, 24 failed. Grounding the support foot on every stop made delayed stops snap at 120 Hz. Limiting this change to the transition out of flight fixed both. `--landing-stops --walk-landings --steer-landings` passed with steady and variable intervals, both slopes of each homeland grade, standing, forward, backward and lateral stops. In the first 70 ms the support gap rounded to 0.0000 m, peak foot speed was 5.81 m/s and slide at most 0.005 m/s. Native motion comparisons remain open.

## December 19 · Returning for a fallen quarry

[Same untracked visit in Chrome](proofs/expedition-trophy-OKGovRYW/arrival.webp) through Roster → Homelands → Visit homeland. Correcting the notification alone still left the bakery on the arrival card. Both now direct Alden to recover Hush membrane from Miller’s Ghost, with no auto-loot or movement. The only action was story:visit:alden. The original arrival assertion failed for all nine regions. The corrected hunt, homeland and regional technique tests and field vet passed, including a reload, a separate Vale pin, an explicit return and a subsequent manual pickup.

## December 19 · Following a local hunt recipe

At the Millstone oven, [before learning](proofs/expedition-oven-kqNiwJIc/recipe-441.webp) and [after learning](proofs/expedition-oven-kqNiwJIc/recipe-442.webp), the missing River hide links to Breadboat curing alongside the ordinary recipe. [Portrait Chrome at 720 × 1280](proofs/expedition-oven-kqNiwJIc/touch.webp) followed the link to the Ferry Winch clue and tapped back to the filtered Here list with ghost and Call Miller’s Ghost restored. [Desktop keyboard run](proofs/expedition-oven-kqNiwJIc/navigation.webp) checked selection, arrows, Tab, reverse Tab and a second search after no results. The first Chrome pass opened Equipment while typing logging. A typed-key regression reproduced the failure and keeping the empty search in edit mode fixed it. Neither final run issued a game action. Bag navigation, tracking, trade review, cache lessons, journal, focused hunt and regional technique tests, data validation, balance simulation and field vet passed. The regional check covers one local ingredient per hunt across nine homelands. Browser touch emulation does not test the tablet keyboard.

## December 19 · Continuous mounted landing views

[Nightfin, Groveback and Moonclaw in Chrome](proofs/expedition-flight-S7MpCV85/landing.mp4) from left to right. The first 1.3 seconds after Space play at normal speed, then at one-third speed with a short hold between runs. Each recording had 109 frames. The largest interval during the comparison was 17 ms. These are capture intervals, not a performance measurement. All three reach with the front legs, land front first and compress before rising. Nightfin stays in the air longest. Inspected the reaches and recovery in profile. Each run also passed purchase, dismount, reload and remount. Use `KITHLANDS_RIDER=fenn node client/e2e/expedition-mount.mjs 22021 --motion-strip --close --profile` and repeat with oren and sol. Frame times are logged in milliseconds relative to Space. The capture rejects gaps over 100 ms through 1.3 seconds. Native and moving comparisons remain open.

## December 19 · Three unusual steeds at rest and in flight

Inspected standing jumps in profile for [Sol and Moonclaw](proofs/expedition-saddle-ohm1wKav/sol.webp), [Fenn and Nightfin](proofs/expedition-saddle-ohm1wKav/fenn.webp) and [Oren and Groveback](proofs/expedition-saddle-ohm1wKav/oren.webp). In Chrome run `KITHLANDS_RIDER=sol node client/e2e/expedition-mount.mjs 22021 --standing-jump --close --profile`, then repeat with fenn and oren. Each rider paid 100 gold, jumped without drifting, rode, dismounted, reloaded the save and mounted again. Nightfin extended its front paws before contact. Groveback’s shell cleared the paving. Moonclaw’s curled tail obscures part of Sol’s shoulder in this view. Checking 706 sickle vertices in 900 uneven frames gave at least 0.89 rig units to the nearest head, shoulder or mantle joint. This measures joint clearance only. Individual screen captures sometimes skip the reach phase, so keep the continuous motion check open.

## December 19 · Rider contact during uneven frames

`godot --headless --path godot --script "$PWD/scripts/field_jump_test.gd" -- --contacts-only` passed 72 cases. The 18 new runs use each mount’s default rider build with two repeating sequences averaging 60 Hz, including individual frames of 33 or 50 ms. Through standing and running jumps, turns, walks and grades, maximum hand, boot and seat anchor errors in those 18 runs were 0.047, 0.031 and 0.032 mm respectively. Rise speed now uses the actual frame length in the check. These are rig measurements. They do not establish how clothing, tack or limb silhouettes look in motion.

## December 19 · Mac and browser at 24a499d4

Built the 152 MiB local arm64 app with `FIELD_PORT=22022 GOMAXPROCS=1 nice -n 19 bash scripts/expedition.command app`. `codesign --verify --deep --strict` and two headless launches passed with separate temporary homes, including one after deleting export staging. The preview on 19728 matched the exported web package byte for byte. `go vet ./cmd/mill_preview` passed from server. The full `make test` run passed 22 packages, including mill_preview in 1321.859 seconds. `godot --headless --path godot --script "$PWD/scripts/field_civic_test.gd"` passed 162 conversation checks across 54 fittings with maximum aim error 0.0612 radians. Metal visuals and frame rates still need a windowed run.

## December 19 · Movement help after rebinding

[Q before and after assigning Crescent, updated field guide and touch journal](proofs/expedition-controls-iQFqCSnd/strafe.webp). In Chrome, opening F9 and choosing Action keys showed Strafe left. Saving Q for Crescent changed the field guide to explain right mouse plus A/D. Verified the saved slot in a disposable profile and inspected the portrait journal without keyboard labels. Headless `field_action_keys_test.gd` and `field_journal_test.gd` passed with Godot 4.7.2. Arrow and pointer presets no longer suggest WASD in the first steps.

## December 19 · Returning to camp for Crownwater

[Desktop](proofs/expedition-return-yfzbmfmD/camp.webp) and [portrait touch](proofs/expedition-return-yfzbmfmD/portrait.webp) in Chrome with an accepted rescue, Hoard of the lost watch pinned and the party at the market. The Rescue tab now keeps Cancel trip separate from Pin quest. Pinning switched guidance to Crownwater. Show on map pointed 28 m east to camp without sending a movement or departure command. Unpin and pin again also worked on desktop. Verified with `godot --headless --path godot --script "$PWD/scripts/field_journal_test.gd"` and `go test ./cmd/mill_preview -run '^TestFrontier(Booking|ResumeWithoutBooking)$' -count=1` from server.

## December 19 · Touch camera controls

[Tap Zoom, hold and release, turn, pinch and return](proofs/expedition-camera-ohbAAsfq/back.webp) in portrait Chrome at 720×1280. A tap or Escape returns to the field. Combat restores the controls automatically. Inspected both exits and desktop H twice at 1087×843. The leader stayed at (−33, −3.2) with no gameplay actions or script errors. The three-member mount fixture passed `godot --headless --path godot --script "$PWD/scripts/field_travel_camera_test.gd"` against a disposable field host. Physical touch hardware still needs checking.

## December 19 · Why Ride is unavailable

[F4 in desktop Chrome](proofs/expedition-ride-PluU1k8M/403.webp) and [the Ride button in portrait touch Chrome](proofs/expedition-ride-PluU1k8M/405.webp) both showed the server’s clearance warning at the lodge. Both runs started with the bay owned, sent no mount request against the building and cleared the message when Alden stepped away. The next press sent exactly one mount:ride:alden and the rider and Dismount button appeared. Before this change touch could not activate the disabled button, and the reason was available only on hover.

## December 19 · Two linked dungeon patrols

At the [Copper Loom](proofs/expedition-route-vcca96PT/loom.webp), sidestep the bat to stun it for 1.6 seconds. In the [Flooded Cloister](proofs/expedition-route-vcca96PT/cloister.webp), dodge or guard the jelly splash to prevent the wider acid ring. Both openings use existing patrols, authored levels and health. TestCopperLoomDive and TestFloodedCloisterSplash reload during the warning and check a hit, a dodge, and for acid a block and a late escape. The BellReturn, FieldCampaign, FieldVaultPacks and LanternRuins tests, data validation and balance simulation passed. Inspected desktop and portrait WebGL with isolated saves. [Paired runs](proofs/expedition-route-vcca96PT/pairs.csv) used temporary combat-entry and exit logging in runCampaignSeed up to the Silent Door for three seeds. The leader’s active rotation checks counters on its own target. Damage received rose from 15.5 to 25.5 on average across the six active pulls. With only leader basics, damage fell at the Loom and increased at the Cloister. These are different paths through the same layout, not identical party states.

## December 19 · Manual loot through the third contracts

[Seed 19073](proofs/expedition-route-vcca96PT/manual.txt) on 7477d55b reached home at level 15 with all nine origin stories, the first pledge path, Vale tasks, wilderness caches, cooperatives, Black Flood and three contracts per hero. The server driver covered 721 encounters in 147,935 ticks with one down, 655 local quest approaches and 46 save checks. The largest save was 319,820 bytes. Reproduce from server with `KITHLANDS_PILGRIMAGE=19073/grand KITHLANDS_PILGRIMAGE_LOOT=manual go test ./cmd/mill_preview -timeout 65m -run '^TestPilgrimage$' -v -count=1`. The driver issued a pickup command for each selected pile and left others behind. A separate [matched boss comparison](proofs/expedition-route-vcca96PT/choices.csv) used TestCampaignBossChoices with its seed list temporarily set to 19073. With companions acting normally and only basic attacks from the leader, one hero fell at the Queen and the team wiped at Vesper. Decisions every 0.9 or 1.5 seconds with active counters cleared both fights without losses. Both tests preceded the changes to the Copper Loom and Flooded Cloister.

## December 19 · Approaching a quest giver

[Touch](proofs/expedition-approach-7ko21Utw/392.webp) and [mouse](proofs/expedition-approach-7ko21Utw/393.webp) in Chrome at 1280 × 800 both showed “Move closer to talk to Warden Elin” at 5 m. No movement or dialogue request went to the server until the player chose a spot to walk to and tapped again. The prompt cleared in range. The earlier reward card appeared briefly in the browser and obscured the quest marker. Range warnings and site hints now leave the loot receipt alone. The headless field_finds_test.gd checks that a live receipt survives an approach and that arriving cannot clear a newer message.

## December 19 · Back on Android

The old debug APK exited to Android Home from Compare. With automatic quit disabled, the emulator also delivered more than one request in a single frame. Kithlands now sends one cancellation through the active controls per frame. A clean API 36 ARM64 emulator at 1280 × 800 returned from Compare and Explore Homeland to the same Pine Hunter. [Two Back presses](proofs/expedition-tablet-ZTUxHvb8/menus.webp) went from Settings to saved adventures and then to creation. After starting The First Watch, Back closed [Bags](proofs/expedition-tablet-ZTUxHvb8/bags.webp) and left [Elin’s offer](proofs/expedition-tablet-ZTUxHvb8/offer.webp) unaccepted. The first region took over a minute to appear with Guest ANGLE under concurrent host load. Taps on Elin at 5 m did not elicit a visible reaction. After walking closer, tapping her opened the offer. See the [debug package and paired host](EXPEDITION_ANDROID.md#install-the-december-19-build-over-usb). Physical hardware remains unverified.

## December 19 · The first mounted step

The walk test now measures each supporting foot from rest until its first lift. The old test skipped a second and missed up to 35.8 cm of drift. Starting the walk with the resting contacts planted kept the largest displacement at 0.10 mm in the logged samples. Nine mounts walked at 0.72 and 1.47 m/s at 30, 60 and 120 Hz. The 2.5 m/s transition checks and the full headless field_jump_test.gd suite also passed. Chrome WebGL comparisons show the old gait at left and the revised gait at right, at rest, 117 ms and 450 ms at 1.47 m/s. See the [bay](proofs/expedition-first-step-wDSCbUSe/step-0.webp), [ram](proofs/expedition-first-step-wDSCbUSe/step-6.webp) and [drake](proofs/expedition-first-step-wDSCbUSe/step-12.webp). These start checks cover straight, level walking.

## December 19 · Linn and the optional replay

After an early victory against the Queen, taking a replay before A chord of brass could send the player to fight a guard in Choir Loft instead of recording the bell inspection. Both routes failed TestBellCampaignDuringReplay before the fix. Pending campaign inspections now take priority once per bell. After reloading, both routes allowed the hand-in and retained the untuned replay and its next objective. The Bell, Vault, WatchChest and Revisit test groups passed.

## December 19 · Leaving a creator panel

[Desktop save menu and comparison](proofs/expedition-back-MOqROLkl/menu.webp) show two separate Escape presses. [Portrait homeland and appearance](proofs/expedition-back-MOqROLkl/back.webp) show the return to classes and races. Both Chrome runs returned from armor zoom and created Rowan exactly once as a level 1 Pine Hunter with appearance 100000. The headless field_class_picker_test.gd checks focus and panel state. The creator handles cancellation after focused controls and the save menu.

## December 19 · Testing the packaged Mac game without a window

Built with FIELD_PORT=22013 GOMAXPROCS=1 nice -n 19 bash scripts/expedition.command app and verified with codesign --verify --deep --strict. The 152 MiB local arm64 app passed two runs of Contents/MacOS/Kithlands --headless and go vet ./cmd/mill_preview passed. The second run used a temporary home with existing desktop.json and desktop.log placeholders plus conflicting film, proof, practice and profiling options. Both placeholders were unchanged, no desktop lock was created in that home, and the temporary profile directory was empty afterward. The launcher checks the creator, first level, story identity, successful shutdown and reload of the saved founder. This does not measure frame time, render pixels or verify sound.

## December 19 · Thirty browser travel circuits

[All 270 arrivals](proofs/expedition-circuits-jTH1Q5Mi/travel.csv) on d1950c78 completed in headless Chrome at 1280 × 720 with no orphaned nodes or distant enemies. The first circuit had a median time of 1,043 ms to the first destination frame. Across the remaining 261 visits the median was 637 ms, the 95th percentile 705 ms and the maximum 715 ms. Each homeland returned to exactly its own texture and buffer totals on circuits 2–30. Sol’s resource count rose from 1,159 to 1,167 by circuit 21 and stayed there. Objects varied from 14,950 to 14,960 over the last ten circuits.

At Sol, Chrome renderer resident memory ranged from 1,049.4 to 1,060.5 MiB and ended at 1,053.1 MiB. Over the last ten circuits the renderer range was 1,051.8–1,053.1 MiB and the GPU process range was 678.5–679.9 MiB. Do not add these measurements together because they can include the same pages. Run FIELD_PROFILE=1 FIELD_PORT=22011 nice -n 19 bash scripts/expedition.command build, serve the private export with a disposable save and run nice -n 19 node client/e2e/expedition-travel.mjs PORT 30 --rss against that port. This isolated tour collects garbage before each Sol sample and stages scene changes from snapshots. Sustained live gameplay, Metal and physical tablet memory are separate checks.

## December 19 · Before the first boss win

At either open door, the nearby action names the unaccepted hunt and who to visit first. The [Belfry Queen](proofs/expedition-rematch-4xGbhWMD/belfry.webp) sequence in Chrome went from Miner Linn to Warden Elin to no warning on acceptance. F entered the belfry before hand-in. A [portrait tap](proofs/expedition-rematch-4xGbhWMD/den.webp) entered Vesper’s den early. Neither sent an acceptance. These were staged saves, including both hand-ins pending in the same adventure. Ten targeted tests passed, covering door state, save and reload, fresh kills, shared hunts, bell guidance and ferries. The warning requires being near a living boss’s open door. Walking straight through can miss it.

## December 19 · Daze after homecoming

A solo founder keeps access to Daze from level 3 after returning from the starter story. A party needs a tank to interrupt. The original 5 m range, 8 mana cost and 7 s cooldown still apply. On [the six Vale quests](proofs/expedition-daze-A9NMZkaH/road.csv), all nine founders reached level 7 with no wipes. Rook’s minimum HP went from 14% to 49% using the same decision rules as [the earlier run](proofs/expedition-drovers-cC5yi9Rf/route.csv). The three tanks’ results were unchanged. The simulator pursues targets and reacts to casts, so these results do not establish human difficulty.

In headless Chrome, the [level 2 and 3 comparison](proofs/expedition-daze-A9NMZkaH/solo.webp) used a staged Mill Bat at the bridge. Keyboard 5 and [portrait touch emulation](proofs/expedition-daze-A9NMZkaH/touch.webp) both interrupted Diving Strike and produced a stun. TestSoloDazeAfterHomecoming covered two founders, target range, a tankless pair and adding a tank with a running cooldown. The targeted origin, counter and six-quest tests passed with make balance-sim, make validate-data and go vet ./cmd/mill_preview. The full make test pass preceded these changes. The [tooltip and guide](proofs/expedition-daze-A9NMZkaH/guide.webp) fit the 1087 × 843 browser panel. The headless field journal passed. The field notice test needed the source project to locate shared/field_origins.json and passed there.

## December 19 · Six Vale quests with nine solo founders

[Cumulative results after every hand-in](proofs/expedition-drovers-cC5yi9Rf/route.csv) cover all nine default classes on seed 2048. From server, run KITHLANDS_DROVER=all go test ./cmd/mill_preview -run '^TestFounderDroverRoad$' -count=1 -v or use all:passive. Both runs play the origin, choose Quest solo, collect nearby drops explicitly, equip direct upgrades, walk to each NPC and reload after homecoming and each of six quests. Pinning the next lead never started movement or accepted work. All nine reached level 7 with no defeats using manual skills. With manual skills withheld after homecoming, five founders suffered 19 wipes in The missing shift and The second toll. Basic attacks, pursuit, automatic healing and recovery still ran. None of the three healers wiped. This measures the server simulation before changing skill access, with no player reading time or manual dodging.

## December 19 · Leaving camp alone

After the founder returns, [Quest solo](proofs/expedition-solo-uQvGvjvJ/home.webp) opens the journal. In Chrome at 1087 × 843, Alden saw [Elin’s first lead](proofs/expedition-solo-uQvGvjvJ/journal.webp), closed the journal and used R to [review Rook](proofs/expedition-solo-uQvGvjvJ/roster.webp). Mira’s [pinned cooking quest](proofs/expedition-solo-uQvGvjvJ/touch.webp) stayed selected at 720 × 1280 with touch emulation. The only action sent on either save was guide:companions. Both leaders stayed in place, with no quest accepted and no new recruit. The headless journal test passed.

## December 19 · Keeping the first rewards

Starter quest rewards and homecoming heirlooms are excluded from both bulk actions. The individual [sale reviews at Bram’s shop](proofs/expedition-heirlooms-wl7HUm2M/warnings.webp) identify the one-time rewards before confirmation. No item was sold. Tests covered stronger duplicates for all nine origins, stale sale and salvage commands, both individual warnings and two reloads. Older saves recover heirloom identity if the matching story receipt still has the gear and hero IDs. Once the receipt has expired there is no reliable way to identify an unmarked heirloom. Use Lock on those older items. Career rewards, errand gear, keepsakes, bulk disposal, salvage and go vet ./cmd/mill_preview passed.

## December 19 · Room at the farm

Alden strafed left from the same save near Tess. [Before](proofs/expedition-seam-ZZLC53K4/farm.webp), Rook walked in front of her. [After](proofs/expedition-stalls-l23Pj37J/visit.webp), he took the open side behind her. Followers now check static Vale vendors and quest givers when choosing a slot and walking to it. Passage takes priority if there is no room to detour. TestFormationAtShop passed 120 combinations of five hosts, eight headings and three formations, including settling at the destination. All 46 targeted formation, handoff, march, narrow passage, spacing and escort tests passed along with go vet ./cmd/mill_preview. This check excludes moving crowds.

## December 19 · Boots on uneven paving

A raised seam under the center of a trader left both boots 35 mm off the ground. Sampling the terrain under each boot at its own heel and toe now covers the initial stance and a turn across the seam. [Chrome close-up](proofs/expedition-seam-ZZLC53K4/turn.webp) shows the prior rig on the left and revised rig on the right in an isolated 35 mm ridge fixture. [All 48 checks](proofs/expedition-seam-ZZLC53K4/contact.txt) on raised and recessed ground at 30, 60 and 120 Hz measured at most 1.7 mm of heel or toe error outside the pivot. The full headless field_civic_test.gd passed. [A real visit to Tess](proofs/expedition-seam-ZZLC53K4/farm.webp) also showed a companion stepping in front of her as the leader strafed. Check companion spacing separately.

## December 19 · Choosing the next watch seal

On seed 2048, three solo founders took the Reliquary, Smuggler’s silver and Silver Reed route from level 2. Alden, Rook and Mira wiped 1, 5 and 1 times and finished at levels 5, 4 and 4. The journal now [shows four Vale routes](proofs/expedition-seals-QGQgj7Vh/choices.webp), orders the level 5 hoard ahead of the level 6 offering and distinguishes old seals from fresh loot. Chrome at 1087 × 843 sent only chest:track:crown and [kept unexplored land hidden](proofs/expedition-seals-QGQgj7Vh/map.webp). TestWatchChestRoutes covered invalid tracking, no travel, save and reload, clearing spent routes and returning to Tor. Watch, Vale, quest, approach and memory tests passed along with vet, validate-data and balance-sim. No minimum level was added.

## December 19 · Training while a companion is away

[Water on credit in Chrome](proofs/expedition-paused-d0QC86vk/paused.webp) shows the required companion’s training while the bond is paused. In a level 15 company with two level 10 tanks, replacing Alden with Brin previously changed the promised 4 XP to Brin. TestMemoryTrainingPreview reproduced that error, swapped Alden back and verified 1 company XP, 4 training XP for Alden and the final 2 mastery points at hand-in. Memory, training and quest tests and go vet ./cmd/mill_preview passed. The earlier migration, detour and founder suite also passed.

## December 19 · Both endings at every council

[Thirty-six journeys](proofs/expedition-journeys-qZYIkO8X/rewards.csv) exercised all nine default founders, both pledges and both hearing outcomes from fresh saves with guided command simulation. TestFounderCouncilJourney reloaded after decisions and evidence visits, checked the repair task after a wrong answer and retried the final claim after another reload. Each founder reached level 2 with 46–62 XP and 10 gold. The receipt matched the promised heirloom. TestFounderFirstReload and go vet ./cmd/mill_preview passed too. These runs do not cover older saves or manual input.

## December 19 · Zooming through a doorway

[The old and new view from the workshop](proofs/expedition-sight-rx6k4doV/wall.webp) show Alden through the door and then across the open courtyard. Only the camera is inside, so the hero stays outdoors. [Rook zooming out and back](proofs/expedition-sight-rx6k4doV/rook.webp) keeps his facing and position. Headless Chrome on 22000 checked both heroes with the analog route, including the stick and second finger, a stationary orbit, two pinches and auto-run release. Headless Godot checked the mounted travel camera and the four walls and roofs on all 27 interiors.

## December 19 · Pinch to inspect armor

[Alden at three points in the gesture](proofs/expedition-pinch-bTTrAQfK/inspection.webp) stays at the same angle as the player spreads two fingers to see the mail and pinches back to the full outfit. Drag with one finger to turn. Headless Godot checked release, focus loss and rotation after a pinch. Headless Chrome used touch emulation at 840 × 1020, then selected Silver wings, created Alden at level one and reloaded the save. Physical tablet review remains open.

## December 19 · Pricing a whole commission

[Fenn’s offer](proofs/expedition-commission-nblLCwG4/offer.webp) shows the cost of buying all missing ingredients in the Vale plus every unpaid fee. [His journal entry](proofs/expedition-commission-nblLCwG4/journal.webp) keeps the next batch separate. Net excludes prior spending. Headless Chrome on 21997 showed the offer and accepted quest. Go commission and crafting tests checked both companion orders, stocks, partial payment, learned trades, garden yields and duplicate orders. Go vet passed for the preview package.

## December 19 · Scenery placement during travel

Scenery reuses the terrain’s room lists while each homeland is built. The exact full search still handles the outer slopes and distant banks. All nine ordered scenery batches matched their previous hashes in headless Godot. Terrain, water and botany tests passed. [Two more Chrome laps](proofs/expedition-ground-JsfPu4xJ/scenery.csv) compare 21994 with 21995. The median first frame improved from 1123 to 1051 ms on arrival and 711 to 647 ms on return. [Glasshouse Hollow and Ashfall Orchard](proofs/expedition-ground-JsfPu4xJ/scenery.webp) retain the reef, furnace banks and road edges in the seven test views.

## December 19 · Faster terrain generation

[Two Chrome laps](proofs/expedition-ground-JsfPu4xJ/travel.csv) compare exports 21993 and 21994 on the same nine stops with identical timing probes and cached light brushes. Each group of six by six ground vertices now considers every nearby room plus any candidate for the nearest distant bank. Landscape construction was faster at every stop. Median time to first frame fell from 1239 to 1123 ms on the first lap and 838 to 711 ms on the second. These are isolated local runs, including normal timing variation. [Seven browser views](proofs/expedition-ground-JsfPu4xJ/terrain.webp) show the reef and orchard with and without the HUD and three close views. Headless Godot compared all nine height and path arrays and placement lists before and after the change. Hashes matched. The terrain test checked 291,741 positions and the nearest bank at each block corner. Reusing brushes also reduced median repeat time in a separate 490-stamp test from 15.03 to 6.70 ms with identical pixels.

## December 19 · Remembering council gifts

The journal records the chosen pledge and its material once. [Rook’s story](proofs/expedition-pledges-Gs1YNQis/history.webp) and [recent rewards](proofs/expedition-pledges-Gs1YNQis/receipt.webp) agree on one Sunfibre. [Alden chose the other path](proofs/expedition-pledges-Gs1YNQis/alden.webp) by touch emulation and received one River pearl. Both cases ran in headless Chrome on 21992. The Go pledge and chronicle suites covered nine origins, both choices, repeat replies, reloads and replay history. Older decisions populate story history from their saved marks without awarding anything again.

## December 19 · Nine daytime scores

Each homeland now arranges the same six recorded movements in a different order. Places that previously shared an entire sequence now use a different lead at each minute of the cycle. Shelter and night still take priority. Godot’s headless field_audio_test and field_audio_mix_test passed. The latter measured music RMS of 0.011 for travel, 0.030 for combat and 0.042 for bosses. Chrome completed nine visits with audio running and one peak effect voice on the isolated 21991 profile. This verifies playback and routing. It does not establish subjective listening quality.

## December 19 · Merchant offers and commissions

In Copperbell Works, [Flint offers 17 gold for Amber](proofs/expedition-bids-x0j8OOfE/quote.webp). [Selling it](proofs/expedition-bids-x0j8OOfE/sold.webp) in headless Chrome on 21990 paid exactly 17 and left his offers visible. Workshop previews and stalls use current local prices, including earned guild demand. The nine homelands retain their customs and separate commissions. TestWorkshopMarketBids compares the previews and actual sales across all nine. TestGuildWorks checks licensed sales.

## December 19 · Clearing the stall at boot height

[Rook stopping at the stall](proofs/expedition-stall-TXQXFO06/boots.webp) shows the original beam above and the corrected view below. The cutaway starts just above the bridge deck. [Fenn’s crossing](proofs/expedition-stall-TXQXFO06/grade.webp) kept the walking surface intact. Headless Chrome passed both routes on 21988. Godot field grade and botany tests passed.

## December 19 · Keeping wildlife out of the lens

Flocks lift clear of a close camera without separating tails, wings or wing tips from the body. Distant paths and settled roosts stay in place. The court fish now have a smooth curved flank with shaded bands and a pale lateral line. [Fenn at 490 ms](proofs/expedition-flock-MFV5oCWE/fenn.webp) and [Mira at 800 ms](proofs/expedition-flock-MFV5oCWE/mira.webp) compare rear approaches on 21980 and 21987, with the earlier view above. School phases vary between runs. Chrome passed both travel routes. The Godot civic flight test places a tilted camera at six distances from each flock and checks near and far responses.

## December 19 · The crook and the knee guard

[Mira in the same front approach](proofs/expedition-linden-kiI972SY/stride.webp) on exports 21980, 21985 and 21986. The middle image moves the crook clear but reveals the knee guard through the skirt. The right image also lets the robe move with the knee. Fenn uses a smaller grip adjustment for his swimming posture. The limb test samples the upper and lower shaft in coat coordinates while idle, walking, running and reversing on all three Springkeepers. The nine-race drape and 38-outfit motion checks passed. These samples do not establish clearance in every cast or equipment combination.

## December 19 · Front and rear jump review

All 18 headless Chrome routes passed on 21980. Run node client/e2e/expedition-turn.mjs 21980 --gait --roster with --front-view or --rear-view. The first two rows show standing and running jumps facing the camera, then the same pair from behind. The camera faces the direction of travel, so an idle hero can initially stand sideways. [Sol](proofs/expedition-angles-fd4FjSnp/sol.webp), [Fenn](proofs/expedition-angles-fd4FjSnp/fenn.webp), [Rook](proofs/expedition-angles-fd4FjSnp/rook.webp), [Alden](proofs/expedition-angles-fd4FjSnp/alden.webp), [Mira](proofs/expedition-angles-fd4FjSnp/mira.webp), [Brin](proofs/expedition-angles-fd4FjSnp/brin.webp), [Vara](proofs/expedition-angles-fd4FjSnp/vara.webp), [Kest](proofs/expedition-angles-fd4FjSnp/kest.webp), [Oren](proofs/expedition-angles-fd4FjSnp/oren.webp). Each row samples 95, 210, 350, 490, 650, 800 and 1050 ms after input. The close angle exposed a staff crossing Mira’s hem, foreground fish and butterflies near the lens, and a crossbar hiding Rook’s boots at a stop. Native and uneven terrain comparisons remain open.

## December 19 · Fenn over a raised deck

The swimmer followed changes in ground height during flight. Predicting the landing and blending from the launch height after smoothing removed the jolt. The bridge test now includes Fenn, checks tail and fin vertices near the surface and compares the hip arc to a level crossing at 30, 60 and 120 Hz. At 120 Hz the measured peak extra vertical acceleration fell from 52.03 to 0.014 m/s² while cruising and from 103.64 to 6.87 m/s² while braking. All nine heroes passed both directions. The swimmer suite passed 160 jumps and 27,000 movement samples on five grades. [Six frames from Chrome](proofs/expedition-glide-M8NOTcBa/grade.webp) show Fenn jumping up the Glasshouse Hollow incline. The measured bridge uses a separate raised test deck.

## December 19 · Shoulder and cloak during a fall

The free arm now rolls across the chest, and the cloak hem settles toward the local ground plane. Compare Alden’s [old silhouette](proofs/expedition-bank-qgql3TvI/archer.webp) and [new silhouette](proofs/expedition-fall-NQ1qtqT7/settled.webp) in Chrome. The free hand sample moved from 0.86 m to 0.42 m above level ground. The knockdown checks now measure the palm against shoulder height and the bank and check that cloth releases on standing. All 228 combinations of outfit and slope passed, along with field_drape_test and field_limb_test. The ground tests measure solid geometry separately from shader displacement. The new cloak still needs Metal inspection.

## December 19 · Previewing field recovery

The fallen companion hint now uses the actual HP calculation for both field aid and combat Rally. A distant companion also shows the option to regroup at camp. With the cursor still over Alden in Chrome, F2 took Brin to him and the [23 / 90 HP preview](proofs/expedition-aid-7JhVVJW6/away.webp) matched [the result after four seconds of aid](proofs/expedition-aid-7JhVVJW6/returned.webp). The hint then switched to control instructions. Rally, aid, interruption, rescue, camp and vet checks passed. Repeating the earlier immediate F2 after camp rest sent the correct leader request, so the one missed input remains inconclusive.

## December 19 · Rest brings fallen companions home

At camp, switching to a restored companion used to take control back to a death site 19 m away. TestRestRegroupsFallenCompanions reproduced it and now tests every rest site, including immediate control transfer. Only downed party members move to the leader. Rested XP, reserve, repeated rest and formation tests passed, along with Go vet for mill_preview. In Chrome, an F2 press before the HUD caught up did not switch. After waiting for the revived portrait, [F2 gave control to Alden at camp](proofs/expedition-handoff-2P4Na6Le/camp.webp) with 90 / 90 HP.

## December 19 · Landing in fitted armor

Alden’s equipped coat held him 20 mm off one slope. The landing calculation now uses the remaining faces of fitted clothing and caches their outer contact points. The headless knockdown test covered 38 starters and 38 equipped outfits on three slopes. Maximum resting error was 3.4 mm for starters and 5.5 mm for equipped characters, with a new 6 mm equipped limit. [Alden next to Brin](proofs/expedition-bank-qgql3TvI/archer.webp) shows the browser position. The camera review still shows a rigid cloak and raised arms. The full animation review remains open.

## December 19 · Two checkpoints for one hero

Leaving during a guide quest used to hide the main chapter in the journal. [Alden’s two entries](proofs/expedition-dual-G0HahQNh/active.webp) now lead to separate destinations. In headless Chrome, J → Active → The First Watch → View in roster → Resume story opened [the Sluice Bat objective](proofs/expedition-dual-G0HahQNh/resume.webp) at 1 / 10. Grain or Iron stays available. TestStoryAndGuideCheckpoints saved and reloaded both paths for every hero and verified each resume. Eight targeted Go tests, go vet for mill_preview and the Godot journal checks passed. No save format change.

## December 19 · Recall before leaving a contract

The [action bar tip and confirmation](proofs/expedition-escape-D2OvEsh9/recall.webp) explain that the next contract starts at the first objective. In combat the tip warns about the immediate loss of progress without confirmation. Completed contracts require a reward pickup. Story checkpoints and rescue progress are retained. The server chooses the description for the current leader. TestContractRecallReview checked all nine contracts. Chrome showed the warning and stayed on The cracked sluice after pressing 8 then 1. Go vet, the Recall and retreat tests and make validate-data passed.

## December 19 · Finding a paused story

Press J and select [All or Active](proofs/expedition-paused-8xg3UJ30/entries.webp). A paused story shows its current title, portrait, homeland, progress, last event and next objective. [View in roster selects the correct hero](proofs/expedition-paused-8xg3UJ30/handoff.webp). Resume story still requires a separate choice at camp or an inn. Story titles come from the current chapter and guide-only checkpoints keep their own entry. TestStoryCheckpointRoster saved and resumed the first step on all nine heroes. The Godot journal test checked guide exclusion. A private Chrome run verified the party remained at camp through selection, then returned to The First Watch with Defeat the Sluice Bat at 1 / 10.

## December 19 · A free hand for the bowstring

The equipped [Skald horn](proofs/expedition-horn-NldCbztz/brin.webp) and [Pine Hunter lure](proofs/expedition-horn-NldCbztz/kest.webp) strap to the quiver. Previously both were feather lures in the drawing hand. The headless `field_volley_test.gd` swaps both accessories on the same rig, checks that changing to Frostblade restores the wrist attachment and measures arrow clearance for every archer at 24, 60 and 120 Hz. Two private browser runs used the cloak test route with a level six founder and an equipped off-hand in place of the cloak. Both completed the run and stop.

## December 19 · Training in the journal

[Warden Elin’s turn-in](proofs/expedition-company-l1qgq1DK/journal.webp) shows Brin and Rook earning 3 XP each alongside the 2 company XP and 8 gold. Personal differences now appear on mainland and companion quest previews, Far Roads routes and hunts, the crossing, delta, lift, bell replay, rescue and local guide offers. Previously only the conversation and receipt showed these differences. The training line stays with the historical receipt after reload and eight more rewards. TestEveryJournalLevel checked company amounts and quest levels across 87 entries and 15 levels. TestPersonalTrainingReceipt checked the before and after text against the mixed party, including reload. Route pacing still needs a separate review.

## December 19 · Harp strings and a hooked maul

[Compare Stonebreaker, Ironbound, Pine Hunter and Skald](proofs/expedition-harp-arTB2EBe/compare.webp). The Ironbound maul has a steel beak, brass collar and a capped striking face. The Harpstring longbow has two pierced limbs with five strings each, separate from the working bowstring. [Preview attacks and the remaining fittings](proofs/expedition-harp-arTB2EBe/fittings.webp) cover both Ironbound and all four Skald options in the browser. Real main-hand items still replace these starting props. Blender added 250,436 bytes to the shared source library. Three old vertex color buffers changed on export and were retained from the prior library. The headless field_volley_test.gd checked model selection across 38 builds, gear overrides and the seven archers’ draw and release.

## December 19 · Keeping browser shortcuts out of combat

A disposable browser run on build 21955 sent both `retreat` and `potion` when pressing Control with 8 and 7. In `node client/e2e/expedition-turn.mjs 21957 --hero=alden --panel-keys`, Control, Meta and Alt with 8, 7 or F sent no actions and holding each with S left Alden still. Map, journal, bags and crafting opened normally. Plain 8 sent a single Recall after the panels closed. Shift combinations retain their existing behavior.

## December 19 · Turning as the mount stops

A rider can tap left or right as the mount stops. The animal looks into the turn immediately and finishes its two braking steps before pivoting. The camera still turns immediately. In the [browser sequence](proofs/expedition-braking-w1E12PI1/turn.webp) the bay turns on the paving in Hearthvale. The [paired measurements](proofs/expedition-braking-w1E12PI1/slide.csv) cover both directions on all nine mounts at 30, 60 and 120 Hz. Peak speed of a planted hoof fell from 2.8434 to 0.0324 m/s on flat ground. Godot headless `scripts/field_jump_test.gd -- --brake-turn` checked the head cue, sole contacts, single input and final bearing. `node client/e2e/expedition-mount.mjs 21956 --brake-turn` checked purchase, riding and remount after reload.

## December 19 · Training on a replay

A level 10 Alden replaying the mill story with a level 11 company sees [3 XP on Ada’s chart](proofs/expedition-training-w48QCAso/alden.webp) and in the rescue trial. Completing it awards Alden 3 XP and the company 2 XP. The receipt separates them when they differ. The payout rules are unchanged. TestGuardianReplayTraining checks the guided route and the spent reward. The keyboard browser run continued through the council and contract.

## December 19 · Moonwell on the first keypress

In Party Orders with Alden leading, press F3 then 9 before the next reply. Build 21951 sent Mira’s slot together with Alden’s Watch Cord, leaving Moonwell unused. [Build 21953](proofs/expedition-handoff-qVtlo6On/moonwell.jpg) sends Mira and Moonwell in a single command. The portrait, field effect and cooldown agree. The Take lead button shares the same handoff.

Ran `node client/e2e/expedition-party.mjs 21953 --quick-lead` with one delayed step and verified the outbound skill, returned leader and active cooldown. The headless party_lesson_test and Prettier passed.

## December 19 · Paying for the coach

On build 21950 a wheel tick over Buy pass and travel spent 120 gold. On build 21951, [mouse and touch emulation](proofs/expedition-coach-qMOk9W8E/pass.jpg) each started at camp with five unlocked routes. Scrolling both ways, middle-clicking and right-clicking sent no coach commands and preserved position and 2,000 gold. A left-click or tap sent one purchase, leaving 1,880 gold in Candlefen. Headless atlas_test, field_dialogue_test and the Go TestCoach cases passed. Scrolling also leaves compass preferences and chapter cards alone.

## December 19 · Rowan in the opening scene

The chapter card now reads the same live portrait as the party bar. Before, [Rowan without silver wings](proofs/expedition-buckler-rkA7kVAO/resume.jpg) appeared after choosing that headpiece. [The same character on build 21950](proofs/expedition-cameo-6S7CAYzD/rowan.jpg) wears it in the creator, introduction and HUD after reload. Verified in headless Chrome with `node client/e2e/expedition-headwear.mjs 21950 --draft` and with the headless field_dialogue_test.

## December 19 · The first shield

The Mill Warden carries a blue buckler with an iron boss. The Oathkeeper carries a bronze sun over red. Compare [Alden before and after](proofs/expedition-buckler-rkA7kVAO/compare.jpg) on builds 21946 and 21949. [Eight shield bearers and three practice moves](proofs/expedition-buckler-rkA7kVAO/roster.jpg) include the switch to Pine Hunter. [Creating and resuming Rowan](proofs/expedition-buckler-rkA7kVAO/resume.jpg) used `node client/e2e/expedition-headwear.mjs 21949 --practice` and a private Chrome profile.

The buckler is part of the starter costume. It adds no armor, inventory item or save field. The support test checks real shield replacement, unequipping, grip, guard and healing. Headless Godot passed field_support_test, field_gear_test and field_inspection_test. The earlier full `make test` passed at 42ad7573. Go vet and the affected kit, supply and contract suites passed on the later server changes.

## December 19 · Recalling a party during a contract

On The Cracked Sluice, pressing 8 out of combat [asks before abandoning the run](proofs/expedition-recall-gNcQ5KGR/choice.webp). [In Chrome](proofs/expedition-recall-gNcQ5KGR/result.jpg), Stay kept Alden, Rook and Mira on the quay. Confirming on the second attempt started the 1.2 second cast, returned the party to camp and put Recall on cooldown. The matching server tests cover nine homelands, including a stale confirmation after Stay, a mismatched exit command, emergency casting in a fight and victory during the cast.

## December 19 · Building a portable kit with quest ore

At Emberforge, crafting a Hinged frame with two ore now [shows the shortfall for A sharper edge](proofs/expedition-kits-A5XWR4QZ/review.webp). In Chrome on build 21945, [Cancel](proofs/expedition-kits-A5XWR4QZ/cancel.webp) kept both ore, the silver and 22 gold. [Confirm](proofs/expedition-kits-A5XWR4QZ/built.webp) built one frame shared by both workshop kits and awarded three Blacksmithing points. TestFieldKitQuestSupplies checks that accepting the quest invalidates an old build command, changing stock invalidates the previous quote, spare ore skips review and replaying the same confirmation cannot charge twice.

## December 19 · Keeping commands inside the open panel

In Chrome on build 21939, pressing 8 in the map sent Recall and took Alden out of The First Watch. Pressing F in the journal and bags sent a camp command. On build 21945, `node client/e2e/expedition-turn.mjs 21945 --hero=alden --panel-keys` [switched from the map through the journal, bags and crafting](proofs/expedition-keys-bDrDCPjA/panels.jpg). Pressing 8, F, Shift+F and 1 sent no field actions or targets in any panel. Escape returned to Alden’s original position. Pressing 8 in the field sent exactly one Recall.

## December 19 · Fitted boots and fins on grades

Run `godot --headless --path godot --script "$PWD/scripts/field_outfit_motion_test.gd" -- --terrain` to send every career across both ends of its home slope with a full level ten kit. Each trial uses 100 ms movement updates, alternating short and long frames, a running jump, a turn and a stop. It measures the equipped mesh against the ground instead of using the ankle as a proxy.

Across 66 boot runs the deepest penetration was 0.56 mm, the largest touchdown gap was 2.41 mm and the largest planted drift was 1.21 mm. Fenn’s ten swimming trials kept at least 10 cm under the tail and fins. The original walking and collar checks passed all 38 outfits. These are geometry checks. They do not establish the feel of a jump on a device.

## December 19 · Reviewing trade orders

At Flint’s counter in Splitstone Pass, [A test of steel](proofs/expedition-trade-55GihYY9/orders.webp) used to take the only ore for A Furnace for Winter. [Review supplies](proofs/expedition-trade-55GihYY9/review.webp) identifies the quest and shows how much ore would remain. In Chrome, cancelling preserved the ore and confirming [paid seven gold and one seal](proofs/expedition-trade-55GihYY9/paid.webp). The order then went on cooldown.

TestWildernessTradeReview checks ordinary stock, unreviewed spending, a changed bag after reloading, a surplus delivery and a repeated confirmation. Exchange, workshop, charter, commission, sale and crafting tests passed. The server rechecks the supply counts, claims, gold and guild seals at payment.

## December 19 · Finding a friendly guardian

Headless field_envoy_test.gd reproduced a miss at the feet. It now checks feet, chest, head, the nameplate, hidden geometry, nearby ground and the size of a long name. In Chrome I right-clicked [Siltbell’s name](proofs/expedition-envoy-ewTX5IwT/238-near.webp) and [the base of the body](proofs/expedition-envoy-ewTX5IwT/235-near.webp) in separate saves. Both opened the rescue without combat. The [old heading](proofs/expedition-envoy-ewTX5IwT/233-result.webp) let the last word of the crate directions spill onto the title. Check [the new layout](proofs/expedition-envoy-ewTX5IwT/235-result.webp), [one step east](proofs/expedition-envoy-ewTX5IwT/235-move.webp) and [undo](proofs/expedition-envoy-ewTX5IwT/235-undo.webp). The field_trial_input_test.gd keyboard checks passed.

The [Cinder Tollman](proofs/expedition-envoy-ewTX5IwT/237-start.webp) and its shadow yield when the camera would put them directly in front of Rook. Compare [the oversized name](proofs/expedition-envoy-ewTX5IwT/old-block.jpg) and [the cleared view](proofs/expedition-envoy-ewTX5IwT/237-block.webp). The name hides if the available space is too small. [Orbiting farther](proofs/expedition-envoy-ewTX5IwT/237-side.webp) brought the guardian back. A ground click moved Rook 1.9 metres without opening a trial.

## December 19 · Shadows during flight

The body shadow softens and spreads as the hero rises. Toe and fin contacts still depend on their own distance from the terrain. The shader uses the existing ground plane. Headless field_jump_test.gd --impulse checked lift and return to ground on all nine rigs with standard and reduced motion.

In the Chrome comparisons the upper row uses the movement from 6f2ba6c4 and the lower row includes both bridge compensation and softer contact shading. Compare the climb from the [side](proofs/expedition-clearance-ehtHuijA/climb-230.webp), [rear](proofs/expedition-clearance-ehtHuijA/climb-rear-230.webp) and [follow camera](proofs/expedition-clearance-ehtHuijA/climb-play-230.webp) and the descent from the [side](proofs/expedition-clearance-ehtHuijA/descend-230.webp), [rear](proofs/expedition-clearance-ehtHuijA/descend-rear-230.webp) and [follow camera](proofs/expedition-clearance-ehtHuijA/descend-play-230.webp). The directional shadow remains visible at the apex. The contact change is easiest to see looking down at the deck.

In the benchmark regions [Fenn](proofs/expedition-clearance-ehtHuijA/fenn-234.webp) and [Rook](proofs/expedition-clearance-ehtHuijA/rook-234.webp) jump from rest in the upper row and while moving below. A resident crosses the edge of the Rook crop. Both Chrome gait runs verified travel and reversal. Native comparisons remain open.

## December 19 · Protecting the split anvil supply

A stale quote for A sharper edge used both ore and three gold even when Brann needed one ore. Wilderness quests now reserve one recovered item until its hand-in. Collecting it before reading all clues also counts. Pre-acceptance stock stays available and older saves keep their existing supply rules.

In headless Chrome [Linn warned that A Furnace for Winter would lose its ore](proofs/expedition-iron-VO8CKC9b/offer.webp). Confirming [delivered one batch](proofs/expedition-iron-VO8CKC9b/paid.webp) for three gold. TestWildSupplyCommission reproduced the old loss and verified stale quotes, workshop review, paying from three ore and a merchant warning after reloading with one left. TestWildSupplyBeforeClues and TestWildSupplyLegacy checked the reserve and release across the wilderness routes.

## December 19 · Jumping on foot across a raised span

A runner’s hips used to follow the deck in midair. The eight bipedal heroes now aim for the landing surface and ease their foot placement back in near contact. Fenn retains the separate fin motion. Mounted and unmounted jumps share the landing estimate.

[Matched headless runs](proofs/expedition-crossing-LTMJtUf4/hip.csv) compare hip acceleration on a 12 cm deck against the same run on flat ground during the middle 58% of flight. Each value is the largest absolute difference in m/s² across both edges in both directions. At 30, 60 and 120 Hz the worst steady run fell from 177.38 to 0.014 and the worst midair stop from 133.31 to 9.93. This isolates the effect of terrain. The remaining stop motion includes normal stride changes. The field_jump_test.gd runs passed with --foot-bridge, --running, --camera, --impulse and --bridge-only.

In headless Chrome, FIELD_FOOT_BRIDGE=1 captured Kest’s [climb](proofs/expedition-crossing-LTMJtUf4/climb-224.webp) and [descent](proofs/expedition-crossing-LTMJtUf4/descend-224.webp). A torch partly hides the landing in the side study. Adding FIELD_BRIDGE_ANGLES=1 showed Kest stayed in view [going up](proofs/expedition-crossing-LTMJtUf4/climb-play226.webp) and [coming down](proofs/expedition-crossing-LTMJtUf4/descend-play226.webp) with the follow camera.

## December 19 · Landscape party orders

At 844 × 390, [orders](proofs/expedition-orders-fHdOd0Ez/215-orders.webp) put formation and group actions beside the selected member. In headless Chrome I tapped Spread, chose [Mira and Auto](proofs/expedition-orders-fHdOd0Ez/215-automatic.webp), opened [her Boss profile](proofs/expedition-orders-fHdOd0Ez/215-edit.webp), cancelled and [took the lead](proofs/expedition-orders-fHdOd0Ez/215-lead.webp). The server retained Spread and returned Alden to Auto. [Portrait](proofs/expedition-orders-fHdOd0Ez/216-automatic.webp) kept the stacked controls. At [1280 × 720](proofs/expedition-orders-fHdOd0Ez/217-spread.webp), Shift+F cycled Wedge, Column and Spread. These were emulated touch screens. Headless field_profile_summary, field_symbols and party_lesson tests passed.

## December 19 · Reading orders and quests on small screens

Compare [the old labels](proofs/expedition-touch-5xWoRxOR/automatic.webp) with [the updated Boss and Normal controls](proofs/expedition-text-E9z6pWI4/203-automatic.webp) and [the companion presets](proofs/expedition-text-E9z6pWI4/203-mira.webp). The party panels draw text at the scaled size. The quest panel also refreshes cached buttons after layout, including when a quest moves to a different row.

Headless Chrome at 390 × 844 showed [Old Tor’s offer](proofs/expedition-text-E9z6pWI4/212-host.webp) and [the accepted quest](proofs/expedition-text-E9z6pWI4/212-active.webp). At 844 × 390 [the same offer](proofs/expedition-text-E9z6pWI4/213-host.webp) placed the objectives and reward alongside the story. [After accepting](proofs/expedition-text-E9z6pWI4/213-active.webp), the counter and Farewell stayed in the right column. Headless quest_sheet_test.gd rotated an equipment offer twice and checked the 44-pixel minimum on its three main controls. This fixture measured 46.95 pixels for each.

## December 19 · Taking control by touch

At 390 × 844 in touch-emulated Chrome, compare [the old side-by-side buttons](proofs/expedition-formation-Yu6XR7t3/197-wedge.webp) with [two full-width rows](proofs/expedition-touch-5xWoRxOR/orders.webp). A tap on Spread changed the formation. Tapping [Mira’s portrait](proofs/expedition-touch-5xWoRxOR/mira.webp) and then [Enable Auto](proofs/expedition-touch-5xWoRxOR/automatic.webp) exposed separate healing thresholds, mana reserves and dodge settings for regular fights and bosses. After closing and reopening Orders, tapping [Take lead](proofs/expedition-touch-5xWoRxOR/lead.webp) gave Mira control, returned Alden to Auto and retained Spread. The test checked the resulting server state. Small text still looks soft on this viewport.

The headless field_profile_summary_test.gd measured the widest example at 423 units within 558 available. On [desktop](proofs/expedition-touch-5xWoRxOR/desktop.webp), T and Shift+F still cycled all three formations at 1280 × 720. Physical device testing remains open.

## December 19 · Changing formation

Shift+F works in Party Orders as well as in the field. In Chrome at 1280 × 720 the same group cycled through [Wedge](proofs/expedition-formation-Yu6XR7t3/196-wedge.webp), [Column](proofs/expedition-formation-Yu6XR7t3/196-column.webp) and [Spread](proofs/expedition-formation-Yu6XR7t3/196-spread.webp). The control now explains how to use each formation. Hovering over [Spread](proofs/expedition-formation-Yu6XR7t3/196-shortcut.webp) while switching to [Wedge](proofs/expedition-formation-Yu6XR7t3/196-next.webp) kept the correct next action. The [Almanac](proofs/expedition-formation-Yu6XR7t3/196-light.webp) and other field controls now have a solid tooltip background.

At 390 × 844 with touch emulation and keyboard input, [Wedge](proofs/expedition-formation-Yu6XR7t3/197-wedge.webp), [Column](proofs/expedition-formation-Yu6XR7t3/197-column.webp) and [Spread](proofs/expedition-formation-Yu6XR7t3/197-spread.webp) fit the frame, but the profile descriptions were too small and the party controls left spare space. Physical touch remains unverified. Headless field_symbols_test, field_finds_test, field_notice_test and party_lesson_test passed.

## December 19 · Mira at the span

On seed 1912 the first voyage put Rook and Mira in the same blast in Column. Both took 37. Mira healed Rook for 17 and had 63 mana when the next hit knocked her down and left Rook at 6 HP. The campaign had chosen Sustain, which does not dodge. Her boss profile does.

[96 matched replays](proofs/expedition-span-pT8cVLCs/timing.csv) used saved fights on the first two crossings. Each formation had eight reaction settings per voyage. With Sustain there were 12 knockdowns and two wipes in Column, eight knockdowns in Wedge, and none in Spread. With Mira on Auto there were no knockdowns in any formation. That result applies to this team, seed and rotation. No enemy or healer values changed.

The replay originally failed when it expected confirmation of a guard and an interrupt sent with just 40 ms left on the second crossing. The simulation advances in 100 ms steps. It now records rejected late presses separately and still fails on an unconfirmed timely counter. The CSV uses −100 for no counter attempt and counts successful guards and interrupts. A late press uses that input opportunity.

The 688-encounter simulation ran with disposable saves. A test overlay reloaded both checkpoints independently using replayWarnings. To repeat through the campaign from server, run `GOMAXPROCS=1 KITHLANDS_SPAN_REPLAY=profiles KITHLANDS_PILGRIMAGE=1912/grand-relaxed KITHLANDS_PILGRIMAGE_LOOT=auto go test ./cmd/mill_preview -run '^TestPilgrimage$' -count=1 -v -timeout 60m`.

## December 19 · Choosing a quest by its reward

In headless Chrome at 1280 × 720, F opened Old Tor’s first offer. Tab switched to [the second quest](proofs/expedition-fit-v9b8DOVC/host.webp), showing Alden’s mail helm and its level-three requirement separately from the level-five quest. Enter [accepted that quest](proofs/expedition-fit-v9b8DOVC/active.webp) and left the other one available. Shift+Tab and the arrow keys also switch topics. Finished entries are skipped. Page Up and Page Down still browse pages.

The preview uses the selected class for starter heirlooms, hosted equipment quests and the Ninth Lock rescue. The exact comparison stays at turn-in. Headless quest_sheet_test.gd checked pending inputs and skipped completed topics. TestQuestGearOffer, TestCareerRewards, TestOriginRewardPreview, TestOriginRewardPreviewRecruit, Ninth Lock tests, TestQuestTopic, TestValeConversation, TestLegacyQuestActionsOpenDialogue, preview vet, make validate-data and make balance-sim passed.

The other seed 1912 run at 23d637bf used grand-relaxed with auto-loot. It reached Black Flood and tier three contracts with 688 encounters, two downs, zero wipes, 101 skipped interrupts and 45 save checks. The largest save was 300,941 bytes. Mira first fell at the same span as on the manual route. The two runs took different quest paths so they do not isolate the effect of auto-loot.

## December 19 · Shared supplies and loot pages

In a disposable Chrome save at 1280 × 720, [Tess warned that Fenn’s order would leave two sage](proofs/expedition-shared-9JBNMelB/offer.webp) while Alden needed three back at camp. [Paying once](proofs/expedition-shared-9JBNMelB/paid.webp) spent two gold, advanced the order once and updated the warning. A stale choice after a stock change fails without charging. Surplus ingredients still allow an ordinary commission.

[Collecting nine gold and five items](proofs/expedition-shared-9JBNMelB/first.webp) then [gathering mint](proofs/expedition-shared-9JBNMelB/added.webp) kept the first page visible. [The second page](proofs/expedition-shared-9JBNMelB/second.webp) showed iron ore, brown trout and the new mint. Each page gets 4.5 seconds. Last Loot retains the original haul separately. Headless field_finds, field_notice and field_loot_select passed along with focused commission, ingredient, craft order and brew tests, preview vet, make validate-data and make balance-sim.

## December 19 · Manual loot and the Belfry

At cef697e0, TestPilgrimage with seed 1912, grand-alt-relaxed and manual loot reached Black Flood and tier three contracts through all nine starters and 27 alternate companion steps. In 745 simulated encounters, Mira went down once at the span. No wipes occurred despite 111 missed interrupts. There were 668 local quest approaches and 45 save checks. The largest save was 325,532 bytes.

TestFieldBelfryTeams and TestCampaignBossChoices passed with KITHLANDS_CAMPAIGN_PRESSURE=1. All 27 level-six trios won with attentive or slower counters without a down. Without counters, 18 won with 31 downs across all attempts. This supports keeping the interrupt window while checking ordinary encounters separately.

## December 19 · Landing into a harvest and stopping to talk

All nine heroes used to hit the ground immediately on starting a cast or harvest in midair. In 18 headless cases each arc now keeps both takeoff and touchdown. The cast can continue in flight. The harvesting pose waits for landing while the server keeps its original timer. In Chrome, [pressing F during Alden’s jump](proofs/expedition-motion-VWimKLqQ/airborne.webp) led to [the sickle stroke](proofs/expedition-motion-VWimKLqQ/cutting.webp) and [the mill objective](proofs/expedition-motion-VWimKLqQ/mill.webp).

[Lockhand Bren at a stop](proofs/expedition-motion-VWimKLqQ/parked.webp) now uses his current position for [conversation](proofs/expedition-motion-VWimKLqQ/resume-offer.webp) and eases out of the head tilt [when walking resumes](proofs/expedition-motion-VWimKLqQ/rejoined.webp). Checked tall and short visitors across nine guide rigs at 30, 60 and 120 Hz on a grade. For the eight walking rigs, the heel and toe checks allow less than 1 cm of movement after settling. The wider view shows the interaction and the headless tests measure the pose.

Ran Godot headless with `scripts/field_jump_test.gd -- --impulse` and `scripts/field_civic_test.gd` with `--escort` and `--departure`. Ran `node client/e2e/expedition-council.mjs 21876 alden --first-offer --keyboard --jump-harvest` and `node client/e2e/expedition-turn.mjs 21876 --guide --escort --pause-guide --hero=alden`. Prettier passed on the modified script. The full `make test` run started at 21357d4f passed. Later Go changes have focused tests recorded below.

## December 19 · Loot prompts and key bindings

A kill grants XP immediately. The defeat notice asks you to loot the body. The nearby prompt shows the correct shortcut or touch action. Potion and Tempest supply awards appear on collection. In Chrome [the bat was still holding six gold and a weapon](proofs/expedition-loot-BNC0hsU9/live-drop.webp) until a tap produced [the receipt](proofs/expedition-loot-BNC0hsU9/live-cleared.webp). [Y assigned to Strike](proofs/expedition-loot-BNC0hsU9/remap.webp) moved loot to 1.

Checked build 21872 with `node client/e2e/expedition-loot.mjs 21872` using `--battle --click-loot`, `--battle --rebound` and `--rebound`. The first standalone remap test pressed the old key. It now exercises the quick pickup case where Shift+1 and Shift-click each take a single pile. Passed the script’s Prettier check, `make validate-data`, `make balance-sim` and `cd server && go test -count=1 -run '^Test(Loot|BossRoomLoot|Tempest|ContractTurn)' ./cmd/mill_preview`.

## December 19 · Gathering before the clues

Reviewed prerequisites, objectives and payouts in the twelve Vale entries, four mainland Far Roads stories and their paired hunts, and Sunwash Delta. [Tor’s watch quest](proofs/expedition-early-0N5EPLPi/host.webp) now uses the map names. The new regression test failed in Brine before the fix. On all four routes a harvest from the named source after acceptance counts while you investigate the clues. Spending the full stack removes credit. The old saves without a source requirement still accept stock. Modern saves cannot reconstruct previously unrecorded harvests.

Inspected [the field tracker](proofs/expedition-early-0N5EPLPi/field.webp) and [the journal](proofs/expedition-early-0N5EPLPi/journal.webp) on an isolated save with the reed already gathered. Both point to the shell font. Opened Tor’s two offers with F and selected the second by mouse. Headless Chrome at 1280×720 used server 21871 with the unchanged 21869 web assets. Passed `make validate-data`, `make balance-sim` and `cd server && go test -count=1 -run '^Test(Wild|WatchChest|RemoteQuestChests|ValeChests)' ./cmd/mill_preview`. This covers the reported cases. The wider quest audit still needs playthroughs.

## December 19 · Reading quests from the keyboard

Open J. Tab and Shift+Tab move between [filters](proofs/expedition-journal-YpbQQlqJ/filter.webp), [quest rows](proofs/expedition-journal-YpbQQlqJ/focus.webp), actions, tracking and navigation. [Enter opens the highlighted quest](proofs/expedition-journal-YpbQQlqJ/selected.webp) without pinning it. Page Down and Page Up scroll [the description and rewards](proofs/expedition-journal-YpbQQlqJ/bottom.webp). Inline text links still use the pointer.

Inspected Sol’s quest and an offscreen offer in headless Chrome on build 21869 at 1087×843. Godot 4.7.2 passed `godot --headless --path godot --quit-after 700 --script "$PWD/scripts/field_bag_navigation_test.gd"` including reverse traversal, the last row, long text, unchanged tracking and bag controls.

## December 19 · Puzzle retries and seed choices

Brin and Fenn get a clue about the missed step until they restart correctly. Checked all fourteen wrong choices across seven steps through a save and reload. Kest and Sol can compare the Farming ranks of each possible seed before accepting. The final preview shows the rank once.

Inspected [Brin at the guide](proofs/expedition-retries-H8WQUA5o/brin-host.webp) and [in the journal](proofs/expedition-retries-H8WQUA5o/brin-journal.webp), [Fenn at the guide](proofs/expedition-retries-H8WQUA5o/fenn-host.webp) and [in the journal](proofs/expedition-retries-H8WQUA5o/fenn-journal.webp), [Kest at the guide](proofs/expedition-retries-H8WQUA5o/kest-host.webp) and [in the journal](proofs/expedition-retries-H8WQUA5o/kest-journal.webp), [Sol at the guide](proofs/expedition-retries-H8WQUA5o/sol-host.webp) and [in the journal](proofs/expedition-retries-H8WQUA5o/sol-journal.webp). Headless Chrome at 1280×720 on build 21867 used isolated saves at each guide. The longer seed lists scroll in the journal. The offers show all three ranks at once. Passed `make validate-data`, `make balance-sim` and `cd server && go test -count=1 -run 'Test(Detour|Bakery|FirstBasket|OpeningPriority)' ./cmd/mill_preview`.

## December 19 · Nine movement routes

Reviewed all nine heroes in fresh saves on Chrome export 21857. [Alden](proofs/expedition-strides-1oaD3rWR/alden.webp), [Rook](proofs/expedition-strides-1oaD3rWR/rook.webp), [Mira](proofs/expedition-strides-1oaD3rWR/mira.webp), [Brin](proofs/expedition-strides-1oaD3rWR/brin.webp), [Kest](proofs/expedition-strides-1oaD3rWR/kest.webp), [Fenn](proofs/expedition-strides-1oaD3rWR/fenn.webp), [Vara](proofs/expedition-strides-1oaD3rWR/vara.webp), [Oren](proofs/expedition-strides-1oaD3rWR/oren.webp), [Sol](proofs/expedition-strides-1oaD3rWR/sol.webp). Run node client/e2e/expedition-turn.mjs 21857 --gait --hero=sol with the desired founder. The four rows show a standing jump, moving jump, walk and initial stop, then running with a settled pose and reverse step. All [279 capture requests](proofs/expedition-strides-1oaD3rWR/requests.csv) were within 3 ms of schedule. Screenshots sample a live game and do not measure the time a frame was presented.

The camera kept Oren visible by the door. Fenn’s fin trailed the turn. Rook and Mira’s hems obscured the soles in some views. Headless field_outfit_motion_test.gd measured 38 fitted outfits on a two-axis grade, with peak support displacement 14.22 mm and sole error 2.42 mm. The complete field_stride_test.gd and field_cadence_test.gd passed. Sol’s helmet crossed the top edge during a stationary jump. [Before and after](proofs/expedition-strides-1oaD3rWR/headroom.webp) on 21857 and 21862 show the same jump at close zoom. The camera now leaves room for taller heroes by setting the closest view from their height and following a little more of the jump arc. [Sol with the HUD and Oren by the doorway](proofs/expedition-strides-1oaD3rWR/controls.webp) on 21862 show takeoff, travel and stop. Pass --hud with --gait to retain the toolbar. Nearby railings can still cross the legs. Native review remains open.

## December 19 · Fenn’s airborne tail

[Fenn standing, moving, swimming and reversing](proofs/expedition-strides-1oaD3rWR/fenn.webp) in Chrome. The floor correction used to draw the hips down as the tail folded. In a stationary jump at 60 Hz it reached −17 cm near the apex. The rig now holds its launch offset in flight, lets the fin follow the tail and resumes ground tracking on descent. A slightly higher bend at full reach keeps the fin above a steep bank. The mounted pose has its own solver.

The headless field_swim_test.gd checks 160 jumps at rest and in a moving turn across four builds, five slopes, normal and reduced motion at 30 and 60 Hz. The largest difference between hip displacement and intended lift in the middle of flight was 4.17 cm. All 27,000 other movement samples passed. Headless Chrome ran node client/e2e/expedition-turn.mjs 21857 --gait --hero=fenn. Full-width JPEG captures retained the frame edges and reduced the largest standing jump capture request delay from 261 to 3 ms. These timestamps measure requests, not presentation.

## December 19 · Benchmark storage

Browser benchmark runs now record image sizes and modification times for the first visit and the return trip. On a later build, the existing cleanup process removes unchanged single-link captures after a day. It skips running profiles, symlinks and modified images. Reports and saves stay in place. Five storage tests passed, including a return trip protected by its parent browser session. Compared the marker contents against four runs with 33, 33, 33 and 42 captures.

## December 19 · Pearl layers and molten vents

The [hanging pearls](proofs/expedition-nacre-WDUfTZoy/fenn-coast04.webp) now show fine bands at close range and blue-green deposits along the foot of each nursery rib. At [Ashfall](proofs/expedition-nacre-WDUfTZoy/rook-caldera.webp) the orange spikes became a shallow moving pool with a crust. The headless botany test checks that each vent face belongs entirely to rock or molten material. The exterior test checks that only Ashfall gets the vent material. The benchmark clears the scouting target from the previous region when moving its synthetic party. Live targeting still comes from the server.

Reviewed [Glasshouse Hollow](proofs/expedition-nacre-WDUfTZoy/fenn.webp) and [Ashfall Orchard](proofs/expedition-nacre-WDUfTZoy/rook.webp) with and without the HUD, the [three geology views](proofs/expedition-nacre-WDUfTZoy/rock.webp) and camera movement past [the nursery](proofs/expedition-nacre-WDUfTZoy/fenn-motion.webp), [basalt](proofs/expedition-nacre-WDUfTZoy/rook-motion.webp) and [over the vent](proofs/expedition-nacre-WDUfTZoy/vent-motion.webp). Smoke intermittently obscures the pool from the side. The overhead view shows the hot rim. Close plants still have angular edges.

Headless Chrome at 1280×720 on export 21852 recorded [59.9–60 FPS across seven fixed views](proofs/expedition-nacre-WDUfTZoy/timings.json). Reflected lava changed mean GPU time by +0.59, +0.33, +0.23 and −0.31 ms across four alternating pairs. These samples cover a scripted tour, excluding load and transition times. Run FIELD_PROFILE=1 FIELD_PORT=21852 bash scripts/expedition.command web on an unused port with a private save and FIELD_COAST_MOTION=1 FIELD_LAVA_BOUNCE=1 FIELD_GPU_TIMING=1 node client/e2e/expedition-benchmark.mjs 21852. Native Metal comparison remains open.

## December 19 · Clearance at the House of Reeds

From the same point beside the hall, compare Oren’s legs and the nearest window across four camera angles [before](proofs/expedition-entrances-5NmvwkGh/before.webp), [with a recessed window](proofs/expedition-entrances-5NmvwkGh/recess.webp) and [after](proofs/expedition-entrances-5NmvwkGh/after.webp). The carved roots and rails now sit inside the walking boundary. Keeping the entire lower facade under one depth curve prevents the tall backing panel from covering the lamps and panes. The original arch depth returns above the windows. Plants can still overlap the ankles. Server movement and doorway entry rules are unchanged.

Headless Chrome exports 21838, 21846 and 21848 used the same destination at (-996.49, 17.03) and four left-drag positions at close zoom. The headless field_exterior_test.gd checks both doors and their attached arches in all nine districts, protected interiors and 27 roofs across weather changes. Native Metal comparison remains pending.

## December 19 · Pausing on the trail

The guide now waits where the player paused the quest. Server prompts, site routing, the map and character picking use that spot. [Lockhand Bren](proofs/expedition-parked-Q8TFnOtZ/guide.webp) walked 4.22 m, stayed put, answered a mouse click beside a second NPC and resumed on 1. Reproduce with node client/e2e/expedition-turn.mjs 21838 --guide --escort --pause-guide --hero=alden. TestPausedGuideLocation covered dialogue and reward claims in all nine homelands. The 18 solo and 18 party routes passed targeted Go tests. Godot headless atlas_test.gd and field_civic_test.gd passed. After a pause and turn, the swimmer now returns at up to 5.8 m/s instead of 6.21 at 120 Hz. Data validation, balance smoke, client build and combat timing checks passed. A fresh full Go suite was still running at publication.

Reviewed [standing and moving jumps](proofs/expedition-parked-Q8TFnOtZ/travel.webp) in Chrome on build 21834, in roster order from Alden to Sol. Standing jumps held position and all nine heroes travelled and steered in the moving test. The orbit produced mostly rear views. Frame spacing varied and these captures do not establish profile or native motion quality.

## December 19 · Loot help and recruitment

Use ? in [Bags](proofs/expedition-advice-N05vZE8s/bags.webp) to compare Auto-loot, routing, Auto-pack and list order against current pack usage. Escape or the back arrow restores the selected item. Tested slash and Escape at 1280×720 and taps at 720×1152 with three heroes, including a six-digit balance in a private save. Headless field_bag_navigation_test.gd, field_bag_order_test.gd and field_loot_order_test.gd passed. [Party Orders](proofs/expedition-advice-N05vZE8s/orders.webp) now opens the suggested recruit without starting their story and explains healer protection on the button. Verified the server accepted Protect party. Inspected the [first story](proofs/expedition-advice-N05vZE8s/story.webp) separately. Class suggestions, checkpoints, reserves, replays and visits passed headless text checks. Physical touch and native presentation remain unverified for this change.

## December 19 · Reading overlapping attacks

In the [portrait comparison](proofs/expedition-boundary-AsBS6oiK/portrait.webp), resetting the camera used to put a warning across the selected jelly. The middle and right frames show the new target layout before selection and after Home. On [desktop](proofs/expedition-boundary-AsBS6oiK/desktop.webp) and emulated touch, Alden, Rook and Mira stayed in place while selecting the second cast, with the wolf still called out as the first danger. Checked 1087×843 mouse and 720×1152 touch through Acid spill. Fangs and bubbles separate the two attack boundaries. The [newt and mantis](proofs/expedition-boundary-AsBS6oiK/habitats.webp) use dark outlines around hot ivory and ice blue rims over lava and shallow water. Their models take precedence over shared combat effects. Godot headless field_target_test.gd and field_loot_select_test.gd passed. These captures do not cover physical touch or Metal.

## December 19 · Two casts at Lantern Ruins

When the selected enemy already poses the most urgent threat, the next exposed cast can now be selected directly beneath its warning. The server ranks threats to the controlled member first, then time to impact. Guarded nonlethal attacks drop out. Releasing a press after the caster changes or the countdown expires cannot select a different enemy.

Compared [mouse at 1280×720](proofs/expedition-crossfire-UGPfov69/web128.webp) and [emulated touch at 720×1152](proofs/expedition-crossfire-UGPfov69/tap129.webp) in headless Chrome on build 21829. Engaged shadeleaf from lanternLookout, selected Caustic bloom before Briar ambush landed, and checked the server target switched to ruin while the wolf stayed the urgent warning. Leadership stayed fixed and no movement path started. Verified TestSecondaryCast, TestIncomingImpact and related guard and counter tests, godot --headless --path godot --script scripts/field_target_test.gd --quit-after 100, make validate-data, make balance-sim, client combat read time and npm run build. The previous make test run finished successfully before this change.

## December 19 · Briar ambush at Lantern Ruins

Scout the [level-three pair](proofs/expedition-ambush-UJlCC4JC/view-0.webp) or approach the jelly from the west to isolate it. [Briar ambush](proofs/expedition-ambush-UJlCC4JC/view-1.webp) commits the wolf to its original mark. Sidestepping gives 1.4 seconds to strike back. [Caustic bloom](proofs/expedition-ambush-UJlCC4JC/view-2.webp) punishes an unguarded hit with a [wider acid spill](proofs/expedition-ambush-UJlCC4JC/view-3.webp). Guarding or escaping the first pool prevents the second. The authored levels, health, drops and patrol paths stay fixed.

Inspected headless Chrome build 21828 with a disposable level-three lanternLookout save and an engagement targeting shadeleaf. Ran make validate-data, make balance-sim and KITHLANDS_FOUNDER_PRESSURE=1 go test ./cmd/mill_preview -count=1 -v -run '^Test(LanternRuins|QuarryHoist|OriginOpening|ThirdLevelPressure|ReedWatch|Nettle|SoloPatrolArmor)' from server for the Go checks. TestLanternRuinsAmbush and TestLanternRuinsBloom separately covered saved attacks, moving targets, guarding, dodging and standing in the wider ring. Linked passive solo and duo attempts wiped. A passive trio survived with one down. Active solo, duo and trio attempts had no downs. All 38 builds beat the isolated jelly with either approach, with mean minimum health of 25.1% on ordinary attacks and 50.3% using basic skills.

## December 19 · Reading a dodge before impact

The warning now changes as the solo hero crosses the damage boundary. [Ashfall Orchard](proofs/expedition-evade-Ny9EXsbF/rook126.webp) calls out the second blast around the newt. [Glasshouse Hollow](proofs/expedition-evade-Ny9EXsbF/fenn126.webp) explains that a miss stuns the mantis. [Kingfisher Weir](proofs/expedition-evade-Ny9EXsbF/alden125.webp) shows when to hit back. Compared three private headless Chrome runs on build 21827 using Tab, End, Enter and S. No damage or enemy levels changed.

Ran make validate-data, make balance-sim and go test ./cmd/mill_preview -count=1 -run '^Test(OriginOpening|Habitat|GuideCombatHandoff|CampGuide|ImpactWarnings|GuardianTrialWarning)' from server for the Go checks. Reentry checks five centimetres on each side, followed by an interrupt. KITHLANDS_FOUNDER_PRESSURE=1 go test ./cmd/mill_preview -count=1 -v -run '^Test(FounderPressure|ThirdLevelPressure)$' compared all 38 starting builds. All won a single opening fight. With two identical opponents, ordinary attacks won 22 and basic skill use won 31. At level three the ravens patrol fell to ordinary attacks for six builds and to basic skills for all 38. The ruin patrol fell in all 76 trials. The duplicated packs are stress tests. These automated runs do not establish human reaction times.

## December 19 · Finding a guide from camp

Press R and select Homelands. A recruited hero’s [new quest](proofs/expedition-camp-6IKTwGHL/offer.webp) shows the decision and guide. Travel & track brings the party to the homeland entrance and pins the guide without accepting the quest or walking. After leaving an escort, the [resume card](proofs/expedition-camp-6IKTwGHL/resume.webp) shows the next task and points back to the guide. Tracked visits skip the merchant introduction that intercepted the first interaction.

Ran TestCampGuideOffer across nine homelands, plus TestVisitGuideEscort, TestVisitGuideClaim, TestGuidePinResume and TestGuideArchive. In headless Chrome, node client/e2e/expedition-turn.mjs 21826 --hero=alden --guide --from-camp used a disposable three-hero TestPartyFixture to open the tab, travel, cancel a choice, confirm the second route and revisit from camp. Inspected both arrivals and the corresponding cards. Also ran make validate-data, make balance-sim, Prettier, the client combat read time test and npm run build. Native layout and physical touch remain unverified.

## December 19 · Bringing the party back to a guide

After recruitment, take the party to a homeland and talk to its guide. [Bren’s two routes](proofs/expedition-visit-ltla6wzT/talk.webp) are available on a return visit. [Save the tools](proofs/expedition-visit-ltla6wzT/confirmed.webp) starts with the boat hook. Leaving pauses the journey. The journal offers party travel back to the guide, retaining work completed and restarting interrupted timed deliveries at pickup. A saved reward has one local turn-in. Completed guides remember the decision and keep supplying the corresponding contract reward.

TestVisitGuideEscort walked both routes in all nine homes, leaving, reloading and returning before checking the chapter, lineup and a repeated claim. The 26 guide, fellowship and homeland visit tests passed with GOMAXPROCS=2 go test ./cmd/mill_preview -count=1 -run 'Test(VisitGuide|Guide|Fellowship|HomelandVisit|QuestHost)' from server. Ran make balance-sim and node client/e2e/expedition-turn.mjs 21823 --hero=alden --guide --visit-party using TestPartyFixture with KITHLANDS_VISIT_FIXTURE=alden and KITHLANDS_PARTY_FIXTURE pointing at visit.json in the build. Headless Chrome covered a three-hero arrival, preview, cancel, stale reply and confirmation.

## December 19 · Clearing the town camera

Compared the [original view](proofs/expedition-sight-wBzgQRvp/116.webp), [rejected dark facades](proofs/expedition-sight-wBzgQRvp/118.webp) and [final cutaway](proofs/expedition-sight-wBzgQRvp/119.webp) at the same three angles. Seven building types cut down to their foundations when they block the party. Mesh dimensions now come from the material so the walls retain their vertex colors. Checked a mounted orbit and Home reset with node client/e2e/expedition-mount.mjs 21823 --sightlines in headless Chrome. The fountain can still clip at close range. Native review remains open.

## December 19 · Riding and running through bends

Mounts lean into a bend according to turn rate and forward speed. The rider absorbs part of the roll instead of adding a second lean. Reversing changes the bank direction. Strafing, stationary pivots, stops and jumps relax the bank. Fenn’s tail follows the combined roll. Testing the rider correction alone initially broke all six fluke checks. All passed after including saddle roll.

Godot headless scripts/field_jump_test.gd passed. [Saddle and combined rider roll](proofs/expedition-banking-uRw7lXaS/bank.csv) compare nine mounts in both directions at 30, 60 and 120 Hz. At 6.67 m/s and 2 rad/s, the bay banked about 6.1° and the rider about 4.8°. [Hoof drift](proofs/expedition-banking-uRw7lXaS/contact.csv) peaked at 0.0012 m/s across 81 speed and rate combinations. Ran node client/e2e/expedition-mount.mjs on builds 21818 and 21820 with --walk --walk-turns --turn. [Canter](proofs/expedition-banking-uRw7lXaS/turn.webp) and [walk](proofs/expedition-banking-uRw7lXaS/walk-turn.webp) show the former build above the current one. Chrome frame timing and positions vary. The camera still shows stippled edges on intervening buildings.

Tight corners retain recent movement timing while reversals still reset it. Compared scripts/field_cadence_test.gd on the stride code from 9c51b412 and this build. [34 of 72 bends](proofs/expedition-banking-uRw7lXaS/corners.csv) had stalls before and none after. All 192 timing cases and scripts/field_stride_test.gd passed. Ran node client/e2e/expedition-turn.mjs 21820 --hero=fenn --guide --escort --bend. [Fenn and the guide](proofs/expedition-banking-uRw7lXaS/fenn.webp) changed direction and held position. Native rendered motion review remains open.

## December 19 · From recruitment to a companion quest

A newly active companion’s [camp card](proofs/expedition-bond-zkCpI3WI/joined.webp) shows their next quest level and contact. The level 2 party can [read Brin’s level 4 offer](proofs/expedition-bond-zkCpI3WI/bond.webp) without accepting it. Miner Linn is 60 m northeast. The journal identifies the Copper Thief and points to Warden Elin for easier work. After pinning and [reloading](proofs/expedition-bond-zkCpI3WI/camp-2.webp), the party is still at camp with the offer waiting. Combat, a solo story, a reserve hero or no remaining bond hides the link.

Ran node client/e2e/expedition-party.mjs 21818 --recruit and again with --mouse. The first export hid the card for a story record with an empty ID. Added regression coverage and verified the corrected export. Ran Godot headless scripts/field_journal_test.gd, scripts/quest_sheet_test.gd and scripts/field_road_test.gd -- shared/field_wilderness.json. Ran go test ./cmd/mill_preview -run '^Test(ApproachPractice|InvestigationAdvice|MemoryBranches|CompanionEvidence|RecruitCampReview|ReserveJoinClass|RejoinSplitHunt)$' -count=1 from server, make validate-data, make balance-sim, Prettier, client combat read time test and npm run build. The earlier full make test run passed. Browser checks used Brin in Chrome at 1280×720.

## December 19 · Keeping both heroes after homecoming

At the end of Brin’s story the [camp card](proofs/expedition-recruit-tvVNl5GJ/camp-1.webp) now offers a [lineup review](proofs/expedition-recruit-tvVNl5GJ/review.webp) when Alden already fills the tank slot. The server offers Ember Mage for the open damage slot. Change and join keeps Alden in command and opens [Brin’s party controls](proofs/expedition-recruit-tvVNl5GJ/joined.webp). Inspect gear, roster and Done remain available without changing classes. A [reloaded adventure](proofs/expedition-recruit-tvVNl5GJ/camp-2.webp) keeps both heroes and the new class.

Ran node client/e2e/expedition-party.mjs 21816 --recruit and again with --mouse. The fixture plays Brin’s story using the Go test helpers through homecoming. The browser handles review, confirmation, returning to the field and reloading from the adventure shelf. Ran go test ./cmd/mill_preview -run '^Test(RecruitCampReview|ReserveJoinClass)$' -count=1 in server, Godot headless scripts/field_journal_test.gd and scripts/field_class_picker_test.gd, Prettier and gofmt.

## December 19 · Inspecting allies under attack

Hold a portrait to see the hero’s current priorities, threat and incoming aid. The card updates independently of combat warnings and stays up for 3.5 seconds after release. Compare [holding Oren](proofs/expedition-party-yKJeENHK/member.webp) with [release](proofs/expedition-party-yKJeENHK/released.webp) as threat changes from 34% to 44%. Rowan remains in control and Vesper, the ground warning, the cast and Daze are visible together. The first placement obscured Vesper. The revised card checks projected actor positions while open.

Ran node client/e2e/expedition-party-battle.mjs 21816 --court --tall --inspect-party --rewards with an isolated party. No skill or handoff was sent during the hold. Defeated Vesper, inspected [loot](proofs/expedition-party-yKJeENHK/rewards.webp) and checked the [receipt](proofs/expedition-party-yKJeENHK/collected.webp) against inventory and gold. Corrected the test’s stale touch coordinate for approaching a distant body. Ran Godot headless scripts/field_resume_test.gd, scripts/field_finds_test.gd and scripts/field_action_tip_test.gd, make validate-data, make balance-sim, client combat read time test, Prettier and npm run build. Chrome touch emulation only.

## December 19 · Opening objectives and rewards

All nine stories now name the actual puzzle at the two early trials. The [tracker](proofs/expedition-rewards-E82d7Q3Q/start.webp) gives the next task without attaching the ten-step journey counter to a single object. The journal distinguishes an [offer](proofs/expedition-rewards-E82d7Q3Q/offer.webp) from an [accepted chapter](proofs/expedition-rewards-E82d7Q3Q/rook.webp). It keeps the current completion reward visible beside the objective. The preview accounts for company experience, separate training, fitted heirlooms, recruitment and previous claims. Optional [homeland details](proofs/expedition-rewards-E82d7Q3Q/homeland.webp) have their own view with a [return link](proofs/expedition-rewards-E82d7Q3Q/back.webp).

Ran node client/e2e/expedition-turn.mjs 21814 --opening --hero=rook and again with --hero=fenn --analog. Both used movement commands on private saves, F to open, Enter to accept and J to check rewards. Checked [Fenn’s quest](proofs/expedition-rewards-E82d7Q3Q/fenn.webp) and Rook’s side quest link and return. Earlier browser checks on 21813 covered Alden. Ran go test ./cmd/mill_preview -run '^Test(Trial.*|CampTrialResume|JournalOpening|OriginRewardPreview.*|StoryNotes|Homecoming.*|Chronicle.*|CareerOrigins|FounderOrigins)$' -count=1 in server, godot --headless --path godot --script "$PWD/scripts/field_journal_test.gd" --quit-after 600, make validate-data, make balance-sim, client combat_read_time.test.js, Prettier and npm run build. The full Go suite for this change is still running.

## December 19 · Volcanic and aquatic crests

The old strand treatment left the basalt spires and parts of the fins behind. Compare [before](proofs/expedition-crests-WDSTTeTc/before.webp), [after](proofs/expedition-crests-WDSTTeTc/angle.webp), [front](proofs/expedition-crests-WDSTTeTc/front.webp) and [touch](proofs/expedition-crests-WDSTTeTc/touch.webp). Columns show Natural, Swept back, High crown and Twin braids. One shape now carries the four volcanic and six reef surfaces together. The sweep tapers toward the trailing fins to avoid a kink. The brow stayed fixed across all six alternate shapes.

Ran node client/e2e/expedition-headwear.mjs 21812 --crests with mouse and --touch. Created [Fenn with swept fins](proofs/expedition-crests-WDSTTeTc/resumed-mouse.webp) and [Rook with a high crown](proofs/expedition-crests-WDSTTeTc/resumed-touch.webp), then checked level, silver wings and appearance after reloading both saves. Ran Godot headless scripts/field_head_test.gd for all 38 fittings and scripts/field_civic_test.gd for 54 resident outfits and 162 conversations before the final fin adjustment. Repeated field_head_test.gd after the adjustment. Also ran make validate-data, make balance-sim, Prettier, client combat_read_time.test.js and npm run build. Native visual comparison remains open.

## December 19 · Scouting into melee

End keeps the camera on the selected target as it approaches. Close combat regains overhead clearance without changing the chosen bearing. Turning manually or switching targets clears the automatic framing. Inspected target selection, close combat, mouse orbit and Home reset on [desktop](proofs/expedition-field-wTBBFae4/desktop.webp) and [portrait](proofs/expedition-field-wTBBFae4/tall.webp). Both parties defeated Vesper using node client/e2e/expedition-party-battle.mjs 21810 --court --melee-view --focus-view with --desktop and --tall. The portrait run used touch selection and keyboard focus. Godot headless field_pick_test.gd checked 144 combinations of viewport, distance and bearing. Ran make validate-data, make balance-sim, client combat_read_time.test.js, Prettier on the three browser scripts and npm run build.

## December 19 · Mounted head and neck motion

The neck extends over the apex and draws back before the front feet land. The head counter-rotates against body pitch. Both motions follow reduced motion settings. Inspected the [bay’s standing jump](proofs/expedition-field-wTBBFae4/jump.webp) with node client/e2e/expedition-mount.mjs 21810 --standing-jump --close --profile. The six frames are ordered samples, with gaps between poses. Ran godot --headless --path godot --script "$PWD/scripts/field_jump_test.gd" --quit-after 20000 with -- --contacts-only and again without filters. All 54 rider contacts and 63 standing cases passed across nine mounts. Visual review of the other eight mounts remains open.

## December 19 · Ashfall road edges

Folded orchard leaves collect in patches around the brass edging and pieces of clinker break up the road margins. The new geometry stays in the existing plaza mesh. Both kiln sizes keep the same paving layout and clear centers. Checked [Rook's arrival](proofs/expedition-field-wTBBFae4/ashfall.webp) in Chrome using node client/e2e/expedition-turn.mjs 21810 --hero=rook --jump --trail. Ran godot --headless --path godot --script "$PWD/scripts/field_kiln_test.gd" --quit-after 600 for both sizes and 16 approaches. Native comparison remains open.

## December 19 · Compare skills before creation

Choose Compare and switch between Stats and Skills. Each row shows the starting ability’s mana cost and cooldown and the level-two effect. Compare [Alden on desktop](proofs/expedition-skills-Z1BedsIS/mouse-skills-alden.webp) and [portrait](proofs/expedition-skills-Z1BedsIS/touch-skills-alden.webp) with [Brin on desktop](proofs/expedition-skills-Z1BedsIS/mouse-skills-brin.webp) and [portrait](proofs/expedition-skills-Z1BedsIS/touch-skills-brin.webp). Selected Pine Hunter in [both](proofs/expedition-skills-Z1BedsIS/mouse-compare-choice.webp) [layouts](proofs/expedition-skills-Z1BedsIS/touch-compare-choice.webp). The new level-one hero [reloaded on desktop](proofs/expedition-skills-Z1BedsIS/mouse-restored.webp) and [in portrait](proofs/expedition-skills-Z1BedsIS/touch-restored.webp) with the selected equipment.

Ran go test ./cmd/mill_preview -run '^TestAllClassLessons$' from server against the live action bar for every class selection. Ran godot --headless --path godot --script "$PWD/scripts/field_class_picker_test.gd" --quit-after 600, node client/e2e/expedition-headwear.mjs 21809 --compare with and without --touch, make validate-data, make balance-sim, client combat_read_time.test.js, Prettier and npm run build. Chrome emulated touch. Physical tablet and native visual checks remain open.

## December 19 · Tracking a town assignment

The [result at the ferry](proofs/expedition-job-3UNmsb56/work-result.webp) offers a choice to track the tank’s work. The [map](proofs/expedition-job-3UNmsb56/work-map.webp) points northeast 35 m without uncovering unexplored terrain. Tapping Track Little Lock in the [roster](proofs/expedition-job-3UNmsb56/project-roster.webp) switched the [HUD](proofs/expedition-job-3UNmsb56/switched.webp) to Mira’s job 88 m southeast. [Reopening the roster](proofs/expedition-job-3UNmsb56/roster-switched.webp) confirmed the change. The party stayed beside Ivo throughout.

Ran node client/e2e/expedition-council.mjs 21808 alden --hints --visit using Chrome touch emulation. Ran go test ./cmd/mill_preview -run '^Test(VisitingInstructorBesideProject|TownProject.*|Residents|HomelandTraining|HomelandVisit.*)$' from server. All nine towns retained the destination on reload, rejected another town’s work and completed jobs, and allowed clearing the pin. Ran godot --headless --path godot --script "$PWD/scripts/field_journal_test.gd" --quit-after 600, make validate-data, make balance-sim, Prettier, client combat_read_time.test.js and npm run build.

## December 19 · Town projects at the work site

Select Town project at the work site to see the assigned party member, local problem and two actions. The roster still shows all assignments. At shared instructors F still starts training. Each of the 27 jobs now has an authored consequence for a wrong answer. Success names the worker, mastery gained and next site. The last job leads to a workshop choice between gold and materials.

Chrome at 1280×720 showed [Ivo’s signal](proofs/expedition-workshop-DsllkG5S/87-project.webp), [the ferry catching on the chain](proofs/expedition-workshop-DsllkG5S/87-retry.webp) and [Rook’s mastery and next stop](proofs/expedition-workshop-DsllkG5S/87-work-result.webp). At 820×1180 the party could [brew or finish the school](proofs/expedition-workshop-DsllkG5S/88-bench.webp), [choose payment](proofs/expedition-workshop-DsllkG5S/88-payment.webp) and [see the children return and the actual reward](proofs/expedition-workshop-DsllkG5S/88-receipt.webp). Ran node client/e2e/expedition-council.mjs 21806 alden --hints --visit and node client/e2e/expedition-council.mjs 21806 fenn --bench --materials --portrait. Touch emulation opened the first task. Keyboard numbers selected the answers. Both tests used isolated party saves.

Ran go test ./cmd/mill_preview -run '^Test(VisitingInstructorBesideProject|TownProject.*|Residents|HomelandTraining)$' from server. Tests exercise all nine towns, premature and stale choices, retries, completed jobs and repeat payment attempts. Also ran make validate-data, make balance-sim, client combat_read_time.test.js, Prettier and npm run build.

## December 19 · Returning to an instructor

The visiting-party timeout came from [the town project taking the first action](proofs/expedition-tutor-rSA6L1U6/82-instructor.webp). At shared story hosts F now starts the [conversation](proofs/expedition-tutor-rSA6L1U6/84-instructor.webp). Tapping the [separate project](proofs/expedition-tutor-rSA6L1U6/84-project.webp) still shows the role assignment. In Chrome touch emulation at 1280×720 the [old layout](proofs/expedition-tutor-rSA6L1U6/83-training.webp) put the second technique below the fold. The [reply](proofs/expedition-tutor-rSA6L1U6/84-hint-1.webp) and [two techniques plus receipt](proofs/expedition-tutor-rSA6L1U6/84-training.webp) fit beside the party. [Rook selected Kindling](proofs/expedition-tutor-rSA6L1U6/85-trained.webp) without receiving another item.

Ran go test ./cmd/mill_preview -run '^Test(VisitingInstructorBesideProject|TownProject.*|Residents|HomelandTraining)$' from server across nine origins. Ran godot --headless --path godot --script "$PWD/scripts/field_dialogue_test.gd" --quit-after 600 for mouse and touch layouts at three sizes. Ran node client/e2e/expedition-council.mjs 21805 alden --hints --visit and node client/e2e/expedition-council.mjs 21805 rook --visit --keyboard, Prettier, combat_read_time.test.js and npm run build. Alden's fixture uses the end of the approach path. Rook's existing fixture starts on the instructor. Physical tablet review remains open.

## December 19 · A lesson from the ferryman

Each of the nine instructors responds to both mistaken answers. The last attempt determines the clue when the player reopens the conversation. Older saves with two equally ranked mistakes keep their eliminated options and show the first matching hint.

Ran go test ./cmd/mill_preview -run '^Test(Residents|ResidentReunion|HomelandTraining)$' from server, make validate-data, make balance-sim, the combat_read_time client test, Prettier and npm run build. A visiting-party fixture timed out before the conversation opened. The starter fixture in node client/e2e/expedition-council.mjs 21803 alden --hints --keyboard passed in headless Chrome. At [the instructor](proofs/expedition-instructor-ExnYChAd/instructor.webp), Ivo explains [the bell](proofs/expedition-instructor-ExnYChAd/hint-1.webp) and [the sack](proofs/expedition-instructor-ExnYChAd/hint-2.webp). Closing and reopening kept each answer. Choosing the rope gave [one reward and two techniques](proofs/expedition-instructor-ExnYChAd/training.webp). The fixture places Alden directly on the instructor, so it does not test approach spacing.

## December 19 · Light on the doorstep

The existing entrance lamps now have a ground pattern baked into the contact map. Compare the kiln [before](proofs/expedition-threshold-TYU6vZ4w/78-rook-kiln-threshold.webp) and [after](proofs/expedition-threshold-TYU6vZ4w/79-rook-kiln-threshold.webp). The cooler reflections are subtler at the glasshouse [before](proofs/expedition-threshold-TYU6vZ4w/78-fenn-glasshouse-threshold.webp) and [after](proofs/expedition-threshold-TYU6vZ4w/79-fenn-glasshouse-threshold.webp) and the dispensary [before](proofs/expedition-threshold-TYU6vZ4w/78-fenn-dispensary-threshold.webp) and [after](proofs/expedition-threshold-TYU6vZ4w/79-fenn-dispensary-threshold.webp).

FIELD_GLASS=1 node client/e2e/expedition-benchmark.mjs ran against separate Chrome exports on 21800 and 21802. The three views retained 113, 98 and 59 draw calls respectively. Headless field_terrain_test.gd checked the sign and placement of the light at three orientations for each building and terrain in all nine homelands. Matched Metal review is outstanding.

The normal export passed node client/e2e/expedition-party-battle.mjs 21793 --court. Rowan and the shield effects partly obscure [Vesper in melee](proofs/expedition-pivot-6oM4zrSl/fight.webp). The [defeat](proofs/expedition-pivot-6oM4zrSl/result.webp) advanced the quest to Old Tor and left the drop for pickup.

## December 19 · Reading a counter during a heal

Holding Daze [covered Rowan and Vesper](proofs/expedition-skill-2kSsrrFl/56-tall.webp). The [portrait card](proofs/expedition-skill-2kSsrrFl/58-tall.webp) temporarily uses the quest area when the lower placement hides more of the party. Compare the [desktop approach](proofs/expedition-skill-2kSsrrFl/58-desktop.webp) with [Alden’s interrupt during Mira’s heal](proofs/expedition-skill-2kSsrrFl/58-cast.webp).

Ran godot --headless --path godot --script "$PWD/scripts/field_action_tip_test.gd" --quit-after 500 and node client/e2e/expedition-party-battle.mjs 21787 --court --preview --inspect-skill with --desktop and --tall. Neither inspection issued a target or action. The --incoming --inspect-skill run checked that the heal remained in progress through capture and resolved once after handoff. Client combat_read_time.test.js, Prettier and npm run build passed. Portrait used Chrome touch emulation.

## December 19 · Fighting Vesper at close range

The [original fight](proofs/expedition-pivot-6oM4zrSl/fight.webp) hid Vesper behind Rowan. The camera now rises when the leader and selected foe line up in melee at the default bearing. Manual orbit and reduced motion disable the adjustment. Damage labels favor spaces beside both actors. The reticle uses one pointer and wider brackets on elites.

Compare the [first side view](proofs/expedition-melee-Ib1yQ6vE/65-desktop-manual.webp) with the [adjusted stance](proofs/expedition-melee-Ib1yQ6vE/75-desktop-manual.webp). The large wolf’s resting snout extended 1.91 m from its center. The revised pose brings it back to 1.23 m. The hind legs step sooner on bends to accommodate the change. Server positions and attack distances are unchanged.

Ran node client/e2e/expedition-party-battle.mjs 21796 --court --melee-view with --desktop and --tall. Both parties defeated Vesper. Inspected [desktop](proofs/expedition-melee-Ib1yQ6vE/75-desktop-wide.webp), [close](proofs/expedition-melee-Ib1yQ6vE/75-desktop-close.webp) and [reset](proofs/expedition-melee-Ib1yQ6vE/75-desktop-fight.webp), then [portrait](proofs/expedition-melee-Ib1yQ6vE/75-tall-wide.webp), [close](proofs/expedition-melee-Ib1yQ6vE/75-tall-close.webp), [drag before](proofs/expedition-melee-Ib1yQ6vE/65-tall-manual.webp), [drag after](proofs/expedition-melee-Ib1yQ6vE/75-tall-manual.webp) and [Home](proofs/expedition-melee-Ib1yQ6vE/75-tall-fight.webp). The close portrait view still crops part of the wolf’s back. Z selected close zoom. Browser touch emulation used mouse drag for orbit.

Headless Godot passed field_creature_contact_test.gd, field_pick_test.gd, field_reticle_test.gd, combat_text_test.gd, field_patrol_test.gd, field_motion_test.gd and field_outfit_motion_test.gd. Tested 54 bites across three sizes at 30, 60 and 120 Hz. Prettier, combat_read_time.test.js and npm run build passed.

## December 19 · Ground patrol turns

A wolf reversing over 30 cm could finish 134° short at 120 Hz. Seven ground rigs now finish turning after arrival and yield to fresh targets. The [reef mantis](proofs/expedition-pivot-6oM4zrSl/fenn.webp) and [kiln newt](proofs/expedition-pivot-6oM4zrSl/rook.webp) use the arc of each foot around the body to step through the turn. The seven views in each sheet show ticks 0, 6, 12, 18, 24, 36 and 60 at 60 Hz. The browser waits for each capture before changing poses.

Compared [120 before and after turns](proofs/expedition-pivot-6oM4zrSl/angles.csv) at 12, 30, 60 and 120 Hz. The largest remaining error was 0.113°. Headless Godot passed field_creature_contact_test.gd, field_bank_test.gd, field_patrol_test.gd and field_motion_test.gd. The contact test checks a lifted toe and recovery during benchmark predator reversals. The bank test checks straight strides for three sizes. Neither guarantees zero foot drift throughout a pivot.

Run FIELD_PIVOT=1 node client/e2e/expedition-benchmark.mjs 21792 against an isolated FIELD_PROFILE=1 export. The first server started before pack registration and missed assets. The first capture sequence also advanced before Chrome finished saving the frames. The accepted run used a fully built export and waited for Chrome acknowledgement. Native Metal review remains open.

## December 19 · Ashfall GPU timing

The native profile now measures viewport GPU milliseconds separately from presentation intervals during eight alternating Ashfall samples. Windows with fewer than ten usable samples or less than 90% coverage omit percentiles. Headless Godot 4.7.2 loaded field_profile.gd and verified the median, 95th percentile and insufficient sample cases using synthetic timings. No Metal measurements are claimed.

With permission to open a Mac window, use `FIELD_PROFILE=1 FIELD_BENCHMARK=1 FIELD_COAST_MOTION=1 FIELD_LAVA_BOUNCE=1 FIELD_QUALITY=high FIELD_PORT=21788 PROFILE_OUT="$(mktemp -d "$PWD/client/tmp/metal-XXXXXXXX")/mac" nice -n 19 bash scripts/expedition.command mac --resolution 1280x720 --disable-vsync` on a free port. Compare gpu-heat rows 1, 2, 4 and 7 with rows 0, 3, 5 and 6. Keep the display visible throughout. Review both arrivals, clean frames, geology close-ups and motion against the browser captures.

## December 19 · Boss room sightlines

Compared the [empty strip above Vesper](proofs/expedition-sight-yTSrhp9d/tall.webp) with the new [resin seams](proofs/expedition-cavern-TmjCcXNx/den-tall.webp) and [desktop view](proofs/expedition-cavern-TmjCcXNx/den-desktop.webp). A single mesh per boss chamber follows the room edges, skipping the passage tiles. The first version had steep back-facing folds and regular horizontal stripes. Revised the corners and sampled mineral cracks with a second tilted texture coordinate. The existing geology texture supplies both samples.

Inspected the [Belfry Queen](proofs/expedition-cavern-TmjCcXNx/belfry-desktop.webp) and [portrait tracker clearance](proofs/expedition-cavern-TmjCcXNx/belfry-tall.webp) after the tracker hid the Queen on approach. Account for the journal even when a target is left of the target panel. Checked the [Iron Steward from the bridge](proofs/expedition-cavern-TmjCcXNx/steward-desktop.webp) and [after looking toward him](proofs/expedition-cavern-TmjCcXNx/steward-tall.webp). The Steward fixture isolates the captain after the escorts. These are approach checks, not full fights.

Ran field_heartwood_test.gd and field_pick_test.gd with headless Godot. Checked four doorway orientations and three screen sizes. Ran node client/e2e/expedition-party-battle.mjs 21785 --court --preview for Vesper, --belfry and --steward, each desktop and with --tall. All six selections matched the preview without pursuit. The portrait Steward check used End to face the target. Native Metal, physical tablet and unrestricted orbit checks remain open.

## December 19 · Keeping Vesper in view

Compare the [original desktop](proofs/expedition-preview-nR8Z2vV4/desktop-selected.webp) and [portrait](proofs/expedition-preview-nR8Z2vV4/tall-selected.webp) views to the [revised desktop](proofs/expedition-sight-yTSrhp9d/desktop.webp) and [portrait](proofs/expedition-sight-yTSrhp9d/tall.webp) views. The camera eases away from the target panel and the portrait quest tracker when scouting. It preserves the manual heading and zoom settings and skips the adjustment in reduced motion. The first portrait attempt still covered Vesper’s snout. The revised view clears the face, feet and alert. It exposes a dark strip above the far wall in portrait. Check the arena backdrop and other boss rooms before closing the camera review.

Ran godot --headless --path godot --script "$PWD/scripts/field_pick_test.gd" --quit-after 500 and checked the output for script errors. Ran node client/e2e/expedition-party-battle.mjs 21782 --court --preview and repeated with --tall. Both passed without pursuit. Full make test passed for the scouting server changes. The camera pass changes only Godot and its projection tests.

## December 19 · Clues before the council

Each fifth story objective introduces the person or evidence behind the next investigation. [Fenn’s patient](proofs/expedition-handoff-RChpkszB/fenn-handoff.webp) identifies green glass without choosing a cure on the player's behalf. [Kes confirms the tint](proofs/expedition-handoff-RChpkszB/fenn-answered.webp) only after the player chooses it. Pip’s greeting explains the bubble mark. [Rook](proofs/expedition-handoff-RChpkszB/rook-handoff.webp) sees something beating in the ash. [Brin](proofs/expedition-handoff-RChpkszB/brin-handoff.webp) counts three children and four lunch boxes.

Ran make validate-data and go test . -run '^TestChronicleChoices$' -count=1 under server/cmd/mill_preview. The full Go suite passed during this work. Ran node client/e2e/expedition-council.mjs 21779 HERO --handoff for all nine heroes in private saves beginning at the council visit. Inspected each journal and each confirmed choice. The test checks the title, objective, second choice, reward and follow-up after dismissing and reopening. Corrected an outdated assertion about the route title and moved portrait taps inside the controls for longer text. The browser fixture skips the earlier fights and does not test Pip’s quiz.

## December 19 · Scouting a patrol

The server identifies the first eligible patrol within 14 metres and checks that the displayed enemy remains eligible when selected. If patrols trade places the selection stays with the one shown. After selection Tab resumes cycling. Tested stable ties, moving patrols, combat and stale range with go test . -run 'Test(Scout|Tab|Target)' -count=1 in server/cmd/mill_preview. The first preview cut off the end of Vesper’s title. Both frames now fit the name to the available width.

Ran node client/e2e/expedition-party-battle.mjs 21779 --court --preview and repeated with --tall. Inspected [desktop preview](proofs/expedition-preview-nR8Z2vV4/desktop-preview.webp), [Tab selection](proofs/expedition-preview-nR8Z2vV4/desktop-selected.webp), [portrait preview](proofs/expedition-preview-nR8Z2vV4/tall-preview.webp) and [touch selection](proofs/expedition-preview-nR8Z2vV4/tall-selected.webp). Vesper approached from 6.3 to 6.1 metres while the party stayed put. Neither input initiated combat. The selected card still covers part of the boss in the close view.

## December 19 · Tracking a runner in photo mode

Hiding the interface slowed close tracking from 20 to 7 per second. Keep the same follow rate with or without the interface outside combat. Run node client/e2e/expedition-turn.mjs 21777 --gait --hero=oren and repeat with --hero=alden. Both passed in headless Chrome. Inspected [Oren](proofs/expedition-follow-7HiAw90c/oren-cam39.webp) and [Alden](proofs/expedition-follow-7HiAw90c/alden-cam39.webp) running, jumping and stopping. Both stayed near the middle of the viewport. These captures include a wider strip than the earlier gait sheets. The doorway still overlaps Oren's feet at the frame.

## December 19 · Weight transfer on foot

Hips and shoulders previously turned together. The eight walking rigs now shift the leading hip forward against the shoulder swing and roll over each boot's sole. Fenn retains the swimming motion. [Alden](proofs/expedition-gait-hTBMy3kF/alden.webp) and [Brin](proofs/expedition-gait-hTBMy3kF/brin.webp) show the change most clearly. Inspected all nine browser sheets from node client/e2e/expedition-turn.mjs 21776 --gait --roster. Rows show walking, running, then stopping and backing up. Some running and jumping captures cropped the leading edge. Oren stops behind a post. Widened the capture for future runs. Head stability, other angles and native comparison remain open.

[Foot and hip measurements](proofs/expedition-gait-hTBMy3kF/measurements.txt) cover 96 combinations of race, direction, speed and frame rate. Headless field_stride_test, field_pivot_test, field_motion_test, field_outfit_motion_test and field_jump_test with --impulse and --running passed, including 384 running jumps.

## December 19 · Armor between breakpoints

Alden’s Bracken mail adds six armor and raises normal absorption from one to three. Checked the [loot tooltip](proofs/expedition-protection-dKcUqNIb/desktop-hint.webp), [portrait inspection](proofs/expedition-protection-dKcUqNIb/portrait-inspect.webp) and [Bags after restarting](proofs/expedition-protection-dKcUqNIb/desktop-bag.webp) with node client/e2e/expedition-loot.mjs 21775 --inspect --armor. An earlier layout buried the change below the scroll cutoff. Comparisons now come first.

TestArmorPreview, TestGearChangeMatchesActualStats, TestGearRatingForecast, TestReserveFitting and TestLootPreviewFollowsParty cover thresholds, incoming hits, changing sets, treatment previews, reserve equipment and switching leaders. The forecast uses current buffs. A reserve needs a valid party projection for the extra line. Workshop and reserve forecasts were checked in Go. The browser checks used emulated touch and mouse. Nine equipment client tests, the client build and make balance-sim passed.

## December 19 · The Cinderling’s trail

The Ember Jar directs players to follow tracks. The [circle by the jar](proofs/expedition-prints-9MDMBeXx/rook-prints0.webp), [crossing](proofs/expedition-prints-9MDMBeXx/rook-prints1.webp) and [burned wood by the den](proofs/expedition-prints-9MDMBeXx/rook-prints2.webp) now show the route. One mesh follows the two story sites. The marks stay after the encounter. The first capture exposed prints below the nursery paving. The second raised them above the copper trim and reduced glare on the wheel tracks. A few prints fade where the ash thins.

Ran field_exterior_test.gd and field_botany_test.gd headlessly. The exterior test checks district transitions, trail bounds, nursery clearance and separation of the orchard and reef materials. FIELD_ASH_TRAIL=1 node client/e2e/expedition-benchmark.mjs 21772 captured the route in isolated headless Chrome. Inspected [Ashfall with HUD](proofs/expedition-prints-9MDMBeXx/rook.webp) and [without](proofs/expedition-prints-9MDMBeXx/rook-clean.webp), plus [Glasshouse with HUD](proofs/expedition-prints-9MDMBeXx/fenn.webp) and [without](proofs/expedition-prints-9MDMBeXx/fenn-clean.webp). The three trail views use fixed cameras. Native Metal comparison and an unaided player navigation test remain open.

## December 19 · Comparing classes and starting protection

Choose Compare to see [Alden’s four classes](proofs/expedition-compare-5zlbionp/compare-choice.webp) or [Brin’s five](proofs/expedition-compare-5zlbionp/compare-brin.webp). Click a row and press Escape or Show hero to see [the selected loadout](proofs/expedition-compare-5zlbionp/compare-model.webp). I checked that the [portrait layout](proofs/expedition-compare-5zlbionp/touch.webp) fits all five choices. The headless Chrome runs used client/e2e/expedition-headwear.mjs with --compare, then --compare --touch. Both created Rowan as a Pine Hunter after visiting Brin and returning. The field and reload agreed on level, stats, equipment, appearance and headwear. Touch was emulated.

The original Stonebreaker inherited zero armor from the brawler. The field now applies the starter material minimum before reinforcement, passive traits and earned gear. TestFounderLoadouts checks every one of the 38 combinations. TestStarterDefense checks a reserve swap, incoming damage, weave and reload. The headless field_class_picker_test.gd exercise covered three through five rows in both layouts. The two character detail Vitest files passed 18 tests. The client build, shared data validator and balance simulator passed.

With KITHLANDS_FOUNDER_PRESSURE=1, TestFounderPressure and TestThirdLevelPressure ran 380 fights. All 38 starters beat one opening foe. Using a starter skill raised wins against two from 22 to 31 and against three from 9 to 25. At level three, 6 of 38 beat the Briar Wolf with basic attacks alone and all 38 won with skills. All could isolate the Moss Jelly and win. TestLanternRuins pairs that jelly with its patrolling wolf. The idle solo hero fell, while active solo play won with two counters. The pair and trio both survived active play without a down. I kept the easier isolated encounter as a reward for pulling carefully.

## December 19 · Interrupting a second attacker

In a staged Ninth Lock battle, Alden kept the ink moth selected while Scrip cast Stormbreak. Compare the [warning](proofs/expedition-incoming-pEzUudY3/alert.webp) with [letting the attack land](proofs/expedition-incoming-pEzUudY3/hit.webp). Alden dropped from 89 HP to 44. On a replay I [selected Scrip](proofs/expedition-incoming-pEzUudY3/select.webp) and [interrupted him](proofs/expedition-incoming-pEzUudY3/stop.webp) with Daze. Alden kept 89 HP. The other two heroes moved clear. I inspected the desktop views at 1280×720 and the [portrait warning](proofs/expedition-incoming-pEzUudY3/touch.webp) and [selection](proofs/expedition-incoming-pEzUudY3/tap.webp) in 768×1024 Chrome touch emulation.

Warnings prioritize attacks on the controlled hero, then time to impact. Ties favor the current target. A shield suppresses the prompt unless the hit would still kill someone. The selection button cancels if the caster changes or expires before release. Tested with TestIncomingImpact, TestSelectThreateningCast, TestExposedParty, TestExposedNamesakes, TestExposedThroughGuard, TestCounterHint, headless field_notice_test.gd and field_target_test.gd. The earlier full make test passed on d339b118. The browser fixture used stewardParty with the Tempest opening aimed at the leader and the ink moth selected.

## December 19 · Dodging the first attack

The first two patrols in Alden, Mira, Brin, Kest, Vara, Oren and Sol use 14 named attacks with independent timing and range. Bats and wolves rush the original mark. Slimes and stone throwers stay back. If everyone clears the circle the enemy is stunned for 1.45 to 1.95 seconds. Rook and Fenn keep their existing vent and surge fights.

I inspected the [warning](proofs/expedition-openers-G5MrVilT/warning.webp) and [counterattack cue](proofs/expedition-openers-G5MrVilT/opening.webp) in headless Chrome using isolated starter saves. Alden kept 35 HP after backing away from Rope dive. Brin also dodged Tunnel rush in the first pass. I replaced the stale detection notice and checked the new message on Alden. TestOriginOpening covers taking the hit, interrupting and dodging after reloading during the windup on all 14 attacks. The general balance simulator covers the underlying RPG, separate from these field scenarios.

## December 19 · Reef schools and kiln bridges

The [pennantfish](proofs/expedition-shoal-H1uOaa/turn.webp) change their spacing through bends, beat their tails faster as they surge and pitch upward when clearing a sightline. The WebGL test ran the position calculations from field_school_test.gd in an isolated scene. Over 120 samples the angle between the inner and middle fish varied by 0.008 radians before and 0.386 after. Minimum horizontal centre spacing was 0.707 m overall and 1.160 m in the same lane with alternating tail beat seeds and no rest offsets. Fish at different depths can still overlap in projection.

The bridge has an iron lip, diagonal ties and narrow hot seams above a recessed bed. Rebuilding region_origins with Blender changed only KilnSpan among 281 meshes. It went from 1,418 triangles to 1,374. The deck keeps the same width and the ties stay under the side entrance cutoff. Headless field_terrain_test.gd inspected 22 bridge openings and 291,741 terrain samples. The full Go suite also passed.

I compared the 1280×720 Chrome views from FIELD_FLIGHT=1 with the same camera positions. The scene clock varies. [Glasshouse before](proofs/expedition-shoal-H1uOaa/3823-fenn.webp) and [after](proofs/expedition-shoal-H1uOaa/3825-fenn.webp), with [before](proofs/expedition-shoal-H1uOaa/3823-fenn-clean.webp) and [after](proofs/expedition-shoal-H1uOaa/3825-fenn-clean.webp) without the HUD. [Ashfall before](proofs/expedition-shoal-H1uOaa/3823-rook.webp) and [after](proofs/expedition-shoal-H1uOaa/3825-rook.webp), with [before](proofs/expedition-shoal-H1uOaa/3823-rook-clean.webp) and [after](proofs/expedition-shoal-H1uOaa/3825-rook-clean.webp) without the HUD. [Short samples](proofs/expedition-shoal-H1uOaa/samples.csv) stayed near 60 FPS. Reported GPU allocation rose by 8.4 MB in the reef sample and 4.2 MB in the orchard. These two runs alone cannot establish why. Native Metal comparisons remain open.

## December 19 · Return gates at close zoom

The blue crystal in [Alden’s view](proofs/expedition-hearth-DMoP0u/alden.webp) is part of the return gate. The upper structure now fades as it nears the camera in front of the player. The ring, shadow and destination stay put. [Ashfall Orchard](proofs/expedition-hearth-DMoP0u/rook.webp) shows the same rule with a different structure. Previous views appear above the new ones. Both runs used expedition-turn.mjs --analog with the same gestures. Walking distances vary with browser timing.

Ran headless field_terrain_test.gd against the staged game. All nine gate meshes use the separate material. The test checks the original quest material and 291,741 terrain positions. Checked the other seven starts in headless Chrome at rest, while scanning, during orbit and after taking over. The arch stays at the edge in Brin’s view. Kest’s roof enters from the left without covering the hero. Fenn’s shell remains low on the right. [Mira](proofs/expedition-hearth-DMoP0u/mira.webp) · [Brin](proofs/expedition-hearth-DMoP0u/brin.webp) · [Kest](proofs/expedition-hearth-DMoP0u/kest.webp) · [Fenn](proofs/expedition-hearth-DMoP0u/fenn.webp) · [Vara](proofs/expedition-hearth-DMoP0u/vara.webp) · [Oren](proofs/expedition-hearth-DMoP0u/oren.webp) · [Sol](proofs/expedition-hearth-DMoP0u/sol.webp)

## December 19 · Switching input devices

The virtual stick cancels auto-run. A physical mouse leaving the game ends a camera drag and two-button movement even on a touch device. Canceled clicks release both buttons. Emulated finger drags, second-finger camera control and intentional auto-run survive pointer exit.

Headless field_travel_camera_test.gd reproduced seven failed assertions before the fix and passed afterward. In [Chrome with touch emulation](proofs/expedition-stick-UWm2eH/movement.webp), expedition-turn.mjs 21758 --analog checked camera orbit, middle-click running, stick input at 0.217 and a complete stop after release for Alden and Rook. The nearest diamond marker occupies a large area at close zoom in Alden’s view. Physical hybrid hardware remains untested.

## December 19 · Facing the patient

Healers turn toward living allies with projected healing, then follow the recipients through the release. Group heals face their center. Self-healing leaves enemy targeting intact. A simultaneous weapon strike retains priority.

Headless field_support_test.gd checked moving patients at 24, 60 and 120 Hz, one release, recovery, group focus, self-healing and 25 support builds. field_reticle_test.gd passed. The [previous](proofs/expedition-patient-AeEob6/3781.webp), [current](proofs/expedition-patient-AeEob6/3782.webp) and [emulated touch](proofs/expedition-patient-AeEob6/3783.webp) Chrome runs of expedition-party-battle.mjs --headless --incoming verified exactly one 37 HP heal across the handoff. The tank and enemy are nearly in line in this encounter, so the angular check uses the separate moving-patient test.

## December 19 · Breaking contact

When a melee enemy blocks the path back to formation, ranged companions caught within striking distance can step directly away before circling. The escape checks walls, party distance, other attacks, nearby patrols and ground warnings. A blocked step leaves the existing flank search available.

TestBacklineBreakContact reproduced both companions ending two 20 cm steps at 1.233 m from the wolf. They now clear its 1.55 m reach within the same two steps. TestBacklineBlockedRetreat covers five hazards. TestWolfBreakContact checks the healer’s sightline to the tank through 26 ticks after loading a live encounter. The Backline, CombatPosition and Tactics test groups passed, as did make balance-sim.

[Headless Chrome comparison](proofs/expedition-withdraw-kfx0FY/wolf.webp) shows the previous build above the new one. Both runs loaded the same disposable save with Mira 1.2 m away. The [original](proofs/expedition-withdraw-kfx0FY/21755.csv) and [updated](proofs/expedition-withdraw-kfx0FY/21756.csv) positions end at 6.09 m. Browser responses vary in duration. The equal-distance test establishes the difference in clearance.

## December 19 · Finding the way back

Kit’s [work instructions](proofs/expedition-bakery-RmdQ4c/work-journal.webp) change with the selected wheat bed, mill or oven. After a [delivery](proofs/expedition-bakery-RmdQ4c/delivery-journal.webp), the journal keeps the first island’s outcome alongside the next task. The [turn-in](proofs/expedition-bakery-RmdQ4c/return-journal.webp) names the person and the place. Moving during a timed interaction [explains why it stopped](proofs/expedition-bakery-RmdQ4c/interrupted.webp).

TestDetourCampaign checked the return location for both reward paths in nine homelands. TestDetourBakery checked interruption and changing instructions through reloads. Godot ran field_journal_test.gd headless. In isolated Chrome runs of expedition-council.mjs, Alden accepted the errand, milled, baked, delivered to Driftwood kitchen and saved. Separate runs checked movement during cutting and choosing a reward at the quay.

## December 19 · Charcoal and orchard baskets

[Ashfall baskets](proofs/expedition-embers-WcCPcL/orchard.webp) hold rounded fruit with leaves and stems. Charcoal has glowing seams. The close study camera moved to clear a quest marker in the [earlier view](proofs/expedition-flight-PlBVoK/rook-motion.webp). The gameplay camera stayed put. Only two of 281 meshes changed. Ashfall gained 64,233 bytes and Frontier gained 4,606 bytes.

Checked the HUD and clean [browser views](proofs/expedition-embers-WcCPcL/) at 60 fps in both benchmarks. Headless field_terrain_test.gd checked 291,741 positions in nine homelands. python3 scripts/rebuild_field_art.py --only region_origins reproduced the same GLB. Native Metal comparison remains open.

## December 19 · Banking over the reef and orchard

[Glasshouse](proofs/expedition-flight-PlBVoK/fenn-motion.webp) fish pitch along the rise of the swimming path, bank into turns and reduce tail movement when coasting. Their scales sample the same refracted light as the seabed. [Ashfall](proofs/expedition-flight-PlBVoK/rook-motion.webp) bees now lean inward according to speed and curvature. The close camera also exposes angular fruit and a foreground obstruction at the orchard square.

I inspected the [1280×720 views](proofs/expedition-flight-PlBVoK/) with and without the HUD at matching camera positions. 3746 precedes the changes, 3750 includes them. Both clean exports measured [60 FPS during short Chrome samples](proofs/expedition-flight-PlBVoK/timing.csv) with unchanged draw and triangle counts. The development pack grew 1,380 bytes. Use FIELD_PROFILE=1 with scripts/expedition.command build and run FIELD_FLIGHT=1 node client/e2e/expedition-benchmark.mjs PORT against an isolated preview for seven extra samples per region. The fish run on shader time. Bees are sampled every 20 simulated frames. Godot headless passed scripts/field_civic_test.gd -- --flight across the nine homelands after failing on the original banking in Rook, Brin and Oren. Native Metal and continuous motion review remain open.

## December 19 · Watching the tank’s lead

In the Ninth Lock, take control of Mira. The Ink moth is on Alden, with Rook at 91% of Alden’s threat on [desktop](proofs/expedition-threat-bRNDOk/desktop.jpg) and in [portrait](proofs/expedition-threat-bRNDOk/touch.jpg). [After the hit](proofs/expedition-threat-bRNDOk/impact.jpg) the lead is safe again. Run node client/e2e/expedition-party-battle.mjs 21748 --enemy-aim and repeat with --touch. These headless Chrome runs used a prepared fight with elevated initial threat for Rook. Scrip’s swing still hit the tank.

From server run go test ./cmd/mill_preview -run '^Test(Focus.*|GuardPostThreat|RangedDefenseThreat|DefensiveThreatBoundaries|ProfileTankDownThreat)$' -count=1. The selected foe’s readout shares combat scoring and ignores dead and unreachable challengers. Checks include the 80% threshold, ties, a change of target, guard, control swaps, stuns and committed casts. Godot headless passed field_notice_test.gd.

## December 19 · The next hunt and the pouch

Leaving a drop behind used to replace the relic instructions. [Alden’s shield](proofs/expedition-relic-QbZAbr/desktop.webp) and [Rook’s gloves](proofs/expedition-relic-QbZAbr/portrait.webp) now show the next patrol alongside the pouch instructions. Chrome selected the second reward and confirmed the [return to camp](proofs/expedition-relic-QbZAbr/camp.webp). Run node client/e2e/expedition-council.mjs 21747 alden --relic and repeat with rook --relic --portrait. Both used keyboard selection in a headless browser.

The journal also keeps gear from a resident’s question in the last eight rewards. From server run go test ./cmd/mill_preview -run '^Test(ContractPouchDirections|LootChampionReturnsToCamp|LootReturningChampions|Residents|ContractReturnVisits|ContractRelicPaths)$' -count=1. Coverage includes ordinary and mixed drops, both paths, nine councils, wrong answers and a saved revisit without a duplicate prize.

## December 19 · The first character sheet

[Compare four Alden classes](proofs/expedition-start-MMathu/compare.webp). The [desktop choices](proofs/expedition-start-MMathu/reach.webp) show reach beside role and armor. Selecting a class shows its weapon, health, power and armor. The server comparison caught 12 missing bonuses. All 38 starts now agree with the stats after creation. Run go test ./cmd/mill_preview -run '^Test(FounderLoadouts|FounderHTTP|EveryCareerPassive|ReedWatchApproach|FoundersRespondToProximity)$' from server. Headless Godot passed field_class_picker_test.gd. Chrome touch emulation covered four practice skills and a save and reload with expedition-headwear.mjs 21746 --touch --practice. The first desktop pass through 38 choices exposed clipped weapon names. The revised --draft view keeps the full weapon name under the hero. Physical touch remains open.

## December 19 · Recruiting from the field

[Recruit at camp](proofs/expedition-roster-t2FhtX/camp.webp) opens the [recommended hero](proofs/expedition-roster-t2FhtX/companions.webp). The same control shows Roster while travelling. Chrome with mouse and [portrait touch emulation](proofs/expedition-roster-t2FhtX/touch-roster.webp) opened the roster without changing formation or starting a story. The next deliberate tap [started Rook’s quest](proofs/expedition-roster-t2FhtX/recruitment.webp). Run node client/e2e/expedition-gather.mjs 21745 --roster. A separate three-hero fixture changed [Wedge to Column](proofs/expedition-roster-t2FhtX/formation.webp) in the same slot.

Inspected both 1280×720 camera pairs in [Glasshouse Hollow and Ashfall Orchard](proofs/expedition-roster-t2FhtX/) with the HUD on and off using expedition-benchmark.mjs. 3726 precedes the shortcut and 3727 includes it. [Browser timing](proofs/expedition-roster-t2FhtX/timing.csv) stayed at 59.9–60 FPS over these brief windows. The subsequent camp-only duplicate removal was checked on the play build. Native Metal and physical touch checks remain open.

## December 19 · Before a linked pull

Select the Mill Bat from the marsh. [The marker beside the Copper Thief](proofs/expedition-pursuit-1HE4Lr/warning.webp) now clears the target panel. [Hold the pointer still and switch between Alden and Mira](proofs/expedition-pursuit-1HE4Lr/switch.webp) to see the risk change with reach. Headless Chrome used paused patrols at the ends of their routes. The warning compares visible allies at the current and projected attack positions. Moving enemies can change the outcome.

From server run GOMAXPROCS=1 nice -n 19 go test ./cmd/mill_preview -run '^Test(LanternRuins.*|ReedWatch.*)$' -v -count=1. [Matched parties](proofs/expedition-pursuit-1HE4Lr/combat.txt) reached 19% versus 82% minimum health at level three and 22% versus 67% at level five with three heroes. Both solo passive attempts wiped. Active play cleared both. The approach test also confirmed the second enemy joined the melee attack. Godot headless passed field_notice_test.gd. The preceding journal build passed make test and make balance-sim.

## December 19 · Linn’s original clue

The journal retains the thread heard at hand-in for smith, nettle, brew, soup and drovers. Older saves keep the lead and the ending without guessing which clue the player heard. All five smith branches failed after advancing in the old build. The new tests advance and reload through the remaining quests, check Tess’s handoff and cover a legacy save. In an isolated Chrome fixture [Linn’s brass shaving](proofs/expedition-thread-KA1vcM/smith.webp) remains after the bell, and View opens [The night watch](proofs/expedition-thread-KA1vcM/watch.webp) as an offer.

The [campaign before this fix](proofs/expedition-thread-KA1vcM/campaign.txt) on 8ef9482f completed 708 encounters with 106 skipped interrupts, two knockdowns, no wipes, 45 reloads and 668 local quest approaches. The first knockdown was in encounter 613. The journey between Sol’s final bond and Candlefen included commission preparation and 45 encounters for 11 company XP. A completionist route through low-level areas is a poor proxy for new-player difficulty. From server run GOMAXPROCS=1 KITHLANDS_PILGRIMAGE=1219/grand-alt-relaxed KITHLANDS_PILGRIMAGE_LOOT=manual nice -n 19 go test ./cmd/mill_preview -timeout 45m -run '^TestPilgrimage$' -count=1 -v.

## December 19 · Live inventory comparisons

In [the storage test](proofs/expedition-hints-0az0Id/locks.webp), the pointer stayed over the second helmet while the server locked and unlocked it. The protection line appeared and disappeared, then selecting the piece revealed its comparison. Mail, reserve persistence and the vault round trip passed in headless Chrome. The same row update runs in crafting, party and journal lists. Those views still need individual review.

## December 19 · The nine stable coats

Reviewed [all nine mounts](proofs/expedition-coats-IHv09O/preview.webp) and [jump poses](proofs/expedition-coats-IHv09O/airborne.webp) in headless Chrome. The [bay comparison](proofs/expedition-coats-IHv09O/bay.webp) and [mounted stride](proofs/expedition-coats-IHv09O/ride.webp) show finer surface variation. Joint seams remain visible at the neck. Godot headless checked nine coat assignments, tack, lights and 54 rein contacts. The compressed pack grew by 1,327 bytes. Native motion review remains open.

## December 19 · The Bell Diver’s offer

Ys now names the fixed level before a route can start. Each button says Accept, names the first room and lists the materials. Farewell keeps both contracts available. Checked the desktop [offer](proofs/expedition-diver-tydZqO/keyboard-offer.webp) and [Dawn](proofs/expedition-diver-tydZqO/keyboard-accepted.webp), then the portrait [offer](proofs/expedition-diver-tydZqO/portrait-offer.webp) and [Dusk](proofs/expedition-diver-tydZqO/portrait-accepted.webp). Both Chrome runs used expedition-council.mjs with alden --ledger and keyboard input on a disposable post-Queen save. Escape and reopening preserve the choices. TestBellReturn takes both routes through combat and turn-in.

## December 19 · Footsteps in silt and ash

A step, fin beat or jump kicks up a small cloud at ground height. The effects use one shared batch with at most twelve recent contacts. Reduced motion suppresses them. A private browser warmup prepares the shader before the first jump. The compressed browser pack grew by 6,539 bytes using Brotli.

Headless Chrome ran expedition-turn.mjs with --jump --arc --trail on fresh heroes. Glasshouse Hollow [takeoff](proofs/expedition-trail-iQHNiA/fenn-takeoff.webp), [landing](proofs/expedition-trail-iQHNiA/fenn-touchdown.webp), [settled](proofs/expedition-trail-iQHNiA/fenn-clear.webp) and [HUD](proofs/expedition-trail-iQHNiA/fenn-arc-3.webp). Ashfall Orchard [takeoff](proofs/expedition-trail-iQHNiA/rook-takeoff.webp), [landing](proofs/expedition-trail-iQHNiA/rook-touchdown.webp), [settled](proofs/expedition-trail-iQHNiA/rook-clear.webp) and [HUD](proofs/expedition-trail-iQHNiA/rook-arc-3.webp). Headless field_trail_test.gd covers expiry, capacity, changing zone and reduced motion. Mounted contact and native Metal still need visual review.

## December 18 · Riding through the stride

The rider's knees now extend as the mount drops and bend again as it rises. Travel follows the fitted stirrup reach, eases into the jump pose, and decays at a stop. Fenn keeps tail contact. [Six frames of Alden on the Riverfolk Bay](proofs/expedition-riding-DCwzCe/stride.webp) show the side view from expedition-mount.mjs --stride. Chrome passed purchase, riding, jumping, dismount, reload and remount on a disposable save.

[All 54 contact cases](proofs/expedition-riding-DCwzCe/riders.csv) cover nine mounts at 30, 60 and 120 Hz plus three additional body builds at 60 Hz. The rigid reference removes the measured saddle displacement from each frame of a straight run. Vertical head travel dropped by 18–38% for standard riders with stirrups at 60 Hz. The shortest travel reduction was 3.9% for one stag rider with little leg extension available. Rein, stirrup and seat errors stayed below 0.22 mm. The headless field_jump_test.gd --contacts-only check now samples the entire second of settling between slope poses instead of counting that second as one frame.

## December 18 · Reading a skill during combat

The [original preview](proofs/expedition-springwell-em2XPk/inspecting-3659.webp) hid Alden. The [revised desktop view](proofs/expedition-read-IDvcFq/desktop.webp) keeps the leader visible, even if that means covering some of a companion. Portrait keeps its existing placement. Checked the Iron Steward fight in headless Chrome with expedition-party-battle.mjs --incoming and ran field_action_tip_test.gd for target selection, dismissal and blocked positions.

## December 18 · When companions dodge

The server now reports which presets evade attacks. Party Orders shows when holding a position suppresses dodging and how to restore it. Verified [Lifeline](proofs/expedition-orders-1EeKMo/evade.webp), [Hold](proofs/expedition-orders-1EeKMo/held.webp), Follow and [Skirmish](proofs/expedition-orders-1EeKMo/skirmish.webp) in headless Chrome using expedition-party.mjs with --presets and a disposable save. TestPlanGuide checks the displayed values against the server tactics.

## December 18 · Turning while walking slowly

At 0.48 m/s Alden entered a stationary pivot for all 720 measured frames at 240 Hz. The skeleton used the distance in one frame to judge whether the hero had stopped. It now uses the same speed threshold as the stop animation. [All eight walking rigs](proofs/expedition-pace-HqeT33/turns.csv) followed the curved path without a stationary pivot at 30, 60, 120 and 240 Hz. The figures come from simulated frame intervals. The sea folk swim and have no planted boots.

Headless field_pivot_test.gd and field_stride_test.gd passed, including 96 straight walks, turns, changes of speed, slopes, falls and respawns. In headless Chrome I inspected [walking](proofs/expedition-pace-HqeT33/walk.webp), [steering](proofs/expedition-pace-HqeT33/diagonal.webp), [running](proofs/expedition-pace-HqeT33/run.webp) and [stopping](proofs/expedition-pace-HqeT33/rest.webp) via node client/e2e/expedition-turn.mjs 21735 --walk --hero=alden. The browser check does not verify a physical 240 Hz display.

## December 18 · Light from the kiln

Iron ribs and bronze pins sit above the leaf-shaped openings. Both wheels use the same stone and cinder textures. The smaller nursery has its own vent radius. In Chrome I compared Ashfall [before](proofs/expedition-vents-hT5xhI/before-rook.webp) and [after](proofs/expedition-vents-hT5xhI/after-rook.webp), then [before](proofs/expedition-vents-hT5xhI/before-rook-clean.webp) and [after](proofs/expedition-vents-hT5xhI/after-rook-clean.webp) with the HUD off. The light now crosses the brass border and fades before the hub. The selection ring remains clear. Glasshouse [before](proofs/expedition-vents-hT5xhI/before-fenn.webp) and [after](proofs/expedition-vents-hT5xhI/after-fenn.webp), and [before](proofs/expedition-vents-hT5xhI/before-fenn-clean.webp) and [after](proofs/expedition-vents-hT5xhI/after-fenn-clean.webp) without the HUD, show no kiln glow.

[Timing and draw counts](proofs/expedition-vents-hT5xhI/browser.csv) show 208 extra visible primitives at the orchard and no extra draws or textures. Buffer readings varied even in the unchanged district. Run FIELD_PROFILE=1 FIELD_PORT=21734 bash scripts/expedition.command web then FIELD_SQUARE=1 node client/e2e/expedition-benchmark.mjs 21734. Headless field_kiln_test.gd and field_exterior_test.gd passed with both wheel sizes, 16 approaches and nine districts. Matched native Metal views are still outstanding.

## December 18 · Scouting and travel zoom

At Pilots’ Graveyard the [old target prompt](proofs/expedition-zoom-SNrHHP/before.webp) covered the boat. The [new view](proofs/expedition-zoom-SNrHHP/field.webp) leaves that space open. [Near the mill](proofs/expedition-zoom-SNrHHP/mill-field.webp) the prompt returns. Tab [selected a bat](proofs/expedition-zoom-SNrHHP/mill-selected.webp) without starting combat. The server uses the same range check for the prompt and Tab.

I inspected the [transition](proofs/expedition-zoom-SNrHHP/zoom.webp), [close view](proofs/expedition-zoom-SNrHHP/close.webp), [wheel](proofs/expedition-zoom-SNrHHP/wheel.webp) and [Home reset](proofs/expedition-zoom-SNrHHP/home.webp) in headless Chrome. The headless field_travel_camera_test.gd checked equal zoom at 100 ms across 30, 60 and 120 Hz steps, reversal, Reduced Motion, two-button exit, canceled middle click, intentional running and touch orbit. TestScoutRange, TestFocusDuringBattle, field_notice_test.gd and field_loot_select_test.gd passed. Native rendering still needs review.

## December 18 · Aid from a town ally

The first contract in each homeland offers one of two responses based on the promise kept there. In isolated browser fights, [interrupting](proofs/expedition-guardian-gqy9SY/interrupt-before.webp) the Rafter Duchess earned [Elin’s heal](proofs/expedition-guardian-gqy9SY/interrupt-after.webp). With ranged companions already clear, [escaping Last flight](proofs/expedition-guardian-gqy9SY/dodge-before.webp) earned [Ada’s mana](proofs/expedition-guardian-gqy9SY/dodge-after.webp). Basic orders do not automatically dodge. TestGuardianResponse covers all 18 choices, failed counters, downed heroes and reloading after a successful response.

## December 18 · Comparing a reserve relic

The full suite caught a mismatch for a benched hero. The reward now presents the next patrol separately from the stat change. [Brin’s two choices](proofs/expedition-reserve-8YMUw1/brin.webp) show which fight each relic unlocks. TestBenchedContractPreview and TestContractRelicPaths passed on rerun.

## December 18 · What the town kept

At the [mother tree](proofs/expedition-tending-qW0Vml/rook-land3678.webp), the children hang [six ember jars](proofs/expedition-tending-qW0Vml/rook-first.webp). Seta makes room for an apprentice with [two seats and a kiln gong](proofs/expedition-tending-qW0Vml/rook-second.webp). At the [dispensary](proofs/expedition-tending-qW0Vml/fenn-land3678.webp), the new shipment carries [raised shell marks and paired ridges](proofs/expedition-tending-qW0Vml/fenn-first.webp) or [violet glass with a mint sign](proofs/expedition-tending-qW0Vml/fenn-second.webp). Unpledged visits retain their existing scenery. The server reads kept vows after restoration without changing the save format.

In server/cmd/mill_preview ran FIELD_TENDING_FIXTURES="$fixtures" go test . -run '^Test(KeptRenewal|HomelandRenewal|RenewalJourney)$' -count=1 with a fresh absolute directory. Both stories ran from their openings to the return visit, including a repaired second pledge and save reload. Ran FIELD_PORT=21728 bash scripts/expedition.command build and node client/e2e/expedition-landmarks.mjs 21728 with "$fixtures/first" and "$fixtures/second" as the final argument in separate runs. Compared clean and close Chrome views with unpledged returns on 21727. A companion can obscure the gong at close zoom. The travel view shows both stools. Native review remains open. Headless mesh checks found finite vertices and one shared first stage. At maturity, the largest variants add 1,496 triangles in Ashfall and 1,172 in Glasshouse, with one mesh per site.

## December 18 · Holding the sluice

The [old tracker](proofs/expedition-wave-1AclQH/3675-wave1left1.webp) depended on the selected foe to show the wave number. Now the journal header shows [live opposition](proofs/expedition-wave-1AclQH/3676-wave1left1.webp) and the countdown stays visible [between waves](proofs/expedition-wave-1AclQH/3676-incoming.webp). The map prompt and duplicate warning in the [earlier gap](proofs/expedition-wave-1AclQH/3675-incoming.webp) no longer cover the fight. On emulated portrait touch, compare [two enemies](proofs/expedition-wave-1AclQH/3677-wave1left2.webp), [the second wave arriving](proofs/expedition-wave-1AclQH/3677-incoming.webp) and [the last bat](proofs/expedition-wave-1AclQH/3677-wave2left1.webp).

Ran go test . -run '^Test(ContractWaveTracker|VeteranWaveLevels|FieldContracts)$' -count=1 in server/cmd/mill_preview and the headless field_notice_test.gd and field_journal_test.gd scripts. The tracker test covers nine homelands, ally aid, recovery and cleared targets. Used FIELD_PORT=21727 bash scripts/expedition.command build and an isolated level-six company at the first sluice wave in headless Chrome. Both 1087 × 843 and 768 × 1024 completed the fight and advanced to fitting the replacement pin. Native and physical tablet checks remain open.

## December 18 · Keep the speaker visible

When a hero stands directly over the speaker, camera clearance hides the resident in the world. The portrait copied that hidden state. Compare [the empty circle](proofs/expedition-relic-46UctT/brin-1.webp) with [Carver Tarn](proofs/expedition-relic-46UctT/tarn-VmnsGD.webp). Replayed the same isolated Brin turn-in in headless Chrome at 1087 × 843 using the release web export from FIELD_PORT=21726 bash scripts/expedition.command build. Pressed F, 2 and Enter and verified the alternate claim with no browser errors.

## December 18 · Banking across a bridge

Compare the earlier motion above the new motion on the [climb](proofs/expedition-bank-zyqu9196/climb.webp) and [descent](proofs/expedition-bank-zyqu9196/descend.webp). The bay gradually pitches down before reaching the downhill seam. The [uphill](proofs/expedition-bank-zyqu9196/climb-views.webp) and [downhill](proofs/expedition-bank-zyqu9196/descend-views.webp) strips show the side, rear and gameplay cameras. Headless Chrome captured 78 frames per build using FIELD_PROFILE=1 FIELD_PORT=21724 bash scripts/expedition.command web and FIELD_BRIDGE_ANGLES=1 node client/e2e/expedition-benchmark.mjs 21724. The comparison at 21725 used the same harness with actor and mount scripts from 2d2c6fe2.

Ran godot --headless --path godot --script "$PWD/scripts/field_jump_test.gd" -- --bridge-only and repeated with --contacts-only. [Results for nine mounts](proofs/expedition-bank-zyqu9196/motion.csv) include 288 crossings over two seams with steady travel or braking, both directions and four frame schedules. Peak saddle rotation fell from 2.202 to 1.459 rad/s. Maximum braking acceleration error fell from 14.079 to 9.848 m/s². New rider contacts stayed within 0.05 mm of the rig targets. The earlier run did not record those contacts. The browser comparison covers one rider and mount. Native motion review remains open.

## December 18 · Relics change the next patrol

Brin can [compare the two hunts](proofs/expedition-relic-46UctT/brin-1.webp), [choose the guards](proofs/expedition-relic-46UctT/brin-2.webp) and [return to camp](proofs/expedition-relic-46UctT/brin-3.webp). The next visit pits the party against two pit hounds. The hammer leads to scavengers instead. The last claimed relic determines one paired encounter, including on veteran repeats. Selling or replacing the gear does not change the decision. Earlier saves keep the original patrol until the next claim. The Chrome run used an isolated ready-to-claim save and caught a blank speaker portrait.

In server/cmd/mill_preview, go test . -run '^Test(Contract|FieldContract|TempestContract|Pledge)' -count=1 passed, including previews, reloads, both patrol spawns and legacy departures. A temporary Go test overlay supplied each prior relic mark to playContract for tiers two and three. [All 36 simulated runs](proofs/expedition-relic-46UctT/combat.txt) finished combat and collected payment. These are prepared parties. A full campaign from creation through each branch remains unverified. Ran make validate-data and make balance-sim.

## December 18 · Reading Springwell before casting

The [old tip](proofs/expedition-springwell-em2XPk/inspecting-3655.webp) [disappeared mid-hold](proofs/expedition-springwell-em2XPk/still-reading-3655.webp). I checked [the enlarged panel at 3.5 seconds](proofs/expedition-springwell-em2XPk/still-reading-3658.webp), [release](proofs/expedition-springwell-em2XPk/released-3658.webp) and [mouse hover](proofs/expedition-springwell-em2XPk/inspecting-3659.webp) in Chrome. Releasing sent no action. A separate tap started a cast. The [result after switching to Rook](proofs/expedition-springwell-em2XPk/healed-3658.webp) matched the forecast of 37 HP for Alden, from 47 to 84 of 89. The server uses current injuries and reach. Conditions can change before the heal lands.

Ran nice -n 19 go test . -run '^Test(MendForecast|IncomingMend|DirectedMend)' -count=1 in server/cmd/mill_preview, FIELD_PORT=21723 nice -n 18 bash scripts/expedition.command build, nice -n 19 godot --headless --path client/tmp/expedition-21723/game --script "$PWD/scripts/field_action_tip_test.gd" and nice -n 19 node client/e2e/expedition-party-battle.mjs 21723 --incoming with and without --touch. A physical tablet remains to be checked.

## December 18 · Browser memory across nine homelands

On macOS run FIELD_PROFILE=1 FIELD_PORT=21721 nice -n 18 bash scripts/expedition.command web, then nice -n 19 node client/e2e/expedition-travel.mjs 21721 10 --rss. The isolated browser pauses at Sol for garbage collection and a ps snapshot of the Chrome processes reported by its own debugging session. RSS includes shared pages and should not be summed as unique memory. The [90 visits](proofs/expedition-memory-UlKmuE/visits.csv) passed with zero orphan nodes or stale enemies. On circuits 2–10 each homeland returned to exactly the same texture and buffer totals at its own stop. At Sol the renderer grew from 1060.7 to 1064.9 MiB and the GPU process from 665.7 to 680.9 MiB over all ten circuits. Resources went from 1153 to 1158. This warrants a longer check before claiming a plateau.

The [camera sweep](proofs/expedition-memory-UlKmuE/views.csv) used FIELD_GLASS=1 FIELD_COAST_MOTION=1 and a local WebGL call trace on expedition-benchmark.mjs. Seven Fenn views held at 232,448,479 bytes and six Rook views at 232,029,343. Changing the camera to face the glasshouse entrance does not load another region. An older run also rose by exactly 37,901,088 bytes there, from 228,492,441 to 266,393,529. The jump is intermittent and predates the nursery material. This run did not reproduce it. The local trace counted whole WebAssembly views on some buffer uploads, so these tables use Godot’s counters. Native and physical tablet process measurements remain open.

## December 18 · Whale nursery pearls

The [old sweep](proofs/expedition-refraction-1aFHdA/1aFHdA-motion.webp) showed the sand through the hanging pearls. The camera now fades the nursery inside 1.4 m while keeping the usual party and target clearance. I checked [the nearest pass](proofs/expedition-nursery-oA126A/oA126A-fenn-coast04.webp), [the side view](proofs/expedition-nursery-oA126A/oA126A-fenn-coast08.webp) and [both nine-frame sequences](proofs/expedition-nursery-oA126A/oA126A-motion.webp). The pearls have a smooth iridescent finish, the ribs a porous surface. The ribs still look angular up close.

I inspected [Glasshouse](proofs/expedition-nursery-oA126A/oA126A-fenn.webp) and [Ashfall](proofs/expedition-nursery-oA126A/oA126A-rook.webp) at 1280×720 and repeated both checks with the HUD hidden in [Glasshouse](proofs/expedition-nursery-oA126A/oA126A-fenn-clean.webp) and [Ashfall](proofs/expedition-nursery-oA126A/oA126A-rook-clean.webp). [Chrome timings](proofs/expedition-nursery-oA126A/browser.csv) held at 60–60.1 FPS for these four views. Reported GPU memory rose from 228 to 266 MB on entering the glasshouse and stayed elevated in Ashfall. The cause and native Metal comparison remain open. Ran FIELD_PROFILE=1 FIELD_PORT=21719 nice -n 18 bash scripts/expedition.command web, FIELD_GLASS=1 FIELD_COAST_MOTION=1 nice -n 18 node client/e2e/expedition-benchmark.mjs 21719 and godot --headless --path client/tmp/expedition-21719/game --script "$PWD/scripts/field_${t}_test.gd" for reef_fog and botany.

## December 18 · Returning to a saved story

F8 shows [Gran’s delivery and the next wheat field](proofs/expedition-resume-Vd41Af/delivery-saved-3650.webp) in [portrait too](proofs/expedition-resume-Vd41Af/delivery-portrait-3650.webp). A collapsed recap label on the first build was fixed before the rerun. Slots seven through nine use [the full grid](proofs/expedition-resume-Vd41Af/portrait-9-3650.webp) with hover details. No change to save format. A [lost copy reply](proofs/expedition-resume-Vd41Af/copy-resized-3650.webp) blocks stale actions until [rechecking slots](proofs/expedition-resume-Vd41Af/lost-recovered-3650.webp). Checked in headless Chrome with node client/e2e/expedition-quick-save.mjs 21717, node client/e2e/expedition-council.mjs 21717 alden --first-offer --keyboard --bread and node client/e2e/expedition-shelf-failure.mjs 21717. From server/cmd/mill_preview ran go test . -run '^Test(Shelf|IndependentCompanies|CopyAdventure|AdventureGuidance)' -count=1. Physical touch remains unverified.

## December 18 · Water light and orchard roots

Compare [the old floor](proofs/expedition-drift-dFiO8b/dFiO8b-fenn-clean.webp) with [the new sand and discarded medicine](proofs/expedition-refraction-1aFHdA/1aFHdA-fenn-clean.webp). A shared moving light pattern follows the sand, [glass roof](proofs/expedition-refraction-1aFHdA/1aFHdA-fenn-glasshouse-roof.webp) and coral. A tipped cobalt flask and a loose cork mark the first patrol. In [Ashfall](proofs/expedition-refraction-1aFHdA/1aFHdA-rook-clean.webp), the tree left of the bridge has spreading roots and stones. The [old trunk](proofs/expedition-drift-dFiO8b/dFiO8b-rook-clean.webp) ended in a cone. I inspected both arrival shots with the HUD on in [Glasshouse](proofs/expedition-refraction-1aFHdA/1aFHdA-fenn.webp) and [Ashfall](proofs/expedition-refraction-1aFHdA/1aFHdA-rook.webp), and [18 shoreline samples](proofs/expedition-refraction-1aFHdA/1aFHdA-motion.webp). Close passes still show dither on the reef crystal.

[Browser measurements](proofs/expedition-refraction-1aFHdA/browser.csv) compare the prior export, a single orchard mesh and the final grouped roots. The Ashfall arrival dropped from 270,245 to 247,941 primitives after grouping, 328 above the previous 247,613. The four arrival views ran at 60 FPS with p95 frame times from 18.1 to 18.5 ms. Reproduce with `FIELD_PROFILE=1 FIELD_PORT=21714 nice -n 18 bash scripts/expedition.command web` and `FIELD_GLASS=1 FIELD_COAST_MOTION=1 nice -n 18 node client/e2e/expedition-benchmark.mjs 21714`. Headless field_botany_test.gd and field_reef_fog_test.gd check paving clearance, separate groves and the change from water to orchard lighting. Native Metal comparison remains open.

## December 18 · Finding the next delivery

Kit’s new [basket message](proofs/expedition-bread-5eo3ha/basket-3646.webp) offers Gull oven or another island. I took the eastern path to Driftwood instead. [Gran’s reply](proofs/expedition-bread-5eo3ha/delivered-3646.webp) explains who goes to Elin and where to gather next. [The journal](proofs/expedition-bread-5eo3ha/delivery-journal-3646.webp) retains the choice and the two remaining stops. No automatic travel. All nine finished local errands name their host and location in the journal.

Passed `node client/e2e/expedition-council.mjs 21712 alden --first-offer --keyboard --bread` after correcting the test approach to Kit. The earlier script required a 1.1 m approach through the 1.2 m collision boundary. It now uses 1.65 m at the host and keeps the original threshold at workstations and delivery sites. Prettier passed. From server/cmd/mill_preview, `nice -n 19 go test . -run '^Test(DetourCampaign|DetourBakery|BakeryIslandOrder)$' -count=1` passed. The wider `nice -n 19 go test . -run '^Test(Detour|Bakery|OpeningPriority|FirstQuestOrientation)' -count=1` suite passed. Only Alden received a fresh browser replay.

## December 18 · Jumping past a trainer

The [full frame before](proofs/expedition-travel-haP51X/6331sZ.jpg) corrects the earlier diagnosis. The ice stays behind Vara. Isel’s name covered her back. [After the change](proofs/expedition-travel-haP51X/haP51X.jpg), the name moves left and the trainer yields while their bodies overlap. The cutaway follows the height of the airborne rig. The ring and gate stay in place. I inspected headless Chrome sequences for [Vara](proofs/expedition-travel-haP51X/show-vara3646.jpg) and [Fenn](proofs/expedition-travel-haP51X/show-fenn3646.jpg). Fenn’s standing view still includes the vendor at the bottom of the frame.

Ran `FIELD_PORT=21712 nice -n 18 bash scripts/expedition.command build`, `node client/e2e/expedition-turn.mjs 21712 --jump --arc --front-view --hero=vara` and the same for fenn. Headless Godot passed field_sign_test.gd and field_travel_camera_test.gd with the isolated mount save. Native visual review remains open.

## December 18 · Keeping Vara visible beside a vendor

The camera missed a basket because the vendor was standing off to one side. Compare [the blocked view](proofs/expedition-jump-Y19XEN/vara3645.jpg) and [the same angle after checking the carried item](proofs/expedition-jump-Y19XEN/vara-after3645.jpg). [Vara’s jump](proofs/expedition-jump-Y19XEN/show-vara3645.jpg) used `node client/e2e/expedition-turn.mjs 21711 --jump --arc --front-view --hero=vara`. The basket clears but the ice briefly blocks the moving jump. The headless travel camera test passed against an isolated mount fixture on port 63759, including the return of the vendor when the item moves aside.

## December 18 · Carrying speed through jump contact

The original takeoff stopped the hips before launching them at full speed. The new trajectory matches push and absorption to the available leg travel, including shorter robe steps and the swimmer’s floating stance. The [measured hip speed change](proofs/expedition-jump-Y19XEN/contacts.csv) spans the samples immediately before and after each contact at 200 intervals per standing jump. Across nine races in both motion settings, the worst change fell from 7.291 to 0.527 m/s. Existing height, duration, interruption, sole contact, slope, camera and steering checks passed with `godot --headless --path godot --script "$PWD/scripts/field_jump_test.gd"`.

The [nine Chrome sequences](proofs/expedition-jump-Y19XEN/) used `node client/e2e/expedition-turn.mjs 21710 --jump --arc --front-view --roster`. Top rows show a standing jump. Bottom rows show forward movement with lateral steering, sampled at the [recorded intervals](proofs/expedition-jump-Y19XEN/timing.txt). Sampling varied and some columns share a frame. A basket blocked Vara, and nearby scenery sometimes covers Fenn or Vara. Native visual review remains open.

Stopping after contact used to cancel hoof placement while the landing animation was still active. The mount now settles one foot of each pair before lifting the other. [405 stops](proofs/expedition-jump-Y19XEN/braking.csv) covered nine mounts, three directions, five delays from 30 to 180 ms and 30, 60 and 120 Hz. Worst planted slide was 0.018 m/s. Support clearance is measured after 70 ms to allow for an airborne foot at the stop. [Chrome on the bay](proofs/expedition-jump-Y19XEN/E5L7ow.jpg) used `node client/e2e/expedition-mount.mjs 21711 --landing-stop --brake`. The well partially obscures the rear legs, so use the headless measurements for contact.

## December 18 · Lowering a greeting on departure

A guide kept the roll of a wave or the inward twist from holding a ledger. The shoulder and wrist now ease into the walking pose over 0.32 seconds while the head and torso straighten. `godot --headless --path godot --script "$PWD/scripts/field_civic_test.gd" -- --departure` failed both the speed and residual rotation checks in all 54 cases before the fix. All nine races passed at 30, 60 and 120 Hz for both starting poses afterward. The full civic test also passed. [Chrome before and after](proofs/expedition-departure-67xdox/67xdox.jpg) with `node client/e2e/expedition-turn.mjs 21709 --guide --escort --hero=alden` and the previous export on 21708 shows the normal departure after dialogue. The guide travelled 1.65 m in both. The peak wave is covered by the headless test because the greeting can end during dialogue.

## December 18 · Keeping combo timers visible

After taking control of Alden, the leadership card used to cover the first combo timer. [Desktop](proofs/expedition-bar-CCLe8F/CCLe8F.jpg) and [emulated tablet](proofs/expedition-bar-CCLe8F/trHVRC.jpg) now show the Aegis deadline alongside the portrait and skill. `node client/e2e/expedition-party-battle.mjs 21708 --hybrids` passed with and without `--touch`. The headless `field_finds_test.gd` caught ten overlaps before the change and none after, covering the entrance animation, four receipt lines and five screen sizes.

## December 18 · Turning to strike after a handoff

The tank could inspect a slime at six metres and silently pull it on switching to a ranged hero. `TestFocusDuringBattle/peace` failed one tick after the switch before 8ef5b2fd. The test now checks that a fresh selection still initiates combat. Focus, scouting, handoff and pursuit tests and `make balance-sim` passed. `godot --headless --path godot --script "$PWD/scripts/field_support_test.gd"` caught all four Oathkeeper builds facing away from a rear target at impact. The test now checks spell and melee contact, recovery and the first turn frame at 24, 30, 60 and 120 Hz. `node client/e2e/expedition-party-battle.mjs 21707 --hybrids` passed. The [Chrome handoffs](proofs/expedition-turn-xkZewQ/xkZewQ.jpg) show Kest, Brin and Alden taking control. The leadership notice overlaps a cooldown label. The headless checks establish contact timing independently of these stills.

## December 18 · Orchard paving and reef sand

I inspected the [four Chrome views](proofs/expedition-drift-dFiO8b/) with and without the HUD against the [earlier paving](proofs/expedition-arches-BEirSJ/). The grates remain visible and the sand changes subtly near the path edges. Draw calls stayed level and [p95 frame times](proofs/expedition-drift-dFiO8b/browser.csv) ranged from 18.1 to 18.5 ms. Reproduce with `FIELD_GLASS=1 FIELD_COAST_MOTION=1 node client/e2e/expedition-benchmark.mjs 21705` against the profiling export. Headless kiln, ash silk, reef fog and exterior checks passed. Matching native views are still due.

## December 18 · Time to start a combo

The [previous action bar](proofs/expedition-deadline-zCkb09/s0JQwv-recharging.webp) showed how long the combo had to land, placing its countdown over the cooldown. Go now reports the last time a player can start casting. Godot shows that deadline above the icon, leaves the cooldown inside and [explains both on hover](proofs/expedition-deadline-zCkb09/EdUdD0-tooltip.webp). Passive effects use a blue label and their own remaining time.

I inspected Chrome using keys 2 and 4 at 1087 × 843, then taps on Bulwark, Springwell and [Orders](proofs/expedition-deadline-zCkb09/zCkb09-orders.webp) at 740 × 1120. The [covered badge](proofs/expedition-deadline-zCkb09/Ci808F-recharging.webp) found at 768 × 1024 prompted moving the portrait shortcuts. [Haven](proofs/expedition-deadline-zCkb09/zCkb09-recharging.webp) and [Ripple](proofs/expedition-deadline-zCkb09/zCkb09-passive.webp) stay readable. Enemy labels now yield to the action bar and painted overlays. Compare [the name behind Springwell](proofs/expedition-deadline-zCkb09/C7Oqou-casting.webp) with [the corrected placement](proofs/expedition-deadline-zCkb09/zCkb09-casting.webp). Physical tablet and native rendering checks remain open.

TestHavenStartDeadline started the heal 0.1 seconds on either side of the deadline. Both healed, only the early start restored party mana. In server/cmd/mill_preview, nice -n 18 go test . -run '^Test(CareerFollowThrough|CareerRecovery|HavenStartDeadline|ComboPromptAvailability|LanternFinishingBlow|SecondLantern|SurgeLastHit|PartyLinks|FirstPair|PairAutoAndReload|PairBreaks|FollowUpLimit|DroverLeads|EveryJournalLevel)$' -count=1 passed. FIELD_PORT=21702 nice -n 18 bash scripts/expedition.command build succeeded. Headless Godot passed field_powers_test.gd, field_sign_test.gd, field_pick_test.gd and party_lesson_test.gd. Prettier passed for expedition-party-battle.mjs. The test runner rejected --lane with --tall even though it included a portrait tap. I enabled that combination and reran nice -n 18 node client/e2e/expedition-party-battle.mjs 21702 --lane --tall. [Alden and the thief exchanged shots](proofs/expedition-deadline-zCkb09/5rhgHE-lane.jpg), the moved shortcut opened the review and Retry restored the opponent at 5.4 m for the second attempt.

## December 18 · Recruitment and combat review

I marked the party gameplay criterion met based on the choices players can make and how those choices change fights. [The first companion choice](proofs/expedition-recruits-6pIOIh/6pIOIh-1.webp) and [the remaining role](proofs/expedition-slot-qsBItw/step2.webp) give the player a way to build a lineup. [All 38 recruitment routes](proofs/expedition-lineups-Xl88N4/recruits.txt) began at level one, finished the recruit’s own story and survived a reload. 25 joined immediately and 13 filled a role already occupied by the founder. During a boss fight the player can [lose the tank](proofs/expedition-rally-O2Srkx/loss.webp), [switch to a healer](proofs/expedition-rally-O2Srkx/handoff.webp) and [revive a companion](proofs/expedition-rally-O2Srkx/O2Srkx-alive.webp). I reviewed these scenes again alongside the lantern and Haven comparisons.

[The new combat runs](proofs/expedition-lineups-Xl88N4/fights.txt) cover all 27 default level-six lineups at the Belfry. Without counters, Brin’s teams won nine fights, Alden’s four and Sol’s five. All teams won with both 0.9 and 1.5 seconds between decisions. The test now fails if ignoring counters always succeeds or always fails, or if a responding team cannot win. On three campaign seeds basic attacks defeated the Queen but lost to Vesper. Both active and delayed responses beat both bosses. The [Black Flood comparison](proofs/expedition-captain-jYrwE1SM/pilot.csv) also shows why control matters late in the game. All seven profiles won with reactive play and all seven wiped with basic attacks alone.

In server/cmd/mill_preview I ran KITHLANDS_CAMPAIGN_PRESSURE=1 nice -n 18 go test . -run '^Test(CampaignBossChoices|FieldBelfryTeams|RecruitAcrossCareers|ProfileEmergencyHandoff|AutoRecruitBossHandoff)$' -count=1 -v. The career test skipped in that invocation. I ran KITHLANDS_CAREERS=1 nice -n 18 go test . -run '^TestRecruitAcrossCareers$' -count=1 -v separately and verified 38 results. A full make test on the earlier build passed. The new suite is running separately. This is a gameplay assessment using simulated decisions and inspected browser play. Human reaction timing and spell presentation across classes still need review.

## December 18 · Only show reachable combos

I used Bulwark with Springwell still recovering in a hidden Chrome window on a private save. [Before](proofs/expedition-lineups-Xl88N4/DwVpLu-haven.webp), Haven offered a 4.6 second window with 6.8 seconds of cooldown left. [After](proofs/expedition-lineups-Xl88N4/g0GXy1-haven.webp), Springwell shows its cooldown alone. The skill description still teaches Haven. Both pairs and trios check the resource lock, combat state, cooldown and cast length before suggesting a finishing move.

TestComboPromptAvailability reproduced a Breach prompt without mana and a Fracture prompt at exact expiry. Both failed on dd37e288 and passed after the change. In server/cmd/mill_preview, nice -n 18 go test . -run '^Test(ComboPromptAvailability|LanternFinishingBlow|SecondLantern|SurgeLastHit|PartyLinks|FirstPair|PairAutoAndReload|PairBreaks|FollowUpLimit|DroverLeads|EveryJournalLevel)$' -count=1 passed.

## December 18 · Credit on the killing blow

I replayed a level-three pair’s accepted lantern hunt with the Briar Wolf wounded to 26 HP in an isolated save. Both Chrome runs used only 1 and 3. [Riposte left 8 HP](proofs/expedition-finish-NHzb6K/NHzb6K-opening.webp). On c2a06240, [Cinder killed the wolf but left 1/2](proofs/expedition-finish-NHzb6K/BCnHrP-kill.webp). [The same kill now earns 2/2](proofs/expedition-finish-NHzb6K/NHzb6K-kill.webp) and directs the party back to Elin. Both runs retained the 12 XP notice and the unclaimed drop.

TestLanternFinishingBlow failed before the fix for both two and three heroes. The finisher consumes its window without damaging a dead enemy. In server/cmd/mill_preview, nice -n 18 go test . -run '^Test(LanternFinishingBlow|SecondLantern|SurgeLastHit|PartyLinks|FirstPair|PairAutoAndReload|PairBreaks|FollowUpLimit|DroverLeads|EveryJournalLevel)$' -count=1 passed. make balance-sim passed.

## December 18 · Two receipts from Tess

At level three, [Tess recognizes the stolen seal](proofs/expedition-tess-2dwsXo/receipt.webp) and points to Linn’s trapped crew. Players can track the level-four rescue or the level-five toll investigation. After the rescue, only the toll remains. The journal remembers the next unfinished thread after a reload. This preserves the choice to tackle the toll first.

I inspected the 1087 × 843 Chrome hand-in from an isolated level-three fixture using F and 1. Both choices, their level warnings and the earned gear were visible. In server/cmd/mill_preview, nice -n 18 go test . -run '^Test(DroverLeads|WatchFollowupPriority|SmithStoryThreads|EveryJournalLevel)$' -count=1 passed, including both tracking choices without automatic travel or acceptance. make validate-data and make balance-sim passed. The full quest audit stays open.

## December 18 · The kiln and glasshouse roofs

I compared [the kiln before](proofs/expedition-arches-BEirSJ/pe6ivZ-rook-kiln-entry.webp) and [after](proofs/expedition-arches-BEirSJ/BEirSJ-rook-kiln-entry.webp). Bands and brass rivets sit on the posts, leaving the gate clear. Seven courses of overlapping tiles and capped ridges replace the flat cone. The [glasshouse before](proofs/expedition-arches-BEirSJ/pe6ivZ-fenn-glasshouse-roof.webp) had metalwork crossing the panes. [Fitted panes](proofs/expedition-arches-BEirSJ/BEirSJ-fenn-glasshouse-roof.webp) now meet at the ribs. Only two of the 281 meshes changed.

FIELD_GLASS=1 FIELD_GEOLOGY=1 node client/e2e/expedition-benchmark.mjs ran on ports 21694 and 21696. I inspected both entrances and roofs plus the two plaza views with and without the HUD in Chrome. [Frame measurements](proofs/expedition-arches-BEirSJ/browser.csv) show unchanged draw calls at the four building views and 16.6 to 16.8 ms median frames. The larger rook pack grew by 52,434 bytes and fenn by 6,394 bytes. The changes are clearest up close. Native comparisons remain open.

## December 18 · Consecutive boss hits

The Belfry Queen and Vesper remember who took their previous main blast. Getting caught twice in a row reduces that hero’s healing by 65% for six seconds. Guard, interrupt or move clear to break the sequence. Aftershocks do not advance it. The existing first-hit penalties still apply. No health, damage, timing or level increases.

In Chrome, [the second warning](proofs/expedition-exposure-TMsnhT/TMsnhT-second.webp) preceded [Alden’s wound](proofs/expedition-exposure-TMsnhT/TMsnhT-result.webp). Starting from the same seal save, [guarding the second cast](proofs/expedition-exposure-TMsnhT/JhiSyk-result.webp) avoided the wound. A [staged wider circle](proofs/expedition-exposure-TMsnhT/mixed.webp) put Alden and Mira in danger and named only Alden for the extra penalty. TestRepeatedBossExposure checks both bosses, individual exposure, healing, three defenses, disengagement and reload.

Compared [the same 24 fights before](proofs/expedition-casters-Ecz709/choices.csv) and [after](proofs/expedition-exposure-TMsnhT/choices.csv). All 12 active and delayed trials matched their previous results. Basic-only Vesper wins went from three to zero. Players who still attack and heal but skip counters can win all six matched fights. Across [81 level-six Belfry trials](proofs/expedition-exposure-TMsnhT/belfry.csv), all 27 trios won at each tested response speed with zero knockdowns. Ignoring counters cost 30 knockdowns and nine defeats. [Full pressure runs](proofs/expedition-exposure-TMsnhT/campaign.txt) finished 205 and 208 encounters. The basic run recovered from two wipes with manual play.

Run KITHLANDS_CAMPAIGN_PRESSURE=1 go test . -run '^Test(FieldCampaignPressure|CampaignBossChoices|FieldBelfryTeams|RepeatedBossExposure)$' -count=1 -v in server/cmd/mill_preview. TestEveryJournalLevel now includes the level-three lantern quest once the full trio unlocks its skills. All 87 entries passed the 15-level audit. Response timings are simulated. Human reaction testing and spell art outside the reviewed encounters remain open.

## December 18 · Countering two bosses

[Two full campaigns](proofs/expedition-casters-Ecz709/campaign.txt) completed 205 encounters each on seed 2048. The player who spent skills on damage and emergency healing but skipped counters finished with zero knockdowns. Leaving special skills to companions after recruitment led to six knockdowns and two wipes. The player reclaimed the party and took control to beat Vesper and the Archivist on retry.

[24 matched fights](proofs/expedition-casters-Ecz709/choices.csv) used saves earned by the same founding trio on seeds 2048, 1218 and 1812. Each policy resumed with matching health, mana, position, lineup and clock. The six active fights required 153 seconds and recorded 482 damage and 466 healing on the tank. At 1.5 seconds between combat decisions with occasional missed interrupts, tank damage rose to 650. Skipping all player counters raised it to 863 and healing to 848. These are simulated decisions. Skipped options count available counter choices, not unique casts.

Even the six basic-only replays ended in wins with one knockdown and 276.3 seconds of fighting. Arriving with the resources earned by active play makes these first bosses forgiving. That result differs from the full basic campaign where the party had already taken losses before Vesper. Keep the pressure of later fights under review. From server/cmd/mill_preview run KITHLANDS_CAMPAIGN_PRESSURE=1 go test . -run '^Test(FieldCampaignPressure|CampaignBossChoices)$' -count=1 -v.

In isolated Chrome saves with deliberately extended, overlapping casts, [mouse selection](proofs/expedition-casters-Ecz709/Ecz709-stack.webp) switched from one Mill Bat to [the one casting Shriek](proofs/expedition-casters-Ecz709/Ecz709-picked.webp). [Touch emulation](proofs/expedition-casters-Ecz709/kY4rrU-stack.webp) selected [the wolf casting Howl](proofs/expedition-casters-Ecz709/kY4rrU-picked.webp). Both spells were still counting down at selection. Physical tablet timing remains open.

## December 18 · The second lantern

Inspected staged Chrome saves for [the offer](proofs/expedition-lamps-3LuofR/offer.webp), [Breach](proofs/expedition-lamps-3LuofR/credit.webp), [the return route](proofs/expedition-lamps-3LuofR/ready.webp), [one light](proofs/expedition-lamps-3LuofR/topic.webp) and [both lamps](proofs/expedition-lamps-3LuofR/paid.webp). The server awarded 24 XP and 18 gold. TestSecondLantern checks both orders, three pairings, recruiting a third hero, duplicate credit and reloads.

TestProfileProtectExposedHealer failed with both a missing and a fallen tank. A saved Auto damage profile can now take threat on the focused enemy while the party has no frontliner. TestProfileChainLateArrival confirms a new enemy still gets a separate safety check.

Held W during [two](proofs/expedition-lamps-3LuofR/scan0.webp) [scans](proofs/expedition-lamps-3LuofR/scan1.webp) 65 ms apart in Chrome. All 15 movement samples aligned with the starting direction through [recovery](proofs/expedition-lamps-3LuofR/return.webp). [Right drag](proofs/expedition-lamps-3LuofR/steer.webp) changed direction. Native and physical touch checks remain open.

## December 18 · Fighting in pairs

At level 3 a pair gets one five-second combination. The opener and follow-up use the actual skills of the chosen classes. Misses, empty healing and blocked automatic follow-ups grant no bonus. Changing control preserves the opening. Losing a member, ending the fight or resetting the roster closes it. Full-party links and area skill requirements are unchanged.

Played three staged Briar Wolf fights in isolated headless Chromium. [Riposte](proofs/expedition-pairs-3Moooz/3Moooz-signal.webp) followed by [Cinder](proofs/expedition-pairs-3Moooz/3Moooz-win.webp) added six base damage. [Bulwark](proofs/expedition-pairs-3Moooz/rEcsQ5-signal.webp) then [Deep mend](proofs/expedition-pairs-3Moooz/rEcsQ5-win.webp) cut two seconds off Bulwark. [Deep mend](proofs/expedition-pairs-3Moooz/wjfHlj-signal.webp) then [Cinder](proofs/expedition-pairs-3Moooz/wjfHlj-win.webp) restored seven mana per hero. TestFirstPair, TestPairAutoAndReload, TestPairBreaks and TestSurgeLastHit cover impact, timing, threat limits, handoff, reward preservation and reload. All 65 selected Go tests passed, as did data validation and the balance smoke test.

TestRallyAndWatchCord checks independent timers. Previous builds stored both in the same entry. Remaining times over 22 seconds can only be a rescue and migrate on load. A shorter ambiguous timer stays with Watch Cord.

## December 18 · Rescue under pressure

In a staged level 10 fight against Scrip, [Alden fell](proofs/expedition-rally-O2Srkx/loss.webp) and Rook took command. F1 on Alden [switched to Mira](proofs/expedition-rally-O2Srkx/handoff.webp). A separate fight started with Rook down. F2 [selected the healer](proofs/expedition-rally-O2Srkx/O2Srkx-ready.webp) and the next F2 [started Rally](proofs/expedition-rally-O2Srkx/O2Srkx-casting.webp). Mira faced Rook while lights rose around his body. The active cast replaces empty resource bars with a countdown. [Rook returned](proofs/expedition-rally-O2Srkx/O2Srkx-alive.webp) while Scrip had 727 HP. The [emulated touch run](proofs/expedition-rally-O2Srkx/Q5F0za-casting.webp) also [finished under threat](proofs/expedition-rally-O2Srkx/Q5F0za-alive.webp). An unavailable [Rally showed the remaining time](proofs/expedition-rally-O2Srkx/locked.webp) and kept control on Alden.

Inspected hidden Chromium frames after a headless Godot export. TestStewardRescue also dropped the tank after a successful rescue to check shared cooldown. TestBattleRally checks the role, mana, range, level and line-of-sight prompts. All 38 selected Go tests passed. Native Metal, a physical tablet and unprompted player timing remain unverified for this sequence.

## December 18 · Battle Rally

The healer gives up four seconds of basic healing to raise a fallen companion at quarter health. A clear eight-meter line, a stationary caster and protection against heavy hits matter. The party spends 60 mana and starts its two-minute cooldown only on success. Free help after combat remains available.

In isolated Chromium saves, Mira used [F1 during the Mill Bat fight](proofs/expedition-rally-BhGnOi/BhGnOi-rally.webp) and [a portrait tap on emulated touch](proofs/expedition-rally-BhGnOi/XvCXjQ-rally.webp). [Alden stood up](proofs/expedition-rally-BhGnOi/XvCXjQ-alive.webp) while Mira stayed under player control. TestBattleRally covers role, level, range, mana, blocked sight, movement, handoff, heavy hits, combat ending, cooldown and reloading before and after completion. The final wheel now has a separate boundary check at 2.50 and 2.51 meters in TestQuestSiteReach. Data validation, balance smoke and the targeted graveyard, handoff, rescue and wheel tests passed.

## December 18 · Walk to a fallen companion

After combat, [F1 from six metres away](proofs/expedition-aid-6n11Rf/6n11Rf-walk.webp) brought Rook to Alden before [four seconds of stationary aid](proofs/expedition-aid-6n11Rf/6n11Rf-aid.webp). Rook [kept control](proofs/expedition-aid-6n11Rf/6n11Rf-alive.webp) until [F1 again](proofs/expedition-aid-6n11Rf/6n11Rf-return.webp). A [portrait tap](proofs/expedition-aid-6n11Rf/njEBwW-walk.webp) gave the [same channel](proofs/expedition-aid-6n11Rf/njEBwW-aid.webp), [revival](proofs/expedition-aid-6n11Rf/njEBwW-alive.webp) and [handoff](proofs/expedition-aid-6n11Rf/njEBwW-return.webp) in headless Chrome with touch emulation. Both runs used a staged knockdown near camp. A first placement near the Mill Bat entered combat and correctly withheld Aid. Ran make balance-sim and go test . -run '^Test(PartyHelp.*|Graveyard.*|ProfileFallen.*|RecallHandoff.*)$' -count=1. The route test covers walls, inaccessible allies, redirection, movement, leader changes, combat, reload and repeated commands.

## December 18 · The cost of ignoring the bells

Bell of dusk and Final toll now cut healing received by 30% for four seconds for each unguarded hero caught in the ring. Each impact refreshes the penalty. The middle cast still tests the back line. Both crew warning bonuses remain intact. The Queen’s level, health and direct damage are unchanged. Her borrowed Confluence phases exclude the penalty.

[32 replays from a single seal save](proofs/expedition-belfry-jsHtzd/seal.csv) and [513 isolated fights](proofs/expedition-belfry-jsHtzd/trios.csv) included temporary test variants. Rebound failed the attentive team test in all three variants and missed every time in the seal comparison. With the healing penalty all 27 default trios won at regular and slower response speeds without a knockdown. Skipping counters cost 15 knockdowns and four defeats. Headless Chrome showed Alden entering the [opening ring](proofs/expedition-belfry-jsHtzd/opening.webp) at 57 HP. [Bulwark](proofs/expedition-belfry-jsHtzd/impact.webp) left him at 50 HP. The [portrait warning](proofs/expedition-belfry-jsHtzd/touch-opening.webp) and [unguarded hit](proofs/expedition-belfry-jsHtzd/touch-impact.webp) left him at 28 HP. Checked the [last ring](proofs/expedition-belfry-jsHtzd/final.webp) and [penalty](proofs/expedition-belfry-jsHtzd/last.webp) on desktop.

On seed 2048 basic play first lost Alden at encounter 53 and wiped at Vesper at 55. The old test assumed the first wipe would be at the Archivist. The expanded test reloaded while fallen, in spirit form and after recovery, won both retries with active controls and finished the second contracts at encounter 205. Ran make validate-data, make balance-sim, go test . -run '^Test(Queen.*|Bell.*|CrewSignal|Vault.*|FieldTelegraphDodge|Resonance.*|FieldBelfry.*)$' -count=1 and KITHLANDS_CAMPAIGN_PRESSURE=1 go test . -run '^TestFieldCampaignPressure$/^basic$' -count=1. Human timing and other seeds remain open.

## December 18 · What happens when the leader stops using skills

[Campaign results](proofs/expedition-steward-BPoKdZ/campaign.csv) start from seed 2048. At the Confluence checkpoint, minimum health across each journey was 59% with regular inputs, 38% with slower decisions and 20% when the player skipped counters. No one fell in those three runs. Leaving special abilities to companions during full-party fights took the weakest hero to 6% by Amber Court. Sol fell first at the Archivist in encounter 167 and the party wiped. The test saved and reloaded while fallen, in spirit form and after reclaiming. Taking control of the tank and using active skills again cleared the encounter and all nine second contracts. The original test read the pre-reload session when checking repeat rewards. It now checks the resumed session. The first attempt without graveyards used camp recovery and failed the rescue. The two pressure comparisons are opt-in to keep routine tests short. Run KITHLANDS_CAMPAIGN_PRESSURE=1 go test . -count=1 -v -run '^Test(FieldCampaignPressure|FieldConfluenceResumeEveryStation)$' in server/cmd/mill_preview. Baselines used go test . -run '^TestFieldCampaign(Relaxed)?$' -count=1 -v before the wheel interaction radius changed. These are simulated outcomes on one seed. The low risk before the Archivist needs further investigation.

## December 18 · From the last escort to the release wheel

The [Steward](proofs/expedition-steward-BPoKdZ/resumed.webp) and [last escort](proofs/expedition-steward-BPoKdZ/normal.webp) now have a clear objective without the completed boat count. After switching between all three heroes, the wheel stayed locked until both enemies fell. The first browser run left the tank in looting range but just out of reach of the wheel. The wheel now uses the same 2.5 m reach and sight check as loot. [Both bodies](proofs/expedition-steward-BPoKdZ/clear.webp) remained untouched until Y. The [receipt](proofs/expedition-steward-BPoKdZ/receipt.webp) showed 50 gold, Potion and Stonecut edge. F [sent the party back to Senn for instructions](proofs/expedition-steward-BPoKdZ/after.webp) without moving them or collecting the Ink moth. Verified with node client/e2e/expedition-party-battle.mjs 21680 --release in headless Chrome using a staged encounter, plus go test . -run '^Test(Ninth.*|PartyBattleFixture|Spark.*|Steward.*)$' -count=1 in server/cmd/mill_preview. TestSparkReachAtImpact also reproduces the old 4.4 m Frostblade stun and verifies that direct and transferred strikes now need melee reach on impact. The ranged control still hits.

## December 18 · The first contract remembers a pledge

The [pledge choices](proofs/expedition-pledges-bMTLQc/bMTLQc-choice.webp) now change the first contract’s preparation site and give 0.4 seconds more time to react to one guardian attack. [Elin](proofs/expedition-pledges-bMTLQc/YSoowy-3.webp) helps with Roostfall, [Ada](proofs/expedition-pledges-bMTLQc/dbRySW-3.webp) with Last flight. Headless Chrome checked both Alden tasks through the next objective. TestPledgeContracts covered [18 contract clears](proofs/expedition-pledges-bMTLQc/routes.csv) using prepared parties, including reloads. Contracts already underway retain their original task. Later tiers are unchanged. TestPledgeRecovery, TestPledgeConsequences, make validate-data and make balance-sim passed. Fresh character playthroughs remain open.

## December 18 · Keeping healing taps off the ground

The full-health slot now stays visible as a disabled cross while targeted healing is learned and combat is active. In headless Chrome on the previous build a 1024×768 tap at (230, 150) next to Mira [sent a walk command](proofs/expedition-mend-k2IfX3/iAEtfZ-step2.webp). The [same tap](proofs/expedition-mend-k2IfX3/k2IfX3-step2.webp) and [portrait equivalent](proofs/expedition-mend-k2IfX3/OBa74Q-step2.webp) now send no command. Both tests healed Rook from 26 to 31 and selected the casting bat without changing the leader. Verified the step requests and reviewed the images. Used a temporary party save with a delayed basic heal and a prolonged warning. Headless Godot field_resume_test.gd passed. Physical tablet testing remains open.

## December 18 · Finding the caster behind a party warning

An enemy that starts casting stops reporting a pursuit victim. Each server snapshot now lists the heroes currently inside that caster’s impact, even with a shield up. The count beside each threatened hero includes that caster, with a gold arc for the time left. When the current target is outside that list the first press selects the earliest cast. Further presses cycle the attackers. Moving clear removes the caster.

Ran 13 Go tests with go test -run '^Test(SelectThreateningCast|CyclePartyAttackers|Impact.*|CounterHint|Interrupt.*)$' -v . in server/cmd/mill_preview and the headless Godot field_resume_test.gd. Inspected [mouse](proofs/expedition-cast-GRTNV8/GRTNV8-2.webp), [landscape touch](proofs/expedition-cast-GRTNV8/1b0ArF-2.webp) and [portrait touch](proofs/expedition-cast-GRTNV8/rMFJZG-2.webp) in headless Chrome. Tapping Mira’s two attackers switched from the scavenger to the bat and back, keeping Brin in control. Used isolated saves, extended enemy health and an 18-second test cast to verify the targets. The landscape test initially tapped the empty healing slot and moved the party. Retested with the actual button center. Touch was emulated.

## December 18 · Belfry counters across both routes

Shattered chime and Final toll each gain one point of impact power. The opening, melee damage, warning duration, health and level stay fixed. Confluence borrows the timing and excludes the extra damage. TestQueenIsolation checks this boundary.

[567 isolated fights](proofs/expedition-bell-bceLcgwn/trials.csv) cover the 27 level-six default trios on seed 100. TestFieldBelfryTeams uses 0.9-second decisions with and without guard and interrupt, plus 1.5-second decisions with occasional skipped interrupts. The no-counter group still attacks and heals. Compared impact pairs (0,0), (5,8), (0,3), (2,0) and (1,1) with no crew. The strongest pair lost four attentive groups and the final-only increase lost one. With (1,1), all attentive and slower groups cleared without knockdowns. Without counters the original 26 clears and six knockdowns became 24 clears and ten knockdowns. Repeated (1,1) with done:bells and signal:dawn or signal:dusk. Each signal produced 25 clears without counters and 27 with each responsive policy. One slower Dusk party lost a member and still won.

Ran make validate-data, make balance-sim and go test -v -run '^Test(FieldBelfry.*|FieldTelegraphDodge|Queen.*|CrewSignal|Bell.*|Vault.*|RescueCrew|Confluence.*)$' . from server/cmd/mill_preview for the Go checks. Also used temporary Go overlays on TestFieldCampaign and TestFieldCampaignRelaxed with both orders of the bell and chest pairs, ending at the Queen turn-in. Four fresh seed 2048 journeys finished this segment at level seven with zero knockdowns. The lowest health across the routes ranged from 38% to 60%. These runs do not measure human response or establish the difficulty of later encounters.

## December 18 · Saving an interrupt for staggered hits

An automatic tank weighs the whole set of announced hits at each ally’s current position, then compares the result without each reachable cast. Only the earliest remaining hit can spend Intercede. The player’s chosen enemy stays selected. Movement, future healing and unannounced attacks can still change the outcome.

TestInterruptStaggeredRescue reproduced four wrong choices before the change. All seven cases now pass, including a manual cast, a ward that expires before impact, reversed enemy order and a caster beyond reach. Ran make balance-sim and go test -run 'Test(Interrupt|ProfileInterrupt|Impact|TacticsStaggered|ShieldThrough|TacticsRescue|Guardian|FieldBelfry)' -v . in server/cmd/mill_preview. All 37 top-level tests passed. The level-six Belfry still produced 27 wins and no knockdowns for both play styles. This checks the decision logic and leaves encounter difficulty open.

## December 18 · Sea fans and cooled seams

Compared seven matched views in headless Chrome with FIELD_GLASS=1 FIELD_COAST_MOTION=1 node client/e2e/expedition-benchmark.mjs on isolated ports 21670 and 21672. The [reef before](proofs/expedition-fans-jlwCOL/WFKmvS-fenn-atoll.webp) and [after](proofs/expedition-fans-jlwCOL/jlwCOL-fenn-atoll.webp) show connected branches. [Basalt before](proofs/expedition-fans-jlwCOL/WFKmvS-rook-basalt.webp) and [after](proofs/expedition-fans-jlwCOL/jlwCOL-rook-basalt.webp) show split cooling seams and light on the inner faces. Changes are subtle at arrival with the HUD on and off. Reviewed the [reef sweep](proofs/expedition-fans-jlwCOL/fenn-3525.jpg) and [lava sweep](proofs/expedition-fans-jlwCOL/rook-3525.jpg). Close camera fades leave conspicuous dots in the [caldera](proofs/expedition-fans-jlwCOL/jlwCOL-rook-caldera.webp). Native Metal comparison remains open.

Headless Godot field_botany_test.gd passed at 3,084 triangles for Atoll and 776 for Basalt. Fenn grew by 8,906 compressed bytes and Rook by 1,128. [Browser timings](proofs/expedition-fans-jlwCOL/browser.csv) show identical draw counts across the paired views.

## December 18 · Saving a wounded companion

New automatic tank profiles include Guard after interrupts in Normal and Boss. Existing saved move lists stay intact. When an ally at or below the Guard threshold draws a pursuer, the tank checks challenge range and threat eligibility before spending the cooldown. Normal skill priority, direct control, available mana and cooldown holds still apply.

In [18 matched patrol runs](proofs/expedition-bulwark-akKpVe/patrols.csv), the level-eight healer started with 11 HP and both enemies’ attention. The player took over healing and delayed the first manual Mend attempt for 1.5 seconds. With Guard available all nine parties cleared the first paired stage. Removing Guard from the Normal skill list left five clears and four fallen healers. Measured activation using Guard’s own cooldown since another effect can grant a shield. This stress test does not predict ordinary encounter win rates.

Inspected [before F3](proofs/expedition-bulwark-akKpVe/akKpVe-1.webp) and [after](proofs/expedition-bulwark-akKpVe/akKpVe-2.webp), then [before tapping Mira](proofs/expedition-bulwark-akKpVe/g6tSzO-1.webp) and [after](proofs/expedition-bulwark-akKpVe/g6tSzO-2.webp) in headless Chromium with isolated saves, extended enemy health and delayed swings. Both pursuers switched to Brin and the selected foe stayed the same. Passed TestRescueDuringContractPatrol, TestGuardBackLineAfterHandoff, the targeted profile, threat, protection and handoff tests, make validate-data and make balance-sim.

## December 18 · Targeting a companion’s pursuer

Press the red crosshair count beside a party frame. From an unrelated target, the server prefers the earliest unobstructed basic strike in reach. Subsequent presses cycle that member’s live pursuers. A stale press leaves pursuit alone. Ground casts retain their separate warning.

Checked headless Chromium with two long-lived attackers in a test save. [Brin targeting the scavenger](proofs/expedition-attackers-W2odls/start.webp) switched to [Mira’s other attacker](proofs/expedition-attackers-W2odls/W2odls.webp) and back. Repeated on simulated [landscape](proofs/expedition-attackers-W2odls/TU8nYD.webp) and [portrait touch](proofs/expedition-attackers-W2odls/INfC4F.webp), including [a wounded healer with Mend cooling down](proofs/expedition-attackers-W2odls/Kpg7go.webp). All retained control of Brin. The level-two setup is for layout testing only. The headless Godot script check, Web export, make balance-sim and go test . -run 'TestCyclePartyAttackers|TestEnemyVictimSnapshot|TestProtectPartyHandoff' -count=1 passed.

## December 18 · Choosing the first companion

The solo recruitment guide offers two roster previews whenever both missing roles have candidates in their current classes. Unlocked heroes take precedence, followed by saved stories with the most chapters completed. Viewing a hero neither starts a story nor changes a class. The full roster and last-slot guide remain available.

Inspected headless Chromium with isolated saves. Using the mouse, [Alden](proofs/expedition-recruits-6pIOIh/6pIOIh-1.webp) reviewed [Rook](proofs/expedition-recruits-6pIOIh/6pIOIh-2.webp) and [Mira](proofs/expedition-recruits-6pIOIh/6pIOIh-3.webp). With simulated touch, [Kest](proofs/expedition-recruits-6pIOIh/ePMrUZ-1.webp) opened [Mira’s checkpoint](proofs/expedition-recruits-6pIOIh/ePMrUZ-2.webp) and [Alden’s fresh story](proofs/expedition-recruits-6pIOIh/ePMrUZ-3.webp). Escape closed the first preview in both cases. Godot headless script check and Web export passed, as did go test . -run 'Recruit|TestFieldPartySwap|Test.*Reserve|Test.*Vacancy' -count=1 in server/cmd/mill_preview.

## December 18 · Returning to changed homelands

The nine level-eight and nine level-ten contracts have 90 new objectives, different enemy pairings and timed work. The route, guardian, wave count and prior aid agreements carry forward. Saves already inside a contract finish their original itinerary. Further clears repeat the veteran visit.

In headless Chromium, [Brin followed the tapping](proofs/expedition-return-j32RV7/j32RV7-1.webp) and [fought the scavenger and shaft bat](proofs/expedition-return-j32RV7/j32RV7-2.webp). At tablet size, [Mira’s party returned to the root channels](proofs/expedition-return-j32RV7/tCTHw8-1.webp) and [began sealing them](proofs/expedition-return-j32RV7/tCTHw8-2.webp). Both used keyboard interaction in isolated saves.

Passed make validate-data, make balance-sim and go test . -run 'TestField(Second|Veteran)?Contracts$|TestContractReturnVisits|TestVeteranWaveLevels|TestEliteLivery|TestNative' -count=1 -timeout 20m in server/cmd/mill_preview for the Go tests. These runs cover 27 departures through reward collection, including mid-fight reloads. They do not measure player reaction times or verify every possible party.

## December 18 · Seeing the guardian behind the tank

Compare [Evening toll before](proofs/expedition-sentinel-Q3qIMg/2.webp) and [after](proofs/expedition-guardian-SQx6FH/SQx6FH.webp) at the same bearing, zoom and party positions. The Dusk Sentinel’s crest stays above Sol during [the opening](proofs/expedition-guardian-SQx6FH/sol1.webp) and [close combat](proofs/expedition-guardian-SQx6FH/sol4.webp). The solver captures the wolves’ new body offset before establishing the paw anchors. The two habitat guardians retain their own models. Combat reach and warning radii stay unchanged.

Inspected the other six changed guardians in headless Chromium with isolated countdown saves. [Foreman](proofs/expedition-guardian-SQx6FH/lAlNdI.webp), [Bloom Eater](proofs/expedition-guardian-SQx6FH/EoPGAc.webp), [Rafter Duchess](proofs/expedition-guardian-SQx6FH/DwuRNr.webp), [Pale Runner](proofs/expedition-guardian-SQx6FH/XHj0Gc.webp), [Velvet Mask](proofs/expedition-guardian-SQx6FH/bplXLr.webp) and [Hollow Moon](proofs/expedition-guardian-SQx6FH/t0gb78.webp). Godot headless field_motion_test.gd exercises all nine through movement, collapse and revival. The target and server guardian identity checks passed. The tank can still obscure part of the muzzle in close combat. Native visual review remains open.

## December 18 · The Sentinel’s cadence

In [27 level-six delayed runs](proofs/expedition-sentinel-Q3qIMg/matched.csv), each of three lineups entered every guardian fight at full health. The lowest member health against the Brass Foreman varied from 43 to 85 percent, but the Dusk Sentinel kept all three groups above 70 percent. [Four attack patterns](proofs/expedition-sentinel-Q3qIMg/patterns.csv) compare three trios with both normal and delayed responses. Base used 2.21, 2.03 and 1.76 seconds. Toll uses 1.9, 1.72 and 1.45 seconds, with a heavy attack every second swing in the opening phase. Chase tried 1.92, 1.6 and 1.36 with the original opening frequency. Drum tried 1.65, 1.48 and 1.25 with the Toll opening and wiped one delayed party. Toll kept all six parties alive and made the follow-up matter for Sol’s delayed group. Intervals are fixed across party compositions. The cast times, damage and starter worlds are unchanged.

From server/cmd/mill_preview, KITHLANDS_GUARDIAN_PARTY=brin KITHLANDS_GUARDIAN_DECISIONS=1 go test . -run '^TestGuardianDecisions$' -count=1 -v fixes the lineup to Brin’s trio across contracts. Omit KITHLANDS_GUARDIAN_PARTY for each homeland’s default group. The initial comparisons used a temporary test overlay and seed 100. Each observation tick is 0.1 seconds. These are individual scripted attempts. In headless Chromium, Sol [engages](proofs/expedition-sentinel-Q3qIMg/1.webp), [gets the full Evening toll warning](proofs/expedition-sentinel-Q3qIMg/2.webp) and [interrupts it with Daze](proofs/expedition-sentinel-Q3qIMg/3.webp). From the rear the tank obscures the guardian’s silhouette.

## December 18 · Form up before the pull

Activating a guardian objective now marks the entry point and starts a 2.5 second countdown. Stationary parties form up for the pull. The controlled hero can move freely and manual holds retain priority. Repeated interaction cannot restart the countdown. TestGuardianArrival checks all nine contracts, including a reload during the countdown and a single spawn on the mark. The original stacked mid-cast fixtures still exercise emergencies.

Headless Chromium shows [Brin preparing](proofs/expedition-arrival-5kNB9m/5kNB9m-1.webp) and [fighting the Brass Foreman](proofs/expedition-arrival-5kNB9m/5kNB9m-2.webp), with [Fenn’s party preparing](proofs/expedition-arrival-5kNB9m/AXlzaB-1.webp) and [engaging Quicksilver Heart](proofs/expedition-arrival-5kNB9m/AXlzaB-2.webp) at a tablet viewport. These saves resume just after activating the objective. KITHLANDS_GUARDIAN_DECISIONS=1 go test . -run '^TestGuardianDecisions$' -count=1 -v in server/cmd/mill_preview produced [27 complete level-six attempts](proofs/expedition-arrival-5kNB9m/decisions.txt). Active and delayed skill use each cleared nine contracts without a knockdown. Companions with basic player attacks cleared none. The delayed party reached a low of 10% in Fenn’s contract versus 85% in Brin’s. These are scripted single runs per configuration.

## December 18 · Read the second hit

The selected guardian’s first warning names the farthest living party member in sight when someone stands exposed. It uses the same targeting rule as the second cast. Movement and casualties can change that prediction until the primary resolves. Blocking or dodging the entire strike prevents the second mark. A fork in the first ring turns into double chevrons on the actual Aftershock. The radius, timing and counter rules are unchanged.

TestGuardianRebound checks all nine guardians including swapping ranged positions, interrupting, shielding, leaving the mark and reloading the second cast. The Godot notice test passed from the source project. Headless Chromium captures show [Lockwheel cry](proofs/expedition-forecast-JDYagx/JDYagx-1.webp) and [the second cast](proofs/expedition-forecast-JDYagx/JDYagx-2.webp), then [Ember levy](proofs/expedition-forecast-JDYagx/BWpNm7-1.webp), [Aftershock](proofs/expedition-forecast-JDYagx/BWpNm7-2.webp) and [Daze](proofs/expedition-forecast-JDYagx/BWpNm7-4.webp) in an emulated tablet layout with a keyboard interrupt. Both use isolated mid-fight saves with a stacked party. No physical tablet or native rendering claim.

## December 18 · Getting the back line home

A retreat used to drop melee avoidance along with the attack target. In a frozen wolf crossing the healer passed within 0.42 m in wedge formation. TestBacklineWithdrawal now checks the enemy’s 1.55 m strike distance for both ranged roles in all three formations. TestBacklineWithdrawalThroughChoke checks the fallback when there is no flank and the leader is pulling away. Explicit personal posts still take precedence.

A damage-enabled healer now checks the earliest threat to each living party member against actual attack recovery, including expiring haste. The handoff test covers 0.8 and 2.2 second warnings, overlapping attacks and a 1.1 second warning with two haste durations. In an isolated headless Chromium replay starting inside a level-ten guardian warning with evasion disabled, Mira [dealt 14 damage](proofs/expedition-healer-FrYkrX/1.webp) and [restored 13 HP to Alden](proofs/expedition-healer-FrYkrX/2.webp) immediately after the hit. The simulation checks withdrawal separately. This replay does not measure human reaction time or how a player would position the party.

## December 18 · Your share of the contract

Compare each item with the named hero’s kit before choosing. The contract pays once and the receipt identifies both the hero and the chosen piece. The hand-in points out the next tier or loot waiting at camp. In headless Chromium, Brin [compared hammer and guards](proofs/expedition-relic-zlZomV/zlZomV-1.webp), [selected the guards by keyboard](proofs/expedition-relic-zlZomV/zlZomV-2.webp) and [received them at camp](proofs/expedition-relic-zlZomV/zlZomV-3.webp). With emulated touch, Mira [compared vestment and ring](proofs/expedition-relic-zlZomV/MorkuC-1.webp), [selected the vestment](proofs/expedition-relic-zlZomV/MorkuC-2.webp) and [returned with it](proofs/expedition-relic-zlZomV/MorkuC-3.webp). Both runs used isolated ready-to-claim saves. The contract, guardian, keepsake and turn-in tests passed, including both payouts across all three tiers for nine homelands, repeated claims and reserve comparisons. Data validation and the balance simulation passed. Native rendering and physical touch were not tested here.

## December 18 · Currents and doorways

The current no longer scales twice with plant size. The blades share normals at their joints, rotate their lighting as they flex and soften leaf detail below pixel size. Tufts now check the full scaled doorway after drawing their random placement. Compare the earlier [Glasshouse](proofs/expedition-glass-3YsmQ2Vb/glasshouse-entry.webp) and [Dispensary](proofs/expedition-glass-3YsmQ2Vb/dispensary-entry.webp) with the new [Glasshouse](proofs/expedition-coast-zDMkgB/fenn-glasshouse-entry.webp) and [Dispensary](proofs/expedition-coast-zDMkgB/fenn-dispensary-entry.webp). Headless field_botany_test.gd checks both buildings at three headings, two scales, small and tall plants, and all 99 blade joints. A separate 1,120-sample numerical comparison of the bend derivatives against finite differences stayed within 2e-10.

With FIELD_GLASS=1 FIELD_COAST_MOTION=1 on the isolated profile export, headless Chrome recorded [145-frame reef](proofs/expedition-coast-zDMkgB/fenn-s.jpg) and [basalt](proofs/expedition-coast-zDMkgB/rook-s.jpg) arcs sampled at 18-frame intervals. The camera follows the nearest tall tuft, so it changed targets after the blocked bed was removed. Inspected the seven fixed views at 1280 × 720, including [Glasshouse](proofs/expedition-coast-zDMkgB/fenn.webp) [without HUD](proofs/expedition-coast-zDMkgB/fenn-clean.webp), [reef](proofs/expedition-coast-zDMkgB/fenn-atoll.webp), [Orchard](proofs/expedition-coast-zDMkgB/rook.webp) [without HUD](proofs/expedition-coast-zDMkgB/rook-clean.webp), [basalt](proofs/expedition-coast-zDMkgB/rook-basalt.webp) and [caldera](proofs/expedition-coast-zDMkgB/rook-caldera.webp). [Short measurements](proofs/expedition-coast-zDMkgB/frames.txt) still show 347 and 287 draw calls at arrival. Native Metal remains unverified. The close camera reveals visible dithering and some straight glowing fissures.

## December 18 · A contract at camp

A full party can [open a nearby contract](proofs/expedition-camp-NsNAK2/GyRDcH-1.webp) without accepting. The closest unlocked tier at or below the party level wins within two levels, favoring heroes already present. An existing booking takes precedence. The roster still lists all contracts. [Review Brin’s guardian tactics](proofs/expedition-camp-NsNAK2/NsNAK2-2.webp) before accepting. [Mira’s accepted job](proofs/expedition-camp-NsNAK2/GyRDcH-5.webp) allows departure or cancellation. The arrival card now shows the local stakes and first objective in [Splitstone](proofs/expedition-camp-NsNAK2/NsNAK2-6.webp) and [Briarwell](proofs/expedition-camp-NsNAK2/GyRDcH-6.webp), leaving the full warning in the journal. Inspected headless Chrome mouse and touch-emulation runs with separate accept, close, reopen and depart actions. Camp, booking, swap and departure tests passed including arrival content at all 27 tiers. The headless Godot satchel comparison passed.

## December 18 · Decisions at level six

[All 27 runs](proofs/expedition-handoff-VNG9av/level-six.txt) started with three level-six heroes, the homeland hero in the lineup and the same minimal gear setup. Each run covers the full contract, including waves before the guardian. The active skill routine cleared eight. Mira’s team lost Rook against the blight and wiped at the fountain. A slower routine that sometimes misses interrupts cleared all nine. The leader using only basic attacks with companion support lost all nine. Timing changes which cooldowns are available. This single seed cannot establish that slower play is generally better. Keep the fixed levels and check better-equipped trios before tuning damage. Run KITHLANDS_GUARDIAN_DECISIONS=1 go test . -run '^TestGuardianDecisions$' -count=1 -v in server/cmd/mill_preview.

## December 18 · Guardians in pursuit

The two campaign runs after adding Aftershock ([1218](proofs/expedition-handoff-VNG9av/3448.txt), [1812](proofs/expedition-handoff-VNG9av/3449.txt)) reached the first contract block over level and lost one hero each at Ilyra. They cannot measure an on-level party’s first visit. Keep contracts at 6, 8 and 10. In the middle phase a guardian can now start the existing 2.2-second warning at 6–7 m with clear sight. TestGuardianPursuit checked both sides of each range and root prevention. TestGuardianRebound, TestContractGuardianPhases, data validation and balance simulation passed. The campaign runs predate pursuit. Measure decisions with a level-six party before changing damage.

## December 18 · From home to the Vale

[Alden](proofs/expedition-handoff-VNG9av/VNG9av-1.webp) sends water to the village, then learns where Tess offers Water on credit. [Returning to camp](proofs/expedition-handoff-VNG9av/VNG9av-2.webp) leaves Elin's quest available. [Brin](proofs/expedition-handoff-VNG9av/T1bWcv-1.webp) needs Miner Linn and [joins the reserve](proofs/expedition-handoff-VNG9av/T1bWcv-2.webp) because Alden already fills Tank. Inspected both in headless Chrome, closing, reopening and finishing with keyboard controls on desktop and tablet layouts. TestHomecomingBondHandoff checks all 27 pledge states and omits previously started and completed openings. The three-hero reward names the contract's actual next level.

## December 18 · A second mark on the back line

On the first contract, interrupt, dodge or guard the [second phase attack](proofs/expedition-rebound-JA4RVI/rook1.webp) to prevent Aftershock. An exposed hit marks the living hero farthest from the impact within line of sight. Move clear or [interrupt the follow-up](proofs/expedition-rebound-JA4RVI/rook4.webp). Higher contracts still punish stacking two guarded heroes. Each homeland briefing names the attack.

Inspected the warning after impact in headless Chrome on [Rook](proofs/expedition-rebound-JA4RVI/JA4RVI.webp), [Alden (touch viewport)](proofs/expedition-rebound-JA4RVI/4dttB4.webp), [Brin](proofs/expedition-rebound-JA4RVI/k6AZcO.webp), [Fenn](proofs/expedition-rebound-JA4RVI/THFHk8.webp), [Kest](proofs/expedition-rebound-JA4RVI/kiIuSB.webp), [Mira](proofs/expedition-rebound-JA4RVI/ZO6BFs.webp), [Oren](proofs/expedition-rebound-JA4RVI/Lq41vW.webp), [Vara](proofs/expedition-rebound-JA4RVI/pzLlmy.webp), [Sol](proofs/expedition-rebound-JA4RVI/eyVd9A.webp). Each used a separate level-six save with the party deliberately stacked and a keyboard interrupt. TestGuardianRebound covered prevention, targeting and recovery on reload. Contract, guardian, resonance and wave checks, data validation and the balance simulation passed. These controlled fights show the mechanic works. Campaign difficulty remains open.

## December 18 · Daze recovery on guardians

Daze used to stop a guardian for the advertised stun and then a second delay. TestGuardianDazeRecovery reproduced 1.49 seconds still on the clock one hundredth of a second after the stun. A level-three or higher elite can now resume its attack cycle on the next tick. Ordinary patrols and lower levels keep their grace period. Tests include normal and enraged phases, a reload during stun, damage during recovery, the next full warning, and the distinction between a canceled spell and a later basic hit. The targeted guardian, contract, counter and Wildfire suite and make balance-sim passed. Headless Chrome finished [Vesper](proofs/expedition-daze-wylTca/aftershock.webp) after three party handoffs.

Repeating the [slower campaign settings](#december-18--missed-interrupts-across-two-campaigns), [1218](proofs/expedition-daze-wylTca/3438.txt) finished 695 encounters and [1812](proofs/expedition-daze-wylTca/3439.txt) finished 722. Both skipped 107 interrupts and reloaded 45 saves. Mira went down once on each first return voyage against Ilyra, previously on the third. Neither party wiped. The change corrects recovery timing but leaves the long stretch before that voyage largely forgiving. Encounter totals vary with travel and fight timing.

## December 18 · Missed interrupts across two campaigns

The [1218 run](proofs/expedition-boundary-BACsWo/1218.txt) finished 700 encounters with 121 skipped interrupts. [1812](proofs/expedition-boundary-BACsWo/1812.txt) finished 716 with 123 skipped interrupts. Both reloaded 45 saves and finished without wiping. Each lost Mira once at level 15 on Ilyra’s span in Black Flood, in encounters 645 and 661 respectively. The earlier [faster campaigns](proofs/expedition-party-4eLYwp/README.md) had no downs. The room for error before the final voyage remains too large. Check midgame pressure and companion responses before changing enemy stats.

From server, run GOMAXPROCS=1 KITHLANDS_PILGRIMAGE=1218/grand-relaxed KITHLANDS_PILGRIMAGE_LOOT=auto nice -n 19 go test ./cmd/mill_preview -timeout 60m -run '^TestPilgrimage$' -v -count=1. Repeat with 1812/grand-alt-relaxed and manual loot. Only a full trio in combat waits 14 idle ticks instead of eight and skips an available interrupt on odd action counts. This measures simulated decisions. Human reaction time remains untested. The earlier runs used the same seeds and route settings on an earlier revision, and movement timing changes encounter counts.

## December 18 · The wall behind the healer

Compare [before](proofs/expedition-embers-DAtDMa/DAtDMa.webp), [desktop](proofs/expedition-boundary-BACsWo/BACsWo.webp) and [touch layout](proofs/expedition-boundary-BACsWo/iCRqLF.webp) with 1.6 seconds on Aftershock. The wide combat camera now accounts for party members standing closer to the camera than both the leader and target on wider screens. The zoom setting and orbit remain under player control. Reduced motion still disables automatic combat framing. A chain of embers shows where the room cuts off the spell in enclosed arenas. The arc beyond the wall is intentionally absent. The floor mask and server damage radius are unchanged. Headless Chrome runs used F3, F2 and F1 before Wildfire, verified exposure of the healer, then reached victory on both layouts. Headless Godot field_rupture_test.gd passed. Physical tablet and Metal rendering remain unchecked for this change.

## December 18 · Listening to the full mix

I listened to two captures. [Travel](proofs/expedition-sound-prAlvr/travel.ogg) is a scripted native Godot mix using the Dummy driver. It moves from Alden through Rook to Fenn. Footfalls and the herb rustle give way to heavier steps and a forge strike, then the score softens under water and bubbles. The regions crossfade without a break. This compresses three settings into one sample, without simulating a journey between them.

[Vesper](proofs/expedition-sound-prAlvr/vesper.ogg) is a 16-second excerpt from the browser game output during an actual fight after cycling control through all three party members. In the first recording the bright repeated spell notes dominated. After lowering the companion impact sounds by 5 dB and softening three high chimes, the hammering rhythm stays audible and the rising warning around nine seconds stands out. Two additional voice slots allow overlapping danger cues during twelve ordinary effects. Music dips by 3.5 dB under those cues and recovers without restarting the bar. Turning effects off suppresses the dip. The full fight peaked at −8.4 dBFS. Both clips are compact Opus encodes. Review used downmixed audio, so left and right placement was checked separately by the mixer tests.

Godot headless field_audio_test.gd, field_station_audio_test.gd and field_audio_mix_test.gd passed with the Dummy driver. They exercise movement, equipment, weather, creature and combat cues, projectiles from both directions, gathering, stations, UI feedback, handoffs, overlapping warnings, mute, cleanup and all three music states. In headless Chrome, node client/e2e/expedition-party.mjs 21644 --audio isolated [the channels](proofs/expedition-sound-prAlvr/settings.webp), measured silence at master zero and with field mute, restored the mix and exercised [Casting first](proofs/expedition-sound-prAlvr/target-pinned.webp), profile saves and reload. The test now taps the center of Casting first after the addition of Protect party. Hardware speakers and Android audio were not assessed in this pass.

## December 18 · Lethal hits through shields

The portrait, interrupt logic and target warning now use the same damage forecast. TestExposedThroughGuard reproduced a missing name before the fix. It checks exact remaining HP, one HP above it, a pair of simultaneous hits, the same hits separated by a combat step and interrupt cooldown. The targeted exposure, counter, shield, lethal damage and interrupt tests passed, as did make balance-sim.

## December 18 · Clearing the second circle

Compare [the previous overlap](proofs/expedition-party-4eLYwp/6.webp) with [desktop](proofs/expedition-embers-DAtDMa/DAtDMa.webp) and [the reduced-motion touch layout](proofs/expedition-embers-DAtDMa/46SOwF.webp) at 1.6 seconds. Spent embers fade inside the same caster’s next attack. The foreground wall still hides part of the lower arc. Both headless browser runs used keyboard handoffs and reached victory. Godot headless field_rupture_test.gd and field_heritage_test.gd passed. Native rendering remains unchecked for this change.

## December 18 · Two complete journeys through Black Flood

[Campaign, recovery and save checks](proofs/expedition-party-4eLYwp/README.md) include 1,446 encounters, 90 reloads, all 38 founder and 38 recruit combinations, 14 historical solo saves and nine replayed starter checkpoints. Both parties finished Black Flood and the last contracts and returned to camp with their progress intact. Separate tests covered forced defeats at nine guardians and 34 rescue stages. The README now walks through reproducing a full campaign without opening a window.

In [36 Vesper fights](proofs/expedition-party-4eLYwp/wildfire.csv), each of six trios won with a 2.3 second Wildfire response and wiped when the window elapsed. TestWildfireCounterDeadline also checked 30 inputs around the cutoff. Human timing, story quality and physical tablet testing remain separate checks.

## December 18 · Two heroes with one name

A founder can take a companion’s name. The server now sends exposed party slots for the selected cast and adds roles to matching names. Movement advice and handoffs use the slot even after a control change. No save data changed. In headless Chrome a party with two heroes named Oren changed control from tank to healer, striker and back. [Wildfire](proofs/expedition-party-4eLYwp/5.webp) marked the tank and Vara. [Aftershock](proofs/expedition-party-4eLYwp/6.webp) marked only the healer. The party defeated Vesper. TestExposedNamesakes checks both directions and field_notice_test.gd checks keyboard and touch hints with and without a ready counter.

## December 18 · Who needs protection

The server checks each living hero against the selected attack’s radius, obstacles and guard duration. The prompt uses the action bar’s current binding and available counter. If only a companion is threatened, it suggests protection or how to switch to them. Leaving the circle or guarding through the hit removes the action prompt. Ground markers and individual timers still cover other enemies.

In headless Chrome Alden used [5 at 3.9 m](proofs/expedition-danger-GI0SB6/2.webp) to [interrupt Rockslide](proofs/expedition-danger-GI0SB6/3.webp). At [5 m on emulated touch](proofs/expedition-danger-GI0SB6/touch2.webp) Daze was still available. At [5.8 m](proofs/expedition-danger-GI0SB6/far2.webp) the prompt changed to Bulwark. A [touchscreen tap](proofs/expedition-danger-GI0SB6/far3.webp) protected Alden. [Wildfire marked Rowan and Vara](proofs/expedition-danger-GI0SB6/5.webp), then [Aftershock marked Oren](proofs/expedition-danger-GI0SB6/6.webp) while showing the 24 mana lost. The party beat Vesper. Targeted Go checks covered interrupted and expired warnings, coverage, changing targets, deaths and movement. Shared data validation passed. Touch was emulated, and these fights do not establish human response times.

## December 18 · Hearing danger before impact

The server sends the announced attack’s effect key during the windup. Four short synthesized sounds distinguish [chain links](proofs/expedition-warnings-c9us5v/1.webp), [falling stone](proofs/expedition-warnings-c9us5v/2.webp), [rising fire](proofs/expedition-warnings-c9us5v/5.webp) and [the double pulse](proofs/expedition-warnings-c9us5v/6.webp). The marked point is the source. Existing mantis and newt calls stay with the creature. A repeated snapshot does not start another voice.

Headless Chrome on isolated saves showed Daze out of reach at 5.3 m and [stopping the slide at 4 m](proofs/expedition-warnings-c9us5v/3.webp). Rowan and Vara lost 24 mana together before [the party recovered and beat Vesper](proofs/expedition-warnings-c9us5v/4.webp). Browser output peaks were 0.462 and 0.422 on the successful runs. These measure the whole mix. Godot Dummy driver captures on Effects gave RMS 0.046, 0.058, 0.045 and 0.057 in cue order. Both field_audio_mix_test.gd and field_audio_test.gd passed from the godot project. Targeted Go tests covered QuarryHoist, Release, Wildfire and Aftershock, including threshold changes and interrupts. Speaker listening and recognition over a busy battle remain open.

## December 18 · Saving Bloom for the next hit

When an automatic profile sets a positive healing threshold, Oren checks the enemy’s current attack interval, stun, timer, windup and hit sequence before spending Bloom purely for damage. He saves the cooldown if the next heavy strike is due before it recovers. An injured party can still receive a heal immediately. Long openings and ordinary packs still allow offensive casts. This prediction cannot anticipate a sudden phase transition.

[Four trios that wiped without player specials](proofs/expedition-burn-AHksyc/replays.csv) repeated the journey with seed 7331. [All twelve results](proofs/expedition-bloom-jfBxpy/replays.csv) include four regular victories and four victories while handing off control, with no knockdowns in either group. With player specials withheld, Rook’s two teams recovered from a knockdown and won. Kest’s two teams still wiped. These are fresh campaign runs with the new Quarry Road encounter. In Chrome, [Briar bloom targeted an injured tank](proofs/expedition-bloom-jfBxpy/3.webp) and [the team defeated Vesper](proofs/expedition-bloom-jfBxpy/4.webp). TestBloomBeforeBossCast checks the opening, a pending second hit, two safe openings and an urgent heal.

## December 18 · The hoist on Quarry Road

Linn warns the party about the cut hoist in The missing shift. The first thieves at Slate Pass still fight normally. At Quarry Road the level-four thief opens with [Drop ore cart](proofs/expedition-hoist-fTC7uY/1.webp). Interrupt, guard everyone inside, or move clear in 2.6 seconds. An unguarded hit triggers [a wider rockslide](proofs/expedition-hoist-fTC7uY/2.webp) on the same patch of ground, with another 1.9 seconds to react. The trap resets on disengage and stays out of the special hunt.

In headless Chrome, level-four Alden stopped inside the circle, lost 21 of 53 HP on the first hit and [used Daze to stop the second](proofs/expedition-hoist-fTC7uY/3.webp). TestQuarryHoist covers the three ways to prevent the second blast, leaving the second warning, Slate Pass and the hunt override. The attack reuses the stone impact effect. There is no animated falling cart yet.

## December 18 · Spreading out in the Heartwood Den

A hero caught unguarded in Wildfire loses up to 12 mana and receives 30% less healing for four seconds. Two unguarded heroes trigger a second circle toward the furthest visible hero. Spread before the cast, move, guard or interrupt. The first attack still gives 2.6 seconds of warning. The other phases keep their original timing. No increase to health, enemy level or base damage.

Chrome showed [Kest staying back](proofs/expedition-burn-AHksyc/ranged5.webp) and [one wounded tank](proofs/expedition-burn-AHksyc/ranged6.webp). For the second check, Vara’s boss profile had evasion and automatic special moves disabled. [Two heroes stood close](proofs/expedition-burn-AHksyc/close5.webp) and [Aftershock threatened Oren](proofs/expedition-burn-AHksyc/close6.webp). The interface showed 24 mana lost and two four-second healing penalties.

[Seed 7331, all 27 default trios](proofs/expedition-burn-AHksyc/replays.csv) from earned checkpoints. Regular play, three control switches and manual specials without deliberate counters each won 27 of 27 with zero knockdowns. Without player specials, nine teams had knockdowns and four wiped. Both graveyard paths led to successful retries for each wipe. [Before the change](proofs/expedition-relay-m9ZJr2/baseline.csv), seven teams had knockdowns and none wiped. All four losses had Oren healing, with Alden or Sol and Kest or Rook. Check Oren’s healing choices and player feedback before adjusting difficulty further.

Run KITHLANDS_COURT_MATRIX=1 go test . -run '^TestCourtPressure$/.*/(regular|relay|basic|no-counter)$' -parallel 2 -timeout 30m -count=1 -v from server/cmd/mill_preview. TestOrchardBurn also checks the earlier Briar warning across the phase change, blocking, clearing the circle, spreading, two hits and three hits.

## December 18 · What the neighbours remember

Each homeland cache holds a personal keepsake. Finish the local errand and open the cache in either order. The completed journal entry names the cache, then the owner. Return in person to collect six gold once. Saves that already opened a cache use its existing flag. The keepsake is a quest record and takes no pack slot.

Chrome with isolated story checkpoints showed [Kit’s return marker](proofs/expedition-keepsake-fBUQCO/0.webp), [the brass bread stamp](proofs/expedition-keepsake-fBUQCO/1.webp), [his promise to use it](proofs/expedition-keepsake-fBUQCO/2.webp) and [Ivo’s spawning pool story](proofs/expedition-keepsake-fBUQCO/ivo.webp). The original resident puzzle still awards gear once. A later visit after pledging changes the conversation without removing training choices.

TestKeepsakeReturn checks the prerequisites, reward, marker, duplicate reply and reload across nine homelands. TestChestPickupReceipt covers both loot settings. TestResidentReunion checks all 18 pledge responses and the initial reward. The Chrome checks cover Alden only.

## December 18 · Choosing who to heal under fire

On touch screens, tap the [green Mend icon beside a wounded ally](proofs/expedition-relay-m9ZJr2/heal1.webp) for a single-target heal. Rook [recovered from 19 to 25 HP](proofs/expedition-relay-m9ZJr2/heal2.webp) with Alden still leading. [Tapping the portrait](proofs/expedition-relay-m9ZJr2/heal3.webp) then switched to Rook. The icon disappears at full health and when group healing replaces Mend. Chrome emulated touch at 1024 × 768. Physical tablet feedback remains open.

In the Heartwood Den, F3 → F2 → F1 passed control to [Oren](proofs/expedition-relay-m9ZJr2/1.webp), [Kest](proofs/expedition-relay-m9ZJr2/2.webp) and [Rowan](proofs/expedition-relay-m9ZJr2/3.webp) without dropping Vesper. Companions used Boss orders until [victory and a lootable body](proofs/expedition-relay-m9ZJr2/4.webp). The [baseline](proofs/expedition-relay-m9ZJr2/baseline.csv) covers all 27 default trios at seed 7331 after recruitment. Each fought four ways. The basic driver leaves companion automation enabled and skips manual specials.

Vesper’s [Wildfire warning](proofs/expedition-relay-m9ZJr2/wildfire.webp) stays visible during the selected enemy’s cast even if another command reports a cooldown. Step out, interrupt or guard to avoid losing up to 12 mana per injured ally. TestVesperWildfireMana checks staying, guarding, moving one ally clear and clamping at zero. [Three matched trios](proofs/expedition-relay-m9ZJr2/wildfire.csv) had unchanged completion times, knockdowns and recorded health across all four modes. Mana pressure alone did not change those outcomes. Keep fight difficulty open.

## December 18 · Healing during Wildfire

While Rook casts Wildfire, order Springwell with 4 or select an injured ally for Mend. A free healer starts immediately. [Both casts in Chrome](proofs/expedition-mend-4LgSrJ/1.webp) show Alden expecting 37 HP. [The result](proofs/expedition-mend-4LgSrJ/2.webp) shows Alden at 62/89 and the Steward at 59/1944, down from 124. The Chrome encounter held the enemies stunned to isolate keyboard input. TestStewardParallelMend used a live 1.7 second warning, with automatic healer specials disabled. Waiting for Wildfire led to a tank knockdown. Ordering the heal after 200 ms saved the tank both with direct control and with a switch to the healer and back. The targeted combat tests and make balance-sim passed. These matched checks do not measure human reaction times.

## December 18 · A necklace at the sluice

TestTowropeRoute now starts in character creation and drives ordinary server commands in one save. Alden earns the flax and trout from Kit, learns Weaving, joins Pella’s dusk round, takes supplies, gathers reed, returns to camp and equips the Towrope knot. After saving and reloading, he returns to Elin. Her opening credits the Driftwood rope maker. The same unguarded bat attack calculates 2 damage without the necklace and 1 with it. Equipment armor rises from 0 to 4. Alden wins the encounter and reaches story step 2 without a wipe. The campaign counter recorded 429.4 m of movement. No test warps, inventory grants, time skips outside the Almanac or disabled enemies were needed. This is a continuous server playthrough. The [browser views](#december-18--from-pattern-to-workbench) were separate checkpoints.

TestFounderHollowJourney also took all nine founders from creation to a hidden cache and a successful local craft with the exploration XP bonus. These crafts include armor, food, tools, potions and processed materials. [Brin and Alden’s browser routes](proofs/expedition-lessons-au6Nb2m4/README.md) show both a primary trade and cooking. TestPatternCatalog checked all 18 pattern sources and item benefits. TestPatternKilnToCaldera checked mining, preparation, crafting and equipping a later ring with a reload, using seeded lessons and simulated travel. This supports the connected gameplay criterion. It does not establish that every recipe is equally attractive or that late-game balance is finished.

Run from server/cmd/mill_preview with `go test . -run '^Test(TowropeRoute|FounderHollowJourney|Pattern|FieldKit|StarterRecipe|GearChangeMatchesActualStats|FieldRecipe)' -count=1 -v`.

## December 18 · From pattern to workbench

Pin a pattern from the recipe details. The tracker names the instructor and watch or the cache and district. It follows an active guild round and then checks stock. Chrome checkpoints show [Pella at dusk](proofs/expedition-towrope-POt1IE/POt1IE.webp), [the reed source](proofs/expedition-towrope-POt1IE/4L7kLX.webp), [the return to camp](proofs/expedition-towrope-POt1IE/niDFVW.webp) and [the workbench](proofs/expedition-towrope-POt1IE/7lajWf.webp). The location hint requires the gathering skill and a ready hollow resource. TestPatternCatalog checked the home and source for all 18 patterns. TestTowropeRoute checked lesson and reward transitions, gathering, station access and clearing the pin after crafting. Browser checkpoints used separate reloads from the simulated route. Full travel and combat between those checkpoints still need a continuous run.

## December 18 · The first basket

[Kit’s offer](proofs/expedition-basket-mhDmdt/oBpbdv.webp) shows the choice before acceptance. Deliver first to Driftwood for [flax and a weaving lead](proofs/expedition-basket-mhDmdt/mhDmdt.webp). [Elin recalls the rope maker](proofs/expedition-basket-mhDmdt/LSyGmc.webp) and the journal retains the result. Gull offers sage for cooking and Little Lock offers ore for smithing. These Chrome checks used staged saves. TestFirstBasket covered each first stop, older partial saves, reloading, double turn-in and the opening record. TestTowropeRoute earned the ingredients, learned Pella’s pattern at dusk, gathered reed, crafted at camp, equipped the necklace and checked armor after reloading. It simulated travel between sites and lesson time. A continuous player-paced run remains open. Targeted Go tests, make validate-data and make balance-sim passed.

## December 18 · Rescue before a lethal follow-up

Two staggered strikes totaling 22 damage used to draw the healer to a safe ally at 1 HP while the tank faced certain defeat. Companions now consider announced strikes in time order, count one-use protection only on the first hit and keep the HUD warning specific to the next impact. This prediction assumes everyone stays in place until the next decision. TestImpactCombinedRescue reproduced the failure before the fix. It and TestImpactSharedProtection passed with reversed enemy order, cancelled casts and expiring protection. The broader tactics, profile, healing, hybrid and impact tests and make balance-sim passed. Server simulation only.

## December 18 · Protecting the healer after a switch

A tank on Protect Party can close on an active attacker across the formation within the existing pursuit limit. Basic attacks and spells retain their range checks. TestProtectAcrossFormation reproduced the missed interception at 9 m, then verified movement, threat recovery, redirecting to the next attacker and ignoring idle or distant groups. Protect, ProfileTarget, CombatPositionHandoff, FrontlineFallback, PursuitHandoff and Backline checks and make balance-sim passed. In matched headless Chrome saves with attacks delayed and enemies stunned to isolate movement, F3 handed control to Mira while keeping the Iron Steward selected. Alden went from [standing 8.83 m from the Ink moth](proofs/expedition-guard-ooIMt2/mOsRdS.webp) to [intercepting at 1.38 m](proofs/expedition-guard-ooIMt2/ooIMt2.webp). Native and touch checks remain open.

## December 18 · Strafing outside melee reach

TestCombatPositionEdgeStrafe checks straight and angled motion by keyboard and click in three formations with Rook, Mira or both. Fourteen of eighteen straight cases broke spacing before the change. All eighteen now pass, including direct retreat and distant movement. CombatPosition, Backline, Formation, ResumeMarch and RangedExchange checks and make balance-sim passed. In headless Chrome, each run started from the same Iron Steward save with attacks delayed and enemies stunned to isolate formation movement. With Shift and alternating E, Q, E, minimum distances over 39 snapshots for Rook and Mira went from [1.44 and 3.22 m](proofs/expedition-strafe-mEL9O8/xg6iqP.webp) to [5.99 and 6.24 m](proofs/expedition-strafe-mEL9O8/mEL9O8.webp). Images show the second sidestep. The minima are from the full runs. Native and touch checks remain open.

## December 18 · Remembering the next move

The roster now recalls a [guardian decision](proofs/expedition-resume-b5aeog/step1.webp), an [unanswered pledge](proofs/expedition-resume-b5aeog/step2.webp) or [paused puzzle](proofs/expedition-resume-b5aeog/step3.webp). The [resumed story](proofs/expedition-resume-b5aeog/step4.webp) repeats the trial details. Inspected in Chrome with a separate camp save. TestCampTrialResume reopened and finished 27 guided boards across all nine heroes. TestTrappedTrolley preserved the dead end across a camp reload and confirmed undo kept mastery available. TestCampDecisionReminder checked the speaker and review site for both decisions in each homeland. Story, guardian, pledge and trial regression checks passed. Native and touch reviews remain open.

## December 18 · Keeping a pledge open

The [warning](proofs/expedition-pledge-tpJMbv/step2.webp) names the speaker and both routes. Keeping the decision open leaves the task and reward pending. Finishing pays once and leads to the [guardian decision](proofs/expedition-pledge-tpJMbv/step4.webp). Existing pledges, including older saves without vow marks, bypass this question. Tested unpledged fieldwork, pledge handoff, chronicle choices, solo origin completion, guardian agreements and replays in Go. Headless Godot dialogue, notice and journal checks passed. Inspected both options with keyboard in Chrome on an isolated Alden fieldwork save. Native and touch flows remain unchecked.

## December 18 · From hunt to puzzle

Tab now explains the [14 m limit](proofs/expedition-hunt-fSBecA/range.webp) when no target is available. Brin follows crumbs to a chain trolley and Kest gathers down to line the basket. Completing a first trial supplies the next live hunt or patrol wait when tracking is enabled. The HUD omits a duplicate if the tracker already shows it. TestScoutRange, TestFocusDuringBattle, TestTrialSolutions, TestStarterInspection, TestEarlyStoryPatrol, make validate-data and make balance-sim passed. Inspected headless Chrome at Elin and from a separate save on the bridge. Tab selected the bat, Enter pursued it, the [kill](proofs/expedition-hunt-fSBecA/kill.webp) revealed the cut rope and clicking the corpse opened [manual loot](proofs/expedition-hunt-fSBecA/loot.webp). Loot all gave [six gold and a Stonecut edge](proofs/expedition-hunt-fSBecA/receipt.webp) while keeping the clue visible. Native and touch checks remain open.

## December 18 · First hunt confirmation

Elin’s [offer](proofs/expedition-first-CJSMxR/step2.webp) and [acceptance](proofs/expedition-first-CJSMxR/step3.webp) now both name the Sluice Bat. The journal retains the story text. The confirmation uses the patrol return timer when needed and only names the quest if objectives are hidden or a guide is active. Verified TestStarterInspection, TestEarlyStoryPatrol, TestVeteranOpeningReward, TestJournalOpening and TestOpeningPriority. Inspected the keyboard flow in headless Chrome with a fresh Alden save. Native and tablet views remain unchecked.

## December 18 · Guide decisions at camp

In the [camp journal](proofs/expedition-guide-iegBMF/camp.webp), Grain or Iron records Lockhand Bren, the saved grain, the public granary, original payment and the named contract that grants extra flax. TestGuideArchive checked all 18 branches during the story, after leaving and reloading without recent receipts, and during another hero’s story. Guide, fellowship, visit claim, story checkpoint and journal tests passed. Chrome inspected for Alden, with native and tablet checks open.

## December 18 · Reading results above loot

Compared the [overlap](proofs/expedition-notices-F11x4u/before.webp) with a replay of the same encounter. The [slime defeat](proofs/expedition-notices-F11x4u/defeat.webp) and [sluice outcome](proofs/expedition-notices-F11x4u/sluice.webp) are readable while the loot prompt and guide remain visible. Chrome 1087×843 inspected. Headless field_loot_select_test checked four layouts and zero through three nearby prompts. Field notice and journal tests passed. Native and physical tablet inspection remain open.

## December 18 · Delivery and signal clocks

Server snapshots include the remaining interval for [timed delivery](proofs/expedition-signal-DOZJz6/rush.webp), [waiting](proofs/expedition-signal-DOZJz6/wait.webp) and [interaction](proofs/expedition-signal-DOZJz6/signal.webp). In Chrome, letting the parcel expire showed [retry directions](proofs/expedition-signal-DOZJz6/retry.webp), and pressing F on green [advanced the escort](proofs/expedition-signal-DOZJz6/escort.webp). A second run defeated the Floodgate Slime first, then advanced on F. The loot prompt overlapped the result message. Older saves keep their seconds and use the remaining time as the initial bar length. Guide, fellowship, errand guide, drill, dialogue, notice and journal tests passed. Native and tablet visuals remain open.

## December 18 · Guide quests during combat

The [story page](proofs/expedition-guide-VIFPUO/story.webp) explains why a guide cannot resume. Kept the journal open during a Sluice Bat fight and inspected [blocked](proofs/expedition-guide-VIFPUO/step2.webp), [available](proofs/expedition-guide-VIFPUO/step3.webp) and [resumed at the same stop](proofs/expedition-guide-VIFPUO/step4.webp) in Chrome. Reward collection reminders now name the guide. Go guide, errand guide and fellowship tests passed, including late combat refusal, retry and pending rewards. Headless Godot dialogue, notice and journal tests passed. Native and tablet inspection remain open.

## December 18 · Menus during story arrivals

Verified the [arrival card](proofs/expedition-arrival-6YI6cy/card.webp) before a single J opened the [journal](proofs/expedition-arrival-6YI6cy/journal.webp). Repeated with B for [bags](proofs/expedition-arrival-6YI6cy/bags.webp) in a separate headless Chrome session. Headless Godot field_dialogue_test covered menu keys, map, party orders, field guide and consumed F, Escape, 1 and Shift+B. Field notice and journal tests passed. No native or tablet visual pass.

## December 18 · Picking up a pledge

The [roster](proofs/expedition-pledge-xNkhbH/step1.webp) marks the active hero’s unfinished story and shows the next evidence stop before resuming. The [field tracker](proofs/expedition-pledge-xNkhbH/step3.webp) matched after clicking Resume story in Chrome. TestPledgeCampCheckpoint checked saving, reloading and returning after a clue, before reporting and after a wrong answer. Go pledge, accord, guardian, story and fellowship checks and headless Godot journal, handoff and profile checks passed. Pressing J during arrival left the field visible. After the region settled, J opened the [journal](proofs/expedition-pledge-xNkhbH/journal-iwIsXr.webp) with the same objective, clue and evidence count. Native and tablet views remain open.

## December 18 · Leaving a solo story

The journal and roster disable the solo exit in combat. The server also explains a late refusal if combat starts after the click. Checked the [combat warning](proofs/expedition-exit-g74xUa/combat.webp) and [available exit](proofs/expedition-exit-g74xUa/safe.webp) in separate Chrome journal sessions. TestStoryCheckpointRoster checked refusal, retry and checkpoint reload for each hero. The roster shares the control but was not separately inspected.

## December 18 · Reading companion orders

The editor describes [Bulwark first](proofs/expedition-orders-Vgcu9w/step1.webp) and updates after [promoting Daze](proofs/expedition-orders-Vgcu9w/step2.webp). The [healer editor](proofs/expedition-orders-Vgcu9w/step6.webp) explains the mana reserve. Holding special skills still permits basic heals. Verified in headless Chrome and with field_profile_summary_test, field_resume_test and field_journal_test in headless Godot. Native and touch inspection remain open.

## December 18 · Guard before Daze

With Guard ahead of Daze, an automatic tank keeps the interrupt for an uncovered or lethal cast. In matched 1087×843 Chrome fights Alden previously [spent both cooldowns](proofs/expedition-guard-NDE44P/sfVOnO.webp). He now [keeps Daze ready](proofs/expedition-guard-NDE44P/NDE44P.webp) and saves 8 mana while Mira and Rook take 2 damage each through Guard. Interrupt-first and manual orders retain their behavior. TestGuardFirstFollowUp failed before and passed after, including shield expiry, personal coverage, lethal damage, manual use and a second cast. Guardian, impact, tactics, interrupt, hybrid, profile, support, Bulwark and balance simulation checks passed. Native and tablet visuals remain unchecked.

## December 18 · Choose the lifesaving interrupt

Two isolated Chrome runs at 1087×843 loaded identical strikes against Mira with 16 HP. On 4ec4d3cf Alden stopped the Mill Bat and [Mira fell](proofs/expedition-counter-mQJx7l/H870Q4.webp). Stopping the Briar Wolf left [Mira in control with 6 HP](proofs/expedition-counter-mQJx7l/mQJx7l.webp) and preserved her selected target. TestInterruptSimultaneousRescue reproduced both the larger strike and two-ally failures, then passed along with manual targeting and range cases. Impact, healing, tactics, interrupt, hybrid, profile and support tests and make balance-sim passed. Native and tablet visuals remain unchecked.

## December 18 · Two strikes at once

In two isolated 1087×843 Chrome fights, the Mill Bat and Briar Wolf hit Alden at the same instant. [Alden fell](proofs/expedition-double-vV4NDa/Krd3oE.webp) on 45b1c20a. Mira now saves Alden at 13 HP before [healing him to 40](proofs/expedition-double-vV4NDa/vV4NDa.webp). TestImpactCombinedRescue checks a later strike and a stunned attacker separately. TestImpactSharedProtection compares the prediction with two resolved hits, consuming Intercede once. Both failed before and passed after. Targeted impact, healing, tactical profile, interrupt and hybrid tests and make balance-sim passed. Native and tablet visuals remain unchecked.

## December 18 · Heal between attacks

In matching 1087×843 Chrome fights, the healer had 0.31 seconds of recovery left before a 0.6-second strike. On 12161bfc [Alden fell](proofs/expedition-recovery-zZ2Ff6/hQLTt5.webp). Mira now waits for the basic heal, keeping him alive at 6 HP before [Mend restores him to 33](proofs/expedition-recovery-zZ2Ff6/zZ2Ff6.webp). TestBasicHealRecoveryWindow covers same-tick recovery, a later rescue, sustained and expiring haste, and a missed deadline. Targeted healing, tactical profile and support tests and make balance-sim passed. Native and tablet visuals remain unchecked.

## December 18 · Beat the impact

Two isolated Chrome runs at 1087×843 loaded the same staged fight with Alden at 1 HP and 0.6 seconds before impact. On eff2bd11, [Alden fell and Rook took over](proofs/expedition-rescue-Xxzype/QeA2xe.webp). With the instant rescue he survived at 6 HP, [recovered to 33 and kept control](proofs/expedition-rescue-Xxzype/Xxzype.webp). TestBasicHealRescue reproduced the failure and now checks both late and timely Mend. Targeted heal, tactics, aid geometry, support, profile and anticipation tests and make balance-sim passed. Native and tablet visuals remain unchecked.

## December 18 · Room for a second blade

In isolated 1087×843 Chrome runs with delayed basic attacks at the wheelhouse, Alden and Vara stood [0.72 m apart](proofs/expedition-spacing-AvM4x8/9dAqhS.webp) before and [1.68 m apart](proofs/expedition-spacing-AvM4x8/AvM4x8.webp) after. Switching to [Vara](proofs/expedition-spacing-AvM4x8/ODNbuF.webp) also left the wolf on patrol. TestCombatPositionSharedFlank failed on both sides before the change and passed after. Combat positioning, dodge, backline, formation, pursuit handoff, ranged exchange and make balance-sim passed. Native and tablet visuals remain unchecked.

## December 18 · Safer melee handoff

Matched 1087×843 Chrome runs used the same isolated fight with delayed attacks, a bound Mill Bat and a stationary Briar Wolf. On 6b126377, F1 switched from Mira to Alden at 5.25 m from the wolf and [pulled it into combat](proofs/expedition-flank-whGeBk/before.webp). The updated [tank position](proofs/expedition-flank-whGeBk/step1.webp) kept the bat at 1.4 m and the wolf at 6.35 m, outside its 5.5 m detection radius. [Switching control](proofs/expedition-flank-whGeBk/step2.webp) left the wolf patrolling. If every reachable flank is exposed the companion still fights. TestCombatPositionSafeMeleeHandoff failed before and passed after for tank and melee DPS. Combat positioning, dodge, backline, formation, pursuit handoff, ranged exchange and make balance-sim passed. Native and tablet visuals remain unchecked.

## December 18 · Last party slot

After reviewing Rook, Alden sees the [open healer slot](proofs/expedition-slot-qsBItw/step2.webp). View Mira opens [her roster entry](proofs/expedition-slot-qsBItw/step3.webp) and leaves starting her story optional. Checked in isolated 1087×843 Chrome. TestLastRecruitGuide covers all three vacancies, reload and a full party. Recruitment guide, camp review, lift guidance and headless dialogue, notice and journal tests passed. Native and tablet visuals remain unchecked.

## December 18 · First heirloom at camp

A solo founder can [inspect gear at camp](proofs/expedition-founder-lbrMZN/step1.webp) while the recruitment guide is open. In isolated 1087×843 Chrome, Alden [compared the exact ring](proofs/expedition-founder-lbrMZN/step2.webp), [equipped it](proofs/expedition-founder-lbrMZN/after1.webp) and [opened Rook’s story](proofs/expedition-founder-lbrMZN/after2.webp). The shortcut requires the reward in recent history and the unequipped item in the hero’s bags. Headless dialogue, notice and journal tests passed. Native and tablet visuals remain unchecked.

## December 18 · Practice from story work

The first gathering and restoration tasks record the actual profession gain including bonuses, the student and any gathered material. The [bell repair](proofs/expedition-practice-TvjGkO/bell.webp) shows banked practice and the next rescue objective. The [Done tab](proofs/expedition-practice-TvjGkO/rewards.webp) links to Blacksmithing. Checked Alden in isolated 1087×843 Chrome and all origins with TestChroniclePracticeReceipts, including repeat visits. No retroactive receipts. Native and tablet visuals remain unchecked.

## December 18 · Review the evidence

Players can [change their answer](proofs/expedition-repair-360RnY/step2.webp) before confirming. In two isolated 1087×843 browser runs, a full turn emptied the cistern and [opened the repair](proofs/expedition-repair-360RnY/step3.webp). A half turn [filled the kitchens](proofs/expedition-repair-360RnY/success.webp) and advanced Alden to the tower bell. Each run sent one answer. Headless Godot dialogue, notice and journal checks and TestPledge passed. Native and tablet visuals remain unchecked.

## December 18 · Before fighting the guardian

Inspected the [decision](proofs/expedition-siltbell-SVDMtY/rescue1.webp) and [confirmed rescue](proofs/expedition-siltbell-SVDMtY/rescue3.webp) in Chromium. In a separate save, [Tab warned Alden](proofs/expedition-siltbell-SVDMtY/fight1.webp) while he was outside detection range. [Victory](proofs/expedition-siltbell-SVDMtY/fight2.webp) revealed the hollow clapper and [collecting the loot](proofs/expedition-siltbell-SVDMtY/fight3.webp) kept that clue visible. Guardian, FocusStoryGuardian and EarlyStoryPatrol Go tests passed along with headless Godot dialogue, notice and journal checks. Native and tablet views remain unchecked.

## December 18 · The promise and the next task

The [pledge preview](proofs/expedition-pledge-ZAP0ir/cistern1.webp) explains when the new path starts. Alden received [Dewheart for the cistern](proofs/expedition-pledge-ZAP0ir/cistern3.webp) or [a river pearl for the spawning pools](proofs/expedition-pledge-ZAP0ir/pools3.webp). Both choices [kept the trout objective](proofs/expedition-pledge-ZAP0ir/pools4.webp). Inspected both branches in headless Chromium. TestPledgeHandoff compared 18 decisions with their first restoration task and checked legacy saves. Pledge, ChronicleChoices, ChronicleMigration, StoryNotes and headless Godot dialogue and journal checks passed. Native and physical tablet views remain unchecked.

## December 18 · Resume with fast input

Alden pressed F, 2, 2 without waiting for the millstone to render. Chromium recorded two consecutive moves on the requested board and no Guard action. Inspected [three aligned wheels](proofs/expedition-keys-RvKqpq/step4.webp) and [the final mastery payment](proofs/expedition-keys-RvKqpq/step5.webp). The client buffers up to eight early numbers for 1.4 seconds. The headless Godot trial input test covers queued requests, invalid controls, timeout, rejection, combat, mismatched boards and Escape. Journal checks also passed. Native and physical tablet checks remain open.

## December 18 · Progress in the starter trials

The six trial types show progress or the ring’s position relative to the crate. In Chromium, Alden [aligned the first wheel](proofs/expedition-trials-oqUTjI/step2.webp), [paused at move two](proofs/expedition-trials-oqUTjI/step3.webp), [resumed](proofs/expedition-trials-oqUTjI/step4.webp) and [earned three mastery](proofs/expedition-trials-oqUTjI/step5.webp). Brin could move [north or east](proofs/expedition-trials-oqUTjI/brin1.webp) and [west after stepping east](proofs/expedition-trials-oqUTjI/brin2.webp). Inspected all six views. Trial and TrappedTrolley Go tests, headless trial input and journal tests passed. Early number presses before the resumed panel appeared triggered guard in one run. Native and touch checks remain open.

## December 18 · Read the clue after looting

In headless Chromium, looting the Sluice Bat erased the clue about the cut rope. Replayed the fight and inspected [the kill](proofs/expedition-clue-b1kUfS/step2.webp), [collection with Y](proofs/expedition-clue-b1kUfS/step3.webp) and [the receipt alongside the clue](proofs/expedition-clue-b1kUfS/step4.webp). The HUD drops the spent loot prompt and keeps the current journal line for its remaining time. Godot field notice checks used both early fight lines from all nine starters, including expiry, hidden objectives, combat and priority for a full bag warning. The journal test passed. Native and tablet views remain unchecked.

## December 18 · Change focus at the opening

With [two sheaves already cut](proofs/expedition-priority-vhcKVP/step1.webp), Alden chose [Accept and track](proofs/expedition-priority-vhcKVP/step2.webp) and saw the [Sluice Bat objective](proofs/expedition-priority-vhcKVP/step3.webp) without moving. Kit’s errand stayed active. A second browser save [tracked Elin from the quay](proofs/expedition-priority-vhcKVP/quay.webp) through the new story-specific action. Inspected both routes in headless Chromium. OpeningPriority, DetourHostConversation, StarterInspection, DetourPin, JournalPreferences, FounderFirstReload and Godot quest sheet and journal tests passed. The server preserves the Vale pin and leaves active journeys running. Native and tablet views remain unchecked.

## December 18 · From the quay to the wheel

A completed starter errand now names the next story and first objective while the offer is still available. Track story restores the tracker without moving or accepting the quest. In headless Chromium at 1087 × 843 with tracking hidden, Alden [chose gloves](proofs/expedition-opening-kG37Nl/step1.webp), [read Kit’s lead](proofs/expedition-opening-kG37Nl/step2.webp) and clicked Track story to [locate Elin 46 m northwest](proofs/expedition-opening-kG37Nl/step3.webp). The party stayed on the quay and the payout was unchanged. Inspected all three views. DetourHostConversation covered all starter stories. DetourPin, DetourFounders, DetourCampaign, Journal and headless Godot quest sheet and journal tests passed. Native and physical tablet views remain unchecked.

## December 18 · Read a patrol

Tab shows how far the target can spot you. A gold plus beside each visible patrol partner indicates who may join from your current position. Moving or breaking line of sight can change the result. In headless Chromium at 1087 × 843, Rook switched from the [Mill Bat](proofs/expedition-assist-8JHCyX/step1.webp) to the [Copper Thief](proofs/expedition-assist-8JHCyX/step2.webp) without starting combat. Inspected both views after moving the marker clear of the target panel. TabScouting, Focus and ReedWatch Go tests and headless Godot field notice and journal checks passed. Native and tablet views remain unchecked.

## December 18 · Scout before the pull

With Rook leading in headless Chromium, [Tab at six metres](proofs/expedition-scout-HvtAqB/step1.webp) left the bat at 45 HP and showed Enter to attack. [Enter started combat](proofs/expedition-scout-HvtAqB/step2.webp) with Rook stationary and Alden intercepting. Direct enemy clicks still open in range and nearby enemies still detect the party. TestTabScouting reproduced the 15 damage before the fix and now covers reload, handoff, enemy detection, click and pursuit. Focus, field selection, ranged quest approach, Godot notice and journal tests passed. Native and touch controls remain unchecked.

## December 18 · Stop on reaching loot

In headless Chromium with two saved piles, [Y offered the visible bat](proofs/expedition-loot-dkEDl7/step1.webp). [Escape stopped the party](proofs/expedition-loot-dkEDl7/step2.webp) with gold unchanged. A new request stopped 2.49 m from the selected pile and [collected six gold](proofs/expedition-loot-dkEDl7/step3.webp). Another Y with no prompt sent no command. Explicit clicks and cycling in an open window remain separate. Go tests matching TestLoot, TestMountLoot and TestFieldAdventure passed alongside the headless Godot loot order, selection and window tests. Native and touch play remain unchecked.

## December 18 · Rewards while a companion waits

A [paused finale](proofs/expedition-resume-1mCVYL/step1.webp) showed the required companion, Tess, XP, gold, Dewheart and the Supper Token. Replacing Brin with Rowan [kept the reward and both objectives](proofs/expedition-resume-1mCVYL/step2.webp) and [tracked the return](proofs/expedition-resume-1mCVYL/step3.webp) without moving the party. Inspected in headless Chromium on a disposable save. TestKeepsakeJournalComparison checked the equipped companion’s comparison and gear serial across swaps. TestMemoryReserveHistory checked reload, manual resumption and progress. TestMemoryTrainingPreview, TestMemoryResume, TestEveryJournalLevel, TestRejoinSplitHunt and field_journal_test passed. Native and tablet layouts remain unchecked.

## December 18 · A companion’s next quest

At camp the roster now shows a reserve companion’s next quest, level and speaker before changing the party. In Chromium, [Brin’s review](proofs/expedition-bond-IMLMw0/step2.webp) offered Replace Alden above replay in priority. One click [put Brin in command](proofs/expedition-bond-IMLMw0/step3.webp) alongside Rook and Mira and left Names under stone unaccepted. R [showed Alden ready](proofs/expedition-bond-IMLMw0/step4.webp) for the reverse swap. TestReserveBondOffer, TestRecruitCampReview, TestReserveSwapPreview, TestReserveHomecomingTraining and field_journal_test passed. The earlier full run passed before these changes. Stopped the subsequent run with the obsolete test fixture and started a fresh run. Native and tablet layouts remain unchecked.

## December 18 · Recruitment at the opening offer

Opening and homecoming use the same company lineup, role and reward checks. [Brin’s offer](proofs/expedition-promises-lQHjUp/reserve.webp) identifies the tank already in the party and explains where to swap. [Alden’s replay](proofs/expedition-promises-lQHjUp/replay.webp) identifies the prior payment. Inspected both in headless Chromium using disposable saves. TestFounderFirstReload, TestRecruitOpenRole, TestReserveHomecomingTraining, TestVeteranOriginReceipt and TestOriginsAsFirstUnlock passed. Native and tablet screens remain unchecked.

## December 18 · One puzzle hint at a time

Rook, Vara, Brin and Fenn keep a requested clue in the journal until a station changes or a sequence resets. The [reloaded journal](proofs/expedition-promises-lQHjUp/hint.webp) shows Evre’s suggestion alongside all three vents. TestDetourRequestedHint checked each puzzle, including manual navigation and a wrong move. TestLinkedStationRecovery, TestDetourSequenceRecord and TestDetourMistakes passed. Inspected in headless Chromium only.

## December 18 · Fallen wood at the roots

The field guide’s secondary trade now adds a fallen branch to the shared plant model. In headless Chromium at Lantern Ruins, Alden could [spot timber](proofs/expedition-deadfall-9Po4lQ/step1.webp), hand off to Rook and [gather](proofs/expedition-deadfall-9Po4lQ/step3.webp) with one use:moss action. The [empty patch and bag receipt](proofs/expedition-deadfall-9Po4lQ/step4.webp) confirmed a single harvest. [Both returned](proofs/expedition-deadfall-9Po4lQ/step5.webp) after 45 seconds. Godot field_trade_test, TestLoggingSharedSites, TestWoodlandGatherPrompts and TestRecipeGuide passed. Native and tablet visuals remain unchecked.

## December 18 · What a logger collects

An untrained leader can call on a logger if the party has no herbalist. [Rook’s prompt](proofs/expedition-wood-1obOG8/step1.webp), the [second F press](proofs/expedition-wood-1obOG8/step2.webp) and [gathering bar](proofs/expedition-wood-1obOG8/step3.webp) all showed one Fallen timber. [The bag and Logging receipt](proofs/expedition-wood-1obOG8/step4.webp) confirmed it in headless Chromium. TestWoodlandGatherPrompts also checks mixed trade yields and a downed specialist. Logging, trade handoff, approach, headless field_trade_test and make balance-sim passed. The specimen still looks like a plant with no fallen wood nearby. Native and tablet checks remain open.

## December 18 · Two presses for River mint

Headless Chromium at Kingfisher Camp showed [Switch to Rook](proofs/expedition-focus-STkuWl/step1.webp), then [Gather River mint at 3 m](proofs/expedition-focus-STkuWl/step2.webp) ahead of Rest. Pressing F twice sent one use:mint and [collected one plant](proofs/expedition-focus-STkuWl/step3.webp). The first press only changes control. The second uses normal server movement and gathering checks. Headless field_trade_test passed for movement, combat, hero changes, missing resources, other interactions and gathering. Native and tablet checks remain open.

## December 18 · Gathering with a companion

When a living companion has the skill, approaching an unfamiliar resource names them instead of opening enrollment. In headless Chromium, F on the [River mint prompt](proofs/expedition-mint-DEcvjY/SXNNin-1.webp) and a separate click on the plant both [switched to Rook](proofs/expedition-mint-DEcvjY/DEcvjY-2.webp). A second plant click [gathered one River mint](proofs/expedition-mint-DEcvjY/DEcvjY-3.webp). The camera follows the new leader and F follows the nearest interaction. TestGatherApproachWithSpecialist, TestGatherReviewOnApproach, TestQuestTradeHandoff and headless field_trade_test passed. Native and tablet input still need checking.

## December 18 · From camp to Lockhand Bren

The [journal](proofs/expedition-travel-PfqdSa/step3.webp) previously pinned Bren while the arrival panel sent the party to the bakery. The [arrival panel](proofs/expedition-travel-PfqdSa/step4.webp) now confirms the route and payout. [Field directions](proofs/expedition-travel-PfqdSa/step5.webp) stay on the guide when passing project sites. In a repeat run from camp in headless Chromium, walked to [Bren](proofs/expedition-travel-PfqdSa/93fuFe-6.webp), pressed F and [claimed the reward](proofs/expedition-travel-PfqdSa/93fuFe-7.webp). TestVisitGuideClaim reproduced both conflicts before the fix and passed for both paths in every region afterward. TestTownProjectBearing, TestTownProjects, TestUnfinishedErrandReturn and TestFellowshipJournalReturn passed. Native and tablet arrival panels still need inspection.

## December 18 · Collecting a guide reward together

Once the homeland is open, the journal offers party travel and tracking for completed guide work. Only the guide can pay the reward. In headless Chromium the [ready marker](proofs/expedition-claim-14DjAP/step1.webp) led to [Lockhand Bren](proofs/expedition-claim-14DjAP/step2.webp). Clicking Complete quest awarded [8 XP, 12 gold and three flax](proofs/expedition-claim-14DjAP/step3.webp) without leaving the region. TestVisitGuideClaim covered both paths in nine homelands, save and reload, duplicate and remote claims, and rejecting unfinished work. TestGuideReunion, TestFellowshipJournalReturn, TestUnfinishedErrandReturn, TestFellowshipOptIn and make balance-sim passed. Party travel from the journal has server coverage only.

## December 18 · A fight on two fronts

First visits and opening waves retain their familiar positions. Second visits change the direction of attack. Veteran pairs split around the objective, while lone reinforcements approach from new angles. In headless Chromium the veteran sluice shows [both approaches](proofs/expedition-flank-tNWRIA/step2.webp) before [the bats close in](proofs/expedition-flank-tNWRIA/step3.webp). TestReturnWaveRoutes checked actual arrivals, reload, clear paths, back line spacing and wipe resets with and without aid where waves remain. TestFieldSecondContracts, TestFieldVeteranContracts, TestVeteranWaveLevels, TestContractReclaimDelay, TestContractWipeKeepsLoot, make validate-data and make balance-sim passed. Other locations and native playback still need visual inspection.

## December 18 · Returning to the orchard

The apple buried after the first orchard rescue has sprouted. [Coalkin Ash reports that it survived the frost](proofs/expedition-visit-7kWDuK/step2.webp) after the second. The contract board, active journal and resident use the same visit, with repeatable work at tier three. The 18 new openings and conclusions use existing victories, without changing objectives, saves or rewards. TestContractReturnVisits checked four visits per contract and reloaded before the second claim. TestFieldContracts, TestFieldSecondContracts, TestFieldVeteranContracts, TestContractGuideSupplies, TestContractBonusPreview and make validate-data passed. Inspected the second orchard turn-in in headless Chromium. Other visits have server coverage only.

## December 18 · Holding the line between waves

A leader facing away from the next wave could pull the back line onto the marked ground in all nine contracts. Companions now use their combat positions when the leader stops close to the visible first entry. The second entry also counts as a threat. In headless Chromium, [Rook and Mira wait behind Alden](proofs/expedition-line-9G1Xod/step2.webp) and [cast from there on arrival](proofs/expedition-line-9G1Xod/step3.webp). TestReinforcementFormation failed before the fix and passed afterward across all nine contracts, including control changes, spacing, hold and movement orders. Contract reinforcement clock, reclaim, wipe loot, backline crossing and steward tests passed along with make balance-sim. Native playback remains unchecked.

## December 18 · Where reinforcements land

Players have 2.5 seconds to choose where to meet the next wave. [Two entry points](proofs/expedition-wave-ROwP26/ROwP26-1.webp) [close inward](proofs/expedition-wave-ROwP26/ROwP26-2.webp) and clear [when the bats arrive](proofs/expedition-wave-ROwP26/ROwP26-3.webp). The [single orchard marker](proofs/expedition-wave-ROwP26/FGnsB1-1.webp) is partly obscured by flowers at this angle and disappears [on arrival](proofs/expedition-wave-ROwP26/FGnsB1-3.webp). Inspected both in headless Chromium. TestContractReinforcementClock checks spawn positions across nine contracts including reload. Contract reclaim and wipe tests and headless field_rupture_test and field_heritage_test passed. Native playback and static reduced-motion marks still need visual checks.

## December 18 · Company and recruit XP

The full Go run caught Sol’s unaccepted errand showing 16 XP instead of 13 at company level seven. TestEveryJournalLevel passed after limiting reserve level previews to accepted errands. TestUnfinishedErrandReturn, TestFellowshipJournalReturn, TestGuideReunion and TestContractReplacement passed alongside it.

## December 18 · Choosing the contract party

In hidden Chromium, an [accepted contract](proofs/expedition-contract-V23cMV/2.webp) offered Rowan. The [review](proofs/expedition-contract-V23cMV/3.webp) identified Brin’s paused quest, the transfer of command and the stat changes. A double click sent one swap and no departure. The [new reward](proofs/expedition-contract-V23cMV/4.webp) changed from 30 gold and rare mail to 50 gold and epic mail, with the same trout and flax. A separate run checked Escape before acceptance. Contract replacement, bonus, fallen party and departure tests passed, as did headless Godot comparison, class, journal and notice tests.

## December 18 · What the guides remember

Brin, Rook and Mira returned to Kingfisher Weir in two isolated browser saves. Clicking Bren revealed [the public granary key](proofs/expedition-reunion-yHjuJv/yHjuJv.webp) or [the boatwright’s seat](proofs/expedition-reunion-yHjuJv/gDHxYw.webp) and the corresponding local contract bonus. TestGuideReunion checked all nine guides before acceptance, during a solo quest and after reload for both completed branches. The party and supplies stayed intact. Targeted visit, guide and supply tests, make validate-data and headless Godot journal, quest sheet and notice checks passed.

## December 18 · Meeting a paused guide

In isolated Chromium, clicked Bren while tracking Kit’s deliveries. The [saved choice](proofs/expedition-guide-mppCoe/mppCoe-2.webp) led back to [sewing the grain sacks at 1/5](proofs/expedition-guide-mppCoe/mppCoe-3.webp). A separate [5/5 turn-in](proofs/expedition-guide-mppCoe/gd3hNb-2.webp) awarded [8 XP, 12 gold and 3 flax](proofs/expedition-guide-mppCoe/gd3hNb-3.webp) and kept West wheat tracked. TestErrandGuideReturn covers nine homelands, including save and reload, stale replies, dismissal and duplicate claims. Targeted guide, errand and headless Godot journal, notice and quest sheet tests passed.

## December 18 · Back to West wheat

TestUnfinishedErrandReturn checked all nine origins through save, reload, a refused off-site return and a solo return with unchanged rewards and progress. TestHomelandVisit and TestFellowshipJournalReturn passed, including the XP preview. Headless Godot passed the journal, class picker and notice tests. In isolated Chromium, [Alden’s journal](proofs/expedition-resume-retFNY/2.webp) resumed Kit’s deliveries at 1/3. The first run showed an unrelated chapter objective. After the fix the [arrival](proofs/expedition-resume-retFNY/3.webp) and [field tracker](proofs/expedition-resume-retFNY/4.webp) both directed Alden to West wheat, 49 m away.

## December 18 · Returning to unfinished patrols

Both branches of TestRejoinSplitHunt reproduced a 40-second wait after loading a save and after returning from a solo story. The unfinished tomb now gets the nine-second cap on return, while the completed quarry and paused solo save retain their timers. Both branches kept three credits, their original lead and the collected clue. Targeted patrol, supply and rejoin tests passed.

## December 18 · Review gear before changing class

At camp, [Brin’s class list](proofs/expedition-gear-sC8Zq5/1.webp) flagged three paths that remove his charm. The [Ember Mage review](proofs/expedition-gear-sC8Zq5/2.webp) named the charm, showed the resulting bag overflow and identified Rowan replacing Rook. [Cancel](proofs/expedition-gear-sC8Zq5/3.webp) kept Brin as tank with Rook and Mira. Verified in a hidden browser with an isolated save. Go tests covered solo and reserve transfers. Headless Godot checked the class picker, stale reviews, journal and notices.

## December 18 · Two keepsakes at Old Tor

A [Vesper victory](proofs/expedition-vesper-ITZJmY/BbJqhG-step2.webp) with Vara tanking alongside Rook and Mira credited both companion chapters. After repositioning the isolated save to Old Tor, [Rook opened first](proofs/expedition-vesper-ITZJmY/DBgmUv-step2.webp) despite Vara being pinned. The corrected conversation [shows Vara first](proofs/expedition-vesper-ITZJmY/9mweD4-step3.webp) and retains companion names on completed topics. In one conversation, claimed [Vara’s Heron ring](proofs/expedition-vesper-ITZJmY/9mweD4-step5.webp), selected Rook, then claimed [Rook’s Oak apple](proofs/expedition-vesper-ITZJmY/9mweD4-step8.webp). Checked the saved inventory, both completion marks and 64 gold gained. Targeted tests passed including TestBossRoleConflict with a third ready turn-in, manual topic selection and a stale reward choice.

## December 18 · Returning to the belfry

The journal and quest giver now use the remaining bells or the state of the Threefold Arch. Entering a solved Amber Court no longer repeats the tree puzzle. TestReturningBondGates covers all three companions, the prior victory, new credit, paused journal and return dialogue. The targeted memory, vault, bell, court and evidence suites, make validate-data and make balance-sim passed. Separate headless Chromium checkpoints used a party with an earlier Queen victory and both bells rung. Inspected [Linn’s offer](proofs/expedition-rollcall-JXlDen/WP0GaY-step2.webp), fought [the Queen](proofs/expedition-rollcall-JXlDen/JXlDen-step2.webp) from full health, checked [new credit](proofs/expedition-rollcall-JXlDen/JXlDen-step4.webp) and [Linn’s reply](proofs/expedition-rollcall-JXlDen/XxpOJw-step3.webp), then [claimed the Oak bell](proofs/expedition-rollcall-JXlDen/op1Mlq-step5.webp). Travel between checkpoints and the other two browser endings remain untested.

## December 18 · The bell and the memorial

TestRejoinSplitHunt reproduced both lost story leads and a full 40-second wait. Both openings now retain their own lead and the evidence in the active and reserve journal. Only the unfinished patrol receives the nine-second cap. Targeted Go tests passed for rejoining, memories, patrols, supplies and evidence. In separate Chromium checkpoints, started with two Starfall kills, took the [clapper on the third](proofs/expedition-clapper-ATE851/gQgjxZ-step4.webp), then fought [all three Barrow Ridge bats](proofs/expedition-clapper-ATE851/C67tPP-step2.webp). Repositioned to Elin and verified [the final journal](proofs/expedition-clapper-ATE851/ATE851-step4.webp) retained the memorial lead without the obsolete kill instruction. [Elin awarded 29 gold and offered the next lead](proofs/expedition-clapper-ATE851/ATE851-step3.webp).

## December 18 · At the silver vein

Two isolated headless Chromium runs started with Brin at 2/3 silver by the Moss Jelly. The first completed the route with F but still displayed a search prompt at the vein. The second used the updated server and Godot export. Clicked the corpse, took all, walked to the [vein](proofs/expedition-inspect-rbfjHm/4.webp), checked the [journal](proofs/expedition-inspect-rbfjHm/10.webp), clicked Inspect here, read the [finding](proofs/expedition-inspect-rbfjHm/5.webp), walked to [Linn and finished](proofs/expedition-inspect-rbfjHm/8.webp). No repositioning after spawn. A nearby inspection only applies to its matching quest. Targeted Go tests for memory, supply inspection and shared fields and headless field_journal_test, field_class_picker_test and field_notice_test passed. The earlier make test run on 5fb519d6 passed separately.

## December 18 · From ore to the memorial

Companion quest loot now shows the count including bag supplies. The active and paused journal entries explain where to inspect and what is set aside. The clue uses a named search area or the quest giver without revealing the map. Inspected headless browser checkpoints using a separate save, repositioned between locations. Clicked the Moss Jelly and Loot all for the [third ore](proofs/expedition-silver-ZiTMbz/3.webp), checked the [clue east of Silver Saddle](proofs/expedition-silver-ZiTMbz/4.webp), inspected the [memorial at the vein](proofs/expedition-silver-ZiTMbz/5.webp) with F and [completed the quest at Linn](proofs/expedition-silver-ZiTMbz/6.webp) to reveal Air below. Targeted Go tests passed including TestSupplyHuntReturns, TestSupplyInspectionClue and TestReserveQuestSales. Travel between these checkpoints still needs a continuous playthrough.

## December 18 · Returning to Silver Saddle

A companion returning from reserve gets the existing nine-second patrol cap when the hunt is active, all sources are down and there is no loot or trained gathering route. TestSupplyHuntRejoin reproduced the full 40-second wait before the fix and now checks both partial and complete supplies. Supply, memory, patrol and roster tests passed. In an isolated headless browser, [Brin resumed Names under stone with two of three ore](proofs/expedition-silver-8YiURP/3.webp) and Rowan resumed Water on credit. The saved Moss Jelly timer fell from 60 to 6.78 seconds over 6.75 seconds of simulation.

## December 18 · Returning to a companion quest

The [roster](proofs/expedition-bonds-3kYFos/FmKeF3-1.webp) warns when a replacement pauses an accepted quest. On a prepared save in headless Chrome, [the journal](proofs/expedition-bonds-3kYFos/FmKeF3-2.webp) let Brin take the lead, [kept the silver count](proofs/expedition-bonds-3kYFos/5Vrek2-3.webp), [explained the reverse swap](proofs/expedition-bonds-3kYFos/3kYFos-4.webp) and [restored the water investigation](proofs/expedition-bonds-3kYFos/3kYFos-5.webp). Swapping from the paused entry tracks the selected chapter. The server rejects completed chapters and stale replacements. The hunt test also reloaded the save and earned another kill.

## December 18 · A reserve hero fills an open role

The roster now offers an explicit class change and join when an unlocked reserve hero can fill a vacancy. The server checks the class and role again before applying either change. Headless Chrome completed Brin’s story, opened [the reserve entry](proofs/expedition-reserve-AinUdE/d9ONM9-3.webp), [reviewed the lineup](proofs/expedition-reserve-AinUdE/d9ONM9-4.webp), [cancelled](proofs/expedition-reserve-AinUdE/AinUdE-5.webp), then confirmed [Brin as an Ember Mage](proofs/expedition-reserve-AinUdE/AinUdE-6.webp) and [returned to camp with Alden leading](proofs/expedition-reserve-AinUdE/AinUdE-7.webp). Headless Godot covered stale previews and cancellation. Go tests checked saved lineups, invalid choices and an occupied role.

## December 18 · Control a new recruit

A headless Chrome run started with Rook’s last Ashfall Orchard turn-in. The [camp card](proofs/expedition-handoff-uIElW6/2.webp) offered F2 and a button to [take control of Rook](proofs/expedition-handoff-uIElW6/3.webp). Switching [back to Alden](proofs/expedition-handoff-uIElW6/4.webp) kept Rook on Auto. [Edit orders](proofs/expedition-handoff-uIElW6/5.webp) and [Inspect gear](proofs/expedition-handoff-uIElW6/6.webp) opened Rook’s profile and trinket. Headless Godot covered touch labels, returning to the previous leader and hiding the switch for a fallen leader.

## December 18 · A first companion

The [camp guide](proofs/expedition-recruit-mCxqm9/1.webp) uses the roster recommendation. It distinguishes a new solo story, a saved chapter, a reserve invitation and a class change. Headless Chrome opened [Rook’s roster entry](proofs/expedition-recruit-mCxqm9/2.webp) without changing the party, then started [Ashfall Orchard](proofs/expedition-recruit-mCxqm9/3.webp) as a level-one Ember Mage only after explicit confirmation. Headless journal, class picker and notice checks passed.

## December 18 · Party spacing at landings

Rescue departures and unlocked boats now use the party’s selected formation. Checkpoint healing preserves nearby positions and brings fallen or distant companions back beside the leader. Headless Chrome showed [the wedge](proofs/expedition-formation-eQ639p/I803o4-4.webp) and [the Sunwash boat arrival](proofs/expedition-formation-eQ639p/FaBfqn-2.webp). With spread selected, a switch to the tank after defeat could put the new leader outside departure range. The return now faces out from camp. The final browser run switched from [Mira at camp](proofs/expedition-formation-eQ639p/eQ639p-2.webp) to [Alden at Pearl Divers](proofs/expedition-formation-eQ639p/eQ639p-4.webp) with F1 and Resume voyage.

## December 18 · Leaving and resuming a rescue

Leaving after a fight used to show the defeated boss’s objective again. The rescue journal now keeps partial wards, the next interaction and unpaid turn-ins across departure and reload. Sixteen short scenes replace combat advice once the enemy falls. A headless Chrome run on an isolated Black Flood save followed [the shore](proofs/expedition-resume-HtQIAN/1.webp), [camp](proofs/expedition-resume-HtQIAN/2.webp), [the resume action](proofs/expedition-resume-HtQIAN/3.webp) and [the checkpoint](proofs/expedition-resume-HtQIAN/4.webp). Party members appeared crowded on arrival. Check formation spacing at expedition checkpoints.

## December 18 · Fen’s return ferries

After Fen pays the party, the [tracker](proofs/expedition-ferry-6gqDjP/1.webp) and [journal](proofs/expedition-ferry-6gqDjP/2.webp) point to the boat serving the objective’s district. The player still boards manually. The turn-in regression reproduced the four-crossing detour before the fix and now passes for locked and open routes, hunt and story turn-ins, and arrival. Headless Chrome used an isolated mid-quest save.

## December 18 · Edrin walks to the landing

After Black Flood’s last fight, [click Edrin](proofs/expedition-pilot-YncGTS/YncGTS-step1.webp) and [lead him home](proofs/expedition-pilot-YncGTS/YncGTS-step3.webp). At Saltwind, [click the bell](proofs/expedition-pilot-YncGTS/S0eWkz-step1.webp) for the [tenth stroke](proofs/expedition-pilot-YncGTS/S0eWkz-step2.webp). A new [replay](proofs/expedition-pilot-YncGTS/S0eWkz-step7.webp) resets the scene. The Pilot uses the existing resident rig and saved escort position. The living Pilot appears only after his defeat. Go verified travel, reload and one bell event, plus five voyage runs. The final placement passed focused Go, data, balance and headless Godot checks. Chrome used two prepared saves for the click tests. The bell uses the existing swing and audio systems. Sound and native rendering have not been independently reviewed.

## December 18 · After the ward breaks

The tracker and interaction prompt use the same surviving ward count and next action. Headless Chrome on a prepared save showed [Help Edrin ashore](proofs/expedition-shore-VApFdy/1.webp), [the next destination](proofs/expedition-shore-VApFdy/2.webp) and [the journal](proofs/expedition-shore-VApFdy/3.webp). The five rescue and five return runs passed, then focused tests passed again after using the warden name table and aligning the channel label. The player can read the rescue but the Pilot and final bell still need a physical presence.

## December 18 · Counting the Pilot home

Three voyages share a route. Second Tide leaves one stone blank. High Water uncovers the missing passenger. Black Flood follows nine witnesses to the landing. Each later tier has 16 distinct objectives and discoveries. The existing clear count restores the right chapter. In isolated Chrome an earlier landing save showed [the tenth bell](proofs/expedition-edrin-rRcCXp/2.webp), [a different adventure at camp](proofs/expedition-edrin-rRcCXp/4.webp), [optional replay](proofs/expedition-edrin-rRcCXp/5.webp) and [departure](proofs/expedition-edrin-rRcCXp/7.webp). All five three-tier runs, chapter reloads, recovery and guidance tests passed along with data validation and balance simulation. The route and encounter mechanics remain shared. Native visuals remain unverified.

## December 18 · Rings on the return voyage

With Mira leading in Chrome, [Black Flood’s choices](proofs/expedition-rings-TubhXF/2.webp) showed who could wear each ring and how their stats would change. [Alden’s signet](proofs/expedition-rings-TubhXF/3.webp) traded one power for one armor. [View on the receipt](proofs/expedition-rings-TubhXF/4.webp) opened [the same item in Bags](proofs/expedition-rings-TubhXF/5.webp). Browser checks used a prepared final landing. Go tested equipping each prize against actual changes, requirements, reopening and duplicate claims. TestReturnVoyage passed all five runs over the three tiers, including a loss to the Pilot with reload and both live recovery options. The focused equipment and rescue suite passed twice and make balance-sim completed. Native visuals remain unverified.

## December 18 · The compass points home

[Crafting](proofs/expedition-compass-5qmQTH/1.webp) now records the compass and explains the party mana bonus. [The council](proofs/expedition-compass-5qmQTH/2.webp) pays XP and gold. [Back at camp](proofs/expedition-compass-5qmQTH/3.webp), the tracker directs the player to the Rescue tab. Inspected [offer](proofs/expedition-compass-5qmQTH/5.webp), [booking](proofs/expedition-compass-5qmQTH/6.webp) and [departure](proofs/expedition-compass-5qmQTH/7.webp) in isolated Chrome. Used prepared saves at the archive and return beacon. Targeted Go voyage, crew, boon and recovery tests, make validate-data, make balance-sim, headless Godot journal, target and notice checks and Web export passed. No native visual review in this run.

## December 18 · The Archivist after a wipe

TestFieldConfluenceResumeEveryStation passed all five routes. A level 10 trio walked to objectives, lost the first Archivist fight, reloaded, then either reclaimed or revived with weakness. Both parties finished with one compass, the offered XP and gold, and no additional reward for resending the claim after loading at camp. This covers the rescue from a prepared party, not character creation.

## December 18 · Back to the ford

A wipe interrupts work and restores surviving guards. Release at the last completed stop when safe and reachable, otherwise use the voyage checkpoint. Reclaim near the fallen party or revive with weakness and regroup with the escort. Headless Chrome showed the [Ford stalker wipe](proofs/expedition-ford-Fkz1Lp/1.webp), [72 m return](proofs/expedition-ford-Fkz1Lp/2.webp), [reclaim](proofs/expedition-ford-Fkz1Lp/4.webp), [divers and five seconds of protection](proofs/expedition-ford-Fkz1Lp/5.webp) and [retry at 3/18](proofs/expedition-ford-Fkz1Lp/6.webp). Both recovery paths passed save and reload checks at all 34 stages, including cargo assignments. Targeted graveyard, voyage, crew and contract tests and make balance-sim passed. The existing automated campaign still tests camp fallback with graveyards disabled. Native visuals remain unverified.

## December 18 · Retrying a contract

Surviving enemies return to their posts at full health. Defeated foes stay down and earned loot persists. Both routes passed targeted Go tests across nine Veteran guardians, including save and resume. Mira’s later wave retained the earlier reward and waited for the last foe. Balance simulation and headless Godot checks passed. Isolated Chrome on Alden’s contract showed [defeat](proofs/expedition-retry-5FUUz6/1.webp), [release](proofs/expedition-retry-5FUUz6/2.webp), [return](proofs/expedition-retry-5FUUz6/4.webp), [protection](proofs/expedition-retry-5FUUz6/5.webp) and [another attempt](proofs/expedition-retry-5FUUz6/6.webp). Native visuals remain unverified.

## December 18 · The second flight

All nine contract briefings distinguish the marked hero from the area of impact. The roster and journal explain shared hits at the guardian’s resonance level. The countdown uses the saved intermission and the actual wave count after an ally’s intervention. In an isolated level 8 Chrome run resumed between flights, [1.4 seconds](proofs/expedition-waves-nTURWl/1.webp) fell to [0.3 seconds](proofs/expedition-waves-nTURWl/2.webp) before [the next target appeared](proofs/expedition-waves-nTURWl/3.webp). [The journal](proofs/expedition-waves-nTURWl/4.webp) showed the guard and Aftershock tradeoff. Contract, guardian, resonance, Tempest, loot and reload tests passed along with headless Godot target, notice and journal tests, make validate-data and make balance-sim.

## December 18 · Recover before departure

With Mira leading and Alden down, [Brin’s paused bond](proofs/expedition-recover-tNCJsO/1.webp) keeps the roster link and explains how to recover. [The booked contract](proofs/expedition-recover-tNCJsO/3.webp) names Alden and disables departure. Resting at camp allowed Brin to join. [The preview](proofs/expedition-recover-tNCJsO/7.webp) and [arrival](proofs/expedition-recover-tNCJsO/8.webp) both named the ruined hinge. The isolated Chrome run sent exactly use:camp, swap:brin and contract:depart:alden. Fallen party, roster, reserve, recruitment, contract departure, memory, help-up and checkpoint tests passed alongside make balance-sim and the headless Godot journal, quest sheet and resume checks.

## December 18 · Before the pledge

TestPledgeBondPreview checks every hero’s two openings, including accepted, in-progress and completed bonds. When an earlier decision has locked a bond, both previews name the actual quest. The council and journal explain what happens if the pledge is skipped. In headless Chrome at Seta’s tree, [the choices](proofs/expedition-pledge-u8tz07/1.webp) named the level 3 schoolyard and level 5 kiln stories. Pressing 2 [selected the keeper](proofs/expedition-pledge-u8tz07/2.webp) and Enter [confirmed the Star slate](proofs/expedition-pledge-u8tz07/3.webp). Pledge, chronicle, replay, memory and bond tests passed with make balance-sim.

## December 18 · Home from the islands

TestDetourCampaign reproduced Kit’s missing journal entry after returning to camp and reloading. Both reward choices across all nine homelands now retain a single inactive entry with the original outcome and payment. Headless Chrome opened the saved campaign at camp, showed [the receipt](proofs/expedition-errands-9c511F/1.webp) and [all three families’ responses](proofs/expedition-errands-9c511F/2.webp) in Journal → Done. Reading the entry sent no gameplay actions. Campaign, journal, homeland, priority and checkpoint tests passed with make balance-sim.

## December 18 · The final basket

Three regression tests reproduced the original nine-sheaf instruction after partial harvest, reload, island deliveries and milling ahead. The active journal now subtracts delivered baskets, flour and cut wheat. In a staged Chrome save with two deliveries, [the tracker](proofs/expedition-bakery-kyfycZ/1.webp) points to East wheat and [the journal](proofs/expedition-bakery-kyfycZ/2.webp) asks for two cuts, one milling and one bake. The original offer still explains the whole job.

## December 18 · Dodging near a patrol

TestTacticsDodgeNearPatrol caught a ranged ally stepping inside the wolf’s 5.5 m detection radius. A companion now weighs patrol exposure during the dodge and skips extra steps toward the wolf once clear. In a staged headless Chrome fight Rook [cleared the warning](proofs/expedition-dodge-ZC1Sjz/1.webp) and [held position outside it](proofs/expedition-dodge-ZC1Sjz/2.webp). The fixture extended the wolf patrol and gave the bat 180 HP and a four-second warning. Targeted tactics, handoff, threat and ranged tests and make balance-sim passed. When every safe exit is too far away, escaping the imminent hit takes priority.

## December 18 · Changing leaders near a patrol

TestFiringLaneNearIdlePack reproduced a striker crossing the wolf’s detection radius when the bat was selected. Ranged companions now consider nearby idle patrols and group assistance when choosing a shot. In a staged Chrome fight the [tank held the bat](proofs/expedition-backline-QBV1cx/1.webp) and [F2 switched to Rook](proofs/expedition-backline-QBV1cx/2.webp) at 5.8 m from the bat. Rook and Mira were 8.41 m and 6.46 m from the wolf, outside 5.5 m. Only the fixture extended the wolf patrol and raised the bat to 180 HP for the handoff. Targeted firing lane, threat, ranged, formation, handoff and tactics tests passed with make balance-sim. Tight spaces and emergency dodges can still expose companions.

## December 18 · Arriving together

The [first arrival](proofs/expedition-crossing-Wolzur/2.webp) put everyone on one spot. The [repeat crossing](proofs/expedition-landing-h5Vw2k/2.webp) in headless Chrome showed three separate heroes with the same patrol and unclaimed evidence intact. TestArrivalFormation exposed two followers choosing the same side of a narrow landing. It now checks clear paths and spacing for 192 combinations of eight landings, three formations and eight headings with rotating leaders. Targeted formation, handoff, graveyard, ferry, coach, navigation and patrol tests passed. The earlier full test run passed mill_preview in 1069.654 seconds before these changes.

## December 18 · Boarding at the crossing

On a staged save with one jelly defeated, [Travel now](proofs/expedition-crossing-Wolzur/1.webp) appeared within reach of the return ferry. One click sent a single crossing command. [Back in the Vale](proofs/expedition-crossing-Wolzur/2.webp), the patrol was still pinned at 1/2, Lower spring was next and the optional brass marker reappeared. Targeted Go crossing, ferry, waypoint and patrol tests passed. Godot headless journal, quest sheet and handoff tests passed, including protection against changing from map to travel during a press. The arrival showed the party overlapping at the landing.

## December 18 · Finding the return ferry

After taking a coach to Candlefen the [old tracker](proofs/expedition-fares-gOB1do/4.webp) paired Warden Elin with the distance to the local ferry. The [new tracker](proofs/expedition-waypoint-Hdt054/4.webp) names the crossing first. Clicking it [shows the ferry on the map](proofs/expedition-waypoint-Hdt054/5.webp) without moving the party. Headless Chrome recorded only the booking. TestValeReturnWaypoints covers offers, patrols, turn-ins, optional evidence and restored local tracking across four Far Roads districts, Sunwash and four dungeon exits. Targeted Go tests for navigation, hunts, supply recovery, patrol evidence and coaches passed. The earlier full suite is still running.

## December 18 · The price of the second toll

Linn’s recovered seal reduces single coach rides by three gold after handoff, including for saves that already recorded the recovery. Skipping the seal leaves fares unchanged. The offer, pickup journal, ending and coach board explain the benefit. Permanent passes keep their price. A staged headless Chrome save with the seal returned showed [the nine-gold Candlefen fare](proofs/expedition-fares-gOB1do/2.webp), [the balance before payment](proofs/expedition-fares-gOB1do/3.webp) and [arrival](proofs/expedition-fares-gOB1do/4.webp). One booking reduced 18 gold to nine. Targeted Go coach, patrol, evidence and quest tests passed, including stale quotes, exact change, reload and pass ownership. Headless Godot quest sheet, journal and handoff checks passed alongside make validate-data and make balance-sim. The full suite in progress started before this change.

## December 18 · Evidence after turn-in

TestPatrolEvidence reproduced the lost Humming brass finding after saving and reopening the first patrol. Completed patrols now read the saved pickup mark using the same rule as companion chapters. The test checks each patrol with evidence after manual pickup, automatic pickup and skipping the evidence. Targeted Go tests for loot, evidence, reserve history and journal entries passed. In headless Chrome a reopened save showed [the payout](proofs/expedition-clue-z1H9EP/1.webp) and [the brass, Elin’s ending and the next story](proofs/expedition-clue-z1H9EP/2.webp). Opening the journal sent no gameplay action.

## December 18 · Reading evidence on pickup

TestPatrolEvidence reproduced a missing finding on pickup. The receipt now puts evidence and its finding ahead of coins and equipment. Taking only coins reveals nothing. Targeted Go loot, evidence and receipt tests passed. With automatic loot enabled in headless Chrome, a right click on the [fallen Moss Jelly](proofs/expedition-evidence-A9H94X/1.webp) sent one loot action. [Elin’s clue and seven gold](proofs/expedition-evidence-A9H94X/2.webp) appeared together, followed by the [Stonecut edge](proofs/expedition-evidence-A9H94X/3.webp). Longer clues can span pages.

## December 18 · Picking stacked enemies

In a staged five-enemy fight at the mill, clicking the [raised Copper Thief name](proofs/expedition-pick-dNE7m6/1.webp) above Briar Wolf [switched the target from Mill Bat to Copper Thief](proofs/expedition-pick-dNE7m6/2.webp). Headless Chromium confirmed the server target and no engagement command from the left click. Headless Godot passed field_pick_test, field_sign_test, field_journal_test and field_resume_test. The picking test covers mouse and touch, both actor orders, overlapping bodies and hidden, camera-filtered or defeated targets. Physical touch hardware remains unverified.

## December 18 · Crowded enemy names

Repeated the [crowded mill encounter](proofs/expedition-threat-Y6e74q/1.webp) on the same test map. The [Moss Jelly and Mill Bat names](proofs/expedition-labels-AeGBgG/1.webp) occupy separate rows before the hit and [after selecting the wolf](proofs/expedition-labels-AeGBgG/3.webp). Ordinary names can move up three rows, then hide if there is no room. The headless Godot sign test overlaps five labels and checks the projected bounds and recovery after the obstruction clears. Journal and resume checks passed.

## December 18 · Threat from follow-up attacks

TestWildfireThreat originally showed 12 damage and zero threat on a target the tank had never hit. Follow-ups now use the same threat modifiers as other attacks without adding weapon damage a second time. Custom profiles can skip unsafe targets. The boss profile still applies when the first hit defeats the boss. TestFollowUpLimit checks 80% versus 81% and preserves the combo window when held. Targeted Go tests for techniques, roles, chains, healing, threat, links and Vesper deadlines passed with make balance-sim. In a staged browser encounter with extended patrol routes and a four-second cast, [Rook targeted the Mill Bat](proofs/expedition-threat-Y6e74q/1.webp). [Cinder rain hit twice](proofs/expedition-threat-Y6e74q/2.webp). The browser responses showed reedling 66 to 54 and watch 134 to 122. The unclaimed wolf stayed at 88 and the high-threat bat at 57. Overlapping enemy labels remain a readability issue in dense groups.

## December 18 · Keeping the last ending

TestReplayJournal reproduced an early rewrite of Alden’s finished story. Starting a replay now saves only the choices needed to reconstruct the last completion. Homecoming clears that temporary record. The current guardian contract bonus still changes at the encounter. A replay already underway in an older save has no prior record to recover. Tested all nine heroes across reloads and completion, guardian changes, pledge routes and story checkpoints. In the browser, [the active replay](proofs/expedition-replay-ZFT5NB/1.webp) shows Mira’s moth clue while Done retains [the previous ending](proofs/expedition-replay-ZFT5NB/2.webp) and [the direct opening](proofs/expedition-replay-ZFT5NB/3.webp) from the same test save.

## December 18 · Completed hero stories

Each completed hero has a portrait and story in Done. The server includes the selected hero’s history only on request. The ending comes first, followed by the recorded decisions and earlier clues. The history reflects the current save, not separate copies of every replay. In a browser fixture, opened [Rook’s story](proofs/expedition-stories-3x3MEr/2.webp), selected [View active contract](proofs/expedition-stories-3x3MEr/3.webp) on his roster entry, and returned to [Mira’s unclaimed reward](proofs/expedition-stories-3x3MEr/4.webp) without sending any gameplay action. Targeted Go tests covered all nine heroes, unfinished and completed chapters, replays and requests for a single history. Godot headless profile, journal and resume tests passed. The earlier make test run at eea25b69 passed with mill_preview in 1094.624 seconds. A separate full run is underway for the archive.

## December 18 · Remembering the first clue

An accepted offer records which opening the player saw. Finishing the local errand later cannot rewrite that choice. Legacy saves without that record retain their existing first note. Council clues and questions appear alongside recorded pledges. Checked all nine direct and local openings across reloads, declines, both pledge branches, checkpoint recaps and migration with targeted Go tests. Inspected [Mira’s garden opening](proofs/expedition-journal-GO2w2A/mira.webp) after accepting and [Ulla’s fourth lunch box](proofs/expedition-journal-GO2w2A/brin.webp) in an older Brin browser save.

## December 18 · The speckled petals

The brush puzzle now uses beetles before the moths hatch. The moths avoid the speckled petals, and the scent leads to a bat guarding the pump. Both [the garden route](proofs/expedition-moth-bv2xnQ/bv2xnQ-1.webp) and [the direct offer](proofs/expedition-moth-bv2xnQ/XnC4kT-1.webp) include the whispered name even if the player skips the journal. In two staged browser saves, clicking Accept tracked the Well Bat [after the garden](proofs/expedition-moth-bv2xnQ/bv2xnQ-2.webp) and [without it](proofs/expedition-moth-bv2xnQ/XnC4kT-2.webp). Checked make validate-data and targeted Go tests for pollen choices, host dialogue and opening rewards. Quest mechanics, XP and saves are unchanged.

## December 18 · Lethal impact warnings

The party frame compares current health with the next marked hit, counting shields and Intercede that last through impact. It does not predict future heals or sum overlapping attacks. Basic means companions use automatic basic actions while the player controls skills. In a staged browser battle with an extended countdown, [Rook at 4 HP](proofs/expedition-lethal-JogJSn/1.webp) had a lethal warning. [Mira healed him to 20 HP](proofs/expedition-lethal-JogJSn/2.webp) and the countdown returned to normal. [He survived at 10 HP](proofs/expedition-lethal-JogJSn/3.webp). Targeted Go impact, healing, Intercede and tactics tests passed along with make balance-sim and headless Godot profile, journal and resume checks.

## December 18 · Basic heal rescue

TestBasicHealRescue reproduced a missed save when the tank had the largest deficit but only the striker faced a lethal hit. The healer now checks whether the basic heal can save a visible ally inside the configured threshold before returning to ordinary triage. Direct control keeps ordinary targeting. Tests cover a lethal, survivable, missed, blocked, over-threshold or overwhelming strike and direct control. Tactical, profile, visibility, incoming and directed Mend, solo healer and balance checks passed. In a staged browser fight with an extended warning and Mend on cooldown, [Rook had 4 HP](proofs/expedition-heal-ZH84bv/1.webp), [Mira healed him to 20](proofs/expedition-heal-ZH84bv/2.webp) and [he survived with 10 while Alden got the next heal](proofs/expedition-heal-ZH84bv/3.webp).

## December 18 · Inspecting a second enemy

TestCombatPositionInspectBeyondReach reproduced a tank leaving melee when a healer inspected an idle target beyond the interception radius. The fallback now recognizes a living opponent already held by the front line. The test covers healer and damage leaders, retreat and a returning enemy. Combat position, backline, focus, ranged exchange, pursuit, formation and balance simulation checks passed. In an isolated browser fixture with an extended stun, [inspecting the wolf](proofs/expedition-hold-tGryUH/2.webp) and [switching to the bat](proofs/expedition-hold-tGryUH/3.webp) left Alden 1.38 m from the engaged enemy, Rook 5.89 m away and Mira 9.3 m away. [After the kill](proofs/expedition-hold-tGryUH/4.webp) they regrouped on Mira.

## December 18 · Crafting with quest supplies

A single batch that would use protected supplies now shows the affected quests, ingredients and quantities before and after. Filling an order uses its own allocation. Crafting for yourself checks all remaining claims. The server rejects stale reviews when stock or the order changes. TestGuildQuestMaterials, TestGuildPausedOrder, TestPersonalBladeDuringOrder, overlapping orders, craft directions, fishing, guild lots and reserve sales passed along with headless trade, journal and resume tests and make balance-sim. In a browser fixture at the camp workbench I [learned Tailoring](proofs/expedition-loom-2wtbrV/6.webp), [reviewed linen](proofs/expedition-loom-2wtbrV/7.webp), [canceled with both flax intact](proofs/expedition-loom-2wtbrV/8.webp) and [made the awning patch for Tess](proofs/expedition-loom-2wtbrV/9.webp).

## December 18 · Quest sale review

The server requires a fresh quote for a single unit when there are no spares. The review names each claim and shows inventory and gold after the sale. Surplus units still sell directly. TestReserveQuestSales covers stale and repeated confirmations, paused deliveries and spare stock. Guild lot, ingredient, paused order, fishing commission, headless trade and balance simulation checks passed. Inspected [the warning](proofs/expedition-sale-e3m3YW/5.webp), [the quote](proofs/expedition-sale-e3m3YW/6.webp), [cancellation](proofs/expedition-sale-e3m3YW/7.webp) and [one confirmed sale](proofs/expedition-sale-e3m3YW/8.webp) in the browser.

## December 18 · Vesper party roles

When two accepted companion hunts need the same boss and their heroes occupy the same role, the journal names an alternative class at camp. The player controls both changes. Inspected [Vesper’s entry](proofs/expedition-vesper-Sja2eT/2.webp), [Vara’s paused hunt](proofs/expedition-vesper-Sja2eT/3.webp), [class selection](proofs/expedition-vesper-Sja2eT/5.webp) and [three active hunts](proofs/expedition-vesper-Sja2eT/7.webp) in the browser. TestBossRoleConflict verifies one kill event puts all three quests into turn-in after the switch. Shared boss, class reassignment and headless journal and handoff tests passed.

## December 18 · Reserve boss credit

A regional or companion hunt links paused chapters for the same boss. At camp the player can review which hero and quest will sit out, then swap and return to the original pin. A chapter that already has kill credit drops out of the reminder. TestSharedBossHunts covers the reserve and return states. Headless journal and resume tests passed. Inspected [the reminder](proofs/expedition-reserve-boss-khTL2J/2.webp), [the swap preview](proofs/expedition-reserve-boss-khTL2J/3.webp), [Brin leading](proofs/expedition-reserve-boss-khTL2J/4.webp) and [the original pin](proofs/expedition-reserve-boss-khTL2J/5.webp) in the browser.

## December 18 · Shared boss hunts

The journal names the other quest giver before the fight and links to their offer. Accept at the NPC with the companion present. Both active entries show shared credit until the kill. Each reward still has its own turn-in. TestSharedBossHunts checks prior kills, locked chapters, acceptance and separate turn-ins for Brin, Rook and Vara. Boss rematch, advice, memory branch, evidence and vault direction tests, make balance-sim and headless journal and resume tests passed. Inspected the browser flow from [the Queen](proofs/expedition-shared-boss-1qDn5k/2.webp) through [Brin’s offer](proofs/expedition-shared-boss-1qDn5k/3.webp), [Miner Linn](proofs/expedition-shared-boss-1qDn5k/4.webp) and [both active hunts](proofs/expedition-shared-boss-1qDn5k/8.webp).

## December 18 · Locating an overlooked clue

Two isolated Chrome replays began with two of three bats credited at each camp. After the last Starfall Cut kill, [the recipe and clue shared the HUD](proofs/expedition-bell-Hv9YKF/step3.webp) and [Air below offered a direct map link](proofs/expedition-bell-Hv9YKF/step4.webp). Moved the saved party to Barrow Ridge and defeated its last bat. With [The inverted belfry pinned instead](proofs/expedition-bell-Hv9YKF/step6.webp), the journal still [located the original unlooted Bent bell tongue 139 m away](proofs/expedition-bell-Hv9YKF/step7.webp). The link neither loots nor navigates. Headless journal tests rejected stale links, mismatched chapters and missing drops. Handoff and Web export checks passed, as did the patrol, companion and shared evidence tests.

## December 18 · Brin’s memorial rubbing

In isolated Chrome, Brin started with two silver ore. The party [looted the last piece](proofs/expedition-clues-S4WtdO/5.webp) from a Moss Jelly and [examined the vein](proofs/expedition-clues-S4WtdO/8.webp) without Mining. Walked to Linn, [confirmed one set aside and two from bags](proofs/expedition-clues-S4WtdO/14.webp), then [collected the reward](proofs/expedition-clues-S4WtdO/15.webp). After reloading the browser, [the finding and outcome remained together](proofs/expedition-clues-S4WtdO/18.webp). [Air below](proofs/expedition-clues-S4WtdO/19.webp) stayed an offer. Existing investigation and pickup records determine which discoveries appear. Memory branches, optional evidence, reserve history, supply and investigation tests passed along with headless journal and handoff scripts, Web export and make balance-sim. The previous full make test run at the homeland training fix passed, including mill_preview in 1106.858 seconds.

## December 18 · Keeping combat effects with their caster

Reproduced a save rejection when Fenn left during Tide before the next combat tick. A party change now drops effects from departed casters and reassigns retained effects and attack timers by hero. Loading reconciles a stale unlocked caster while still rejecting invalid pulse timers. Reproduced a second failed reload after a wounded hero with an incomplete legacy unlock record went into reserve. Founderless saves recover their actual party membership, using the home lineup during a recruitment story. TestTideCasterSwap, TestInsertionPreservesCaster, TestLegacyReserveRecovery, TestGlasshouseTideResume, targeted ancestry, solo, founder and roster tests, and make balance-sim passed.

## December 18 · Reserve health and mana

TestReserveVitals reproduced a 3 HP, 7.5 MP hero returning at 35 HP and 100 MP. The server now retains depleted resources by hero across saves, including when a class change reorders the party. A camp rest restores reserves too. Fallen members need help or rest before replacement or an active class change. In isolated Chrome [Bonds](proofs/expedition-reserve-pzFtbq/3.webp) and [Roster](proofs/expedition-reserve-pzFtbq/4.webp) report 9 HP and 18 MP for Brin. [After the swap](proofs/expedition-reserve-pzFtbq/5.webp) healing had begun at 27/75 HP, then [camp rest restored everyone](proofs/expedition-reserve-pzFtbq/6.webp). TestReserveVitals, TestReserveRest, targeted roster, class, recruitment and bond checks, make balance-sim, the Web export and headless journal and handoff tests passed.

## December 18 · Resuming a companion story

A paused story now offers a direct party change wherever the server allows roster changes. The roster preview remains available. In an isolated Chrome save [Brin’s page names the departing leader and paused quest](proofs/expedition-bond-ciyLS9/3.webp). Swapping [keeps Names under stone selected and reveals the hunt](proofs/expedition-bond-ciyLS9/4.webp). The player [pinned Silver Saddle](proofs/expedition-bond-ciyLS9/5.webp) and [switched back to Water on credit](proofs/expedition-bond-ciyLS9/7.webp). The journal and handoff headless tests passed, alongside TestMemoryReserveHistory, TestMemoryResume, TestMemoryBranches, TestMemorySurvivesLatePledge and TestMemoryLegacyBranchPriority.

## December 18 · Orders on recruitment

In an isolated 1280×720 Chrome replay, [Mira joined with Auto and Heal 60%](proofs/expedition-recruit-uodreh/1.webp). A 300 ms click [opened Mira’s own plans](proofs/expedition-recruit-uodreh/3.webp) while Alden kept the lead. Pinning Boss [updated the welcome card to 80%](proofs/expedition-recruit-uodreh/5.webp). Done [restored the Stonecut edge pin](proofs/expedition-recruit-uodreh/6.webp). A separate 1087×843 replay also selected Mira directly. Held and omitted heals and guards now show as off. Restored paused companion quest counts after field_journal_test caught a missing progress line. Headless field_journal_test, field_profile_summary_test, field_support_test, field_resume_test, the Web export and targeted Go recruitment tests passed.

## December 18 · Restoring homeland training

The journal intercepted trainer replies for all nine homelands. Reproduced Hold the Ford failing for Alden, then restricted the journal to known carving IDs. The existing trainer now handles both lessons, switching, and persistence again. The training test checks that the journal declines every offered trainer reply. Targeted TestHomelandVisit.*, TestHomelandTraining and TestCourt.* passed together, as did make balance-sim.

## December 18 · Healing before impact

In the level 3 Copper Loom replay, [Alden has 4 HP and Rook has 10](proofs/expedition-heal-SvlfFx/1.webp). Mira’s automatic Mend [raises Rook to 30](proofs/expedition-heal-SvlfFx/2.webp) before Diving strike [leaves him at 16](proofs/expedition-heal-SvlfFx/3.webp). The isolated Chrome fixture extends the warning to five seconds. Single-target healing respects the saved health threshold and visibility. Automatic Oathkeepers check whether the group heal alone would save a marked ally before assigning Intercede. TestTacticsMendRescue and TestOathkeeperRescue cover survivable hits, missed attacks, explicit manual healing, thresholds, damage beyond rescue and the difference between a group heal and a protected hit. Predictions use the current positions and one announced impact at a time.

## December 18 · Interrupting a lethal cast

TestProfileInterruptCoverage reproduced an automatic tank spending Daze on a survivable hit before a lethal strike on the healer. Automatic interrupts now prioritize predicted knockdowns, then unguarded hits, then guarded hits, with the earliest impact breaking ties. Estimates use the announced phase, current positions and HP, armor, ward, talents, guard and Intercede expiry. Healing, movement and other intervening attacks can change the result. Manual targeting remains explicit. In an isolated Chrome replay with extended warnings, [Mira at 5 HP faces Diving strike](proofs/expedition-daze-Jdo8mT/1.webp). [After F3, Alden interrupts the bat](proofs/expedition-daze-Jdo8mT/2.webp) while Rockfall continues and the thief stays selected. The 75 targeted tests covering profiles, guardians, talents, hybrid skills and cast deadlines passed. TestInterruptIntercedeExpiry separately verified the lethal damage boundary and that predictions never consume protection. The balance simulation also passed.

## December 18 · Finding missed carvings

In A collar of thorns, [choose Ash](proofs/expedition-carving-route-2H1dnG/3.webp) to see [the direction under fog](proofs/expedition-carving-route-2H1dnG/4.webp), [change to Yew](proofs/expedition-carving-route-2H1dnG/6.webp) or [resume the boss route](proofs/expedition-carving-route-2H1dnG/7.webp). The Chrome replay kept Elm prepared at the Court entrance. TestCourtCarvingRoute covers the Vale entrance, switching routes, saving and reloading, walking to Ash, reading it and walking to the arch. This travel check disables enemies to isolate directions. Entering the den clears the optional route.

## December 18 · Lessons from the carvings

In A collar of thorns, select [one discovered carving](proofs/expedition-carvings-4hOUFB/2.webp) outside combat. [Ash](proofs/expedition-carvings-4hOUFB/3.webp) adds 1.5 seconds to an interrupt against Wildfire. Get everyone clear of Snap of winter for [Yew](proofs/expedition-carvings-4hOUFB/4.webp) or Briar circle for [Elm](proofs/expedition-carvings-4hOUFB/5.webp) to stun Vesper for 2 or 1.2 seconds respectively. At least one living hero must escape the original mark. Headless Chrome covered all three selections on an isolated journal fixture at 1087 × 843. TestCourtLessonSelection and TestCourtLessonCounters checked saved selection, unread trees, combat lockout, partial evasion and all three combat effects on the server. Vesper release, Wildfire deadlines, court routing, revisit tests, data validation, balance simulation and headless Web export passed. Native and tablet interaction remain unchecked.

## December 18 · Tor and the Yew

Players who open the arch before accepting A hive without bees bring three samples to Tor. In an isolated Chrome save, [Tor identifies the Yew](proofs/expedition-sap-P5qn7T/3.webp), [a thorn and ribbon connect the bees to the hound](proofs/expedition-sap-P5qn7T/4.webp), and [A collar of thorns still requires acceptance](proofs/expedition-sap-P5qn7T/5.webp). The journal keeps discovered carvings alongside the return note. TestRevisitSolvedSites covers out-of-order sampling, reload, payment and the saved ending. TestCourtJournalRoute covers all seven unsolved states. The campaign and pilgrimage drivers now follow journal directions instead of trying switch combinations. TestFieldCampaign completed 202 encounters on seed 2048. The browser fixture starts at turn-in and does not cover travel.

## December 18 · Companion target markers

In the Copper Loom, F3 transfers control to Mira. [Alden’s portrait points to the bat](proofs/expedition-intercept-SW932l/2.webp) while the player’s target remains the thief. [After contact](proofs/expedition-intercept-SW932l/3.webp) both enemies target Alden and the extra marker clears. Headless Chrome used an isolated encounter save. Ran `GOMAXPROCS=1 nice -n 19 go test -p 1 . -run '^Test(ProtectParty|Profile|CompanionOrders|OrdersReload|FirstCompanionOrders|GuardianProfile|Tactics|RangedDefense|DefensiveThreat|PursuitHandoff)' -count=1` in server/cmd/mill_preview and Godot headless `field_reticle_test.gd`, `field_resume_test.gd`, `field_support_test.gd` and Web export. The support test includes a change of focus before a melee hit.

## December 18 · Protect party

In a staged Copper Loom encounter [Alden led](proofs/expedition-protect-KcLmoq/combat1.webp) with the Copper Thief selected and a Mill Bat after Mira. [F3 transferred control](proofs/expedition-protect-KcLmoq/combat2.webp). Alden [hit the bat](proofs/expedition-protect-KcLmoq/combat3.webp) for 15, switching its target from slot 2 to slot 0. The thief remained selected. Verified [normal profile](proofs/expedition-protect-KcLmoq/3.webp), [pinned order](proofs/expedition-protect-KcLmoq/4.webp), [editor](proofs/expedition-protect-KcLmoq/5.webp) and [portrait layout](proofs/expedition-protect-KcLmoq/6.webp) in headless Chrome. Existing saved profiles and boss defaults remain unchanged. Ran `GOMAXPROCS=1 nice -n 19 go test -p 1 . -run '^Test(ProtectParty|Profile|CompanionOrders|OrdersReload|FirstCompanionOrders|AutoRecruitment|GuardianProfile|CombatPosition|Tactics|RangedDefense|DefensiveThreat|PursuitHandoff)' -count=1` from server/cmd/mill_preview, `make validate-data balance-sim`, headless Godot checks and Web export. Restarted the full suite after the previous test binary rejected the new shared target option.

## December 18 · Ranged companions under fire

Matched isolated headless Chrome runs started from the same Shattered chime cast. With 0.8 seconds left [Mira used to dodge beside Alden](proofs/expedition-dodge-ETwinb/4aR5fu.webp), 2.70 m from the Queen. Now [she sidesteps](proofs/expedition-dodge-ETwinb/ETwinb.webp) to 5.26 m. Both companions avoided damage and [regained their positions](proofs/expedition-dodge-ETwinb/recovered.webp). All six role and formation cases reproduced the original problem. Ran `GOMAXPROCS=1 nice -n 19 go test -p 1 . -run '^Test(CombatPosition|Tactics|QueenFirstEncounter|Skirt|CrewSignal|VaultRouteChoice)' -count=1` from server/cmd/mill_preview and `make balance-sim`. The prior full suite passed before this change. A new `make test` is running.

## December 18 · Vault directions

From the Sluice, headless Chrome showed [both choices](proofs/expedition-bell-paths-CeTz1n/2.webp), [Dusk through the Undertow](proofs/expedition-bell-paths-CeTz1n/3.webp), [the southeast bearing under fog](proofs/expedition-bell-paths-CeTz1n/4.webp) and [Dawn through the Hall of Ropes](proofs/expedition-bell-paths-CeTz1n/6.webp) on this vault seed. The first actual ring removes the choices and points to the remaining bell. Ran `GOMAXPROCS=1 nice -n 19 go test -p 1 . -run '^Test(CrewSignal|Patrol|Queen|Vault|RevisitSolvedSites|PatrolEvidence|Bell)' -count=1` in server/cmd/mill_preview, including seeded directions after reload, both fresh and repeat inspections, stale clicks and ringing a different bell from the tracked one. Headless Godot check and Web export passed.

## December 18 · The first bell

[Linn](proofs/expedition-crew-Q4OKhK/Q4OKhK-3.webp) and the [journal](proofs/expedition-crew-Q4OKhK/Q4OKhK-2.webp) preview the trade. Dawn brings riggers to slow Final toll. Dusk brings scouts to warn of Shattered chime. Turning in the rescue grants 0.4 seconds of extra warning for that attack until the Queen quest is complete. Replay contracts keep their original timings. Headless Chrome with isolated quest fixtures showed the [return note](proofs/expedition-crew-Q4OKhK/ffKf7S-2.webp), [Linn’s response](proofs/expedition-crew-Q4OKhK/ffKf7S-3.webp), [payment](proofs/expedition-crew-Q4OKhK/0USP35-6.webp) and [follow-up offer](proofs/expedition-crew-Q4OKhK/0USP35-7.webp). Ran `make validate-data balance-sim` and `GOMAXPROCS=1 nice -n 19 go test -p 1 . -run '^Test(CrewSignal|Queen|Vault|RevisitSolvedSites|PatrolEvidence|Bell)' -count=1` in server/cmd/mill_preview for both orders, early visits, reloads, repeat rings and actual boss casts.

## December 18 · Choosing a patrol camp

The Missing Shift now shows [both patrols](proofs/expedition-camps-6t4mlP/2.webp). In headless Chrome I chose [Quarry road](proofs/expedition-camps-6t4mlP/3.webp) and [returned to Slate pass](proofs/expedition-camps-6t4mlP/4.webp) without moving. The server restores the choice on reload and switches to the unfinished camp once either quota is met. Verified with `GOMAXPROCS=1 nice -n 19 go test -p 1 . -run '^Test(.*Patrol|DetourStopChoice)' -count=1` in server/cmd/mill_preview and the headless Godot Web export.

## December 18 · Choosing the next island

In Chrome, changing [Gull oven](proofs/expedition-islands-n9XBu4/2.webp) to [Little Lock](proofs/expedition-islands-n9XBu4/3.webp) changed the [map bearing](proofs/expedition-islands-n9XBu4/4.webp) without moving Alden or exposing unexplored terrain. [Reload](proofs/expedition-islands-n9XBu4/5.webp) preserved the basket and selection. Chrome aborted a step request at navigation without a console error. A separate copy at [the dock](proofs/expedition-islands-n9XBu4/dock2.webp) recorded [one delivery](proofs/expedition-islands-n9XBu4/dock3.webp), cleared the waypoint and returned the tracker to wheat. TestDetourStopChoice covers all three quests, saved selection, completing another stop and stale requests. The bakery and local detour selection, headless Godot check and web export passed.

## December 18 · Hints at starter workstations

In isolated Chrome, [clicking the mill before harvesting](proofs/expedition-bakery-ZX5gQ1/3.webp) pointed to West wheat. [Cutting with the mouse](proofs/expedition-bakery-ZX5gQ1/8.webp) and four F interactions emptied the bed. [Clicking the stubble](proofs/expedition-bakery-ZX5gQ1/13.webp) suggested grinding. After [milling](proofs/expedition-bakery-ZX5gQ1/16.webp), [another click](proofs/expedition-bakery-ZX5gQ1/17.webp) suggested baking. Hints never queued work or movement. TestBakerySiteHints checks before acceptance, after each step and out of reach. The bakery and detour tests, headless Godot script check and Web export passed.

## December 18 · Keeping track of the rescue

The journal uses the saved pilot choices and aid for each boat. Chrome showed Rook and the Orchard pupils [in the Pilot House](proofs/expedition-crew-TE4RaC/9.webp) and [back in the quarry](proofs/expedition-crew-TE4RaC/12.webp). TestNinthPilotForecast checks the promised supplies after changing the roster and pledge, then reloading. TestNinthRescueLog checks both aid thresholds and removes unattainable targets once the last pilot departs. TestNinthRollCallRecovery verifies the clerk’s clue remains intact and the journal does not reveal the correct boat. The Ninth Lock, Homecoming and recruitment selection passed.

## December 18 · Planning the three crossings

[Senn’s chart](proofs/expedition-outlook-fehyrP/8.webp) and the journal use the saved boat order, current company and pledges. In Chrome, [Rook](proofs/expedition-outlook-fehyrP/9.webp) matched Witness, no hero matched Rigging and two matched Care. [Dispatch](proofs/expedition-outlook-fehyrP/10.webp), [reload at the quarry](proofs/expedition-outlook-fehyrP/13.webp) and [reentry](proofs/expedition-outlook-fehyrP/21.webp) kept Rook, one aid and the Hall of Ink objective. The first reload logged one failed fetch from the field POST wrapper. A repeat with request failure logging passed without errors. TestNinthPilotOutlook covers all three rotations and each leg. Ninth Lock, Homecoming and recruitment tests passed.

## December 18 · Recruiting for the Ninth Lock

Short parties can choose [Track company banner](proofs/expedition-banner-6E5eys/3.webp) without starting the rescue. Chrome showed [Recruit Mira at camp](proofs/expedition-banner-6E5eys/4.webp) and [Mira ready to join](proofs/expedition-banner-6E5eys/6.webp) after Recall. Reloading the resulting party at the [lift](proofs/expedition-banner-6E5eys/lift1.webp) showed three heroes. [Review rescue](proofs/expedition-banner-6E5eys/lift3.webp) precedes [explicit acceptance](proofs/expedition-banner-6E5eys/lift4.webp). TestNinthLiftGuidance checks both tracking buttons with one hero and both two-hero combinations, including refusal, stale actions, preserved position and the automatic change of destination after recruitment. Ninth Lock, Homecoming and recruitment tests passed.

## December 18 · Returning from the belfry

The journal records what changed on the road home. The Queen and Vesper each have a separate rematch entry. Optional evidence still shows where to loot it or what it proves. In isolated Chrome, [the journal](proofs/expedition-return-JKMnbN/2.webp) showed the mill wheel turning after the Queen fell. [Discuss reward](proofs/expedition-return-JKMnbN/3.webp) opened Elin’s conversation. [Complete quest](proofs/expedition-return-JKMnbN/4.webp) awarded 54 XP, 80 gold and the Stonecut edge of the Oak. [Track the lift](proofs/expedition-return-JKMnbN/5.webp) marked the Ninth Lock while the party stayed by Elin. TestValePatrolChain, TestBossRematchStory, the quest and dungeon selection, make validate-data and make balance-sim passed.

## December 18 · Stationary handoffs

Changing leaders at rest used to move the tank up to 3.75 m in a column. In headless Chrome at Kingfisher Camp, switching from [Alden](proofs/expedition-handoff-ZB9J3p/1.webp) to [Mira](proofs/expedition-handoff-ZB9J3p/2.webp) and [back](proofs/expedition-handoff-ZB9J3p/3.webp) shifted the camera while the party stayed put. [Mira leads the party to the bridge](proofs/expedition-handoff-ZB9J3p/4.webp) after a ground click. TestStationaryHandoff checks all three formations and departure. TestStationaryHandoffInterrupted checks a new formation and an ambush. Combat positioning, tactics and route resumption tests passed.

## December 18 · A healer in reserve

At camp the [roster](proofs/expedition-reserve-ThX6Mp/2.webp) kept Mira’s story selected while Kest showed DPS → Healer. [Fen Druid](proofs/expedition-reserve-ThX6Mp/4.webp) became a suggestion, leaving [Join party](proofs/expedition-reserve-ThX6Mp/5.webp) as a separate action. Verified [F3 after Auto for all](proofs/expedition-reserve-ThX6Mp/9.webp) and a second run in 768 × 1024 touch emulation. The [class picker](proofs/expedition-reserve-ThX6Mp/portrait3.webp) scrolled to the suggestion on open, then tapping Join party kept both members and a [portrait tap](proofs/expedition-reserve-ThX6Mp/portrait5.webp) switched to Rook. Tested using separate camp saves. Headless Godot script check, Web export and focused recruitment, reserve, watch, boss guidance and class tests passed.

## December 18 · Intercede during a handoff

Automatic Oathkeepers check who is in danger before starting Intercede and again when the spell lands. A minor wound outside the circle no longer takes precedence over an exposed ally. TestOathkeeperAnticipation switches control while the cast is paid, checks the resulting protection with and without a tank interrupt, and covers critical patients and manual selection. TestOathkeeperDeadlines checks two simultaneous warnings, existing shields, late casts and expiry. Passed make balance-sim and go test -p 1 -run 'Test(Oathkeeper|Profile|Hybrid|AidGeometry|Support|AutoRecruit|GuardianCrossCast|RangedDefenseThreat)' . in server/cmd/mill_preview. These are server simulations.

## December 18 · Tor’s daughter and the orchard trees

In the browser, [turning Ash](proofs/expedition-carvings-1Zac8t/ash2.webp) opened the arch on the first move and recorded [Wildfire and the two unread trees](proofs/expedition-carvings-1Zac8t/ash3.webp). In a separate staged save after turn-in, [Read Elm carving](proofs/expedition-carvings-1Zac8t/1.webp) revealed [the ribbon](proofs/expedition-carvings-1Zac8t/2.webp) and added [Briar circle to the Vesper journal](proofs/expedition-carvings-1Zac8t/3.webp). The readings are optional. TestCourtCarvings checks the one-turn solution, turn-in, reading both missed trees without changing lights and restoring both journal entries after reload. Passed make validate-data, make balance-sim and focused court, vault, revisit, Vesper, rematch and companion tests.

## December 18 · Returning for boss loot

The Silent Door and Threefold Arch show the live boss level or the respawn countdown. Both boss exits warn when loot remains without blocking departure. Checked [the Silent Door](proofs/expedition-boss-loot-F2Osqh/1.webp), [the exit](proofs/expedition-boss-loot-F2Osqh/5.webp), [a 60 gold receipt](proofs/expedition-boss-loot-F2Osqh/7.webp), [the cleared exit](proofs/expedition-boss-loot-F2Osqh/8.webp) and [Vesper’s return](proofs/expedition-boss-loot-F2Osqh/den.webp) in isolated browser saves with staged drops. TestBossRoomLoot kills both bosses and checks separate rooms, partial pickup, reload, reentry and collection. Focused vault, loot, bond, Amber Court and rematch tests passed.

## December 18 · Reading the bells before the Queen

On a staged solo save, checked [the Silent Door](proofs/expedition-belfry-aCGinG/1.webp), [party advice](proofs/expedition-belfry-aCGinG/2.webp) and [the two attack cues](proofs/expedition-belfry-aCGinG/3.webp) in the browser. Clicking Enter in the journal triggered use:vault_seal and switched the objective to the Queen. The prompt uses the live enemy’s level. The active quest shows the warnings in battle order for bells already rung. Passed go test -p 1 -run 'Test(Vault|Bell|Queen)' . in server/cmd/mill_preview, including a reload after each bell and removing advice after victory.

## December 18 · A live patrol on the ore road

[The missing shift](proofs/expedition-live-patrol-4YdS51/journal.webp) points from Quarry road to Slate pass during a staged respawn. The tracker checks the other camp’s fixed level, remaining quota, available enemy, clear path and estimated travel time against the local respawn. No movement command or save change is required. TestPatrolLiveAlternative covers both directions, a lower-level hero, an unavailable patrol and a guard about to return. Passed make validate-data, make balance-sim and focused patrol, watch, quest host, smith, solo road and jelly tests.

## December 18 · Three letters from the Vale

Turn in The night watch to read [three appeals](proofs/expedition-letters-4FGgiT/letters.webp) beside their levels, contacts and patrol warnings. Choosing Tess tracked her location without walking or accepting the quest. In Journal → Done → The night watch, scroll down to read [Tess’s reply](proofs/expedition-letters-4FGgiT/reply.webp) in a separate browser run with her completion staged. TestWatchLetters checks all three messages across out-of-order completions and reload. Passed make validate-data, make balance-sim and the focused watch, patrol, quest host, solo road, smith and jelly tests.

## December 18 · The ferryman’s patch

With a separate quest and recipe pinned in headless Chrome, Alden learned Tailoring and [spun three linen](proofs/expedition-linen-5xpKBQ/step6.webp). The journal opened [the awning patch with two flax left](proofs/expedition-linen-5xpKBQ/step7.webp). Crafting it [marked Tess’s quest ready](proofs/expedition-linen-5xpKBQ/step8.webp) without changing either pin. TestGuildQuestMaterials checked a stale quote and completed the handoff. TestGuildPausedOrder checked two potion orders across a party swap and reload. Single crafts remain available with a warning. Targeted crafting, commission, supply and guild tests, make balance-sim and a headless Web export passed.

## December 18 · Supplies for a reserve hero

[The paused journal](proofs/expedition-reserve-eL3ESe/step3.webp) keeps the inspection finding and next handoff. It also distinguishes a pending inspection from a delivery and shows progress at both patrol sites. In headless Chrome, Brin took [four trout to the merchant](proofs/expedition-reserve-eL3ESe/market.webp) and [sold two for eight gold](proofs/expedition-reserve-eL3ESe/step4.webp). The last two remained for Alden. Manual single sales still work with a warning. TestReserveQuestSales reproduced the stale bulk offer and unsafe commission advice, then checked reload, rejection, surplus sale, turn-in and a partially filled cooking order. Targeted guild, commission, memory, trade and crafting tests, make balance-sim and headless Godot Web export passed.

## December 18 · Optional clues at turn-in

In headless Chrome, M opened the water ledger map for Alden. On emulated touch, Fenn [selected a reward](proofs/expedition-ledger-oCjWKV/fenn3.webp), [mapped the unclaimed seal](proofs/expedition-ledger-oCjWKV/fenn4.webp) without accepting a payout or revealing unexplored ground, then returned and [chose the Kingfisher seal without the bonus](proofs/expedition-ledger-oCjWKV/fenn6.webp). TestCompanionEvidence covered all six companion patrols with and without clues after reload. Targeted patrol, host, journal history and supply tests, make validate-data, make balance-sim and a headless Godot Web export passed.

## December 18 · A founder’s chosen name

Eight passages across five origin stories no longer assume the default hero name. In headless Chrome, a staged save with Rowan as founder followed the silver fry branch. [Tess’s handoff](proofs/expedition-ledger-oCjWKV/rowan3.webp) and [the completed journal](proofs/expedition-ledger-oCjWKV/rowan5.webp) both kept the spawning pool ending. The branch tests and make validate-data passed.

## December 18 · Supplies at handoff

[Tess](proofs/expedition-handoff-sBu5Oz/sage2.webp) and the [journal](proofs/expedition-handoff-sBu5Oz/sage3.webp) distinguish two reserved sage from the one due from bags. After [completion](proofs/expedition-handoff-sBu5Oz/sage4.webp) the staged browser save had zero sage and 30 gold, up from 21. TestCompanionSupplyHandoff checked all four splits against the actual deduction. Targeted supply, Vale, watch, homecoming, memory, journal and host tests passed along with make balance-sim.

## December 18 · The watch ledger

[Journal → Done](proofs/expedition-handoff-sBu5Oz/history.webp) shows Tor’s conclusion followed by the three discoveries, newest first. A headless Chrome check used a staged save. TestWatchChestSeals now reads the completed journal frame after reload on both routes, checks the order and verifies the conclusion survives on older saves without seal marks.

## December 18 · Helping a fallen companion

From within 2.5 m and with a clear line to the ally, use the portrait or its F key to help for four seconds. The hero returns at one quarter health rounded up. Movement, control changes and combat interrupt the attempt. The channel is transient. A full wipe still requires graveyard recovery. Targeted party, recovery, graveyard, movement, gathering, rest, defeat, recall and handoff tests passed, as did make balance-sim and the headless Godot Web export.

In headless Chrome, Rook defeated the bat after Alden fell, [started helping with F1](proofs/expedition-aid-s35BiA/step2.webp), [interrupted by moving](proofs/expedition-aid-s35BiA/step3.webp), then used the portrait. Alden [stood with 15 of 59 HP](proofs/expedition-aid-s35BiA/step5.webp) before passive healing added two. Rook kept control until [another F1 press](proofs/expedition-aid-s35BiA/step6.webp). A [1024×768 simulated touch run](proofs/expedition-aid-s35BiA/touch.webp) repeated the recovery with a tap.

## December 18 · Taking over after a knockdown

A knockdown transfers the paid cast to its caster after companion timers advance, so the deadline only advances once. A surviving caster who takes control keeps their own manual cast. TestProfileFallenLeaderHandoff checks the standard Mend and Spark timers, costs, targets and follow-up actions. TestProfileFallenLeaderReload checks both ownership cases on load.

Matched headless Chrome runs used the same level-five save with a five-second Springwell for visibility. Alden fell and Rook took control. Pressing 3 previously showed [Finish casting first](proofs/expedition-survivor-SUtCXH/before.webp). With the fix [Wildfire and Springwell cast together](proofs/expedition-survivor-SUtCXH/step2.webp). Rook defeated the Mill Bat, and Mira [restored Rook from 39 to 49 HP](proofs/expedition-survivor-SUtCXH/step4.webp). The test save alone changed the duration.

## December 18 · Clear of the warning ring

A ranged companion whose formation spot is still under attack can walk up to 0.55 m past the warning edge. Damage and impact timing still use the exact spell radius. TestTacticsWarningRim covers a wall, a second attack and a wolf blocking the extra step. TestTacticsEscapePastFlanker now follows both companions through the entire countdown.

In the same staged Rockfall save in headless Chrome, Mira moved from [2.36 m from the center](proofs/expedition-flank-CFyJJ2/CFyJJ2.webp) to [2.90 m](proofs/expedition-rim-IC9M0e/step1.webp) against a 2.35 m radius. She stayed 2.33 m from the wolf and [returned to formation](proofs/expedition-rim-IC9M0e/step3.webp) after impact.

## December 18 · Dodging past a flanker

When several routes avoid the same hits and stay within formation range, ranged companions prefer one that avoids crossing a close attacker’s reach. The player still controls the leader. TestTacticsEscapePastFlanker checks Rook and Mira against a wolf with 1.5 seconds and 0.31 seconds left to move. Targeted tactics, formation, profile, warning, dodge and handoff tests passed, as did make balance-sim.

Two headless Chrome runs loaded the same test save with a staged Rockfall and a Briar Wolf. Both images show 1.3 seconds on the warning. Mira stopped [0.90 m from the wolf before](proofs/expedition-flank-CFyJJ2/rWsN7e.webp) and [2.27 m away after](proofs/expedition-flank-CFyJJ2/CFyJJ2.webp). The wolf’s melee reach is 1.55 m. The server measured Mira outside the 2.35 m blast in both runs, although the warning ring still overlaps her feet at that distance.

## December 18 · Practice earned from a pledge

The confirmation uses the hero’s recent payout and shows whether the trade is currently learned. If that receipt has expired, the speaker reports only the known item count. The second-chance response shows practice still available after repair. Targeted pledge, chronicle, homecoming, quest host and rescue tests passed along with make balance-sim.

In headless Chrome, Ada’s [offer](proofs/expedition-practice-UTYoes/step2.webp) matched the [receipt](proofs/expedition-practice-UTYoes/step3.webp). Following the [journal link](proofs/expedition-practice-UTYoes/step4.webp) showed [4/5 saved](proofs/expedition-practice-UTYoes/step5.webp) and [4/5 active](proofs/expedition-practice-UTYoes/step6.webp) when Alden learned Blacksmithing with Mining. In a separate save, the [wrong key](proofs/expedition-practice-UTYoes/repair3.webp) and [repair journal](proofs/expedition-practice-UTYoes/repair4.webp) both showed one wedge and two practice points pending.

## December 18 · Crews already underway

After dispatch, pledges show the crew already sent. Heroes who could still pilot a boat see their own options. Once all captains have left, unassigned heroes see no crew offers. Completing the rescue retires the preview. Pledge, Ninth Lock, chronicle and late memory tests passed alongside make balance-sim.

In headless Chrome, Alden returned to Ada with the [Cistern crew already underway](proofs/expedition-dispatch-oaOj5c/step2.webp), [chose the spawning pools](proofs/expedition-dispatch-oaOj5c/step3.webp) and [received a River pearl](proofs/expedition-dispatch-oaOj5c/step4.webp). The test save recorded the new pledge on branch 1 while the boat retained branch 0.

## December 18 · Reporting the evidence

TestPledgeReportMarker checks both paths for every hero. The speaker gets a turn-in marker after the final clue. The marker clears on success or a repair assignment. The targeted pledge, chronicle, quest host, homecoming and rescue tests passed, along with make balance-sim.

In headless Chrome, Rook found Seta by the [gold question mark](proofs/expedition-report-VuL4bW/step1.webp) and [map](proofs/expedition-report-VuL4bW/step2.webp). Clicking her opened the [hearing](proofs/expedition-report-VuL4bW/step3.webp). Choosing two children per jar [earned compost](proofs/expedition-report-VuL4bW/step4.webp) and [cleared the marker](proofs/expedition-report-VuL4bW/step5.webp).

## December 18 · Returning to a rescue

Rook chose to help the Tollman. Returning from camp still told him to drive the guardian away. Camp now shows the rescue plan or latest journal entry. Resuming, backtracking and directions after a story kill use the current journal objective. TestGuardianCampReturn leaves, saves, reloads and resumes before and after helping each of the nine guardians. No save format changes.

Inspected Rook’s [camp roster](proofs/expedition-recap-AiforW/step2.webp), [return to Ashfall Orchard](proofs/expedition-recap-AiforW/step3.webp) and [journal](proofs/expedition-recap-AiforW/step4.webp) in headless Chrome. All three direct Rook to lay out hearth plots with the Tollman.

## December 18 · Rook’s finishing shot

A damage companion using a profile can finish a single target with a ready basic attack instead of spending a class cooldown. A lethal basic hit can exceed the normal threat cap once a living tank has established threat. Companions still wait for tank contact when configured to avoid aggro. The prediction includes gear, talents, hunting relics and revival weakness. Manual casts and area skills retain their existing priority.

In two headless browser runs we loaded the same isolated save after recruiting Rook. We staged [an eight-HP Mill Bat](proofs/expedition-finisher-p2jr7T/step1.webp), set Alden’s attack timer to 30 seconds and Rook’s to three, and put Rook just above his threat limit. The previous build finished around 8.2 seconds into the fight. [Rook’s updated shot](proofs/expedition-finisher-p2jr7T/step2.webp) landed at about three seconds. The server recorded 96 mana and no Wildfire cooldown on the killing hit. The timing comparison applies to this controlled encounter.

TestProfileFinishingShot reproduced the unnecessary cast and threat stall before the fix. Fourteen cases passed including the melee, chained, manual, healing, reserve, range, weakness and tank contact checks. The focused profile, tactics, threat, Wildfire, graveyard and handoff tests and make balance-sim passed.

## December 18 · Brin’s heirloom

A new homecoming receipt pairs the exact heirloom with the recruit who earned it. For an unassigned reward, inspection prefers that recruit while the class still fits the gear’s role. Current ownership and personal bag transfers take precedence. Older receipts without a recorded recipient retain their previous behavior. The journal directs players to camp or an inn when the intended reserve is unavailable.

In an isolated headless browser, [Brin returned to camp](proofs/expedition-heirloom-qaKQQY/step2.webp) with Alden still tanking. Inspect gear opened [Brin’s necklace](proofs/expedition-heirloom-qaKQQY/step3.webp). Equipping it [gave Brin the bonuses](proofs/expedition-heirloom-qaKQQY/step4.webp) without changing the party. The journal showed [Worn by Brin](proofs/expedition-heirloom-qaKQQY/step6.webp) and then [For Brin](proofs/expedition-heirloom-qaKQQY/step9.webp) after removal. Both links reopened Brin’s equipment. TestReserveHomecomingTraining covered reload, duplicate hand-in, item identity and reserve gear ownership. The headless Godot journal test and Web export passed.

## December 18 · The party at camp

The roster first recommends a reserve already able to fill an open role. Otherwise it prefers the furthest saved recruitment that fits before suggesting a new story. This selection also feeds the boss and rescue advice. During a solo story, Classes now checks the roles of the party waiting at camp. Selecting a different class still requires returning to camp or an inn.

In a headless browser, R opened [Mira’s saved chapter](proofs/expedition-recruit-jKbWlp/step2.webp). Resume story restored [the Well Bat objective](proofs/expedition-recruit-jKbWlp/step3.webp). [Class previews](proofs/expedition-recruit-jKbWlp/step5.webp) showed Springkeeper would join and Mill Warden would enter reserve behind Alden. After Leave story, [the roster](proofs/expedition-recruit-jKbWlp/step7.webp) still selected Mira at 1/10. TestPausedRecruitAdvice reproduced the skipped chapter before the change. Recruitment, reserve, checkpoint and boss advice tests passed, along with the headless Godot field_class_picker_test.gd and Web export.

## December 18 · Late pledges at the Ninth Lock

Accepting Water on credit before pledging used to lock Alden into the Cistern crew for future rescues. New dispatches now follow the pledge, including the pilot preview, guard count, crew and supplies. The original errand keeps its own reward. Crews already on the water keep the choice recorded at dispatch.

In a headless browser with the earlier errand accepted and the spawning pools restored, [Alden’s preview](proofs/expedition-pilot-QqZqYX/step4.webp) showed Pike fishers, Rigging and a river pearl. [Sending Alden](proofs/expedition-pilot-QqZqYX/step5.webp) confirmed the fishers set their net under the hoist. TestNinthLockLatePledge reproduced the failure and passed after the fix, including reload and reward collection.

## December 18 · The missing payroll

Tor wants to know where the watch payroll went on the night of the flood. Each of six chests contains a different clue. Inspecting an empty chest after accepting the job reveals the clue without paying out the treasure twice. Only the three clues actually found during the investigation go into the journal. Earlier saves keep their existing credit and gain notes for new discoveries.

In a headless browser, [the ferry ticket](proofs/expedition-seals-rxYXfR/step2.webp) led to [Tor recognizing his daughter’s teeth](proofs/expedition-seals-rxYXfR/step3.webp). [The conclusion](proofs/expedition-seals-rxYXfR/step4.webp) explained the missing payroll and offered the awarded helm for inspection. TestWatchChestSeals checked two routes covering all six sites, duplicate interactions, saves after each clue and a single reward. The chest, revisit and quest host tests passed along with make validate-data and make balance-sim.

## December 18 · Switching heroes in combat

Alden can inspect a second enemy during a fight without turning that inspection into a ranged attack when Rook takes over. Tab cycles attackers in combat. Explicit pursuit still works. Ranged companions prefer a clear firing lane outside the inspected patrol’s detection radius. A blocked retreat, a moving patrol or walking too close can still start a fight.

In an isolated headless browser encounter at Wheelhouse Landing, [Alden inspected a wolf](proofs/expedition-target-uFphda/step2.webp) while fighting the Mill Bat. [F2 gave Rook control](proofs/expedition-target-uFphda/step3.webp) at 5.8 m from the bat. [Tab stayed on the bat](proofs/expedition-target-uFphda/step4.webp). [Mira took over as the bat fell](proofs/expedition-target-uFphda/step5.webp). The wolf stayed idle at 88 HP throughout. The fixture held the wolf still and delayed attacks to isolate positioning and selection.

Passed make balance-sim and the focused server tests including TestFocusDuringBattle, TestFiringLaneNearIdlePack and TestCombatPositionUninvolvedFoes. The first two reproduced the targeting and movement bugs before the fixes. The third caught an early version that displaced companions when an unrelated patrol walked past.

## December 18 · Reading a quest offer

The journal now puts the objective and its story ahead of reward stats for offers and active quests. Compare gear shows the reward choices together and Quest details returns to the story. Completed entries retain their payment history. The quest list scrolls to the selected row after rotation.

In headless Chromium I opened [Tess’s offer](proofs/expedition-journal-GxZfFA/step2.webp), [compared the two Supper Token choices](proofs/expedition-journal-GxZfFA/step3.webp), rotated to [portrait](proofs/expedition-journal-GxZfFA/step4.webp), [returned to the story](proofs/expedition-journal-GxZfFA/step5.webp) and [compared again](proofs/expedition-journal-GxZfFA/step7.webp). [Switching quests](proofs/expedition-journal-GxZfFA/step8.webp) restored the story view. These were emulated touch inputs at 1024×768, 768×1024 and 1087×843. Headless field_journal_test.gd, field_trade_test.gd and Web export passed. The earlier full make test run at 672d1b55 also passed.

## December 18 · Tracking unclaimed clues

Tracked patrols can show a second map button while a clue is on a body in the Vale. It gives the name, turn-in bonus, direction and distance. The normal route still points to the objective. The extra button yields to combat, hidden guidance, first steps, a pinned recipe or limited touch space. The full map respects exploration and the player must approach and loot the body.

In headless Chromium with an isolated save after simulated patrol kills, [the ledger was east and Elin west](proofs/expedition-clue-4Zs9Tg/step2.webp). Clicking the clue [showed its location through explored terrain](proofs/expedition-clue-4Zs9Tg/step3.webp). I [walked to the loot](proofs/expedition-clue-4Zs9Tg/step5.webp), [clicked it](proofs/expedition-clue-4Zs9Tg/step6.webp) and [took only the ledger](proofs/expedition-clue-4Zs9Tg/step7.webp). The clue button disappeared and the turn-in remained visible. Targeted Go evidence, memory and journal tests, headless field_journal_test.gd, Web export and make balance-sim passed.

## December 18 · The kitchen ledger

Alden, Mira, Brin, Kest, Fenn and Oren each have a clue found on a defeated patrol while that companion is present. The party can finish both hunting grounds and skip the clue. Taking it adds five gold at hand-in and changes the conversation. The next chapter remembers the discovery for five companions. Fenn’s patrol ends the story and keeps the pledge-specific closing line.

I checked two isolated Chromium saves after simulated combat. At Copper turn I [opened the body](proofs/expedition-ledger-oKyR0r/loot2.webp) and [picked only the ledger](proofs/expedition-ledger-oKyR0r/loot3.webp). With the clue already collected at the warden, [Elin recognized the thumbprint](proofs/expedition-ledger-oKyR0r/elin2.webp) and [paid 23 gold](proofs/expedition-ledger-oKyR0r/elin3.webp). Track next quest [pinned the offer](proofs/expedition-ledger-oKyR0r/elin4.webp) and [Tess’s entry explained the missing names](proofs/expedition-ledger-oKyR0r/elin5.webp). TestCompanionEvidence checks all six patrols for absent heroes, duplicate drops, both saved outcomes, payment and reserve history. Targeted memory, evidence and keepsake tests and make validate-data balance-sim passed.

## December 18 · Reserved sage

Alden can finish Water on credit with sage from another source while a Moss Jelly still holds a quest-only sprig. The hand-in and save loader now remove that reservation. A body with nothing left loses its loot link. Ordinary sage and gold stay available.

TestRetireReservedSage failed before the fix and passed afterward. In Chromium I loaded an isolated save with the stale quest sprig, an ordinary sprig and two gold. [The loot window](proofs/expedition-sage-Nf7rRH/step2.webp) offered only the regular items. I clicked Loot all and checked [the receipt](proofs/expedition-sage-Nf7rRH/step3.webp) against the resulting save, which held one sage and eleven gold, up from nine. Targeted supply, memory, salvage, evidence, corpse and loot tests and make balance-sim passed. The earlier full make test run at cdb3a573 also passed.

## December 18 · Following the brass

The completed journal and the hand-in conversation now share the same rules for choosing an unfinished story lead. As the player advances, the journal shows the next eligible clue. When every linked quest is finished, the link disappears. No save conversion is needed.

In an isolated Chromium fixture with the blade already forged, I [met Linn](proofs/expedition-thread-zIJSXr/step2.webp), [claimed the reward](proofs/expedition-thread-zIJSXr/step3.webp), chose Farewell and reloaded. Journal → Done showed [one payment](proofs/expedition-thread-zIJSXr/step5.webp) and [the brass clue](proofs/expedition-thread-zIJSXr/step6.webp). View opened [Elin’s offer](proofs/expedition-thread-zIJSXr/step7.webp) without accepting it or moving Alden. TestSmithStoryThreads covers all five branches and the finished chain. Targeted handoff, journal, topic and crafting tests, headless field_journal_test.gd, Web export and make balance-sim passed.

## December 18 · Roadside iron for Linn

Crafting orders compare the straight-line travel time to gathering range with each deposit’s remaining refill time. A miner near Linn still gets the nearby vein. At Emberforge the same order can use two roadside deposits. This estimate does not account for obstacles. The tracker shows a search area and leaves the player to find the ore.

In a separate Chromium save, Alden [needed two ore](proofs/expedition-deposits-vz8Ij1/step1.webp), [mined one](proofs/expedition-deposits-vz8Ij1/step3.webp), [approached the next outcrop](proofs/expedition-deposits-vz8Ij1/step6.webp) and [got the forge objective](proofs/expedition-deposits-vz8Ij1/step8.webp) after mining again. Targeted order, crafting, school, gathering and recipe tests and make balance-sim passed.

## December 18 · A blade for Alden

At the bench, Fill order sends a batch to the current recipient. Craft for self spends the same ingredients, awards practice and keeps the result without advancing the order. A packed meal blocks a second personal meal. The server rejects stale personal requests once the order is filled.

In an isolated Chromium save at Emberforge, Alden started with [four iron](proofs/expedition-orders-FykP46/step2.webp), [kept a rare blade](proofs/expedition-orders-FykP46/step3.webp), [reloaded with two iron and the order open](proofs/expedition-orders-FykP46/step4.webp), then [filled Linn’s order](proofs/expedition-orders-FykP46/step5.webp). [One blade remained](proofs/expedition-orders-FykP46/step6.webp) and [Alden equipped it](proofs/expedition-orders-FykP46/step7.webp) with the return objective tracked. Targeted Go order, direction and recipe pin tests, headless field_trade_test.gd, Web export and make balance-sim passed.

## December 18 · First forge trip

A level 2 smith returning to Kingfisher Camp with 10 gold can now gather two iron without buying from Bram or crossing the higher-level quarry patrols. Look for rusty stone on both sides of the road west toward Emberforge. Each surface deposit takes 75 seconds to refill. Mining is still required. The deeper deposit refills in 30 seconds and keeps its survey and atlas progression.

K → Trades suggests wearable party equipment at the current trade rank, favoring fewer missing supplies and then an empty slot. Reserved orders and unknown patterns are excluded. Choose Pin recipe on a standard recipe. The separate supply list follows inventory changes without replacing the quest, revealing nodes or moving the player. Tap the list to reopen the recipe. Successfully making the pinned batch clears it.

In a copied Rowan save staged on the west road with Blacksmithing learned, the browser run [pinned Stonecut edge](proofs/expedition-forge-95DgPc/step3.webp), collected [one ore](proofs/expedition-forge-95DgPc/step5.webp) and [the second](proofs/expedition-forge-95DgPc/step7.webp), opened [Emberforge](proofs/expedition-forge-95DgPc/step9.webp), [crafted](proofs/expedition-forge-95DgPc/step10.webp) and [equipped the blade](proofs/expedition-forge-95DgPc/step12.webp). The Warden Elin quest remained tracked. TestRoadsideIron covers travel from camp, training, both deposits and crafting. TestRecipePin covers invalid changes, failed crafting, reload and completion. Focused Go tests, headless field_trade_test.gd, make validate-data and make balance-sim passed.

## December 18 · Pledge practice

A fresh Alden founder named Rowan followed the cistern pledge through the evidence stops and returned to camp. The headless browser reopened that save. The [journal receipt](proofs/expedition-practice-8VMbrt/step3.webp) shows four Blacksmithing practice points for the pledge. Another three came from restoration. The [profession preview](proofs/expedition-practice-8VMbrt/step4.webp) showed level 2 with 2/5 XP and both slots open. Choosing Learn [kept the rank and enabled Mining](proofs/expedition-practice-8VMbrt/step5.webp) for one primary slot.

The active journal links to the chosen trade. New pledge receipts only offer that link for the hero who earned the practice. Switching heroes leaves the recipient’s name in its place. TestPledgeBankedPractice, pledge recovery and consequence tests, chronicle choices, the headless Godot journal test and make balance-sim passed.

## December 18 · Finding awarded gear

Open J → Done → Recent rewards. New equipment receipts carry the awarded item ID. The link shows its current location and opens that piece in Equipment. Earlier receipts and items no longer in the carried inventory keep their original text without a link. In the staged browser test a full company bag routed Bracken mail of the Minnow to [Alden’s bag](proofs/expedition-receipt-5zSV9x/step3.webp). Inspect opened [the exact chest piece](proofs/expedition-receipt-5zSV9x/step4.webp). Equipping it [raised armor from 7 to 17](proofs/expedition-receipt-5zSV9x/step5.webp) and the [receipt updated](proofs/expedition-receipt-5zSV9x/step6.webp).

The headless Godot journal test checks duplicate names, a missing item and a legacy receipt. TestContractReceipts checks full bags and save reload. TestContractTurnIn checks each awarded ID. Focused tests also covered starter rewards, detours, training, wild quests, Ninth Lock and the return voyage.

## December 18 · Leaving a contract

The [active contract](proofs/expedition-exit-O3SfIY/step2.webp) lists its actual tier reward and companion bonus alongside the next objective. An unfinished run asks before restarting progress. When a reward is waiting, the gate still directs the party to the resident and the journal [explains the loss](proofs/expedition-exit-O3SfIY/step3.webp) before anyone can forfeit. Escape keeps the contract. Only the explicit forfeit reply [returned the test party to camp](proofs/expedition-exit-O3SfIY/step5.webp) in this staged headless browser run.

TestFieldActiveObjective covers the gate, dismissal and stale replies. TestContractTurnIn checks all homelands, including rejection of a claim from the exit screen and rejection of an unfinished exit command after victory. TestFieldContractExit checks patrol restoration. No save fields changed.

## December 18 · Guardian choices and contract rewards

Recall now directs the party to the resident while a contract reward is waiting. If victory lands during the cast, Recall cancels and refunds its cooldown. The explicit abandon action remains available. In a staged headless browser run, pressing 8 after the last wave kept the group in the field and [named Ferryman Ivo](proofs/expedition-accord-jU7Y2D/recall.webp). TestContractTurnIn exercises both cast timings, the gate, abandonment, reload and collection across the regions.

The homecoming sheet names the three-hero contract affected by the guardian decision. Compare the [shorter defense](proofs/expedition-accord-jU7Y2D/aid.webp) with the [extra trout](proofs/expedition-accord-jU7Y2D/watch.webp) in staged Alden saves. TestGuardianHomecoming checks both decisions and an unresolved plan in every homeland. The gear comparison and immediate reward stay intact.

## December 18 · What changed before the quest

If the party wins before accepting a hunt, Elin now tells you why the running mill is still unsafe and Tor explains how the broken collar grew back. Both rematches still need a new victory. Their offers, objectives, turn-ins and completed journal entries follow the kill history at acceptance. A first win after acceptance keeps the original ending. No new save fields or additional payouts.

A kept homeland pledge now appears in the final conversation, including a promise repaired after a setback. A skipped or unfinished pledge leaves the original ending intact. In staged headless Chrome saves at 1087 × 843, F opened [Elin’s rematch offer](proofs/expedition-rematch-sZTX4e/queen.webp) with the wheel already turning and [Alden’s homecoming](proofs/expedition-rematch-sZTX4e/pledge.webp) with the first bucket delivered. Vesper and the other homelands were checked in Go.

TestBossRematchStory, TestBossHuntCredit, TestVaultRewardDirections, TestMillRestoration, TestBossQuestAdvice, TestPatrolEvidence, the pledge tests, FounderFirstReload and OriginsAsFirstUnlock passed. Ran make validate-data and make balance-sim.

## December 18 · Healing around cover

In a trio, a mobile backline healer now looks for a ranged position with a clear view of an injured ally on the other flank. The healer keeps sight of the leader, frontliner and enemy, honors the active profile’s healing threshold and stays at the original safe distance if no clear ranged position exists. Hold still takes precedence.

A staged Briar Wolf encounter on the Wheelhouse Landing map started with Rook at 2 of 49 HP. Alden held the wolf and Mira had Auto set to 60% with her special moves disabled. The same save in headless Chrome at 1087 × 843 left Rook [at 2 HP](proofs/expedition-healing-pOqLlR/blocked.webp) before the change. Mira moved about 1.86 meters and [healed him to 15 HP](proofs/expedition-healing-pOqLlR/healed.webp), then reached 28 in the final server response. Neither teammate moved. The delayed enemy attack isolates positioning and basic healing.

TestAidGeometryFlank failed before the change. It now checks threshold, hold, release, movement and healing. TestAidGeometryWoodWolf repeats the field coordinates. Both passed together with formation, assist, handoff and pursuit checks. The balance simulator completed separately.

## December 18 · A healer from the reserve

If nobody has a class selected for the missing role, the roster and boss advice prefer a class change for an unlocked reserve over changing a locked hero and playing a new story. The roster shows which class fills the vacancy and who would be replaced in the current class. A current match still takes precedence over a class change.

In a staged save with Alden and Rook, Kest in reserve and no healer selected anywhere, the previous build sent the player to recruit Mira as a Springkeeper. TestReserveClassForVacancy reproduced that result before the fix. Headless Chrome at 1087 × 843 now shows [Kest as a Pine Hunter](proofs/expedition-vacancy-ueiUbd/step2.webp), [Fen Druid as the healer suggestion](proofs/expedition-vacancy-ueiUbd/step3.webp), [the confirmed class](proofs/expedition-vacancy-ueiUbd/step4.webp), [Join party](proofs/expedition-vacancy-ueiUbd/step5.webp) and [three members](proofs/expedition-vacancy-ueiUbd/step6.webp). The browser sent only class:kest:bloom and swap:kest. The team stayed at two after the class change. The headless Godot field_class_picker_test.gd and targeted Go recruitment, class reassignment, boss advice and Ninth Lock tests passed.

## December 18 · Joining from the roster

At camp or an inn, press R to see the same recruit the quest giver recommends. If a reserve fills an empty role, Join party takes priority over replaying their story. If the role is taken, the comparison still names the hero who would leave. Recruitment stories and class changes still require an explicit choice.

In headless Chrome at 1087 × 843, the [previous roster](proofs/expedition-recruits-QIMWyT/before.webp) selected Alden even though Kest was ready to heal. With the same staged save, R selected [Kest](proofs/expedition-recruits-QIMWyT/join.webp). Two clicks 220 ms apart issued only swap:kest. All three members remained [after reload](proofs/expedition-recruits-QIMWyT/reload.webp). With Mira already healing in a second fixture, the [comparison](proofs/expedition-recruits-QIMWyT/replace.webp) showed the stat changes before Replace Mira. Selecting it sent one swap and kept Alden and Rook. The headless field_class_picker_test.gd checks action order and closing after a join. TestReserveBossAdvice and TestNoSelectedHealerAdvice check server selection.

## December 18 · Finding a healer before the belfry

The boss [offer](proofs/expedition-reserve-glrqw4/offer.webp) and [accepted quest](proofs/expedition-reserve-glrqw4/accepted.webp) now point to a reserve who can join immediately. In a staged headless Chrome save at 1087 × 843, Alden and Rook spoke to Elin with Kest in reserve as a healer. Pressing F and clicking Accept quest kept the same instructions. If no reserve fits, the advice names a recruitment story. If no chosen class fits, it names a class change for an inactive character. TestReserveBossAdvice checks Kest joining after a reload. TestNoSelectedHealerAdvice covers locked and unlocked alternatives.

On the preceding build, all 18 fresh seed 2048 investigations reached turn-in without a down using KITHLANDS_INVESTIGATIONS=mixed. The full suite also found three failures. A remote interaction check still treated speakers at 2.5 meters as out of reach. Pending routes stopped early on the workshop exit and Vara’s search trail used the speaker radius, leaving the party outside the quarry’s detection range. TestQuestSiteReach, TestShopReloadLegacyPositions and TestTravelForRareHunts passed after separating conversation distance from route arrival and search range. TestTrailSearchReach checks both uses of the same landmark.

## December 18 · Switching from a distant healer

If a stationary leader is outside attack range but the frontliner is already fighting the selected enemy, the companions keep their combat positions. Moving away still calls them back. A mobile companion caught in a blast can dodge toward the party even when starting well outside normal spacing. If the only timely escape is outward, the companion can break formation to avoid the hit. Direct control and hold orders still take precedence.

I replayed the same staged Iron Steward save in headless Chrome with a six-second warning of radius two centered on Mira. Starting 11 meters from the boss, I switched from Mira to Alden with F1. Around two seconds before impact, [the previous build](proofs/expedition-formation-M80Dwebs/before.webp) had Alden at 5.92 meters and Rook at 8.99 meters, both outside basic attack range. On the new build [Mira started in danger](proofs/expedition-formation-M80Dwebs/party1.webp), [Alden took control](proofs/expedition-formation-M80Dwebs/party2.webp) and [the group held their attack ranges](proofs/expedition-formation-M80Dwebs/party3.webp) at 1.38, 5.99 and 6.24 meters respectively for Alden, Rook and Mira. [After impact](proofs/expedition-formation-M80Dwebs/party4.webp) Mira had 82 of 82 HP in both runs. The browser comparison demonstrates the spacing change. The isolated tests reproduce the failed dodges.

Before the fix, a healer at 9.5 meters stood still in a warning, another took a hit despite a clear exit with 0.2 seconds left and a tank abandoned melee after switching to a posted healer. All three cases now pass, along with retreat, hold and regroup checks. Ran `cd server && go test -p 1 ./cmd/mill_preview -run '^Test(CombatPosition.*|Backline.*|Pursuit.*|Tactics.*|StormbreakInterception|.*Handoff.*|.*Formation.*)$' -count=1` and `make balance-sim`. The staged warning checks movement only. It does not measure normal boss difficulty.

## December 18 · Talking beside Emberforge

Ordinary quest NPCs and the people in origin stories and local errands can talk across 3.5 meters of clear ground. Objects still require 1.9 meters. When there are several prompts, the tracked speaker gets the F key for a pinned offer or a guided turn-in. The other choices stay clickable. Hiding the tracker restores distance order, and a nearby investigation keeps priority.

A previous playthrough stopped beside Emberforge at (−25.645, −3.775), where Elin refused to talk from about 2.48 meters away. In headless Chrome I restored a test save at that position. [Both controls appeared](proofs/expedition-conversation-urzXwKZX/elin1.webp). [Clicking Elin](proofs/expedition-conversation-urzXwKZX/elin2.webp) and [pressing F](proofs/expedition-conversation-urzXwKZX/elin4.webp) each opened the same reward preview. Selecting [Forge at Emberforge](proofs/expedition-conversation-urzXwKZX/elin5.webp) opened crafting. The browser sent only `use:warden`, `use:warden` and `use:smith`.

Passed `cd server && go test -p 1 ./cmd/mill_preview -run '^Test(TrackedSpeakerByForge|ConversationReach|MountConversation|MountVillageRoutes|CrossingSequence|QuestTopic|LegacyQuestActionsOpenDialogue|DetourHostApproach|StarterInspection|TownProjectBearing)$' -count=1` and `go test -p 1 ./cmd/mill_preview -run '^Test(RangedQuestApproach|DetourHostMovement|DetourHostConversation|LocalDetourAction|MountHuntHosts|ValeApproaches|GatherReviewOnApproach|ApproachPractice|StoryHostSpacing|OriginHomecomingRequiresLocalConfirmation|WildHostConversationStaysPut)$' -count=1`. The regression cases cover clear and blocked sight lines, the outer limit, untracked crafting, explicit acceptance and no automatic movement or payment.

## December 18 · The bell rim

Elin can now fit the missing brass against the piece she found in the sluice. The first eligible Moss Jelly carries a single optional fragment. Leave it behind and the sound under the bridge still leads to the night crew. Bring it back and Elin tests whether the rim itself is calling the bats. Linn also recognizes the names on the foreman’s lamp when offering A chord of brass. The journal and quest giver identify the search ground nearest an unclaimed piece of evidence.

In headless Chrome I used two copies of a test save after simulated kills at both crossings. I checked [the journal lead](proofs/expedition-brass-PqzXc7Pw/ford2.webp), clicked [the marked body](proofs/expedition-brass-PqzXc7Pw/ford3.webp), opened [its loot](proofs/expedition-brass-PqzXc7Pw/ford4.webp) and [took only the brass](proofs/expedition-brass-PqzXc7Pw/ford5.webp). After a respawn fight, Recall, the walk to town and a reload, [Elin recognized the piece](proofs/expedition-brass-PqzXc7Pw/take2.webp), [paid 11 gold](proofs/expedition-brass-PqzXc7Pw/take3.webp) and [described her test](proofs/expedition-brass-PqzXc7Pw/take4.webp). Without the fragment she [gave directions back](proofs/expedition-brass-PqzXc7Pw/skip2.webp), [paid 8 gold](proofs/expedition-brass-PqzXc7Pw/skip3.webp) and [reported the noise](proofs/expedition-brass-PqzXc7Pw/skip4.webp). Both saves recorded the expected gold, one completed quest and no automatic acceptance of The night watch.

Passed `make validate-data balance-sim` and `cd server && go test -p 1 ./cmd/mill_preview -run '^Test(SharedJellyEvidence|PatrolEvidence|PaidQuestJournal|QuestTopic|LegacyQuestActionsOpenDialogue)$' -count=1`. Coverage includes reverse kill order, manual and bulk pickup, saved decisions, payment and preserving Tess’s sage when Elin’s clue is left behind.

## December 18 · From the quay to the mill

All nine origin stories remember whether the hero finished the local errand before accepting the main quest. The journal and the first speaker or object now connect that result to the opening problem. Players who start directly keep the original opening. The first two fights in each origin identify the target by its name in combat. Vara needs to defeat the Watch Hound, for example, and Sol can complete the vow without waiting for sunset.

In headless Chrome, an isolated save placed Alden at Elin after a simulated bread run and actual reward selection. The [journal](proofs/expedition-handoff-g1p4of1e/firstwatch2.webp) explained why the islands needed the wheel tomorrow. I declined, [spoke to Elin again](proofs/expedition-handoff-g1p4of1e/firstwatch4.webp), accepted, crossed the bridge, [fought the Sluice Bat](proofs/expedition-handoff-g1p4of1e/firstwatch9.webp) and checked [the cut rope and next puzzle](proofs/expedition-handoff-g1p4of1e/firstwatch10.webp). This run did not replay the baking steps or inspect the other eight openings visually.

Passed `make validate-data balance-sim` and `cd server && go test -p 1 ./cmd/mill_preview -run '^Test(DetourHostConversation|.*Opening.*|Starter.*|.*Origin.*|.*Story.*|.*Habitat.*)$' -count=1`. TestDetourHostConversation reloads each paid errand, compares both enemy names to the objectives, declines the offer and accepts it again without a second payout.

## December 18 · Calling a rare hunt

All five summons and trophy descriptions now name the search ground used by the tracker. The earlier clue for Aurik sent players to Old Ore Road while the map asked for Quarry road. The clues retain nearby landmarks and advice for each fight.

In headless Chrome, a test party at Juniper Apothecary with five saved Alchemy practice points learned the profession, returned to [Aurik’s recipe](proofs/expedition-quarry-zegEBKTV/aurik5.webp), [called him once](proofs/expedition-quarry-zegEBKTV/aurik6.webp), pinned the hunt and [opened the map](proofs/expedition-quarry-zegEBKTV/aurik8.webp). [After reloading](proofs/expedition-quarry-zegEBKTV/aurik9.webp), the clue and tracker both named Quarry road. The leader stayed at the apothecary. Bell ash and Wild sage each fell from two to one in the save.

Passed `make validate-data balance-sim` and `cd server && go test -p 1 ./cmd/mill_preview -run '^Test(.*Hunt.*|.*Quarry.*)$' -count=1`. TestHuntCatalogue checks all five map names in the recipe, trophy and summon message.

## December 18 · From loot to recipes

Choose a material in Bags, then View recipes. The filter uses the item ID, so a recipe with a similar name only appears if it consumes that material. Editing the search switches back to text matching. Selecting a different tab clears the filter.

In headless Chrome, clicking View on the Brass Foreman’s loot receipt opened [Bell ash](proofs/expedition-ingredients-BbNZKGPb/step7.webp). View recipes showed [five rare hunts](proofs/expedition-ingredients-BbNZKGPb/step8.webp), the Alchemy requirement and missing Wild sage. Map station [located Juniper Apothecary](proofs/expedition-ingredients-BbNZKGPb/step9.webp) without travel. In portrait, [iron ore](proofs/expedition-ingredients-BbNZKGPb/step11.webp) kept its shelf selector beside View recipes and opened [matching plans](proofs/expedition-ingredients-BbNZKGPb/step12.webp). Searching for [rare hunt](proofs/expedition-ingredients-BbNZKGPb/step13.webp) showed the calls. Searching for [Mintless](proofs/expedition-ingredients-BbNZKGPb/step14.webp) showed Aurik and both charms made from his coin. Headless Godot trade, finds and journal tests passed. This character lacked Alchemy and did not call a quarry in this run.

## December 18 · Champion pouches at camp

When a contract champion’s Bell ash is still unclaimed, the resident tells you to open the glowing pouch at camp. The [desktop](proofs/expedition-pouches-XR8IsGOH/hint2.webp) and [portrait](proofs/expedition-pouches-XR8IsGOH/hint3.webp) turn-ins list the apothecary, skill level and ingredients from the hunt recipe. A previous run’s pouch does not trigger this hint.

In headless Chrome with Auto-loot enabled, [two pouches waited at camp](proofs/expedition-pouches-XR8IsGOH/camp5.webp) after returning from the mine. Clicking the Brass Foreman’s pouch [showed the Bell ash receipt](proofs/expedition-pouches-XR8IsGOH/camp6.webp) and left the Rafter Duchess’s pouch untouched. TestLootReturningChampions checks eight successive returns and a repeated pickup command. TestLootChampionReturnsToCamp covers all nine homelands. Placement favors open ground within reach and falls back to the least crowded reachable spot. Existing pouches retain their saved positions.

## December 18 · News from home

Each of the 18 completed guide routes adds news to the next local contract turn-in. The contract listing, active journal, turn-in, payout and receipt use the same supply quantities. A watch and guide sending the same material now show one stack of two. Unfinished guide routes do not send supplies.

Headless Chrome loaded two saved returns to Carver Tarn with the same party and watch agreement. After [repairing the stair](proofs/expedition-dispatch-VgMfDWO7/stairs2.webp), Pell’s children brought iron and the total was two iron ore. After [rigging the lift](proofs/expedition-dispatch-VgMfDWO7/lift2.webp), the fourth shift paid its toll and the total was one iron and one silver. The [stair](proofs/expedition-dispatch-VgMfDWO7/stairs3.webp) and [lift](proofs/expedition-dispatch-VgMfDWO7/lift3.webp) portrait views showed both the story and the quantities. Both claims returned to camp with matching receipts. TestContractGuideSupplies checks all nine homelands and both choices, including duplicate claims and the three matching supply pairs. Data validation and balance simulation passed.

## December 18 · Guide endings

The reward dialogue previously hid the final action in each story. Both that moment and the lasting outcome now appear in the reward window, active turn-in description, completed journal and later conversations. In a headless Chrome save at the end of Save the tools, Bren’s [desktop reward window](proofs/expedition-endings-pgaULy32/tools2.webp) and [portrait layout](proofs/expedition-endings-pgaULy32/tools3.webp) show the youngest carving her initials. [Completing the quest](proofs/expedition-endings-pgaULy32/tools4.webp) paid 8 XP, 12 gold and three iron ore. [Talking again](proofs/expedition-endings-pgaULy32/tools5.webp) showed the ending and contract bonus. TestFellowshipRoutes checks both sentences across 18 paths, including reopened conversations and saved progress. The guide and fellowship tests passed.

## December 18 · Missed deliveries

In Grain or Iron, missing a deadline used to cancel the player’s current order. Only the expired delivery is canceled now. In headless Chrome, a ground click with one second remaining kept Alden [walking after the sacks split](proofs/expedition-orders-6miXgtXL/walk4.webp). He [reached the selected spot](proofs/expedition-orders-6miXgtXL/walk5.webp) while the objective pointed back to the sewing table. TestGuideDeadlineKeepsPlayerOrders reproduced the lost walk and unrelated gathering order before the fix. It passed afterward alongside TestGuideDeadlines and TestFellowshipRoutes.

## December 18 · Guide workbenches

Click or tap the supplies at a nearby guide bench to restart a missed run. F still works. Guides step aside, even when a save places them inside the bench. See [Alden at the sacks](proofs/expedition-stations-JopMnM6y/grain1.webp), [the retry message above the action bar](proofs/expedition-stations-JopMnM6y/grain4.webp) and Kest’s kite in [landscape](proofs/expedition-stations-JopMnM6y/kite1.webp) and [portrait](proofs/expedition-stations-JopMnM6y/kite2.webp).

Headless Chrome ran 18 saved pickups across nine homelands. The initial [mouse pairs](proofs/expedition-stations-JopMnM6y/mouse.webp) show before and after. The [touch pairs](proofs/expedition-stations-JopMnM6y/touch.webp) show landscape and portrait before tapping in landscape. These grids predate the guide sidestep. Keeper Rua intercepted a tap on [Sol’s wick](proofs/expedition-stations-JopMnM6y/wick1.webp). After prioritizing the available bench, the same tap [started the crossing](proofs/expedition-stations-JopMnM6y/wick3.webp). The kite rerun passed after an earlier connection reset. Headless Godot picking and journal checks and the Go guide and fellowship tests passed. Physical tablet and native movement checks remain open.

## December 17 · Grain or Iron

Bren’s guide quest now uses the name Grain or Iron to distinguish it from Kit’s bread deliveries. Old receipts still match The Last Dry Boat. Each timed run has a preparation station, advance warning and a specific way to restart without repeating earlier work. In headless Chrome, [the sacks on the bench](proofs/expedition-deadline-XWD2Z1KL/run1.webp) marked the sewing task. [The journal](proofs/expedition-deadline-XWD2Z1KL/run2.webp) named the drying loft before [the countdown](proofs/expedition-deadline-XWD2Z1KL/run4.webp). [Missing the deadline](proofs/expedition-deadline-XWD2Z1KL/run6.webp) sent Alden back for dry sacks. [Interacting at the bench](proofs/expedition-deadline-XWD2Z1KL/run7.webp) [restarted the run at 2/5](proofs/expedition-deadline-XWD2Z1KL/run8.webp).

TestGuideDeadlines and TestFellowshipRoutes cover both paths in nine homelands. TestGuideLegacyReceipt verifies the previous title. Headless Godot built every station mesh. The journal test, make validate-data and make balance-sim passed. See [guide workbenches](#december-18--guide-workbenches) for the remaining stations and the banner fix.

## December 17 · Pausing an escort

The guide tracker now shows only the current route. Pausing restores the previous homeland pin and makes the origin decision available again. Starting a guide from camp respects hidden tracking. An explicit new pin takes precedence. TestGuideFocus checks the pledge and guardian stages in all nine homelands with save reloads. In headless Chrome, [Bren’s delivery](proofs/expedition-focus-mBVDLG1x/focus2.webp) was at 2/5. Pause quest [restored Kit’s wheat objective](proofs/expedition-focus-mBVDLG1x/focus4.webp). [The paused route](proofs/expedition-focus-mBVDLG1x/focus5.webp) explained when the delivery timer would restart. [Resume quest](proofs/expedition-focus-mBVDLG1x/focus6.webp) restored the parcel pickup at 2/5 without an unrelated pledge prompt.

## December 17 · Returning to a guide

The [journal](proofs/expedition-guides-Vs6o8MDx/guide2.webp) keeps unfinished solo guide quests visible after recruitment. Resume solo opens the hero’s story from camp or an inn. A completed chapter starts a replay and keeps its recruitment credit. In headless Chrome a paused five-step quest [resumed at the hand-in](proofs/expedition-guides-Vs6o8MDx/guide3.webp). [Lockhand Bren](proofs/expedition-guides-Vs6o8MDx/guide10.webp) paid [8 XP, 12 gold and three flax](proofs/expedition-guides-Vs6o8MDx/guide11.webp). The test driver timed out waiting for gameplay updates while the adventures screen was open. A new browser session loaded the resulting save, showed [the completed guide route and 12 gold](proofs/expedition-guides-Vs6o8MDx/camp1.webp) and [restored the three heroes at camp](proofs/expedition-guides-Vs6o8MDx/camp2.webp). TestFellowshipJournalReturn checks all nine homelands including rejected travel away from camp, stale commands and duplicate claims. The full campaign audit remains open.

## December 17 · Choosing a patient

With a healer in the party, Shift-click a portrait or use Shift-F1 through Shift-F3 to request a heal. In headless Chrome, [Rook’s portrait](proofs/expedition-mend-CCYvzI3i/heal1.webp) showed the shortcut. [Mend restored Rook from 16 to 25 HP](proofs/expedition-mend-CCYvzI3i/heal2.webp) while Alden stayed at 5 HP and kept control. [Shift-F1 healed Alden](proofs/expedition-mend-CCYvzI3i/heal3.webp) after the cooldown. [A plain click switched to Rook](proofs/expedition-mend-CCYvzI3i/heal4.webp). Server tests cover invalid requests, blocked sight, incoming health, switching control during a cast and choosing another wounded ally when the original patient recovers before impact. Group heals still reach all eligible allies. Touch keeps tap to control and hold to inspect.

## December 17 · Comparing reserve heroes

At camp, a reserve hero’s roster entry compares maximum health, power and armor with the active hero in that role. It also shows who will lead, the incoming hero’s equipment count and their party order mode. In headless Chrome, [Brin’s forecast](proofs/expedition-swaps-7v5bzYSD/swap3.webp) matched [the active Stonebreaker](proofs/expedition-swaps-7v5bzYSD/swap4.webp) at 39 HP, 5 power and 0 armor. [Alden’s forecast](proofs/expedition-swaps-7v5bzYSD/swap5.webp) matched [the returning Mill Warden](proofs/expedition-swaps-7v5bzYSD/swap6.webp) at 41 HP, 6 power and 4 armor.

TestReserveSwapPreview compared all six reserve heroes in a full party, including fitted equipment, automatic orders and saved boss profiles. Repeating a request for the current hero no longer refills health or mana. The targeted party, equipment, recruitment and profile tests and the headless Godot journal checks passed.

## December 17 · Where a new recruit went

After the final conversation, [Rook joins an open DPS slot](proofs/expedition-recruits-eha0YyV4/joined2.webp) and [View in roster opens his entry](proofs/expedition-recruits-eha0YyV4/joined3.webp). [Brin goes into reserve](proofs/expedition-recruits-eha0YyV4/reserve2.webp) because Alden is already tanking. The [roster shows Replace Alden](proofs/expedition-recruits-eha0YyV4/reserve3.webp) and leaves that decision to the player. The camp prompt remembers the latest new recruit until reviewed or dismissed.

Headless Chrome completed both homecomings, opened the intended roster entry and checked the lineup after closing it. TestRecruitCampReview covers reload, dismissal with a stale hero ID and replay. The headless Godot journal checks cover both placements and hiding the prompt away from camp.

## December 17 · Keeping a guardian agreement

A completed rescue previously reverted to combat when the player replayed a homeland and closed the guardian dialogue. Replays now default to the last resolution. Starting the retained trial locks that plan for this run. Changing the plan leaves the earned contract bonus intact until the encounter is resolved.

In headless Chrome, Alden [reviewed a previous combat choice](proofs/expedition-replay-VHXdUeiy/siltbell2.webp) and [switched to helping Siltbell](proofs/expedition-replay-VHXdUeiy/siltbell4.webp). Rook [reviewed the previous trial](proofs/expedition-replay-VHXdUeiy/tollman2.webp) and [chose to fight the Tollman](proofs/expedition-replay-VHXdUeiy/tollman4.webp). TestGuardianReplay covered all nine origins, including dismissal, a peaceful reload, a repeated rescue without extra XP and both directions of bonus replacement.

## December 17 · Distance from safety

The [solo recap](proofs/expedition-impact-lA9u8guU/solo1.webp) shows Alden 2.6 m inside the Belfry Queen’s ring. The [portrait touch recap](proofs/expedition-impact-lA9u8guU/party1.webp) shows the same cast hitting three guarded heroes at different distances. Each value measures the shortest distance to the circle’s edge at impact. Obstacles may require a longer escape. Basic attacks and older saves with no impact data retain the original recap.

Headless Chrome loaded isolated low-health saves from resolved casts. TestGraveyardImpactDepth checked shield state and distance across reload. TestGraveyardGuardianRetry forced a fatal opening hit for each of the nine solo guardians, reloaded while fallen, released at the graveyard, returned to the body and verified a fresh warning on re-engagement with the combat choice intact. The targeted graveyard, guardian and telegraph checks, data validation and balance simulation passed.

## December 17 · Revisiting decisions

Alden’s [optional pledge](proofs/expedition-choices-sQc2mi6V/optional1.webp) opens [Ada’s location and bearing](proofs/expedition-choices-sQc2mi6V/optional2.webp) without uncovering unexplored terrain or moving the character. Rook’s [nearby review button](proofs/expedition-choices-sQc2mi6V/guardian1.webp) reopened the [guardian decision](proofs/expedition-choices-sQc2mi6V/guardian2.webp). After [confirming the trial](proofs/expedition-choices-sQc2mi6V/guardian3.webp), the tracker [replaced the combat objective](proofs/expedition-choices-sQc2mi6V/guardian4.webp) and removed the choice button.

Headless Chrome recorded no use action for the map, one interaction for the review and one explicit reply to confirm. The headless Godot journal test also checks approaching a speaker between pressing and releasing the button.

## December 17 · Council deadlines

[Alden’s council](proofs/expedition-promises-X9Grx9Nm/millpledge1.webp) and [Rook’s council](proofs/expedition-promises-X9Grx9Nm/coalpledge3.webp) show the immediate material, follow-up task, possible payout, profession practice and future rescue allies before confirmation. Both choices paid once in separate browser runs with [Alden](proofs/expedition-promises-X9Grx9Nm/millpledge4.webp) and [Rook](proofs/expedition-promises-X9Grx9Nm/coalpledge4.webp). Leaving without a pledge keeps the decision open until fieldwork ends. The [journal](proofs/expedition-promises-X9Grx9Nm/deadline2.webp) names the speaker and the [interaction prompt](proofs/expedition-promises-X9Grx9Nm/deadline1.webp) warns that finishing skips the pledge.

Headless browser checks used isolated saves. TestChronicleChoices checked both previews for all nine origins, dismissal, confirmation, removal of the warning and reload. The targeted chronicle, pledge and trial tests, data validation and balance simulation passed.

## December 17 · Returning to a trial

The tracker offers [Start trial](proofs/expedition-resume-RKZt3bIR/mill1.webp) within reach. Escape leaves the [next move on the tracker](proofs/expedition-resume-RKZt3bIR/mill3.webp) and records it in the journal. Guided trials retain their mastery warning. Click again to [reopen the board](proofs/expedition-resume-RKZt3bIR/mill4.webp). After the last move Alden [earned three mastery and learned where the water went](proofs/expedition-resume-RKZt3bIR/mill5.webp). Kest’s [paused trail](proofs/expedition-resume-RKZt3bIR/nest3.webp) also [resumed at move two](proofs/expedition-resume-RKZt3bIR/nest4.webp).

Verified both boards in isolated Chromium sessions. TestTrialSolutions covers reload, close, resume and completion across eighteen starter trials. The control, dead end, guardian, opening and headless journal checks passed.

## December 17 · The first fight

The target panel identifies the specific enemy that advances the active origin story. A future patrol, a lookalike, an envoy receiving aid and a hidden objective get no such marker. Contracts using the same patrol slots show their own wave and its defeated count.

Inspected headless Chromium runs starting near each encounter. Kest [selected the wolf](proofs/expedition-targets-5YhyK10F/kest1.webp), [hit from range](proofs/expedition-targets-5YhyK10F/kest3.webp) and [learned the clutch was safe](proofs/expedition-targets-5YhyK10F/basket2.webp) with [loot still waiting](proofs/expedition-targets-5YhyK10F/basket3.webp). Alden [selected the bat](proofs/expedition-targets-5YhyK10F/alden1.webp), [closed to melee](proofs/expedition-targets-5YhyK10F/alden5.webp) and [found the cut rope](proofs/expedition-targets-5YhyK10F/rope2.webp). His later contract showed [two attackers](proofs/expedition-targets-5YhyK10F/wave1.webp), [a ground warning](proofs/expedition-targets-5YhyK10F/wave6.webp) and [one remaining](proofs/expedition-targets-5YhyK10F/second3.webp).

## December 17 · Finding the first clue

Seven openings start with objects and two with people. The first guide names the tracked target. An arrow follows its screen direction [before](proofs/expedition-openers-rB2wztRX/orbit1.webp) and [after turning the camera](proofs/expedition-openers-rB2wztRX/orbit2.webp). The second prompt waits until interaction is available and only suggests F when that target comes first. On portrait touch, [the arrow toward Elin](proofs/expedition-openers-rB2wztRX/elin1.webp) gives way to [the tap prompt](proofs/expedition-openers-rB2wztRX/elin2.webp) and [her offer](proofs/expedition-openers-rB2wztRX/elin3.webp).

Inspected isolated headless Chromium starts and ran field_journal_test.gd headlessly. Before adding the arrow, walked Kest to [the bracken](proofs/expedition-openers-rB2wztRX/kest1.webp), used F to [read the offer](proofs/expedition-openers-rB2wztRX/kest2.webp) and [accepted the hunt](proofs/expedition-openers-rB2wztRX/kest3.webp). Also accepted Elin’s offer on emulated touch. Native and physical tablet checks remain open.

## December 17 · Ned and Nell

[Linn at the quarry](proofs/expedition-voices-oiBbPpRi/linn1.webp) remembers [the net Alden brought](proofs/expedition-voices-oiBbPpRi/linn2.webp). [Elin at the bridge](proofs/expedition-voices-oiBbPpRi/elin1.webp) recalls [the mark on a pupil’s jar](proofs/expedition-voices-oiBbPpRi/elin2.webp). Linn recalls the Roll Call pilot, Tor the Salt Hospice pilot and Elin the Chain House pilot. The saved choice selects one of eighteen family stories. The completed journal credits the same pilot regardless of rescue order.

For Tor’s nettles, [the tracker](proofs/expedition-voices-oiBbPpRi/quay1.webp) and [Sunwash map](proofs/expedition-voices-oiBbPpRi/quay2.webp) point to a fixed hunting ground when hunting is the next step. Crossing and loot directions take precedence. Inspected three isolated Chromium saves. Targeted Ninth Lock, Homecoming, Steward, Wick and Vale salvage tests passed alongside data validation and balance simulation.

## December 17 · Picking up the rescue

After a false call the [tracker](proofs/expedition-roll-VPii9aMR/ink1.webp) names the ink moth and the [journal](proofs/expedition-roll-VPii9aMR/ink2.webp) records the rejected boat. Once the moth falls the [desk becomes available](proofs/expedition-roll-VPii9aMR/clerk1.webp) and the [clerk repeats the clue](proofs/expedition-roll-VPii9aMR/clerk2.webp) alongside the remaining choices. Leaving keeps the [crew count](proofs/expedition-roll-VPii9aMR/resume1.webp) and [unfinished task](proofs/expedition-roll-VPii9aMR/resume2.webp) visible at the lift.

Inspected three isolated Chromium saves. TestNinthRollCallRecovery covers two wrong answers, the correct answer, the pending handoff outside and reentry. The Ninth Lock, Homecoming and Steward tests, data validation and balance simulation passed.

## December 17 · The Steward collects

Scrip first stamps the [tank’s position](proofs/expedition-levy-SbZMuCnL/seal3.webp) with a [brass seal](proofs/expedition-levy-SbZMuCnL/seal5.webp). At 66% health he marks the [visible hero with the most mana](proofs/expedition-levy-SbZMuCnL/interest1.webp). Mira [escaped the siphon](proofs/expedition-levy-SbZMuCnL/interest6.webp) by leaving the marked ground. At 32% he [closes a chain around himself](proofs/expedition-levy-SbZMuCnL/debt3.webp). Alden stayed in range and [lost six mana](proofs/expedition-levy-SbZMuCnL/debt4.webp). Guarding prevents the drain, and Aftershock cannot collect twice.

Inspected three isolated headless Chromium runs starting at different health thresholds. Targeted combat tests, make validate-data, make balance-sim and headless Godot effect and audio routing checks passed. Native playback and listening remain open.

## December 17 · Choosing a pilot

Senn shows the crew each hero brings, the number of guards at the crossing, the pledged material and quantity, and the aid that weakens the Steward’s escort. The party can compare pilots or close the chart before confirming. The Roll Call riddle still takes a direct answer.

Inspected an isolated browser save at the Pilot House. Changed from [Alden](proofs/expedition-pilots-osFbFIWR/pilot2.webp) to [Rook](proofs/expedition-pilots-osFbFIWR/pilot3.webp) and confirmed with Enter. [Rook’s crew](proofs/expedition-pilots-osFbFIWR/pilot4.webp) earned two aid and faced two guards. The same starting save in portrait touch emulation let me [review](proofs/expedition-pilots-osFbFIWR/touch1.webp), [select Mira](proofs/expedition-pilots-osFbFIWR/touch2.webp) and [dispatch the gardeners](proofs/expedition-pilots-osFbFIWR/touch3.webp). Her crew earned zero aid and faced three guards. Verified one dispatch command and the corresponding captain, aid and living guards in each save.

Ninth Lock and Homecoming tests, headless field_dialogue_test.gd, make validate-data and make balance-sim passed. TestNinthPilotForecast also checked a roster swap, pledge change and save reload between selection and reward. Native and physical tablet review remain open.

## December 17 · The towline and the winch

A separated escort now gets a bearing to the infirmary barge itself. Once the boat reaches shore, any surviving Keel runner must be cleared at Stillwater. The winch distinguishes missing orders from companions walking to their plates. The countdown replaces the interaction prompt once the crew is in position.

Inspected a staged party of three in the browser. The [tracker](proofs/expedition-tow-CvTiOM09/barge1.webp) and [map](proofs/expedition-tow-CvTiOM09/barge2.webp) both showed the stranded barge 23 m north without revealing unexplored rooms. At the [interrupted winch](proofs/expedition-tow-CvTiOM09/winch1.webp), one press of F sent the crew to [both plates](proofs/expedition-tow-CvTiOM09/winch2.webp). The [timer](proofs/expedition-tow-CvTiOM09/winch3.webp) completed and [the crew returned](proofs/expedition-tow-CvTiOM09/winch4.webp). Ninth Lock and Homecoming tests, make validate-data, make balance-sim and headless atlas_test.gd passed. The atlas test used the staged imports because the source cache lacked ferry.svg’s imported texture. Native visuals remain open.

## December 17 · Water on the paddles

Elin’s wheel stays still until the first Queen victory. Older saves can restore it from the completed quest or a replay. The river continues to flow. The paddles, spray, ripples and nearby splashes resume together. Alden’s starting area has its own spindle.

Inspected matching browser saves by the same bridge with the [jammed wheel](proofs/expedition-wheel-cNCggZQW/jammed1.webp) [holding still](proofs/expedition-wheel-cNCggZQW/jammed2.webp) and the [restored wheel](proofs/expedition-wheel-cNCggZQW/turning1.webp) [turning](proofs/expedition-wheel-cNCggZQW/turning2.webp). TestMillRestoration, vault and boss credit tests passed. Ran field_water_test.gd at simulated 30, 60 and 120 Hz and field_audio_test.gd headlessly. Fixed a spray emitter leak exposed by the first audio run and repeated both tests cleanly. The sound was checked for position, bus, pitch and gain. Listening and native visual review remain open.

## December 17 · Fighting the Belfry Queen

At 65% health, Shattered Chime marks the farthest living party member in sight. At 28%, Final Toll closes around the Queen. The warning names the distant target, the circle stays where it was announced and the outcome replaces the warning. The diver’s replay still begins with its chosen verse.

On isolated browser saves with the boss set to half and one fifth health, inspected [Rook leaving the mark](proofs/expedition-queen-bzwlElVL/rook1.webp), [the clear](proofs/expedition-queen-bzwlElVL/rook4.webp), [Final Toll](proofs/expedition-queen-bzwlElVL/final1.webp) and [Alden taking the hit](proofs/expedition-queen-bzwlElVL/final3.webp). Both TestFieldCampaign and TestFieldCampaignRelaxed reached and defeated the Queen at level 7. Targeted Queen, Bell, Vault, BossHuntCredit and Reckoning tests passed, including solo play, cover, downed allies, interrupt and threshold changes during a cast. Ran make validate-data and make balance-sim. Native visuals remain unverified for this change.

## December 17 · Linn and the stolen lamp

After a [turn-in](proofs/expedition-linn-9LTinM30/linn1.webp), [Ask about it](proofs/expedition-linn-9LTinM30/linn2.webp) opens the [next offer](proofs/expedition-linn-9LTinM30/linn3.webp) when the speaker offers the single lead. Other destinations retain tracking. Checked both actions in scripts/quest_sheet_test.gd headlessly. Inspected a browser playthrough with an isolated save and verified the last command was reply:topic:bells. The next quest still requires explicit acceptance.

## December 17 · A chord of brass

The journal explains which corridor and side passage lead to the remaining bell in this save. Each bell has its own pitch, a swinging clapper and an explicit ring prompt. Repeat strikes leave progress intact. The second strike opens the eastern door and directs the party back to Miner Linn.

Inspected isolated browser saves with the guards cleared for [Dawn](proofs/expedition-chord-Knc1lQFs/dawn2.webp), [the next passage](proofs/expedition-chord-Knc1lQFs/dawn4.webp), [the corrected southern approach](proofs/expedition-chord-Knc1lQFs/south1.webp), [opening the door](proofs/expedition-chord-Knc1lQFs/south2.webp) and [turn-in directions](proofs/expedition-chord-Knc1lQFs/south4.webp). Targeted vault and bell tests covered layout changes, reverse order, repeat strikes, reload and exit. make validate-data, make balance-sim and headless Godot journal and audio checks passed. Pitch and routing were checked programmatically. Native visuals and listening remain unverified.

## December 17 · Dodging Rockfall

New Normal profiles now enable blast avoidance for all three roles. Existing saves keep their settings. In Party Orders, select the hero, choose Edit Normal, toggle Dodge blasts and save. The profile card reports [the old setting](proofs/expedition-rockfall-mUkSfX9i/orders2.webp) and [the change](proofs/expedition-rockfall-mUkSfX9i/orders4.webp).

In a separate browser replay with the new defaults, [Rockfall threatened both heroes](proofs/expedition-rockfall-mUkSfX9i/dodge1.webp). [Rook cleared the circle](proofs/expedition-rockfall-mUkSfX9i/dodge2.webp) with 1.17 seconds left. [Alden lost 19 HP and Rook stayed at 43](proofs/expedition-rockfall-mUkSfX9i/dodge3.webp). [Only Enter moved Alden into melee](proofs/expedition-rockfall-mUkSfX9i/dodge4.webp). TestNormalProfileRockfall checks the leader, held positions, disabled dodging and regrouping. Targeted profile, tactics and threat tests, make validate-data and make balance-sim passed. Native visual review remains open.

## December 17 · Return fire at Slate pass

At five metres a Copper Thief could kill Alden while Rook waited for a melee opener. A basic projectile that damages a surviving tank outside melee reach now generates threat for that tank against the attacker. The usual projected threat limit still controls companion attacks. No change to damage or pursuit.

In a level-four browser replay the thief [targeted Alden at 110 HP](proofs/expedition-defense-oSKXbDm7/range1.webp). Alden took nine damage and [Rook answered for sixteen](proofs/expedition-defense-oSKXbDm7/range2.webp). Alden only [closed to 2.1 m](proofs/expedition-defense-oSKXbDm7/range3.webp) after Enter. Leaving the pair unattended through Rockfall still caused a wipe in the server simulation. Profile tests, defensive threat boundaries, evidence regression and make balance-sim passed. Native inspection remains open.

## December 17 · Evidence on the ore road

The missing shift and The second toll now give the player a reason to search the thieves. Bring the foreman’s lamp for six more gold or the stolen seal for eight. Each item changes Linn’s dialogue and the ending in the journal. The original patrol counts and base rewards remain available. Claiming without the evidence clears only the quest item from its pile.

In the browser, [the lamp appeared alongside gold and a potion](proofs/expedition-evidence-wfGMZ09B/lamp1.webp). [Taking just the lamp](proofs/expedition-evidence-wfGMZ09B/lamp2.webp) left both behind. In a separate ready-to-claim save, [the journal showed the clue and total](proofs/expedition-evidence-wfGMZ09B/journal1.webp), [Linn recognized the lamp](proofs/expedition-evidence-wfGMZ09B/return2.webp) and [paid 34 gold](proofs/expedition-evidence-wfGMZ09B/return3.webp). TestPatrolEvidence checks both quests, direct pickup, loot all, skipping, payment and reloading. Targeted patrol and loot tests, headless journal, make validate-data and make balance-sim passed. Native inspection and a continuous browser run remain open. The first party wiped to a ranged thief while looting.

## December 17 · The cut cable

The Vale has sixteen new turn-in lines alongside Tess’s existing awning dialogue. Linn, Tess, Elin and Tor can point from four side quests into unfinished stories. A local question opens a conversation. A remote lead offers a pin. The player can leave, and existing campaign branches keep priority.

The isolated browser party had finished The night watch. [Linn examined the edge](proofs/expedition-threads-sGd2K0BY/linn1.webp), [matched the cut to the crew’s rope](proofs/expedition-threads-sGd2K0BY/linn2.webp) and [explained the two patrols](proofs/expedition-threads-sGd2K0BY/linn3.webp). Only [Accept quest](proofs/expedition-threads-sGd2K0BY/linn4.webp) started The missing shift. TestSmithStoryThreads checks all five campaign leads and the completed chain. Focused quest tests, make validate-data and make balance-sim passed. The remaining conversations and native presentation still need visual review.

## December 17 · A sharper edge

Alden can buy two iron ore and pay Linn for the work. With a trained companion in the party, the journal also offers a switch to the miner, then to a qualified smith once the supplies are ready. Nearby resource prompts offer the same choice of miner. The quest stays pinned and the player still needs to travel, gather and forge. Fallen heroes, reserves and heroes in combat are excluded.

In an isolated level-four browser save, [Alden saw both choices](proofs/expedition-trade-H42GjN0Q/switch1.webp). Clicking Switch to Rook changed the objective to [mining at Starfall Quarry](proofs/expedition-trade-H42GjN0Q/switch2.webp). Pressing F [beside the vein](proofs/expedition-trade-H42GjN0Q/switch7.webp) yielded [one ore and a Mining point](proofs/expedition-trade-H42GjN0Q/switch8.webp). TestQuestTradeHandoff supplies the second ore and checks forging and hand-in. The focused school, gathering, crafting and headless journal tests passed. Native visual inspection remains open.

## December 17 · The next quest after a reload

The save menu previously showed the first unfinished quest in the data file. At level four the adventure card suggested Warden Elin while the HUD sent Alden to Miner Linn. The server now picks the objective for both views. It accounts for pinned work, active stories, guide quests, rare hunts, town projects, turn-ins, level, campaign recommendations and expeditions. Hiding the HUD still leaves a useful reminder on the save card.

In isolated Chrome, [the journal](proofs/expedition-guidance-9kuwJb9G/menu1.webp) marked A sharper edge as Suggested and [the adventure card](proofs/expedition-guidance-9kuwJb9G/menu2.webp) named Miner Linn. I [pinned The Last Blue Hive](proofs/expedition-guidance-9kuwJb9G/pinned5.webp) and [checked the new card](proofs/expedition-guidance-9kuwJb9G/pinned6.webp). The first test harness waited for a gameplay frame while the menu was paused. A second run watched the menu response instead. After restarting from the saved copy, [the pin](proofs/expedition-guidance-9kuwJb9G/reopened1.webp) and [full ferry objective](proofs/expedition-guidance-9kuwJb9G/reopened3.webp) survived. Continue kept the quest unaccepted.

Godot headless field_journal_test.gd and the targeted shelf, guidance, independent company, guide, town, frontier, homeland hunt and campaign tests passed. Native menu inspection is outstanding.

## December 17 · Class changes at camp

Open Roster with R and select Classes on an active hero. If a change would add or remove a party member, the [class list](proofs/expedition-class-IJTyFl59/party1.webp) now flags it for review. The [preview](proofs/expedition-class-IJTyFl59/party2.webp) shows each role, the new leader, open slots and moves to reserve. Cancel or Escape [returns to the choices](proofs/expedition-class-IJTyFl59/party3.webp) without changing the party. The preview and the actual change use the same server rule.

In an isolated 1087×843 headless browser session, Rook led Alden and Mira with Brin in reserve. Switching Alden to Pine Hunter showed Brin taking point and Rook going to reserve. Escape sent no order. Confirming on a second attempt sent one order and produced the [expected party](proofs/expedition-class-IJTyFl59/party5.webp). The two-hero case with no replacement also left the tank slot open as shown.

TestClassPreview covers four lineups, including preserving an existing leader and adding a reserve without displacing anyone. Field class, roster, career and Recall checks passed, as did Godot headless field_class_picker_test.gd. In a 720×1280 headless browser with touch emulation, Manage party opened the roster. I [reviewed the change](proofs/expedition-guidance-9kuwJb9G/touch4.webp), canceled, then [confirmed it](proofs/expedition-guidance-9kuwJb9G/touch6.webp). Only the confirmation sent a class order. Native and physical tablet inspection remain open.

## December 17 · Recall across a handoff

A second-slot leader could start Recall, switch back to the first hero and leave an adventure that failed to reopen. The loader used the spell’s default role as a fixed slot. It now checks the party’s actual role assignments and accepts manual Recall from the hero who started it. While a companion finishes casting at camp, roster changes wait for that spell to resolve.

I reproduced this with the server from 45e7ef9a and a disposable Alden and Rook save. The old server rejected its own save with “invalid companion cast”. The patched server opened those same bytes through the normal adventure endpoint, completed Recall and returned both heroes to camp with Alden leading. No save conversion is required.

TestRecallHandoffResume passed with Mira and Rook. It also rejects a mismatched hero, automatic Recall and a wrong-role cast. TestRosterDuringPaidCast verified that Mira finishes her paid heal before Oren can replace her. The targeted handoff, wipe recovery, roster and difficulty tests passed.

## December 17 · Returning to a story

Press R at camp and pick a hero marked Resume. The [saved chapter and recap](proofs/expedition-checkpoint-DkXO3ix7/resume2.webp) distinguish an unfinished recruitment from a new story. I left Rook after the first coal, saved with Alden leading, then resumed through the roster in a fresh headless browser. [The cinderling objective](proofs/expedition-checkpoint-DkXO3ix7/resume3.webp) was still active. Resume returns to the homeland entrance with the chapter intact. Native visuals and touch remain unchecked.

Before the fix, both of Brin’s delivery routes allowed a trip to camp and back with an active parcel. Leaving now sends time-sensitive cargo back to the previous stop just like pausing. An ordinary save keeps the timer. Earned rewards remain available.

The Godot headless field_class_picker_test.gd check passed. TestStoryCheckpointRoster checked the first chapter across all nine heroes. TestFellowshipRoutes passed 18 routes including leaving both of Brin’s timed deliveries, entering Rook’s story, reloading at camp, collecting fresh cargo and completing the routes. TestFellowshipClaimDuringReturn, TestGuidePinResume and TestFellowshipSaveValidation also passed.

## December 17 · Party attackers

Party portraits count enemies actively targeting each hero, including those outside the current selection. Hover or hold a portrait for names. The server excludes enemies that are stunned, returning or committed to a ground attack. A movement warning still takes precedence during a dodge.

In an isolated browser save at Lantern Ruins, a Moss Jelly and a Briar Wolf [both targeted Rook](proofs/expedition-pressure-QCUdBuKs/incoming1.webp). When Alden drew the jelly away, [the counts split and the open tooltip showed only the wolf](proofs/expedition-pressure-QCUdBuKs/incoming3.webp). After [F2 handed control to Rook](proofs/expedition-pressure-QCUdBuKs/incoming4.webp), the tooltip switched to her active orders without moving the mouse.

Godot headless field_resume_test.gd passed, as did TestEnemyVictimSnapshot, TestFrontlineFallback, TestMobileFiringLane and TestAutoRecruitBossHandoff. Native visuals and touch inspection remain unchecked.

## December 17 · Story object clicks

The ember jar sits behind its interaction point. A mouse click on its body used to send Rook onto the jar. Story objects now use the bounds of their placed mesh, including terrain height and rotation, with extra tolerance on touch screens. The bounds clear when the homeland unloads. Quest actions still require the player to be nearby.

In an isolated browser save I repeated the original click at 921,442. Rook [stayed five metres away](proofs/expedition-jar-Pmd9yUTS/jar3.webp). I clicked the ground [beside the jar](proofs/expedition-jar-Pmd9yUTS/jar4.webp), then clicked its left side at 625,425 to [open the offer](proofs/expedition-jar-Pmd9yUTS/jar5.webp). After reloading in a 720 × 1280 touch browser, I [tapped the jar](proofs/expedition-jar-Pmd9yUTS/touch1.webp) at 480,671 and [received the same offer](proofs/expedition-jar-Pmd9yUTS/touch2.webp). Both sessions sent one local interaction and left acceptance to the player.

Godot headless field_pick_test.gd and field_quest_hosts_test.gd passed, including three camera angles and 13 quest hosts. Native visuals and physical tablet input remain unchecked.

## December 17 · First companion orders

When a solo hero gains a second active party member, both heroes start with automatic orders unless they already have a preset or a profile. The player keeps control of the leader. A third hero inherits Auto from a fully automatic party. Recruiting a reserve leaves the active party alone. Existing parties keep their orders and can enable Auto for all with Shift+T.

I resumed the isolated Alden save, [selected Rook](proofs/expedition-recruit-OImNUL3Y/recruit1.webp), entered [Ashfall Orchard](proofs/expedition-recruit-OImNUL3Y/recruit3.webp) and [accepted the ember jar quest](proofs/expedition-recruit-OImNUL3Y/recruit7.webp). The [second coal clue](proofs/expedition-recruit-OImNUL3Y/recruit8.webp) led to the first fight. The campaign harness played through to the nursery stone. In headless Chrome I [turned in Rook’s story](proofs/expedition-recruit-OImNUL3Y/party1.webp), checked [Rook on Auto](proofs/expedition-recruit-OImNUL3Y/party2.webp), pressed [F2 to lead with Rook](proofs/expedition-recruit-OImNUL3Y/party3.webp) and opened [Party orders with T](proofs/expedition-recruit-OImNUL3Y/party4.webp). Native visuals remain unchecked.

KITHLANDS_CAREERS=1 go test ./cmd/mill_preview -run '^TestRecruitAcrossCareers$' -count=1 -v passed all 38 combinations, with 25 active joins and 13 reserves. Targeted tests verified Mend after reload, third-member inheritance, leadership changes, explicit Manual and Boss orders, and reserve recruitment. The balance simulation passed.

## December 17 · Pledge consequences

Both wrong answers on each of the 18 pledge routes now have their own consequence. The repair mark records the answer. Older saves with a pending repair retain the objective without guessing what the player chose. The journal records the mistake, the repair and the outcome between the guardian and the return to the main story.

I used campaign movement and local interactions between headless browser sessions on a separate Alden save. I traced the pipe, collected Elin’s clue and chose the red key at [Ada’s hearing](proofs/expedition-cistern-QAwOrdZM/key1.webp). [The drain opened](proofs/expedition-cistern-QAwOrdZM/key2.webp) and [the journal](proofs/expedition-cistern-QAwOrdZM/key3.webp) sent me to prime the cistern. After reloading I [earned the wedge and two Blacksmithing points](proofs/expedition-cistern-QAwOrdZM/pump1.webp). [The repair](proofs/expedition-cistern-QAwOrdZM/pump3.webp) stayed in the journal. [Ringing the bell](proofs/expedition-cistern-QAwOrdZM/bell1.webp) revealed who cut the rope and became [the newest entry](proofs/expedition-cistern-QAwOrdZM/bell3.webp). The [turn-in preview](proofs/expedition-cistern-QAwOrdZM/cart1.webp) matched [the actual payout at camp](proofs/expedition-cistern-QAwOrdZM/cart2.webp) of 12 XP, 10 gold and a rare ring. The next prompt offered recruitment.

Targeted pledge, journal and chronicle tests passed, including save reload and all 36 mistakes. Data validation and the balance simulation passed. Native visuals remain unchecked.

## December 17 · Town hall routes

The original full suite failed TestTownProjects in all nine homelands. The tracker assumed the last waypoint was under the host’s feet. It now recognizes the conversation stop as well. When the project is tracked and the resident would otherwise be the default interaction, F opens the assignment. The town project, story host spacing and detour host tests passed across all nine origins.

In a separate headless browser party fixture I sent the hall coordinates as a ground movement command. The tracker kept Ferryman Ivo visible [on approach](proofs/expedition-hall-q1VjtGeh/hall1.webp) and [on arrival](proofs/expedition-hall-q1VjtGeh/hall2.webp). F opened [Rook’s assignment](proofs/expedition-hall-q1VjtGeh/hall3.webp). I clicked [Talk to Ferryman Ivo](proofs/expedition-hall-q1VjtGeh/hall4.webp), left the riddle, pressed F again and selected the ferry signal. [Rook earned eight mastery](proofs/expedition-hall-q1VjtGeh/hall5.webp) and the project prompt cleared.

I also resumed Alden’s aid choice in a separate save and played [the shallow channel](proofs/expedition-hall-q1VjtGeh/channel2.webp) without a guide. [The rescue](proofs/expedition-hall-q1VjtGeh/channel5.webp) awarded 13 XP and five mastery, unlocking Daze at level three. [The journal](proofs/expedition-hall-q1VjtGeh/channel6.webp) pointed to the cistern pipe and recorded Siltbell’s contract aid. Native visuals remain unchecked.

## December 17 · Guardian rewards

The guardian choice now shows the XP each route offers alongside the standing contract benefits. Combat previews include available rested XP. The trial bonus accounts for the remaining mastery limit after rescue training.

In an isolated headless browser save, Alden followed the bell wire from a trout to [Ada’s chart](proofs/expedition-chart-U2fXBR9e/chart2.webp). It offered 13 XP and five extra mastery for solving the channel unaided, or 10 XP and loot for fighting. I selected the channel, clicked Confirm trial and verified [the oak stop instructions](proofs/expedition-chart-U2fXBR9e/chart6.webp) and the saved aid choice. Guardian, rested XP, training and trial tests passed. Native visuals remain unchecked.

## December 17 · Story so far

Press J, select the active hero story and open Story so far. The server reconstructs notes from completed steps, the selected pledge, guardian outcome and discovered evidence. Players can read the newest entry first and return to the objective without changing the tracked destination. No new save fields are needed.

I used the campaign controls to reach the tower from the millstone save. In a separate headless Chrome session the [floodgate entry](proofs/expedition-weir-SNoClLCg/watch2.webp) showed the marked key. Raising the [distress flags](proofs/expedition-weir-SNoClLCg/watch6.webp) earned five mastery. [Ada’s explanation](proofs/expedition-weir-SNoClLCg/watch9.webp) linked the cut rope and the trapped millers. I chose the cistern, then checked [the next objective](proofs/expedition-weir-SNoClLCg/watch13.webp) and [the recorded pledge](proofs/expedition-weir-SNoClLCg/watch14.webp). The player save was untouched by the choice.

TestStoryNotes passed all nine origins and both pledge routes. TestGuardianAgreements, TestChronicleChoices, TestPledgeRecovery, TestPledgeReload, TestEarlyStoryPatrol, TestTrialSolutions, make validate-data, the headless satchel.gd compile check and field_journal_test.gd passed. The browser test caught a type inference error in an earlier export. The corrected build completed the route without script errors. Native rendering remains unchecked.

## December 17 · Trial guidance and recovery

G or the guide button now asks before the first move that would forfeit mastery. Escape dismisses that prompt. Already guided trials and practice with no remaining mastery award still allow direct help. The server checks routes in push, trail and pouring trials on input and reload. A dead end prompts Undo or Reset without spending mastery.

I continued the Mill Bat save to the millstone in isolated Chrome. G showed [the three-point cost](proofs/expedition-trials-BG7Ay4Rq/mill2.webp). Escape followed by 1, 2, 2, 4 [earned all three points and revealed the floodgate](proofs/expedition-trials-BG7Ay4Rq/mill5.webp). A separate Brin fixture used 1, 1, 2, 3 to [trap the trolley](proofs/expedition-trials-BG7Ay4Rq/cart3.webp). I clicked Undo, then clicked Guide and Confirm for [one guided move](proofs/expedition-trials-BG7Ay4Rq/cart6.webp).

TestTrialSolutions passed both trials for every homeland. TestTrappedTrolley verified save, reload and recovery. TestTrialControls and the headless Godot field_trial_input_test.gd passed. Native rendering remains unchecked.

## December 17 · The first fight

After the bakery errand the campaign walked Alden to the exact coordinates of Warden Elin. Story characters now use the same approach spacing as errand hosts, with the world’s NPC prop distinguishing people from objects. The same route now ends [1.65 metres from Elin](proofs/expedition-elin-RWRIwMk1/start.webp).

In headless Chrome, clicking Elin opened [The First Watch](proofs/expedition-elin-RWRIwMk1/step1.webp). After accepting, I crossed the bridge, selected the bat with Tab, approached with Enter and used Riposte. The [frayed rope clue](proofs/expedition-elin-RWRIwMk1/step11.webp) appeared with 9 XP and the loot prompt. The tracker pointed to the millstone. Clicking the sparkling bat [opened its inventory](proofs/expedition-elin-RWRIwMk1/step13.webp). Loot all [confirmed 6 gold and a Stonecut edge](proofs/expedition-elin-RWRIwMk1/step15.webp).

TestStoryHostSpacing, TestEarlyStoryPatrol, TestStarterInspection, TestDetourHostMovement, TestDetourHostApproach, TestDetourHostConversation and TestFounderOrigins passed. The patrol test verifies that story feedback respects hidden objectives. The origin test covers all 38 starting combinations.

## December 17 · From the quay to the mill

Each of the nine starter hosts now connects a completed errand to the opening story if the hero has yet to start it. Kit used the last flour for the deliveries, so he asks Alden to check on Elin’s wheel. The extra line disappears after the opening step and stays out of completed origins and visits. It leaves movement, quest acceptance and rewards alone.

In isolated Chrome, [Kit’s turn-in](proofs/expedition-lead-iYiQk0Ss/kit3.webp) led to [The First Watch](proofs/expedition-lead-iYiQk0Ss/kit5.webp). The [completed journal](proofs/expedition-lead-iYiQk0Ss/kit7.webp) kept the lead alongside the delivery outcomes. TestDetourHostConversation checks conversation and journal text before and after the first step and with a completion mark. It passed across all nine hosts after accounting for survey records above the dialogue and delivery records below. TestHomelandVisitReplay, TestVeteranOpeningReward, TestStarterInspection, TestDetourCampaign, TestDetourFounders and make validate-data passed.

## December 17 · Kit’s reward choice

Kit’s new gloves favor defense. On a fresh Weirguard, the [choice](proofs/expedition-kit-ssSrKmeu/reward2.webp) gives +1 power and +3 armor for gloves or +2 of each for boots. Selecting gloves and completing the quest in headless Chrome brought up [the Kingfisher receipt](proofs/expedition-kit-ssSrKmeu/reward4.webp). Existing items keep their original stats.

TestErrandGearAcrossCareers now checks both comparisons on each of nine errands for all 38 starting combinations. It passed along with TestDetourCampaign, TestDetourFounders, TestDetourGearLocation, TestDetourHistoricalRewards, TestReadyQuestGearPreview, TestKeepsakeReceiptBags, make validate-data and make balance-sim.

## December 17 · Room to talk

The bakery campaign previously stopped on Kit’s coordinates. Clicking the ground at a host’s feet now uses the same approach as talking. Walking toward a host leaves room to move around them. Old saves can still move out. TestDetourHostMovement reproduced both failures before the fix. It and TestDetourHostApproach passed for all nine hosts, along with 18 campaign routes and 38 founder runs.

In isolated headless Chrome, clicking Kit from five metres away prompted Alden to move closer. Walking back with W showed [Talk to Kit](proofs/expedition-quay-D8yMZLBW/kit6.webp). Clicking his torso then opened [the turn-in](proofs/expedition-quay-D8yMZLBW/kit8.webp). The two Weirguard rewards showed identical stat gains.

## December 17 · Returning to Kit

Completed starter errands resolve their reward by its original item ID on each visit. Kit’s [receipt](proofs/expedition-errand-eYuw0cWD/receipt.webp) opened [the awarded gauntlets](proofs/expedition-errand-eYuw0cWD/inspect.webp) in the equipment panel. After a separate Equip click, returning to Kit showed [Worn by Alden](proofs/expedition-errand-eYuw0cWD/worn.webp). If the item has left inventory, the receipt retains its history without opening a same-name substitute.

TestDetourCampaign passed all 18 choices with save and reload. TestDetourGearLocation checks moving, wearing and removing a reward alongside a duplicate. TestDetourHistoricalRewards, TestReadyQuestGearPreview and TestKeepsakeReceiptBags passed. The isolated Chrome save was made by walking the bakery errand in the campaign test. Its final position overlapped Kit, so inspect the approach separately from the reward flow.

## December 17 · From reward to equipment

NPC quest receipts for a single gear award now identify the actual destination, including overflow. Inspect gear opens the awarded item by ID. The player can still leave, choose a follow-up or inspect the item before deciding whether to equip it.

In an isolated 1087×843 Chrome run, Tess’s [receipt](proofs/expedition-inspect-ebGa9VyS/receipt.webp) opened the [Supper Token of the Minnow in the company bag](proofs/expedition-inspect-ebGa9VyS/inspect.webp). Only the separate Equip click put it in [Alden’s trinket slot](proofs/expedition-inspect-ebGa9VyS/worn.webp). Power rose from 6 to 13 and armor from 4 to 6.

The headless quest_sheet_test.gd passed. Go coverage includes TestReadyQuestGearPreview and TestKeepsakeReceiptBags for ordinary routing, a low-level recipient, an eligible personal pack, a full company bag and overflow when a spare already occupies that slot.

## December 17 · Comparing keepsakes

Each companion finale shows both possible stat changes in the [journal](proofs/expedition-keepsakes-yGFJLHxT/journal.webp) before the player talks to the quest giver. Comparisons use the recipient’s equipped gear, including set changes. In headless Chrome at 1087×843, [Tess’s turn-in](proofs/expedition-keepsakes-yGFJLHxT/offer.webp) showed the same two options. Selecting Minnow and confirming produced [the token and the well ending](proofs/expedition-keepsakes-yGFJLHxT/receipt.webp).

The headless field_journal_test.gd and targeted Go reward, keepsake and memory branch tests passed. TestKeepsakeJournalComparison checks a different leader, an identical equipped charm, removing that charm and preserving the gear serial. Random rewards keep their existing preview.

## December 17 · A clue that carries through

The opening investigation now supplies the clue for the next chapter and a detail in the ending for each of the nine companions. In Wire in the reeds, Tess follows a [stain to a pipe](proofs/expedition-threads-CixB12QP/well.webp) or matches [wire from a trout to a net](proofs/expedition-threads-CixB12QP/net.webp). The two leads converge on the same Copper Thieves. At supper, Alden sees either a clean sprig of sage or fry swimming through the sluice. Existing completion marks determine the branch. Objectives, rewards and save format are unchanged.

TestMemoryBranches checks both routes per companion in the NPC offer, turn-in and reserve journal. The memory suite and make validate-data passed. In 1087×843 headless Chrome, two isolated saves showed the different clues. Scrolling the [well route](proofs/expedition-threads-CixB12QP/history.webp) revealed the full objective and the link to Water on credit.

## December 17 · Hunting for supplies

Alden can recover wild sage without learning Herbalism. At Barley ford the [fallen jelly](proofs/expedition-foraging-77jLe1uu/step1.webp) holds the first sprig until the player collects it. Pressing Y with Auto Loot on produced [one receipt and a seven-second countdown](proofs/expedition-foraging-77jLe1uu/step3.webp). The tracker reached [one second](proofs/expedition-foraging-77jLe1uu/step7.webp) with the party still at the ford. Inspected at 1087×843 in headless Chrome with an isolated save.

If all eligible enemies are dead, accepting a companion supply quest or collecting a reserved drop caps the earliest return at the existing nine-second patrol interval. Two ordinary 42-second waits between three jellies now total at most 18 seconds after prompt collection. The final pickup, trained gathering routes, unclaimed supplies and live alternatives leave normal timers alone.

TestSupplyHuntReturns covers early kills, gold-only looting, three separate pickups, the well inspection and return to Tess. TestSupplyHuntAlternatives covers two patrols and a trained gatherer. Both passed alongside TestCompanionSupplyJournal, TestGathererRecovery, TestPatrolRelief, TestMemoryDeliverySalvage, TestPinnedSupply and make balance-sim.

## December 17 · When the purse runs short

At Bram’s counter, Alden has one of three sage and no gold. The [field tracker](proofs/expedition-sage-AHbc2qRm/step1.webp) and [pinned journal](proofs/expedition-sage-AHbc2qRm/step3.webp) both direct him to Moss Jellies at Barley ford. The merchant remains available. For companion supplies with a hunting alternative, the shop takes priority nearby only when the player can afford the remaining quantity. Existing drops still take precedence.

TestCompanionSupplyJournal reproduced the zero-gold failure before the fix and now passes through purchases, inspection, reload and hand-in. TestCompanionMarketAlternatives checks each remaining quantity for untrained companions’ recoverable supplies, including the exact price when stocked. Supply, salvage and commission tests passed. Inspected the 1087×843 headless Chrome run with an isolated save.

## December 17 · Companion skills

The [field tip](proofs/expedition-onboard-CwrSSmI1/start.webp) explains what Auto does. Press T for [party orders](proofs/expedition-onboard-CwrSSmI1/step2.webp). A healer on [Manual](proofs/expedition-onboard-CwrSSmI1/step4.webp) still gives basic heals. Select the healer and choose Enable Auto to let them use class skills while you keep leading.

The headless party_lesson_test.gd passed. In an isolated 1087×843 Chrome session, enabling Auto for Mira left [Rook on Manual and Alden in control](proofs/expedition-onboard-CwrSSmI1/step6.webp). No combat rules or save changes.

## December 17 · Auto orders after recruitment

A party of two or more with every hero on Auto gives an unconfigured arrival that role’s own Normal and Boss settings. This applies when a recruit joins, a reserve replaces a party member or a class change reorganizes the team. An explicit Manual preset counts as a saved choice. Mixed parties keep their existing behavior.

With the level-six test party, `KITHLANDS_CONTROL_PRESSURE=1 go test -p 1 ./cmd/mill_preview -run '^TestControlPressure$/^hunt$/^(auto|assisted|manual|passive)$' -count=1 -v` from server covered 36 runs. With the leader using basics, Auto companions cleared nine hunts without a down. With everyone using basics six runs wiped. These results depend on the party and formation.

TestAutoProfileRecruitment, TestAutoRecruitBossHandoff and TestAutoRecruitmentRespectsManualOrders cover new and returning heroes, class changes, saves, engagement and disengagement. A disposable browser save replaced Mira with Fenn in an Auto party before engaging Chainbreaker. [The portraits](proofs/expedition-takeover-SdebFqw4/portraits.webp) show Brin leading, [Fenn taking control](proofs/expedition-takeover-SdebFqw4/healer.webp) with F3 and Brin leading after F1 and the kill.

## December 17 · Countering homeland rares

Eight optional level-five hunts now deal more damage when a marked strike connects. Glassjaw and Bog Lantern repeat their first special more often. Chainbreaker opens with a shorter warning and changes attacks at 48% health. The Egg Taker already took the exposed level-six party down to 6% and keeps its original attacks. Ordinary enemies, hero stats, XP and hunt levels are unchanged.

Run `cd server && KITHLANDS_HUNT_MATRIX=1 go test -p 1 ./cmd/mill_preview -run '^Test(RareHuntPressure|TravelForRareHunts|HomelandQuarries)$' -v -count=1`. The matrix starts at camp with the required ingredients and a three-person company, makes the lure, travels, fights and retrieves the trophy. It compares the same lineup with timely counters, slower decisions and no manual Daze or Bulwark. The 54 runs at levels five and six had no fallen heroes. Median lowest individual health along the route was 78%, 77.5% and 22.5% respectively. The 15 percentage point minimum improvement is a regression threshold for this scripted party. Other lineups and human reaction times still need review.

An isolated browser run started near Chainbreaker with Brin, Rook and Mira at level five. The party used Daze, [guarded the second phase](proofs/expedition-chain-b9969lHg/step4.webp), faced [Hoist collapse](proofs/expedition-chain-b9969lHg/step5.webp) and [left the trophy on the body](proofs/expedition-chain-b9969lHg/step8.webp). Shared data validation and the general balance simulator passed.

## December 17 · Returning for a trophy

Paid hunts and uncollected trophies appear in [Journal → Active](proofs/expedition-quarry-glrEFgNv/step1.webp) outside their homeland. At camp or an inn, Travel & track returns the party to the gate and pins the selected hunt or errand. View homeland still opens the roster. [The arrival](proofs/expedition-quarry-glrEFgNv/step2.webp) identifies the missing trophy. [The map](proofs/expedition-quarry-glrEFgNv/step3.webp) gives a bearing without revealing unexplored ground.

TestHomelandQuarries checked all nine paid and defeated hunts, the original drop position, no repeat charge, manual pickup and rejection of stale requests. TestHomelandVisit checked selected errands and invalid destinations. The browser run loaded a disposable save after Miller’s Ghost fell. The only command was the requested trip. Godot journal checks passed headlessly.

## December 17 · Returning to unfinished errands

Accepted errands in unlocked homelands stay in [Journal → Active](proofs/expedition-errands-0joLaCkC/step1.webp) after departure. View homeland opens the [corresponding roster entry](proofs/expedition-errands-0joLaCkC/step2.webp). Choose Visit homeland at camp or an inn to travel. The [arrival screen](proofs/expedition-errands-0joLaCkC/step3.webp) recalls the pinned errand and its next objective. The Vale pin stays saved.

TestHomelandVisit checked acceptance, departure, reload and return in all nine homelands. The first browser pass showed East wheat from camp and West wheat at the gate. The preview now measures from the arrival point. The repeat run with Alden, Rook and Mira showed West wheat throughout and sent only one travel command. The headless journal test checked that reading an errand leaves the campaign list unchanged.

## December 17 · Island deliveries and unfinished work

Kit’s journal lists the islands still waiting, the provisions left after baking and the families already fed. Oren’s route names the trees still asleep. Mira’s route records the next brush or collection step at each unfinished bloom. All three keep the written outcome of each completed stop using existing save marks.

The [browser journal](proofs/expedition-quay-gIdQ9hhv/journal.webp) resumed a disposable mid-delivery save after Little Lock. At 1087 × 843 the two pending stops, cargo, remaining flour, night watch and pin notice fit together. Server tests checked loaded baskets, partial bloom work, awakened trees, reloads, historical rewards and quest levels. The headless Godot journal test passed.

## December 17 · Pickup history after reconnecting

The company save keeps one receipt. If a chest or corpse pickup succeeds before the browser disconnects, press B and choose Last loot to review it. Older saves start with no history. The receipt does not grant items or play a pickup on login.

A disposable browser save resumed after an abbey chest pickup. [Bags](proofs/expedition-receipt-EspdzwRI/step1.webp) showed 18 gold and one rare sword. [Last loot](proofs/expedition-receipt-EspdzwRI/step2.webp) showed the same gold and Stonecut edge of the Fox without sending another action. Headless Godot checked switching companies. Server tests checked chest and corpse reloads, full bags, duplicate requests and paid quests.

## December 17 · From a homeland to a personal quest

Alden’s offer had lost both the reason Tess needed sage and the quantity when the journal substituted monster loot directions. All 18 openings now check the authored premise, original task, investigation and correct contact before acceptance. The active roster opens the current branch in Bonds without taking the quest, moving or replacing a pin. Replay remains separate. Reserve chapters link to their predecessors and paused successors.

From server, go test -p 1 ./cmd/mill_preview -run '^Test(Memory|QuestSuppl|SoloFishing|SoloAbbey|FieldQuest)' -count=1 passed. Headless field_journal_test.gd and Web export passed. Inspected [Alden’s roster](proofs/expedition-bond-leads-22pJvTvV/camp2.webp) and [Water on credit](proofs/expedition-bond-leads-22pJvTvV/camp3.webp) in Chrome at 1087×843 with A bell beneath the river pinned. A reserve run logged a transport reset. A clean repeat followed the [previous ending](proofs/expedition-bond-leads-22pJvTvV/away1.webp) to the [paused hunt](proofs/expedition-bond-leads-22pJvTvV/away2.webp), then [swapped Alden back](proofs/expedition-bond-leads-22pJvTvV/away5.webp) and [reopened the hunt](proofs/expedition-bond-leads-22pJvTvV/away6.webp) at 1 of 5.

## December 17 · Overlapping casts and guard

Automatic tanks previously stopped the earliest reachable cast even if a shield covered it and another cast threatened an unprotected ally. Both expiry and personal guard failed TestProfileInterruptCoverage before the fix. The tank now stops the earliest exposed attack first and otherwise stops the earliest covered attack. A guarded hero at risk of falling still counts as exposed. The estimate uses the announced phase and a conservative damage ceiling before armor. Movement and healing can still change outcomes. Explicit manual commands retain the selected target.

From server, go test -p 1 ./cmd/mill_preview -run '^Test(InterruptAnnouncedPhase|VesperRelease|ProfileInterrupt|GuardianProfilePriority|Bulwark|TacticsStaggered|SentinelCovers|CounterChannel|WildfireCounter|TempestPressure)' -count=1 passed. Eight coverage cases include a manual cast, a distant caster and a mixed group. Two run the remaining attack to impact. TestInterruptAnnouncedPhase checks Briar circle during the transition into Wildfire. The make balance-sim smoke check passed.

KITHLANDS_FOUNDER_PRESSURE=1 go test -p 1 ./cmd/mill_preview -timeout=12m -v -run '^Test(FounderPressure|ThirdLevelPressure)$' -count=1 compared 38 race and class combinations in 380 solo fights. All cleared their first single enemy. Basic attacks alone won 19 of 38 doubled and 6 of 38 tripled encounters. Adding the first skill won 31 and 21 respectively. Those extra enemies were test duplicates. At level 3, all 38 beat the wolf with skill use and none beat it with basic attacks alone. All beat the jelly in either mode. This comparison used fixed starting gear and scripted inputs without tuning enemy stats.

## December 17 · Pursuit during a handoff

A healer posted 10 m behind the tank could take control while a foe was 1.5 m in front of the tank. The old chase check restored all 900 HP and cleared the cast on the next tick. TestPursuitHandoff reproduced the reset before the fix. The same test now preserves damage, spends 0.1 s of the 1.5 s windup and resolves the hit against the stationary tank. TestPursuitBoundaries checks active and idle posts, walls, fallen heroes and the 14 m patrol limit.

From server, go test -p 1 ./cmd/mill_preview -run '^Test(PursuitHandoff|GuardPostThreat|FieldLeashAndDefeat|FieldVaultPacks|CombatPosition|Profile|Focus|FieldBelfryBalance|FieldTelegraphDodge|WildPursuit|FieldTalent)' -count=1 and go test -p 1 ./cmd/mill_preview -run '^Test(Pursuit|Enemy|GuardPost|FieldLeash)' -count=1 passed. The level 8 Belfry party won in 43.6 seconds with active commands. Without them it reset in phase two. The parallel make balance-sim smoke check passed.

## December 17 · Companion stories in reserve

Journal → Bonds retains accepted chapters for absent heroes. Paused entries show the objective, count and a link to that hero’s roster card. Finished chapters keep the ending and recorded reward in Bonds and Done. Reserve entries stay outside the active quest list, so they cannot claim rewards, appear on the map or replace an active objective.

From server, go test -p 1 ./cmd/mill_preview -run '^TestMemory' -count=1 passed, including TestMemoryReserveHistory for swaps and kill credit. The staged Godot headless field_journal_test.gd passed. Inspected the saved party in headless Chrome at 1087×843. [Paused at 1 of 5](proofs/expedition-bonds-NsHQl4gN/step2.webp), [previous ending and reward](proofs/expedition-bonds-NsHQl4gN/step3.webp), [roster link](proofs/expedition-bonds-NsHQl4gN/step4.webp), [resumed patrol and pin](proofs/expedition-bonds-NsHQl4gN/step6.webp).

## December 17 · Hero endings at camp

The recruitment notice used to replace the last line of a hero’s story. The ending now precedes the placement and reward at camp. Roster → Hero stories shows the chapter title and ending for completed heroes, including reserves. Existing completion marks supply the history without a save migration.

From server, go test -p 1 ./cmd/mill_preview -run 'Test(OriginsAsFirstUnlock|ReserveHomecomingTraining|RecruitOpenRole|OriginHomecomingRequiresLocalConfirmation)$' -count=1 passed. All nine origins check for spoilers, completion and persistence after reload. Inspected [Brin’s camp return](proofs/expedition-endings-WZyeQjM4/step2.webp) and [reserve story](proofs/expedition-endings-WZyeQjM4/step4.webp) in headless Chrome at 1087×843. The temporary roster footer truncates long reward names. The camp notice and item card show the full roll.

## December 17 · Party recruitment and story returns

Leaving a solo story used to fill open slots from the entire reserve. In the regression case, Brin took Kest’s earned DPS slot. Returning now restores the previous party and only assigns a newly earned hero to an open role. Replays preserve deliberate reserve choices. The camp guide stays available until the party grows or the player dismisses it.

KITHLANDS_CAREERS=1 go test -p 1 -timeout=25m -v ./cmd/mill_preview -run '^TestRecruitAcrossCareers$' -count=1 passed 38 recruitment and reload cases, including 13 reserve placements. Focused story, save recovery, guide and roster tests, make balance-sim and the headless field_class_picker_test.gd passed.

Browser playthrough with an isolated save at 1087×843. [Brin’s turn-in](proofs/expedition-recruits-CHQlBhjt/step1.webp), [camp result](proofs/expedition-recruits-CHQlBhjt/step2.webp), [open role](proofs/expedition-recruits-CHQlBhjt/step3.webp), [Kest’s choices](proofs/expedition-recruits-CHQlBhjt/step4.webp), [Ironbound reserve](proofs/expedition-recruits-CHQlBhjt/step5.webp), [Fen Druid healer](proofs/expedition-recruits-CHQlBhjt/step6.webp).

## December 17 · Social animation backlog

Party orders currently triggers Bow and Cheer for living party members outside combat. The slash key currently opens the Field guide. Section 5 of the goal now tracks individual slash commands, starting with /sit and /laugh, and the guide shortcut change needed to support them.

## December 17 · Looking ahead over a jump

[Riverfolk Bay](proofs/expedition-gaze-pykE4NE8/bay.webp) before and after, left to right. [Cragborn Ram](proofs/expedition-gaze-pykE4NE8/ram.webp) before and after, top to bottom. The standing jumps used the same side camera and capture delays in headless Chrome. Browser frames differ in jump phase. Compare the [running jump angles](proofs/expedition-gaze-pykE4NE8/pitch.csv) for synchronized motion. The head angle measures the head bone relative to vertical, not the pupils.

At 60 Hz Brin’s head tilted 24.53° at the peak of the nod. It now reaches 7.03° and the torso still reaches 48.36°. The neck accounts for saddle pitch and the rider’s body proportions. The old check covered nine default builds. The new check includes 30, 60 and 120 Hz and three additional builds per rider at 60 Hz.

Headless Godot ran scripts/field_jump_test.gd and its --conversation-only mode. In 81 mounted conversations both palms stayed within 2 mm of the rein targets. Chrome ran client/e2e/expedition-mount.mjs with --standing-jump --profile --close. Alden ran on 21311 and 21312. Brin ran on 21311 and 21313 after the body proportion adjustment. Native rendering remains unverified. The stirrup contact tests cover the ball of the foot. Wider sole checks suggest side intersections and need separate geometry review.

## December 17 · Reading a position order

[Desktop takeover](proofs/expedition-post-YlfGhsaD/badges2332.webp), [Mira’s tooltip](proofs/expedition-post-YlfGhsaD/tip2332.webp) and [Rook walking to his post in portrait](proofs/expedition-post-YlfGhsaD/tablet2334.webp) on build 21311. Holding and To post take priority over the usual combat badge. The tooltip still shows the active profile and threat. It explains that the order stops automatic dodging and that Follow releases the hero.

Headless Chrome repeated the Iron Steward takeover with the same disposable save and injected orders as 21309. The second test sent Rook to a new post and kept Mira stationary on an emulated touchscreen. Both states were inspected. Headless Godot ran scripts/field_resume_test.gd for movement, release instructions, takeover, incapacitation and profile details.

## December 17 · When the tank falls

[Iron Steward takeover](proofs/expedition-survivor-0eOMRyjC/switch.webp) in headless Chrome on build 21309. The disposable save started Alden at one HP with no mana in the party. The test sent Hold orders for Rook and Mira through the command stream. When Alden fell, only Mira retained a post. After moving Rook with S and switching to Mira with F3, neither had a post. The Auto badges in these frames do not distinguish a posted companion.

TestCombatPositionHandoffSurvivor and TestCombatPositionHandoffStop failed before the change. The stopped switch moved two allies by 28 cm on the first update. The same tests, companion orders, profile, formation, mount and movement regressions and make balance-sim passed after the fix.

## December 17 · Rereading a chest payout

[Desktop](proofs/expedition-review-L4qBmRS2/desk2328.webp) and [emulated touch](proofs/expedition-review-L4qBmRS2/touch2328.webp) on build 21308. Open Bags and select Last loot to see the last pickup again. While a receipt is visible this restarts its current set of pages. After it fades the button replays the last server payout. It clears on world load and leaves saves unchanged.

Headless Chrome ran node client/e2e/expedition-trails.mjs 21308 alden --review-loot with and without --touch. Both runs checked unchanged gold and no new pickup. Both pages were inspected. Headless Godot ran scripts/field_finds_test.gd to check the button, both pages, replacement by a notice and clearing on load.

## December 17 · Holding position on a handoff

[Iron Steward and Scribe](proofs/expedition-handoff-jqFm9RbN/positions.webp) in headless Chrome on build 21306. F3, F2 and F1 moved the camera and controls between Mira, Rook and Alden. All three stayed in position across 28 updates. The disposable fixture stunned both enemies to isolate the effect of switching.

Before the fix, nine handoffs could move the healer 9.66 metres in Spread. TestCombatPositionHandoff now checks Wedge, Column and Spread. The danger, flanker and orders cases cover pursuit, evasion, a wolf attacking the healer and a retreat with one ally on hold. The position snapshot lasts only in memory. Targeted Go tests and make balance-sim passed.

## December 17 · Inside the coffer

[The lockmaster’s chest](proofs/expedition-coffer-x3QnmvrG/coins.webp) holds six stacks of coins and two tied rolls. [Widow’s Teeth](proofs/expedition-coffer-x3QnmvrG/cache.webp) holds a strapped parcel and rolls. A single temporary light brightens the lid, ground and nearby armor as the lid swings up. The props illustrate the type of cache. The receipt lists the actual award.

Headless Chrome ran the Alden trail on build 21305 and a second run with a disposable revealed cache at Widow’s Teeth. Both openings were inspected. The cache run kept patrols on respawn. Godot field_quest_hosts_test.gd checked parcel bounds, light timing, reduced motion and removal. The web pack grew from 11,753,532 to 11,755,580 bytes. Native Metal appearance remains unverified.

## December 17 · Local Far Roads supplies

[The Tide Bat and the shell font](proofs/expedition-supply-KRfsfyOt/reed.webp) in headless Chrome on build 21304. Alden already had one Night reed. The tracker and pickup prompt still identified the Tide Bat. Pressing Y with Auto-loot enabled raised the stack to two and showed the reed, girdle and six gold. The next objective was 22 metres away. The party stayed in place.

TestWildStories and TestWildSupplyRecovery caught old stock and unrelated drops bypassing local work. TestWildSupplyLegacy reloaded active routes with the older save layout in each district. TestWildSupplyRegrowth spent a harvest, added replacement stock and recovered a fresh supply from patrols. The full TestWild group, TestFarRoadsTurnInWaypoints, TestJournalDistrict and make balance-sim passed. The browser save came from TestWildSupplyRecovery with KITHLANDS_SUPPLY_FIXTURES set to a temporary directory.

## December 17 · Unclaimed hunt trophies

A second call could spend the next lure and hide the previous trophy. The [recipe](proofs/expedition-trophy-hQqxLGK2/card.webp) now offers to pin the trophy. After pinning, Show on map opened the [pickup bearing](proofs/expedition-trophy-hQqxLGK2/map.webp) with fog intact. Headless Chrome ran build 21303 with a disposable TestHuntFromBoss save at the distillery. The hero had no Alchemy training after reload and could still track the coin.

TestHuntFromBoss and TestHomelandQuarries reproduced the lost lead before the fix. Both passed afterward with spare ingredients. All nine homeland cases leave the area, reload, try a second call and collect the first trophy before checking the recipe again. TestQuarryJournal checks the pickup instructions for each regional target. The targeted run also covered travel, recall and old hunt levels.

## December 17 · Reaching for the latch

[Approach, reach and open lid](proofs/expedition-unseal-507koQel/open.webp) from headless Chrome running `node client/e2e/expedition-trails.mjs 21301 alden`. Alden turns toward the chest and bends as the lid starts to lift. The camera keeps its framing. The server awards loot immediately. Reduced motion skips the lid delay and swing.

The opening event identifies the actor and chest on a successful award. TestChestPickupReceipt, TestWildSecrets and TestWatchChestInspections passed. The Godot audio test checked that the latch precedes the wooden lid and the reward, that mute suppresses the sequence and that the voices are released. These checks cover timing and routing. They do not measure perceived loudness.

## December 17 · Fitted leg armor

The [first pass](proofs/expedition-greaves-HQJorZJL/edge.webp) showed a sharp edge on the lower thigh in profile. The [revised fitting](proofs/expedition-greaves-HQJorZJL/fitted.webp) shows mail followed by leather at 25 and 106 degrees in a headless Chrome WebGL study using Alden’s equipment rig. The new thigh lining curves into a flexible cuff. The knee guard wraps around the joint. Rivets and straps stay rigid. Removing the greaves disconnects their pose updates.

Headless Godot ran field_outfit_motion_test.gd across 38 outfits. It checked independent knee angles, cuff masks, gear removal, robe and fluke exceptions, and sole contact on a slope. Peak sole error was 2.42 mm. The gear and finish tests checked 2,098 models from 86 items and the starter wardrobe. The close-up covers two materials on one rig.

[Portrait touch regression](proofs/expedition-greaves-HQJorZJL/touch.jpg) on the combined build. Headless Chrome ran `node client/e2e/expedition-trails.mjs 21300 alden --touch --cover-receipt`. The trail opened through exploration, the chest lit up and the two reward pages survived a map check. Touch was emulated.

## December 17 · Knee bends

[Original and weighted cuffs at 58 and 103 degrees](proofs/expedition-knees-62BBJBCx/bend.webp) in a separate WebGL study. Each pair starts with the original. At 103 degrees the old leather corner cut through the back of the trouser leg. The cuff now follows the thigh through part of the bend. The metal guard and ornaments keep their rigid shape. The lower boot under a robe ends below the joint, so it keeps the shin and sole weights.

[Standing, jumping, landing and running jump](proofs/expedition-knees-62BBJBCx/jump.webp) from `node client/e2e/expedition-turn.mjs 21299 --hero=alden --jump --profile-view`. Build 21298 reported a mismatch between the new boot and the two bones of the resident rig. Build 21299 passed after the resident rig gained the corresponding bind. Headless Godot passed field_motion_storage_test.gd, field_stride_test.gd and field_civic_test.gd. This covers the shared default boots. Independently equipped greaves still use separate attachments.

The full `make test` rerun passed with the cache combat and repeat pickup checks.

## December 17 · Pointing at a gathering spot

[River mint before hover, on hover, after training and after harvesting](proofs/expedition-pointer-7IRws7jD/first.webp). Desktop hover and clicks use the same target selection. A hand marks interactions and a small glint identifies the gathering spot under the pointer. Moving away clears it. Neither hovering nor learning Herbalism picked the mint.

Headless Chrome ran `node client/e2e/expedition-gather.mjs 21297`. It checked the pointer on Kit and the sprig, the default cursor away from the plant and after gathering, and the single mint in the saved bag. Headless Godot passed projected picking, loot navigation and quest host tests on the staged export project.

## December 17 · Hidden wilderness caches

[Widow’s Teeth](proofs/expedition-cache-TUQQY9Ql/cache.webp) in headless Chrome on build 21296. A temporary save started beside the revealed cache. The Tide Bat interrupted the first attempt. With enemies on respawn, F opened the lid and the receipt stayed after the chest disappeared. The test used a disposable save and did not change encounter settings.

Headless Godot ran field_quest_hosts_test.gd with shared data for all four caches. They stay hidden until the clue, light up when available and disappear after opening. Reduced motion skips the lid swing. TestWildSecrets checked the reward and repeat interaction.

## December 17 · Reading loot after a map check

[Portrait touch sequence](proofs/expedition-receipt-5d49VrG0/touch.webp) and [desktop pages](proofs/expedition-receipt-5d49VrG0/desktop.webp) show the first reward page returning after opening the map for longer than one page, followed by the pattern and cooking lesson. Chrome ran `node client/e2e/expedition-trails.mjs 21295 alden --cover-receipt` with and without `--touch`. The server sent the receipt once. Touch was emulated.

Headless Godot passed the field finds, notice, loot order, window and selection tests. Bags, field menus, a hidden HUD and skill previews pause the receipt. Viewing gear keeps unread pages. The top notice omits entries already listed in the receipt while retaining separate warnings.

## December 17 · Opening a chest

[The lockmaster’s chest before and during opening](proofs/expedition-chest-BzPsBYtc/open.webp) and [both pages of the receipt](proofs/expedition-chest-BzPsBYtc/rewards.webp) came from `node client/e2e/expedition-trails.mjs 21294 alden` in headless Chrome. The light now shares the chest’s visibility range. A shorter cutoff hid the stars at normal camera distance. Reduced motion keeps the stars still and opens the lid immediately.

Opening the chest grants its contents once. The server lists the actual gold, equipment, materials, pattern and lesson in the response. Each pickup page stays for 4.5 seconds. Go tests covered both Auto-loot settings in all nine starter areas, an ordinary chest and a wilderness cache. The browser check for consecutive corpse pickups also passed on 21294. Existing opened chests stay claimed.

## December 17 · Lantern Ruins

At level three, the Moss Jelly can cover the Briar Wolf near the eastern nettle. From the southwest approach, targeting the wolf shows an assist while the jelly is close enough to join. The western patch allows a split pull. Moving northeast on the map breaks pursuit in the retreat test. Levels and individual enemy stats are unchanged.

In `TestLanternRuins`, an idle solo hero wiped, a duo lost one member and a trio reached 19% minimum health. With active defense and attacks the same parties won at 34%, 70% and 82% minimum health. The tests set up the initial positions. They do not measure how often a new player will take the risky path.

The control comparison now orders pursuit against stationary shooters and selects the dropped trophy. From server, `KITHLANDS_CONTROL_PRESSURE=1 go test ./cmd/mill_preview -run '^TestControlPressure$' -count=1 -timeout 15m -v` covered 144 runs. In Tempest veteran contracts, basic attacks with companion profiles cleared one of nine, manual specials cleared seven and assisted play cleared nine. All three cleared nine ordinary veteran contracts. These results cover the prepared company in the fixture.

## December 17 · Rigid arrows in flight

[The previous ribbon on the left and the modeled arrow on the right](proofs/expedition-arrow-FPH6BJ1F/angle.webp) show the same six-meter shot halfway through its arc at three angles in headless Chrome. The arrow now uses the same mesh as the one in the bow. The shaft stays rigid and the glow narrows as it approaches the camera. Each flying arrow adds one mesh instance until the trail expires.

[Moving shot in the Ninth Lock](proofs/expedition-arrow-FPH6BJ1F/ricochet.webp) from `node client/e2e/expedition-party-battle.mjs 21293 --ricochet --strafe` shows Kest moving through the shot. The three contacts arrived in order. Headless Godot passed `scripts/field_flight_test.gd`, `scripts/field_volley_test.gd` and `scripts/field_audio_mix_test.gd`. Flight checks include the tip at moving contacts, interrupted chains, reduced motion and 105 poses including vertical and coincident endpoints. Native rendering and the cost of simultaneous arrows remain unchecked.

## December 17 · Longbow quivers

[Front and rear views](proofs/expedition-quiver-ymgtBfVi/outfits.webp) show Alden, Mira and Kest as Pine Hunters, followed by Brin, Fenn, Vara and Oren as Skalds. A leather case with five fletched arrows follows the torso or the moving mantle. The first rear pass exposed the cape cutting through the case. After moving the mount, I checked all seven outfits from the front, side and back in headless Chrome on build 21292. The quiver is cosmetic and adds no ammunition cost. The Brotli base pack grew by 2,565 bytes compared with build 21291.

[Full draw in combat](proofs/expedition-quiver-ymgtBfVi/draw.webp) comes from `node client/e2e/expedition-party-battle.mjs 21292 --ricochet --draw`. All three hits landed in order. Headless Godot passed `scripts/field_volley_test.gd`, `scripts/field_drape_test.gd`, `scripts/field_gear_test.gd`, `scripts/field_inspection_test.gd` and `scripts/field_outfit_motion_test.gd`. The volley checks cover 38 outfits, weapon swaps and 63 moving draws across 24, 60 and 120 Hz. These checks do not rule out clipping with every cloak in motion.

## December 17 · Talons at ramp edges

[Kest at the lower edge of the High Pines ramp](proofs/expedition-talon-QCPmiLGl/talon.webp) shows the same planted foot before and after in an isolated Chrome view. The outer talon on the left penetrated the ramp by 5.6 mm at 60 Hz. The revised contact check on the right uses the outermost low points of a wide forefoot, cached when weighting the mesh. The comparison hides the other boot and the selection ring. [Kest in the regular browser build](proofs/expedition-talon-QCPmiLGl/keys.webp) shows E and Q in the village, moving and stopped, using expedition-turn.mjs --hero=kest --brake.

field_stride_test.gd --side-hills runs both strafe directions uphill and downhill on eight homeland grades at 30, 60 and 120 Hz. The actor walks, brakes, runs, briefly reverses and stops on the opposite shelf. [Original measurements](proofs/expedition-talon-QCPmiLGl/hill2215.txt) failed all three rates for Kest on one uphill approach. [All 96 revised crossings](proofs/expedition-talon-QCPmiLGl/stride2221.txt) passed. Across these runs the deepest remaining intersection was 1.2 mm and the largest supporting sole gap was 7.3 mm. A separate [144 angle checks](proofs/expedition-talon-QCPmiLGl/extra2219.txt) covered nine approach angles for Kest, Brin, Oren and Rook at 30 Hz. Native visual verification remains open.

## December 17 · Sideways steps

[Matched front views](proofs/expedition-sidestep-seVbk65p/front.webp) show Alden strafing at 4.2 m/s. Each column samples the same tick on both rigs, 50 ms apart. The old gait above spends much of the cycle airborne with legs spread wide. The new gait below shortens the stride, carries the feet lower and leaves room for the trailing boot. These are isolated poses in headless Chrome. The normal gameplay camera shows E and Q while moving and stopped [before](proofs/expedition-sidestep-seVbk65p/keys21289.webp) and [after](proofs/expedition-sidestep-seVbk65p/keys21290.webp) with expedition-turn.mjs --hero=alden --brake. Grass hides parts of the boots in those views.

field_stride_test.gd --sidestep reverses direction then stops, measuring fixed ankle drift throughout and intervals without planted feet during steady travel. At 1.5 m/s the longest unsupported interval went from 200 ms to zero. At 4.2 m/s it went from 233 to 133 ms. Compare [48 original traces](proofs/expedition-sidestep-seVbk65p/2206.txt) with [48 revised traces](proofs/expedition-sidestep-seVbk65p/2207.txt) across eight walking races at 30, 60 and 120 Hz. The full headless stride, jump, landing and motion suites passed. The jump suite needs the shared data alongside the source project. Native visual checks and combined sloped strafing remain open.

## December 17 · Courier weight transfer

[Matched poses in headless Chrome](proofs/expedition-stance-bcZvNwsA/stance.webp) compare the original walk above with the revised walk below. From left to right the couriers are Alden, Brin, Mira, Kest, Oren, Rook, Vara and Sol. Their hips now move toward the supporting boot while the shoulders lean back toward center and the head stays level. Fenn swims and uses a separate motion.

The new field_civic_test.gd --footfalls check rejected all 72 [original walks](proofs/expedition-stance-bcZvNwsA/base2203.txt) for zero hip travel. The [revised walks](proofs/expedition-stance-bcZvNwsA/civic2199.txt) cover flat ground and two opposite slopes at 30, 60 and 120 Hz. Maximum sole height error fell from 0.0052 to 0.0013 local units. Peak horizontal heel speed in stance remained 0.053 m/s. A trial that dropped the sole correction on entering a pivot caused a jump on slopes. Continuing it through the turn passed all 144 turn cases and the full civic suite. The regular Web export passed a separate touch investigation at Barley Lane. Native visual review remains open.

## December 17 · Search districts

[Water on credit at Sunspool Farm](proofs/expedition-search-14U3h0m2/field.webp) shows the pinned objective and journal opened with the mouse. The clue uses the same area boundaries as the compass. No resource bearing or map marker is added. [At Barley Lane](proofs/expedition-search-14U3h0m2/inspect.webp), tapping the objective and the investigation on a portrait viewport revealed the finding and changed the route to Tess. The patch was depleted in the disposable save. Headless Chrome, Web export and the Godot atlas, journal and bag comparison tests passed.

## December 17 · Vents and mirrors

[Rook and Evre](proofs/expedition-signals-5JjeTbB7/2182.webp) and [Vara and Io](proofs/expedition-signals-5JjeTbB7/2183.webp) compare the journal with the host after the first switch and a reload in headless Chrome. Both show which stations are on and off. The optional hint still requires a conversation. TestLinkedStationRecovery compares the labels for all eight combinations in each region before solving from each save. The targeted detour suite passed.

## December 17 · Survey journals

[Sol in landscape](proofs/expedition-survey-tWuqLNlG/sol-stage.webp) and [Kest in portrait](proofs/expedition-survey-tWuqLNlG/kest-stage.webp) each resumed a split visit in headless Chrome. Each strip shows the three sites, the seed choices after scrolling and the return entry after finishing the second site with F. The first pass left [Vael](proofs/expedition-survey-tWuqLNlG/sol.webp) and [Tal](proofs/expedition-survey-tWuqLNlG/kest.webp) above the viewport. The journal now resets the detail scroll when the quest or its stage changes.

TestDetourSurveyJournal checks host and journal agreement after preparing all three sites out of order. TestDetourSurveyRefuges covers reloads, all spared sites and single payouts. The headless field_journal_test.gd and Web export passed. These captures use disposable saves and keyboard input in both layouts.

## December 17 · Branching basalt seams

[Compare the fractures](proofs/expedition-fissures-HcZtS9Eg/seams.webp) before on the left and after on the right. Eight tapered branches now split from the hot seams in each ten-column formation. Each branch shares edges with the surrounding stone. Two early triangles tilted away from their lighting normals. Aligning the base of each hot column under its split fixed both. The headless field_botany_test.gd rejected that intermediate mesh and passed the original and revised versions.

Matched 1280 × 720 headless Chrome views show the earlier build above the revised build. Compare [arrival](proofs/expedition-fissures-HcZtS9Eg/rook.webp), [arrival without HUD](proofs/expedition-fissures-HcZtS9Eg/rook-clean.webp), [basalt](proofs/expedition-fissures-HcZtS9Eg/rook-basalt.webp) and [the vent](proofs/expedition-fissures-HcZtS9Eg/rook-caldera.webp). At normal travel distance the branches are small. The change reads most clearly near the lava. Smoke and flow continued moving between captures. The close-up stayed at 73 draw calls and 120,929 primitives. Seven benchmark views including Glasshouse Hollow retained their draw and primitive counts. Native Metal review remains open.

The Blender 4.2.2 export still uses 788 triangles per basalt cluster, with four fewer vertices. The other 280 meshes retained identical vertex and index buffers. The source GLB shrank by 144 bytes. The Ashfall archive shrank by 675 bytes and the frontier by 191 bytes. All ten other archives retained their hashes. The playable build matched all 12 benchmark archive hashes. Ran `python3 scripts/rebuild_field_art.py --only region_origins` for byte reproduction, headless field_botany_test.gd and field_exterior_test.gd, and `FIELD_GEOLOGY=1 node client/e2e/expedition-benchmark.mjs 62655` against the isolated profile server.

## December 17 · Reflected lava timing

[Compare the basalt](proofs/expedition-bounce-QCG6SE0Y/basalt.webp) with reflected light off on the left and on at right. The camera stayed fixed while lava and smoke moved. Red light reaches the lower faces of the pillars. The cracks stay bright in both shots. The current effect remains enabled.

Three headless Chrome runs at 1280 × 720 each captured Glasshouse Hollow and Ashfall Orchard with and without HUD, three geology views and eight two-second basalt windows. Each window recorded 73 median draw calls and 120,929 median primitives. Without GPU instrumentation the four windows per setting averaged 60.00 FPS off and 59.98 on. The mean of the four 95th percentile frame intervals was 18.35 ms off and 18.40 ms on.

[Frame measurements](proofs/expedition-bounce-QCG6SE0Y/frames.json) include the regular run followed by two WebGL timer runs. The GPU query spans the scene draw. Each adjacent pair measures the difference in mean GPU time with the effect enabled minus disabled. Alternating which setting ran first gave four pairs per run. The first run averaged −0.006 ms across 972 readings and the second +0.167 ms across 971. Individual pairs ranged from −0.210 to +0.468 ms. The eight-pair mean of +0.081 ms is small relative to the variation. Native Metal cost and motion review remain open.

To repeat, serve a disposable profile using `FIELD_PROFILE=1 FIELD_PORT=21280 ./scripts/expedition.command web` on an unused port. Run `FIELD_LAVA_BOUNCE=1 node client/e2e/expedition-benchmark.mjs 21280` and repeat with `FIELD_GPU_TIMING=1` as well. The latter requires EXT_disjoint_timer_query_webgl2. The report records raw nanoseconds, coverage and paired differences. A timing run fails with missing windows, invalid readings, changed geometry counts or less than 95% coverage in any window. Seven malformed datasets were rejected during local validation.

## December 17 · Couriers yielding to visitors

Couriers turn their head and eyes toward the visitor blocking the lane and ease back to facing forward as they resume walking. The regression places a second visitor on the opposite side and swaps the order of the two visitors every frame. All 108 direction checks failed on the previous export. The current run passed both directions at 30, 60 and 120 Hz for nine lineages. Peak head speed during the sudden side change was 4.415 rad/s.

The [headless Chrome study](proofs/expedition-glance-HGXJTCWt/studs.webp) shows the same Alden courier looking left, ahead and right. Both rows use the new gaze. The upper row exposed beads suspended in front of the hair. The lower row shows their new gold pins. Each pin intersects the head mesh on both sides across four face shapes and nine lineages with the two-bead style. The study used a separate camera and a local export with the resident assets included. Native motion review remains open.

Ran headless Godot on the staged game with field_civic_test.gd, field_groom_test.gd, field_head_test.gd and field_outfit_motion_test.gd. The regular browser export passed `node client/e2e/expedition-council.mjs 21277 fenn --visit` through conversation, dismissal and training.

## December 17 · Tablet quest controls

The target bar obscured both quest arrows in portrait. The arrow can now move farther down the model to clear that bar. In landscape the field notes scale down enough to expose the third answer before scrolling.

In headless Chrome with touch enabled at 820 × 1180, [Mira collected pollen](proofs/expedition-tablet-pzCBv9Np/pollen.webp) and [Oren watered the hazel and refilled his cup](proofs/expedition-tablet-pzCBv9Np/roots.webp). Both journals showed one completed stop and the next destination. Run `node client/e2e/expedition-council.mjs 21273 mira --local-stop --pointer --portrait` and repeat with oren. Omit `--portrait` for [Mira’s three answers at 1280 × 720](proofs/expedition-tablet-pzCBv9Np/answers.webp). These checks use simulated touch. Physical tablet testing remains open.

Headless Godot passed field_outpost, field_sign, field_quest_hosts, field_reticle, field_action_tip, field_target, field_dialogue and quest_sheet. The Go suite passed with `make test`. On the preceding export, `node client/e2e/expedition-loot.mjs 21272 --click-loot --consecutive` verified that nearby drops wait for input and receipts clear across reconnects.

## December 17 · Pointing at quest objects

The tracked objective points to the actual outpost model. The old interaction point could be two meters away. Right-click or tap the downward arrow to interact. A notice that would cover it moves above the action bar. Check Dawn petal with [mouse](proofs/expedition-pointer-ctUJTXxy/dawn-mouse.webp) and [touch](proofs/expedition-pointer-ctUJTXxy/dawn-touch.webp), then the hazel mother with [mouse](proofs/expedition-pointer-ctUJTXxy/hazel-mouse.webp) and [touch](proofs/expedition-pointer-ctUJTXxy/hazel-touch.webp).

Headless Chrome ran `node client/e2e/expedition-council.mjs 21272 mira --local-stop --pointer --keyboard` and repeated with oren, then both without `--keyboard` for touch emulation. The pointer opened the flower inspection and collected the pollen after a keyboard brush choice. At the tree it watered the roots and refilled the cup.

Godot checked 27 stations from three angles with mouse and touch sizes using local and streamed models. Ran the staged project's main script with `--check-only` and the headless field_outpost, field_sign, field_quest_hosts, field_reticle, field_action_tip and field_target tests. The browser checks cover landscape mode.

## December 17 · Mothveil in bloom

[Compare all three flowers](proofs/expedition-mothveil-WTMwnkJf/flowers.webp) from top to bottom in Sunset, Midnight and Dawn order. Each row shows the earlier model, the new bloom and the same bloom after gathering. Sunset has clusters of pollen around its red petals. Midnight has silver threads and a hanging cocoon. Dawn has a nectar cup below the raised pollen. The hovering moth now beats its wings and banks as it circles. The [harvested flowers after reloading](proofs/expedition-mothveil-WTMwnkJf/restored.webp) have no pollen and draw two additional moths.

Headless Chrome used `node client/e2e/expedition-council.mjs 21268 mira --local-stop --keyboard --close --reload --stop=1` and repeated with stops 2 and 3. Each run began with a separate accepted quest, completed one stop and verified the next destination on reload. The Brotli package grew by 6,110 bytes from build 21265. Native graphics still need visual review.

The headless outpost test checked local meshes and web packs for all nine regions, including wing picking with mouse and touch, still poses and eight saved masks. Run `godot --headless --path client/tmp/expedition-21268/game --script "$PWD/scripts/field_outpost_test.gd" -- "$PWD/shared/field_detours.json" "$PWD/client/tmp/expedition-21268/web/packs"` and repeat without the packs argument. From server, `go test ./cmd/mill_preview -run '^Test(LocalDetourAction|DetourRootSprings|DetourUnfinishedBlooms|DetourPollenDecisions|DetourTaskChannels)$' -v -count=1` passed.

## December 17 · Staggered attacks

Mira used to run toward a safe endpoint and get hit on the way there. Companions with evasion enabled now check where they will be when each attack lands. They favor routes with fewer hits and, on a tie, try to escape the earliest warning first. The calculation assumes their current speed until the next movement update.

The test places Mira 20 cm inside the first circle with 0.1 seconds to move. A second circle overlaps it and bursts after 0.8 seconds. Across 24 angles, Mira escaped both at normal speed. Repeating all 24 while casting, she escaped the first and took the second. The stationary leader took the first hit in every run. The field test resolves actual enemy damage. In a separate [Stormbreak browser run](proofs/expedition-evasion-CkzlqLEj/stormbreak.webp), Alden went around a single warning and reached Scrip while Rook remained under player control.

From server, `go test ./cmd/mill_preview -run '^Test(Tactics|CombatPosition|BacklineCrossing|BacklineSteward|HabitatDodge|FieldTelegraphDodge|StormbreakInterception|PartyBattleFixture|ImpactWarnings|AftershockDelay|WildfireCounterDeadline)' -v -count=1` passed 34 tests. Run `go test ./cmd/mill_preview -run '^$' -bench '^BenchmarkDodgeRoute$' -benchtime=200ms -count=3` to compare movement decisions. On an M1 Max, median cost for overlapping marks rose from 2.09 to 3.46 microseconds per route and from 2.03 to 3.97 while casting. Both runs measured zero heap allocations. Also ran `make balance-sim` and `node client/e2e/expedition-party-battle.mjs 21265 --detour`.

## December 17 · Turning in flight

The bat, winged guardian and Archivist now lean into short turns and finish facing the direction of travel. A new target takes priority. Compare the [previous turn](proofs/expedition-flight-5ZYvuwQ5/before.webp) with the [new turn](proofs/expedition-flight-5ZYvuwQ5/after.webp). The rows show the three rigs in that order. Each column samples the same 30 cm reversal after 0, 6, 12, 21 and 50 ticks at 60 Hz in a separate headless Chrome scene. The old rigs stopped turning after six ticks, 31.4° short.

In 36 headless Godot cases at 12, 30, 60 and 120 Hz, the largest final heading error fell from 67.794° to 0.113°. Peak turn speed outside attacks fell from 47.552 to 10 radians per second. The test also checks bank recovery and one aligned melee contact per strike. Run `godot --headless --path godot --script "$PWD/scripts/field_creature_contact_test.gd"` with the staged project. The patrol, motion and reactions scripts passed, including 1,645 patrol pose comparisons. The live [Mill Bat dive](proofs/expedition-flight-5ZYvuwQ5/dive.webp) passed in Chrome with `node client/e2e/expedition-party-battle.mjs 21264 --dive`. The hero partly obscures the bat during the attack.

## December 17 · Nearby flowers and trees

Mira can [start at Dawn petal](proofs/expedition-local-1unoYKm5/mira-local.webp), [choose a stroke](proofs/expedition-local-1unoYKm5/mira-choice.webp) and [collect pollen](proofs/expedition-local-1unoYKm5/mira-collect.webp) before the tracker [suggests Sunset](proofs/expedition-local-1unoYKm5/mira-resume.webp). Her [journal](proofs/expedition-local-1unoYKm5/mira-journal.webp) records Dawn. Oren can [water the hazel mother first](proofs/expedition-local-1unoYKm5/oren-local.webp), [refill there](proofs/expedition-local-1unoYKm5/oren-choice.webp) and [continue to the alder](proofs/expedition-local-1unoYKm5/oren-resume.webp). His [journal](proofs/expedition-local-1unoYKm5/oren-journal.webp) records the awakened tree.

Verified in headless Chrome with isolated saves staged at the third stop. Run `node client/e2e/expedition-council.mjs 21263 mira --local-stop --keyboard` and repeat with oren. From server, `go test ./cmd/mill_preview -run '^Test(LocalDetourAction|BakeryIslandOrder|Detour|FirstQuestOrientation)' -v -count=1` passed.

## December 17 · Out-of-order bread deliveries

When you arrive with bread at an island that still needs it, the tracker offers the local delivery even if the suggested route pointed elsewhere. The handoff names the island and reports the total delivered. During preparation the round counter keeps the island total separate from the wheat count. The journal names the served islands before the instructions and replaces the recipe with Kit’s return message after the last basket.

In headless Chrome a fresh Alden started beside Kit, cut wheat, [ground flour](proofs/expedition-island-IeArhB6e/grinding.webp), [baked bread](proofs/expedition-island-IeArhB6e/baking.webp) and took the eastern path to [Driftwood kitchen](proofs/expedition-island-IeArhB6e/island.webp) first. The [open shutters and tracker](proofs/expedition-island-IeArhB6e/delivered.webp) and [journal](proofs/expedition-island-IeArhB6e/delivery-journal.webp) show the first delivery. Run `node client/e2e/expedition-council.mjs 21261 alden --first-offer --keyboard --bread`.

Passed `make validate-data`, `godot --headless --path godot --script "$PWD/scripts/field_journal_test.gd"` and, from server, `go test ./cmd/mill_preview -run '^Test(DetourBakery|BakeryIslandOrder|DetourCargoReload|DetourHostConversation|DetourPin)$' -count=1 -v`. The island order test reloads at Little Lock, Driftwood kitchen and Gull oven in that order. It supplies baskets directly while the separate bakery test covers all three bakes.

## December 17 · Kit’s bakery directions

Ask Kit about an active bread delivery and the answer now follows your work. Kit points to an available wheat bed, explains the mill or oven, then names the next waiting island when you have bread. The shutters dialogue appears while carrying a basket. The three deliveries can still be made in any order.

Headless Chrome checked [Kit’s directions](proofs/expedition-sickle-TH8IzIV7/reopened.webp) and [touch layout](proofs/expedition-sickle-TH8IzIV7/touch.webp). On desktop the player walked to the wheat, used F for [three cuts](proofs/expedition-sickle-TH8IzIV7/cutting.webp) and saw the tracker [switch to the mill](proofs/expedition-sickle-TH8IzIV7/mill.webp). This run used a new founder placed beside Kit.

Passed `make validate-data`, `godot --headless --path godot --script "$PWD/scripts/field_quay_test.gd"` and `node client/e2e/expedition-council.mjs 21259 alden --first-offer` with and without `--keyboard`. From server, `go test ./cmd/mill_preview -run '^Test(Detour|FirstQuestOrientation)' -v -count=1` passed 17 top-level tests, including checks at both wheat beds, the mill, the oven and each delivery after loading a basket.

## December 17 · Starter quest markers

Starter errands now use the same separate marker as other quest hosts. Offers show a gold exclamation point, work in progress a pale question mark, and returns a gold question mark. A completed errand has no quest symbol. The marker stays clickable when distance hides the caption.

Compare the previous and updated signs in [desktop Chrome](proofs/expedition-starter-mark-1bYTh8Tr/desktop.webp) and [touch emulation](proofs/expedition-starter-mark-1bYTh8Tr/touch.webp). Each row shows the previous sign on the left. After accepting, a click on the question mark [reopened the active errand](proofs/expedition-starter-mark-1bYTh8Tr/reopened.webp) in both layouts.

Passed `godot --headless --path godot --script "$PWD/scripts/field_sign_test.gd"`, `godot --headless --path godot --script "$PWD/scripts/field_quest_hosts_test.gd" -- "$PWD/shared"` and `node client/e2e/expedition-council.mjs 21258 alden --first-offer` with and without `--keyboard`. The host suite checks 13 additional hosts.

## December 17 · First quest acceptance

The starter tutorial ends when a player accepts an errand, chooses a guide route or accepts work in the Vale. Browsing an offer or declining the guide keeps the tutorial available. Loading a save with an accepted quest or a chosen guide clears a stale tutorial flag.

In a fresh Alden campaign positioned beside Kit, compare [the initial prompt](proofs/expedition-orientation-YLuc4hCn/before.webp), [Kit’s offer](proofs/expedition-orientation-YLuc4hCn/offer.webp) and [wheat tracking](proofs/expedition-orientation-YLuc4hCn/tracking.webp). The [touch run](proofs/expedition-orientation-YLuc4hCn/touch.webp) clicked Kit and tapped Accept quest. The keyboard run used F and Enter. Both closed dialogue with Escape.

Passed `node client/e2e/expedition-council.mjs 21257 alden --first-offer` with and without `--keyboard` in headless Chrome. From server, `go test ./cmd/mill_preview -run '^Test(FirstQuestOrientation|JournalPreferences|FounderFirstReload|DetourBakery|FellowshipOptIn|VillageJournal|DetourFounders)$' -v -count=1` covered three acceptance and reload paths, including simulated stale flags, and completed local errands for 38 founder choices.

## December 17 · Lantern handoff

Couriers lower their hand to change between scroll and lantern. Light fades as the hand lowers at dawn and builds as it rises at dusk. The two props still switch meshes at the low point. A newly visible courier starts with the appropriate light and grip.

The [original](proofs/expedition-lantern-JSUXodXJ/before.txt) and [revised](proofs/expedition-lantern-JSUXodXJ/after.txt) runs cover all four watch changes, nine lineages, two starting positions and 30, 60 and 120 Hz. The largest combined rate of change of shoulder pitch, shoulder roll and wrist pitch fell from 134.518 to 3.860 rad/s. The largest change in visible lamp energy per second fell from 270.712 to 7.999. All 216 revised cases passed grip, switch count and final light checks.

Each row shows two moments with dbfb7143 on the left of each pair. Compare [Alden at dusk](proofs/expedition-lantern-JSUXodXJ/study-0.webp), [Fenn at dawn](proofs/expedition-lantern-JSUXodXJ/study-6.webp) and [Brin at the shop](proofs/expedition-lantern-JSUXodXJ/study-12.webp) in headless Chrome. Native comparison remains open.

Passed `godot --headless --path godot --script "$PWD/scripts/field_civic_test.gd"` and `node client/e2e/expedition-council.mjs 21256 fenn --visit`. The second run checked a separate conversation and training in Glasshouse Hollow. Append `-- --handoff` to the Godot command for the watch changes alone.

## December 17 · Courier pace at dusk

Couriers ease into the next watch and adjust their pace when rain starts or clears. Across 54 crossings with changing conditions, peak acceleration fell from [45.291 m/s²](proofs/expedition-courier-zJesKKcX/before.txt) to [5.903 m/s²](proofs/expedition-courier-zJesKKcX/after.txt). The runs cover both directions for nine lineages at 30, 60 and 120 Hz. Waiting boots moved at most 0.00003 m. The swimmer has no boot check.

Compare [Alden](proofs/expedition-courier-zJesKKcX/study-0.webp), [Fenn](proofs/expedition-courier-zJesKKcX/study-6.webp) and [Brin](proofs/expedition-courier-zJesKKcX/study-12.webp) in headless Chrome. Each row shows two moments with 3b382dfc on the left of each pair. The lantern and arm still switch poses abruptly. Native comparison remains open.

Passed `godot --headless --path godot --script "$PWD/scripts/field_civic_test.gd"` and `node client/e2e/expedition-council.mjs 21255 alden --visit`. The browser visit checks conversation and training separately from the controlled crossing.

## December 17 · Steering in flight

When a rider reverses near touchdown, the mount now redirects its front legs earlier and the rider eases into the change. The [measurements](proofs/expedition-air-turn-CwwiKwkh/landings.csv) compare b5210743 and the revised motion over 864 landings each. Each row takes the worst result over eight headings after a forward approach. Nine mounts switched direction at 50%, 80%, 96% and 99% of flight at 30, 60 and 120 Hz.

Peak planted slide fell from 4.9155 to 0.0118 m/s. During the measured airborne interval, peak torso pitch rate fell from 5.260 to 2.403 rad/s and head pitch rate fell from 3.535 to 1.202 rad/s. Peak joint displacement from the socket increased from 0.339 to 0.357 m and peak foot speed from 19.63 to 20.12 m/s. Minimum sole spacing held at 0.225 m.

Each row shows two moments with the original on the left of each pair. Compare the [bay](proofs/expedition-air-turn-CwwiKwkh/study-0.webp), [drake](proofs/expedition-air-turn-CwwiKwkh/study-6.webp) and [opposite side](proofs/expedition-air-turn-CwwiKwkh/study-12.webp) in headless Chrome during a late reversal. The [mounted browser run](proofs/expedition-air-turn-CwwiKwkh/rider.webp) switches from W to S after Space and checks the change in travel direction. Native visual comparison remains open.

Passed `godot --headless --path godot --script "$PWD/scripts/field_jump_test.gd"` and `node client/e2e/expedition-mount.mjs 21254 --steer-jump`. Append `-- --steer-landings` to the Godot command for steering alone.

## December 17 · Landing into a sidestep

Narrow mounts make room for their feet when landing sideways at a walk or changing gait. They keep planted feet anchored over a longer step and ease the hind foot through the middle of a long return swing. The jump arc and travel speed are unchanged.

The [contact measurements](proofs/expedition-walk-landing-jkLf7KCJ/landings.csv) compare the mount code in 1dbdc2df with the revision. Each of 189 rows reports the worst result over eight directions, covering nine mounts at seven speeds and 30, 60 and 120 Hz. Minimum separation between paired sole points increased from 0.002 to 0.167 m. Peak planted slide fell from 0.6733 to 0.012 m/s and peak foot speed fell from 33.86 to 15.85 m/s. These are point measurements. They do not prove that every mesh clears every other mesh.

Read each row as two successive pairs, original on the left and revised on the right. In Chrome compare the [bay from the front](proofs/expedition-walk-landing-jkLf7KCJ/study-0.webp), [drake](proofs/expedition-walk-landing-jkLf7KCJ/study-6.webp) and [bay from behind](proofs/expedition-walk-landing-jkLf7KCJ/study-12.webp) from 0.10 to 0.43 seconds after touchdown at 2.5 m/s. The [production browser run](proofs/expedition-walk-landing-jkLf7KCJ/ride.webp) uses Shift, E and Space and remounts after a save reload.

Run `godot --headless --path godot --script "$PWD/scripts/field_jump_test.gd"` for the full suite including turns between landing groups. Append `-- --walk-landings` for the seven speeds alone. The full run and `node client/e2e/expedition-mount.mjs 21253 --walk-jump` passed. Native visual comparison remains open.

## December 17 · Retrying the Archivist

From server, `KITHLANDS_PILGRIMAGE=7331/profiles,7331/profiles-only KITHLANDS_PILGRIMAGE_LOOT=auto go test ./cmd/mill_preview -timeout 60m -run '^TestPilgrimage$' -v -count=1` compared [two fresh campaigns](proofs/expedition-7331-fka300lT/profiles.txt). The active player completed 384 encounters with no knockdowns. The basic attack run failed at encounter 245 against the Undertow Archivist. That driver expects a clear on the first attempt. The two runs arrived with different combat histories.

For a controlled comparison, run `KITHLANDS_PILGRIMAGE=7331/profiles-archivist KITHLANDS_PILGRIMAGE_LOOT=auto go test ./cmd/mill_preview -timeout 60m -run '^TestPilgrimage$' -v -count=1`. [Four replays](proofs/expedition-7331-fka300lT/retry.txt) started with the same party, health, positions, mana and cooldowns. With active counters the lowest health was 60%. Skipping counters cost one knockdown. Basic attacks with companion skills led to a wipe. The same approach with the wound penalty disabled left 4% health at the lowest point.

The retry saves the defeated party at camp, loads it again and checks the secured wardens. The player resumed at cf15, defeated the boss with active skills and finished with no further knockdowns. Repeating the claim left exactly one compass. This recovery rule applies to the rescue instance. The open world uses graveyards.

## December 17 · Safe Ricochet targets

With threat avoidance on, Kest used to hold Ricochet whenever the first nearby enemy had no tank threat, even if another enemy was safe. Kest now skips unsafe targets both when choosing the cast and at impact. If all secondary targets are risky, Kest holds the cast. If that happens after paying for the shot, the primary still lands once. The player keeps their target.

From server run `go test ./cmd/mill_preview -run '^Test(ProfileChainLateArrival|ProfileSafeStrike|TechniquePaidCastAndNoPhantomBounce)$' -count=1`. This covers an eligible third enemy, an over-cap second enemy, targets entering or losing tank coverage mid-cast, handoffs, and mana accounting. The profile, technique, hybrid, tactics and relic tests and `make balance-sim` also passed. In [manual play](proofs/expedition-safe-flight-FHopPzOb/manual.webp), `node client/e2e/expedition-party-battle.mjs 21251 --ricochet --headless` verified all three flight segments. The automatic selection cases ran in Go.

## December 17 · Alternate pledges and Black Flood

On 312bc51d, [seed 7331](proofs/expedition-7331-fka300lT/alternate.txt) completed all 27 steps of the nine alternate companion routes, all Vale quest book entries, the wild roads and caches, every cooperative and the third contracts. The driver approached quests locally 659 times. Its 45 save and reload checks reached a maximum save size of 307,679 bytes. From server run `KITHLANDS_PILGRIMAGE=7331/grand-alt KITHLANDS_PILGRIMAGE_LOOT=auto go test ./cmd/mill_preview -timeout 60m -run '^TestPilgrimage$' -v -count=1`.

The party still had at least 47% health at its lowest point through High Water. Rook fell at Ilyra’s span on encounter 654, the only knockdown in 708 encounters. The party completed Black Flood and returned with 2,898 gold. The cooperative sequence reduced gold from 4,144 to 610. That sequence included supply collection and crafting. Combat occupied 16% of the entire run. This route used automated decisions and fresh saves. It leaves human difficulty, historical saves and the other pledge choices to check separately.

## December 17 · Patrol journal

The [previous journal](proofs/expedition-journal-RnZJz6V9/1891.webp) left both enemy levels and site counts below the fold. The [updated journal](proofs/expedition-journal-RnZJz6V9/1892.webp) puts them above the reward at 1280 × 720. The server also omits the duplicate destination from unaccepted patrol descriptions.

Run `node client/e2e/expedition-council.mjs 21250 alden --patrol` to compare Elin’s offer with the active quest and open the journal. Run `godot --headless --path godot --script "$PWD/scripts/field_journal_test.gd"` to check display order. The Vale chain, split save, migration and journal tests passed.

## December 17 · Patrol levels

Warden Elin’s [quest offer](proofs/expedition-patrol-levels-2LckFQ8x/offer.webp) and [active quest](proofs/expedition-patrol-levels-2LckFQ8x/active.webp) show the level at each site. When only one unfinished patrol is at or below the hero’s level, the tracker recommends that site first. Otherwise it recommends the closer unfinished site. Either order earns credit.

Run `node client/e2e/expedition-council.mjs 21249 alden --patrol` to check both layouts and confirm acceptance leaves the hero still. From server, `go test ./cmd/mill_preview -run '^TestPatrolLevelDirections$'` checks levels during respawn across 13 quests and checks directions after reload and level gain on The Night Watch and Waterline.

## December 17 · Turning into a throw

The Copper Thief turns through the windup to face a crossing player. In [50 paired throws](proofs/expedition-throw-turn-G53km2wH/throws.csv), the highest turn rate fell from 49.68 to 18 radians per second. The largest facing error at release fell from 5.54 degrees to less than 0.1 degree. The stone left the hand on the same frame in every pair. Damage, range and targeting are unchanged.

Run `godot --headless --path godot --script "$PWD/scripts/field_contacts_test.gd"` for five starting angles, both crossing directions at 4.6 m/s and 12, 24, 30, 60 and 120 Hz. The volley, creature contact and reaction suites also passed. In Chrome, [Alden crosses the road as the stone arrives](proofs/expedition-throw-turn-G53km2wH/crossing.webp). Run `node client/e2e/expedition-party-battle.mjs 21247 --lane --crossing --headless` to check movement, a return arrow and another opening throw after retry.

## December 17 · Aiming on the move

An archer turning to a target behind them could swing through nearly 90 degrees in one frame at 24 Hz and still release facing slightly off target. The turn now follows the time left in the draw, with a speed limit through recovery. This changes the rendered pose only.

Run `godot --headless --path godot --script "$PWD/scripts/field_volley_test.gd"`. The [63 paired trials](proofs/expedition-moving-draw-EBqUQMYR/aim.csv) use seven Pine Hunter and Skald builds at 24, 60 and 120 Hz. The archer moves at 3.5 m/s while strafing either way against a crossing target or retreating from a stationary target. Peak rotation dropped from 37.69–49.80 to 16.50 radians per second. Horizontal shaft error at release dropped from 0.62–2.33 degrees to below 0.1 degree. Each shot released once, within one rendered frame of the scheduled time. The full stride, support and motion tests passed.

[Watch Kest draw and release while moving](proofs/expedition-moving-draw-EBqUQMYR/kest.webp). Headless Chrome ran `node client/e2e/expedition-party-battle.mjs 21246 --ricochet --draw --strafe --headless`. The test requires movement before and after the skill event and checks all three targets. The screenshot sequence shows the moving draw. The behind-the-archer turn is measured separately in Godot.

## December 17 · Landing near residents

With the camera close behind the hero, a landing could leave the lens inside a resident. Interactive residents now step out of view when they cover the center of the hero or intersect the camera. The wider threshold still applies to ordinary pedestrians. A hidden quest giver’s body, contact shadow and quest marker disappear together, and the hidden body cannot take a click. Combat retains its previous visibility rules.

[Sol and Vara after landing](proofs/expedition-resident-view-DpN1gsFu/landing.webp) compare the same input sequence on 21240 and 21244. Frame timing can shift the stopping point. [Vara on 21243](proofs/expedition-resident-view-DpN1gsFu/vara.webp) stopped closer to the original spot, before the marker visibility change. Repeat `node client/e2e/expedition-turn.mjs 21244 --jump --arc --hero=sol --profile-view` for each hero. In headless Godot, field_travel_camera_test.gd used a disposable TestMountFixture with the mount purchased. It checked the lens inside an interactive host, visibility after orbiting away, photo mode, combat and the mounted party. The field_pick_test.gd and field_quest_hosts_test.gd runs covered mouse and touch picking, including hidden bodies at 13 quest hosts.

## December 17 · Shop awnings

In the starter settlements for Mira, Kest and Oren, the wall faded when the camera passed behind a workshop, but the fabric still covered the character. The awning now uses the same visibility mask. [Compare the original view, standing, airborne and landed](proofs/expedition-awning-6oVdvITX/awning.webp) in that order. The three rows follow Mira, Kest and Oren.

The initial headless Chrome pass used `node client/e2e/expedition-turn.mjs 21240 --jump --arc --roster --profile-view`. Review the original [Alden, Rook and Mira](proofs/expedition-awning-6oVdvITX/set1-1848.webp), [Brin, Kest and Fenn](proofs/expedition-awning-6oVdvITX/set2-1848.webp) and [Vara, Oren and Sol](proofs/expedition-awning-6oVdvITX/set3-1848.webp) views. Each row samples a standing jump, then a moving jump, steering and a stop. Captures use browser time and do not sample every animation frame. The moving camera returns behind the character. See the landing review above for the blocked views after Vara and Sol stop.

Repeat `node client/e2e/expedition-turn.mjs 21242 --jump --arc --hero=mira --profile-view` with mira, kest and oren. In both builds the standing jump preserved position and the moving jump covered more than half a meter.

## December 17 · Arm swing while backing up

Alden’s sword hand used to swing forward with the boot on the same side when backing up. [Compare the original top row with the corrected lower row](proofs/expedition-backstep-JdMhzP1P/steps.webp). The shoulder, elbow and torso now follow the forward component of the smoothed direction, so a reversal passes through neutral. The swimmer and mounted poses retain their own timing.

Run `godot --headless --path godot --script "$PWD/scripts/field_stride_test.gd"`. The [192 comparisons](proofs/expedition-backstep-JdMhzP1P/hands.csv) measure wrist and ankle movement along the actor’s forward axis after a second of travel. Across eight walking races, both sides, 30, 60 and 120 Hz, and speeds of 1.5 and 4.2 m/s, all 96 backward correlations changed from above +0.97 to below −0.97. All 96 forward correlations stayed below −0.97. For the side view run `node client/e2e/expedition-turn.mjs 21241 --backpedal --hero=alden`. The original used 21240.

## December 17 · Heartwood camera clearance

The low camera behind Heartwood Den’s wall could see through the wall, but a glowing trunk still hid Rowan and Vesper. [Compare the same angle before and after](proofs/expedition-heartwood-7J3GaSod/tree.webp). The bark now uses the party and target visibility masks. The upper branches remain visible throughout the [cast, stagger and recovery](proofs/expedition-heartwood-7J3GaSod/fight.webp).

Run `node client/e2e/expedition-party-battle.mjs 21240 --court --counter --headless --profile-view --low` to repeat the fight in Chrome. Build 21239 supplied the obstructed view.

## December 17 · Wolf stagger

[Watch Vesper lower the head and shoulders, then rise](proofs/expedition-stagger-NMtY5ROW/vesper.webp) as Daze wears off. The wolf rig bends the legs, pins the ears and quiets the tail. In headless Godot, the four paw contacts stayed within 3 mm per unit of scale during a stationary 0.8-second stun and recovery at 30, 60 and 120 Hz, at both normal and 1.52 scale. The test samples each paw from the first frame of the stun.

Run `godot --headless --path godot --script "$PWD/scripts/field_creature_contact_test.gd"`. The staged patrol, motion and reaction scripts also passed. Headless Chrome defeated Vesper using `node client/e2e/expedition-party-battle.mjs 21239 --court --counter --headless --profile-view`. Adding `--low` revealed an obstructing tree.

## December 17 · Enemy stun countdown

Daze replaces the interrupted cast with a violet countdown in the [target panel](proofs/expedition-stun-nYHfm12F/broken.jpg). In the [Vesper sequence](proofs/expedition-stun-nYHfm12F/sequence.webp), Briar circle at 2.2 seconds gives way to 1.7 seconds of stun, then Vesper resumes targeting Rowan. Distance and quest credit stay legible. The server reports remaining time only for active enemies.

Run `node client/e2e/expedition-party-battle.mjs 21238 --court --headless --counter` against the staged web build. From server, `go test ./cmd/mill_preview -run '^TestStunFrames$' -count=1` checks normal and enraged Daze, reload, inactive targets and expiry.

## December 17 · Diving strike and Howling leap

A Mill Bat leaves twin wing trails and a Briar Wolf rakes three claw marks across the ground. The direction comes from the attacker’s approach. Both complete the attack gesture on a [clean dodge](proofs/expedition-pounce-z5Jo285t/dodge.webp) and release once at the center of the original 2.35 m warning. Alden kept 35 HP after stepping clear. [Standing inside](proofs/expedition-pounce-z5Jo285t/hit.webp) left him with 27 HP against the bat and 21 against the wolf. [Reduced motion](proofs/expedition-pounce-z5Jo285t/reduced.webp) removes the airborne fragments and holds the trails still as they fade.

Run `node client/e2e/expedition-party-battle.mjs 21237 --dive` and repeat with `--howl` in place of `--dive`. Each passed on its own, with `--dodge` and with `--dodge --reduced` in headless Chrome. The Go release tests cover basic attacks, hits, dodges, interrupts and Tempest. Both browser fixtures reload an active warning. Headless Godot checked den boundaries, direction, shared geometry and sound routing. The isolated wing and bark cues peaked at 0.1611 and 0.1330 on the Effects bus. The Brotli pack grew by 2,571 bytes relative to build 21236. Native visual and listening checks remain open.

## December 17 · Copper Thief Rockfall

[Warning, hit and recovery](proofs/expedition-rockfall-4DppDHRc/sequence.webp) in Coldwater Reach. Standing inside the 2.35 m circle cost Alden 19 HP. [Stepping clear](proofs/expedition-rockfall-4DppDHRc/dodge.webp) left him at 35 HP. Both produced one impact at (11, −33). The [first version](proofs/expedition-rockfall-4DppDHRc/first.webp) had evenly spaced cracks. The revision breaks up the seams and sends 46 tumbling stones out through the dust. [Reduced motion](proofs/expedition-rockfall-4DppDHRc/reduced.webp) holds the dust and cracks still, omits the stones and fades out. The impact uses a single mesh surface and adds 1,614 bytes to the Brotli pack compared with build 21233.

Run `node client/e2e/expedition-party-battle.mjs 21236 --rockfall`, then repeat with `--dodge` and `--dodge --reduced`. TestRockfallFixture checks an active cast across reload. TestRockfallRelease distinguishes a hit, dodge, basic throw, interrupt and Tempest. Headless Godot ran field_rupture_test.gd, field_audio_test.gd and field_audio_mix_test.gd. The fracture sound reached 0.1534 peak on the Effects bus. The rupture test now rejects a broken shader even when Godot still creates its material. Checked against a failing intermediate export. Native visual and listening checks remain open.

## December 17 · Smoother jump camera

At close zoom the camera used to follow the vertical velocity of the character, including the abrupt start and end of flight. It now eases toward the apex and back to rest. The character and mount retain their own timing, ground contacts and compression. Reduced motion still suppresses the jump camera.

Headless Godot ran `scripts/field_jump_test.gd` with `-- --camera` and separately with `-- --contacts-only`. The [54 response measurements](proofs/expedition-jump-camera-3zQfFzMs/response.txt) compare the old and new vertical inputs before camera distance weighting, in meters per second and meters per second squared. At 60 Hz Alden’s peak input speed fell from 5.94 to 3.91 on foot and from 3.59 to 2.42 in the saddle. Every sampled camera curve reached at least 98% of the jump height.

Headless Chrome ran `node client/e2e/expedition-turn.mjs 21233 --jump --arc` and repeated the route on 21232. [Alden](proofs/expedition-jump-camera-3zQfFzMs/alden.webp) and [Fenn](proofs/expedition-jump-camera-3zQfFzMs/fenn.webp) show a standing jump followed by travel, steering and a stop. The upper row shows the prior build. Captures vary in timing. [Side view in the saddle](proofs/expedition-jump-camera-3zQfFzMs/saddle.webp) uses `node client/e2e/expedition-mount.mjs 21233 --standing-jump --close --profile`. Native visual checks remain open.

## December 17 · Changing pace on a bend

The renderer keeps the speed estimate through diagonal turns and starts a fresh estimate when the player changes pace. With alternating 67 and 133 ms updates at 60 Hz, a seven-second replay had [46 nearly stationary frames](proofs/expedition-bends-VYcuTKUr/before.txt) during continuous movement. The same route [had none after the change](proofs/expedition-bends-VYcuTKUr/after.txt). At the worst point in the 24 replays the actor trailed the latest server position by 0.85 m. Sharper turns beyond 60 degrees still reset the estimate.

Headless Godot ran `scripts/field_cadence_test.gd` and `scripts/field_stride_test.gd`. The 120 straight and 24 mixed replays passed at 30, 60 and 120 Hz. Gaps are in units of 1/30 second. Stalls count frames below 5% of requested speed. The [27 character replays](proofs/expedition-bends-VYcuTKUr/feet.txt) check unselected party members through departure, repeated diagonal turns, changes between walking and running, and arrival. The eight walkers kept planted ankle drift below 3 mm. The swimmer checks movement and arrival only.

Headless Chrome ran `node client/e2e/expedition-turn.mjs 21232 --walk`. [Alden](proofs/expedition-bends-VYcuTKUr/alden.webp) and [Fenn](proofs/expedition-bends-VYcuTKUr/fenn.webp) show Shift movement, diagonal input, release into a run and rest. These captures check the live controls. The timing measurements come from the deterministic replays.

## December 17 · Longer gaps between guide positions

A guide can cover more than three meters while the client waits for an update. The renderer now considers how long the position held before deciding whether to relocate the guide. In a one-second gap at 60 Hz the Vale guide previously [snapped 4.85 m in one frame](proofs/expedition-guide-gap-C5PLnCeB/before.txt). The guide now turns and runs back at up to 6.06 m/s.

Headless Godot ran `scripts/field_civic_test.gd` with [135 reversals](proofs/expedition-guide-gap-C5PLnCeB/after.txt) across nine lineages at 30, 60 and 120 Hz. The existing 100, 300 and 500 ms gaps still allow one second to settle. The new 800 and 1,000 ms cases allow 1.5 seconds after the target stops. All finished within 4 mm. Peak separation reached 6.69 m during the longest delay. A separate 9 m relocation still took effect immediately.

Headless Chrome ran `node client/e2e/expedition-turn.mjs 21231 --guide --escort --delayed --long-gap` and the same route on 21229. The [Vale courier](proofs/expedition-guide-gap-C5PLnCeB/alden.webp) and [reef swimmer](proofs/expedition-guide-gap-C5PLnCeB/fenn.webp) show the earlier build above the new one. The test holds the guide’s position in game responses for a second. Frame timing varies between captures. Native visual review is still open.

## December 17 · Returning to a saved hero

When slot one has a hero and Chrome downloads the engine, the browser starts loading shared scenery after both core files finish. Godot consumes the same response and checks the archive digest. The request starts around 7.7 seconds instead of 12 seconds on the connection below. No archive request appeared on warm reload. A cold engine download is a hint and can occur even if the player still has the scenery on disk.

| Saved region | Previous cold reveal | Two cold runs | Two F8 reloads |
| --- | ---: | ---: | ---: |
| [Glasshouse Hollow](proofs/expedition-startup-AZKfMnAQ/arrival1777.webp) | 23.69 s | 20.98 and 20.97 s | 6.99 and 6.80 s |
| [Ashfall Orchard](proofs/expedition-startup-AZKfMnAQ/arrival1776.webp) | 23.05 s | 27.86 and 20.83 s | 7.08 and 6.69 s |

Run `node client/e2e/expedition-return.mjs 21229 fenn --tablet` and repeat with rook. The [timings](proofs/expedition-startup-AZKfMnAQ/) use the Chrome settings below. Both regions requested the shared archive once. The download began before the first game state request. The slower Ashfall run finished that transfer at 16.99 seconds and took another 10.87 seconds to reveal the field. Startup time still varies. Run `node client/e2e/expedition-pack-retry.mjs 21229` to check that creation skips scenery and a [corrupt archive can be replaced](proofs/expedition-startup-AZKfMnAQ/retry1771.webp) without creating a second hero.

## December 17 · Browser game state compression

Chrome loaded a saved hero with an empty cache and reloaded from the F8 menu. The shell requests gzip from the existing Go endpoint, then hands Godot the decoded stream without the compressed length or encoding. The native client keeps its own decoder. TestFieldWireGzip, TestLootSectionInvalidation and TestFieldSectionInvalidation passed. The browser workshop test covered [crafting and reloaded bags](proofs/expedition-transfer-CVm0zrLG/work.webp), gathering, trades and saved filters.

| Saved region | First state bytes before → after | Median subsequent state bytes before → after on cold run | MB by reveal cold / reload | Seconds to reveal cold / reload |
| --- | ---: | ---: | ---: | ---: |
| [Glasshouse Hollow](proofs/expedition-transfer-CVm0zrLG/fenn1762.webp) | 500,919 → 105,208 | 76,651 → 18,180 | 33.24 / 0.12 | 23.69 / 7.52 |
| [Ashfall Orchard](proofs/expedition-transfer-CVm0zrLG/rook1763.webp) | 501,930 → 105,224 | 76,643 → 18,193 | 32.56 / 0.12 | 23.05 / 7.30 |

Run `node client/e2e/expedition-return.mjs 21227 fenn --tablet` and repeat with rook. These are individual headless Chrome runs with touch emulation at 1024 × 640 and 20 Mbps down, 5 Mbps up and 60 ms latency on a Mac running other tests. Timing includes rendering and compilation. Resource Timing counts completed same-origin transfers at the start of the reveal. The full logs also include later game updates and background music. The cold runs waited for the score before opening the save menu. Refreshing mid-request in an earlier run produced a fetch error during navigation. The save-menu path passed. Physical Android performance and recovery during forced refresh need separate checks.

[Reef before](proofs/expedition-transfer-CVm0zrLG/fenn-plain-cold.json) · [reload](proofs/expedition-transfer-CVm0zrLG/fenn-plain-reload.json) · [reef after](proofs/expedition-transfer-CVm0zrLG/fenn-gzip-cold.json) · [reload](proofs/expedition-transfer-CVm0zrLG/fenn-gzip-reload.json) · [orchard before](proofs/expedition-transfer-CVm0zrLG/rook-plain-cold.json) · [reload](proofs/expedition-transfer-CVm0zrLG/rook-plain-reload.json) · [orchard after](proofs/expedition-transfer-CVm0zrLG/rook-gzip-cold.json) · [reload](proofs/expedition-transfer-CVm0zrLG/rook-gzip-reload.json)

## December 17 · Moss Jelly acid surge

[Warning, impact and recovery](proofs/expedition-acid-FAkEjNKd/sequence.webp) in headless Chrome on Roundroot Lane. Holding E until clear of the 2.35 m mark [left Alden at 35 HP](proofs/expedition-acid-FAkEjNKd/dodge.webp). Standing still took him to 27 HP. Both runs saw one impact at (−10, 20). The [first pass](proofs/expedition-acid-FAkEjNKd/1745.webp) had an overly bright continuous rim. [The revision](proofs/expedition-acid-FAkEjNKd/1747.webp) breaks the highlights into smaller patches. [Reduced motion](proofs/expedition-acid-FAkEjNKd/1749.webp) omits flying drops and holds a low profile. The effect reuses one indexed mesh, fades within 620 ms and adds 1,687 bytes to the Brotli web pack measured against build 21224.

Run `node client/e2e/expedition-party-battle.mjs 21226 --acid`, then repeat with `--dodge` and `--reduced`. TestAcidFixture checks an in-progress save and TestAcidRelease covers a basic shot, hit, dodge, interrupt and Tempest replacement. The Godot rupture, audio, audio mix and 46-scene export tests passed headless. The isolated splash reached 0.1471 peak on the Effects bus. Native visual and listening checks remain open.

## December 17 · Contract gear on the bench

TestBenchedContractPreview equips Brin’s existing hammer, records a comparison at the reward’s quality, swaps Brin for Alden, saves and reloads the ready contract. The existing hammer remains assigned to Brin and contributes no stats to Alden. Its stats still count when comparing Brin’s reward.

Headless Chrome ran `node client/e2e/expedition-council.mjs 21224 brin --benched` and opened Carver Tarn’s conversation. [Before](proofs/expedition-benched-BaGb5iEh/1738.webp), the Craghammer of the Kingfisher showed +8 power, +1 armor and +1 haste. [After](proofs/expedition-benched-BaGb5iEh/1739.webp), the same reward shows +1 power, +1 haste and −1 ward. TestContractBonusPreview, TestContractTurnIn for all nine regions and TestBenchedContractPreview passed.

## December 17 · Delayed guide updates

With a 300 ms gap just after a reversal, the old guide [jumped 3.23 m in one frame at 60 Hz](proofs/expedition-delay-clePCpKr/before.txt). The first column in that trace counts 100 ms intervals. The renderer now distinguishes a large change between server positions from a guide catching up after a turn.

Headless Godot ran scripts/field_civic_test.gd with [81 reversals](proofs/expedition-delay-clePCpKr/routes.txt) covering all nine guides at 30, 60 and 120 Hz and gaps of 100, 300 and 500 ms. Peak speed stayed below 6.21 m/s with zero backward travel. Every route finished within 4 mm of its target and honored a separate 9 m relocation. During a half-second gap the guide can temporarily trail by 4.26 m. A single server displacement of 3 m or more can still trigger relocation.

Headless Chrome ran `node client/e2e/expedition-turn.mjs 21224 --guide --escort --delayed` and repeated the same test on build 21223. The test injects guide coordinates into live responses after accepting an escort and holds one position for at least half a second. Compare [the courier](proofs/expedition-delay-clePCpKr/alden.webp) and [the swimmer](proofs/expedition-delay-clePCpKr/fenn.webp). Each image shows two rows before and two rows after. Frame spacing varies, so timing measurements come from the Godot test.

## December 17 · Escort reversals

Headless Godot ran scripts/field_civic_test.gd. Nine guides at 30, 60 and 120 Hz chased a target moving at 4.85 m/s with position reports every 100 ms. On a sudden reversal, [backward travel of 0.780 to 0.831 m](proofs/expedition-escort-turn-ojLWq7mQ/before.txt) fell to [zero at all three rates](proofs/expedition-escort-turn-ojLWq7mQ/after.txt). The guide pauses to pivot, increasing peak separation from 1.016 m to 2.405 m. All 27 reached the final position within 5 mm. The longest separation still needs review under delayed network updates.

Headless Chrome ran `node client/e2e/expedition-turn.mjs 21223 --guide --escort --reverse` and the same route on build 21222. The [Vale courier](proofs/expedition-escort-turn-ojLWq7mQ/alden.webp) and [reef guide](proofs/expedition-escort-turn-ojLWq7mQ/fenn.webp) follow a forward run, a right strafe and a left reversal. The upper row shows the earlier build. Screenshots vary in timing and route, so the distances above come from the controlled Godot test. Native visual review remains open.

## December 17 · Comparing quest rewards

The nine starter routes used normal movement, objectives and a mid-quest reload in TestCouncilFixture with KITHLANDS_COUNCIL_REWARD=1. Each reached its own host ready for payment. The browser test uses that saved state. With Kit at 844 × 390, [compare the old and new page](proofs/expedition-quest-layout-B2eNYOHw/landscape.webp). The claim button grew from 23 to 45 pixels high. The sheet uses two columns when they enlarge the content by more than 16% in landscape.

Headless Chrome ran `node client/e2e/expedition-council.mjs 21223 alden --reward`. A tap [selected the gloves](proofs/expedition-quest-layout-B2eNYOHw/picked.webp). Rotation kept the selection. [Changing to boots and confirming](proofs/expedition-quest-layout-B2eNYOHw/touch.webp) paid Weirguard Reef sabatons of the Oak. Keyboard input also completed the claim. Headless Godot ran scripts/quest_sheet_test.gd, including topic changes before selection, pending replies, rotation and duplicate input. The web export decoded 46 scenes and 1,620 surfaces. Physical tablet verification remains open.

## December 17 · Both starter rewards

From server, `go test ./cmd/mill_preview -run '^TestDetour(Campaign|Founders)$' -count=1 -v` passed 18 fresh reward routes and 38 founder career runs. Each reward route walks the errand, reloads during the work, reopens the conversation after a second reload at the host, chooses one item and reloads after payment. Repeating the reply must leave gear, materials, XP, gold and the stored receipt unchanged. The 38 career runs check the first choice with the mid-quest reload.

These are the current level-one offers. Each includes two units of the listed material and one choice of gear. The earlier measured routes below used different rewards and fewer conversations. The server driver exercises gameplay actions and saves. It does not verify how the choice reads on screen.

| Quest | XP | Gold | Material | Gear choices |
| --- | ---: | ---: | --- | --- |
| The last bread boat | 24 | 22 | Trout | Hands or feet |
| Breath of the caldera | 18 | 18 | Amber | Wrists or shoulders |
| A garden after dark | 20 | 16 | Blossom | Waist or hands |
| Under the counting house | 15 | 15 | Silver | Head or wrists |
| The wind census | 16 | 16 | Fern | Feet or shoulders |
| Names in the glass | 19 | 20 | Reed | Hands or waist |
| The second sunrise | 18 | 18 | Crystal | Shoulders or head |
| A gift for the sleepers | 18 | 18 | Honey | Wrists or feet |
| On both sides of the tide | 16 | 16 | Sage | Waist or head |

## December 17 · Mounted walking turns

Holding Shift and steering through a corner used to drag the inside foot. Mounts now take shorter steps around the bend, move the free leg around the supporting foot and begin lifting earlier. Releasing the turn opens the stride again.

[Paired measurements](proofs/expedition-walk-turn-3WH35V7C/turns.csv) compare the previous browser staging tree at 3942ae4c with the new solver. The test uses the actual rider, 10 Hz position updates and continuous steering at 2.4 radians per second. Each row combines left and right turns with straight approaches and exits. Across nine models, two speeds and three simulated frame rates, peak planted sole or toe drift fell from 3.2359 to 0.0012 m/s. Minimum distance between opposite foot centers increased from 12.9 to 18.5 cm. The largest swing speed rose from 10.683 to 11.313 m/s. At Shift speed at least two feet stayed down. Run `godot --headless --path godot --script "$PWD/scripts/field_jump_test.gd" -- --walk-turns` to repeat.

Straight walking views in Chrome on build 21220 show [Alden](proofs/expedition-mounted-walk-cw1Axx11/walk.webp), [Brin](proofs/expedition-walk-turn-3WH35V7C/brin.webp), [Fenn](proofs/expedition-walk-turn-3WH35V7C/fenn.webp), [Kest](proofs/expedition-walk-turn-3WH35V7C/kest.webp), [Mira](proofs/expedition-walk-turn-3WH35V7C/mira.webp), [Oren](proofs/expedition-walk-turn-3WH35V7C/oren.webp), [Rook](proofs/expedition-walk-turn-3WH35V7C/rook.webp), [Sol](proofs/expedition-walk-turn-3WH35V7C/sol.webp) and [Vara](proofs/expedition-walk-turn-3WH35V7C/vara.webp). Wings and foliage hide parts of the riders in profile. The rider contact test checks seat, reins and stirrups through the walk and both turns. The fountain obscures part of the stag’s stride.

The full headless field_jump_test.gd suite passed, including 54 rider contact runs. Build 21221 passed the 46-scene check. [See the bay turn and straighten](proofs/expedition-walk-turn-3WH35V7C/turns.webp) in frames from `node client/e2e/expedition-mount.mjs 21221 --walk --walk-turns --brake`. The new solver still needs visual review on rough paths and the other eight mounts in turns.

## December 17 · Walking in the saddle

All nine mounts used a gallop even at walking speed. A slow stride now has four separate footfalls and a longer planted interval. Releasing Shift blends back into a run. The sound cues follow individual contacts through the transition.

[Measurements](proofs/expedition-mounted-walk-cw1Axx11/contacts.csv) cover level ground at 30, 60 and 120 simulated frames per second. In all 54 steady walks at 0.72 and 1.47 m/s the minimum number of planted feet rose from zero to two. The largest saddle excursion fell from 16.4 cm to 4.3 cm. An additional 27 cases at 2.5 m/s check intermediate gait contacts and sound events. Sound counts cover emitted cues, not speaker output. Each case also switches repeatedly between the sampled pace and 6.67 m/s.

Run `godot --headless --path godot --script "$PWD/scripts/field_jump_test.gd" -- --walk-only` for the gait checks. The full jump suite passed after separating gait changes from quick restarts. The focused suite passed again after the audio change. In Chrome, `node client/e2e/expedition-mount.mjs 21220 --walk --brake` checks the Shift input and shows [Alden walking](proofs/expedition-mounted-walk-cw1Axx11/walk.webp) and [running into a jump](proofs/expedition-mounted-walk-cw1Axx11/jump.webp). See the mounted walking turns entry above for the remaining eight profiles.

## December 17 · Inspect supplies

The [Bell ash preview](proofs/expedition-supplies-5NiG0DxQ/review.webp) fits all five recipes. [Touch pickup](proofs/expedition-supplies-5NiG0DxQ/touch.webp) shows the item before inspection, the projected bag count and the receipt. Inspection leaves the inventory revision unchanged.

Build 21217 passed 46 scene checks, headless field_loot_window, field_loot_select, field_action_keys and field_finds, and both Chrome runs of `node client/e2e/expedition-loot.mjs 21217` with `--camp --inspect` and `--inspect --cycle --long-name`. The prior server revision 8dd02692 passed `make test`.

## December 17 · Overlapping attacks

When an attack is due during a server update, Guard can still cover a second warning that remains active. The first hit resolves before the shield goes up. A single expired attack or two warnings expiring together cost no mana and start no cooldown.

In `TestOverlappingGuard` the first attack had 50 ms left and the second had 800 ms left. With a 100 ms update the first dealt 8 damage with or without Guard. After save and reload, the second dealt 14 without Guard and 3 with Guard. The targeted counter regressions and `make balance-sim` passed. Headless Chrome defeated Vesper in build 21215 using `node client/e2e/expedition-party-battle.mjs 21215 --court --counter --headless`. The Go fixture isolates the two deadlines.

## December 17 · Skill and loot keys

[Before and after](proofs/expedition-bindings-vWrcL9R4/shortcut.webp) show Strike assigned to Y and the second slot assigned to 0. Build 21214 advertised Y twice and never sent Strike. In 21215 the saved bindings still work and the loot prompt shows 1. With two drops nearby, headless Chrome observed the Strike request with both drops untouched, then used 1 to [inspect and cycle between the bodies](proofs/expedition-bindings-vWrcL9R4/pickup.webp). Shift+1 took only the bat’s 7 gold. Shift-click took the wolf’s gear and gold.

Run `node client/e2e/expedition-loot.mjs 21215 --quick --rebound`. Headless field_action_keys_test.gd, field_loot_select_test.gd and field_loot_window_test.gd cover the default, fallback, undo, guide, prompts and selection.

## December 17 · Residents on raised paths

[Matched browser poses](proofs/expedition-deck-MAlsHwKe/contacts.webp) show Alden, Brin and Kest from top to bottom. The left column uses the terrain alone. The right includes the actual plank and stone meshes with neutral materials. Residents now stand on the deck and span a missing grid sample at a narrow seam when both neighbors support the foot. Leaving a region discards its cached heights.

Run `godot --headless --path godot --script "$PWD/scripts/field_stream_test.gd"`. The test places the courier paths on a slope and samples each courier through 330 frames of walking and turning at 60 Hz. Across the eight walking models the deepest heel or toe marker went from [27.5 mm](proofs/expedition-deck-MAlsHwKe/before.txt) to [4.8 mm](proofs/expedition-deck-MAlsHwKe/after.txt) below the expected surface. Fenn’s check covers body height only. The test also checks the outer edge, unloading and 40,224 raw interpolation samples. It does not cover every approach to a deck or every plaza layout.

## December 17 · Courier boots on ramps

[Three consecutive browser poses](proofs/expedition-crossings-HA2NlrZ5/steps.webp) show Brin on an 18% incline. The left column uses 0009ad3c and the right uses the new foot placement. Each row advances 12.5 mm. In the old version the front of the boot cuts through the ramp until the whole sole suddenly pitches up. The new version reads the height under each end of the boot where the grade changes and bends the knees to keep the leg within reach.

Run `godot --headless --path godot --script "$PWD/scripts/field_civic_test.gd" -- --crossings`. The test uses both ends and directions of each walking lineage’s own incline, four offsets within a step and 241 samples per pass. In [the original 128 passes](proofs/expedition-crossings-HA2NlrZ5/before.txt), the worst displacement of the steadier boot between samples was 45.6 mm and the deepest heel or toe penetration was 80.6 mm. [After the change](proofs/expedition-crossings-HA2NlrZ5/after.txt) those were 1.2 mm and 9.6 mm. The markers measure the sole centerline. Cross-slope motion, uneven paving, swimmers and native playback need separate review.

## December 17 · Loot during a party switch

[Before F2, after F2 and after expiry](proofs/expedition-click-oljAbAzB/qkGwbW-handoff.webp) show Alden handing control to Rook while the list still shows 11 gold and the Stonecut edge of the Kingfisher. The bat’s 7 gold remained on the ground. The party frame marks the new leader while the receipt has priority. The headless field_finds_test.gd case failed on 21210 and passed on 21211. Headless Chrome passed `node client/e2e/expedition-loot.mjs 21211 --click-loot --handoff` including save and restart.

## December 17 · Wolf animation cost

Against build 21209, reusing paw contact data cut median offscreen update time from 15.27 to 11.39 microseconds while moving and from 8.93 to 2.58 while idle. Visible walking went from 30.60 to 26.33. These are headless simulation timings per wolf. Run `godot --headless --path godot --script "$PWD/scripts/field_patrol_test.gd" -- "$PWD/shared/field_wilderness.json" --timing` to repeat. All 8,760 sampled transforms had the same combined hash across versions. All 1,645 patrol comparisons passed. Build 21210 decoded 46 scenes and passed the browser Vesper fight with counter and result frames inspected.

## December 17 · Paws on reentry

A wolf walking behind the camera used to forget where it planted its paws. Keeping those contact positions current fixed 62 mismatches in the original 945 comparisons, including the first frames of collapse. The expanded test adds a stop and reversal with alternating 30, 120 and 60 Hz samples and eight regional forms. It also checks that the offscreen front limb keeps its mesh transform until the camera returns.

Run godot --headless --path godot --script "$PWD/scripts/field_patrol_test.gd" -- "$PWD/shared/field_wilderness.json". The expanded test found 248 mismatches in 1,645 comparisons on both a9369d34 and fcc8f30a. The new source and staged export both passed all 1,645. In a headless timing check of three batches of 3,000 straight walking steps, median cost per moving wolf increased from 1.7 to 15.7 microseconds offscreen. Evaluating the full pose took 31.5 microseconds. This measures one rig without rendering. Check frame rates separately in crowded scenes.

The landing, reaction, contact, stride and motion scripts passed. In Chrome, node client/e2e/expedition-party-battle.mjs 21209 --court --counter --headless captured the [Briar Circle warning and defeat](proofs/expedition-patrol-KuOmAfu9/vesper.webp) and verified the interrupt. That encounter checks combat on the wolf rig. The camera reentry comparison runs headlessly.

## December 17 · Throwing a stone

The Copper Thief [draws its arm back and opens its hand](proofs/expedition-throw-MlSUIW5v/arm.webp) before the [stone crosses the road](proofs/expedition-throw-MlSUIW5v/lane.webp). Run node client/e2e/expedition-party-battle.mjs 21208 --lane --throw --headless to repeat the 5.4 meter exchange and retry. The stone’s sound and flight now start at the hand. Other enemies sharing the same model keep their melee attacks.

Run godot --headless --path godot --script "$PWD/scripts/field_contacts_test.gd" to repeat throws at 12, 24, 30, 60 and 120 Hz. The hand moved at least 0.38 meters behind the body before release, with the release point 0.926 to 0.927 meters forward. Hiding, defeat and interruption retired pending launches. The full make test run for the Ricochet server change passed, including mill_preview in 769.763 seconds. A separate patrol re-entry test found 62 wolf pose mismatches in both the previous and current exports.

## December 17 · Nocking a longbow

In the [Chrome comparison](proofs/expedition-fletching-GbEkUuRA/draw.webp), Kest previously pulled an empty string on the left. On the right a wooden arrow with feather vanes, bindings and a steel point sits above the bow hand. [Three frames](proofs/expedition-fletching-GbEkUuRA/loose.webp) follow the shaft as Kest lifts the bow, draws and opens the fingers. Run node client/e2e/expedition-party-battle.mjs 21207 --ricochet --draw --headless for the side view. These are individual captures of the draw. The projectile after release still uses the existing flight shader.

Run godot --headless --path godot --script "$PWD/scripts/field_volley_test.gd" for the 38 career combinations. The seven Pine Hunter and Skald combinations also run at 24, 60 and 120 Hz. The test checks the nock against both string segments and the drawing hand, measures the shaft against the arrow rest and compares the world-space arrow tip with the release signal. It swaps to Stonecut during a draw and checks that the shaft and string are hidden. In the first pass the loose string followed the hand sideways after the fingers opened. The final pass keeps the shaft aligned with the rest as the string springs forward. The flight and support checks passed alongside 880 client tests and the production client build.

## December 17 · Following the hunter’s arrow

[Kest’s Third flight in Chrome](proofs/expedition-ricochet-MZhd5V60/kest.webp) shows the arrow leaving Kest, bouncing off the Copper Thief and returning from the second thrower. Run node client/e2e/expedition-party-battle.mjs 21205 --ricochet --headless after building that port. The test opens a disposable save, presses 3 and checks the three reported source and target pairs. The panels show frames 4, 7 and 9 from the second browser run. Damage still resolves immediately. Only the arrow, sound, local reaction and floating numbers follow the flight.

The server includes the previous target ID on each bounce. The original hunter keeps credit for each hit. From server/cmd/mill_preview run go test . -run '^Test(RicochetDrill|Technique.*|RangedExchange|Hybrid.*)$' -count=1. The tests cover a lethal second hit followed by a third target, a return to the first enemy and a single hit with no bounce. Run godot --headless --path godot --script "$PWD/scripts/field_flight_test.gd" to step the actual tweens in both motion settings. Each leg starts at the previous moving target’s contact point. Warping or replacing a target cancels the remaining path. The test also counts one bowstring per chain and checks an unrelated spell in the same update.

## December 17 · Hearing an incoming shot

The bowstring used to sound at the recipient when the arrow landed. Now the bowstring plays at release, and each arrow makes a shorter impact at its destination. Sling stones, acid and tide shots use pitched leather, splash and breaker sounds at their sources. The mixer reserves four of twelve voices for higher priority sounds by skipping new release cues when eight voices are busy. This change leaves server damage timing alone.

Run godot --headless --audio-driver Dummy --path godot --script "$PWD/scripts/field_audio_mix_test.gd" for the [channel measurements](proofs/expedition-stereo-aUbMxg93/channels.csv). Each shot travels between points five meters to the left and right of the listener and one meter ahead. Negative side means left. The first 270 ms of each release produced about 2.95 times as much energy on the shooter’s side as on the opposite side. The second window includes the impact and any remaining release tail. A simultaneous ricochet checks for one bowstring and separate impact players four meters to either side. The flight test separately covers moving targets, warps and disappearing targets.

Chrome exchanged arrows and stones at 5.4 meters and repeated the opening shot after a retry in node client/e2e/expedition-party-battle.mjs 21204 --lane --headless. Before the ricochet adjustment, node client/e2e/expedition-party.mjs 21203 --audio verified the channel switches, field mute and restored output. Stereo measurements come from Godot’s mixer, not the browser.

## December 17 · Room at the bridle

In [Elin’s conversation](proofs/expedition-bridle-JvyNCTst/elin.webp), the old pose is on the left. On the right the bay stops at an angle and turns its head slightly toward Elin while Alden looks at her. The mount takes the shorter turn and keeps that side until the conversation ends. The angle tapers off between 1.7 and 2.65 meters. Run node client/e2e/expedition-council.mjs 21202 alden --mounted --keyboard after building on port 21202 to check speaking, dismissing and accepting a quest in Chrome.

Run godot --headless --path godot --script "$PWD/scripts/field_jump_test.gd" -- --conversation-only for 27 standing and [81 mounted checks](proofs/expedition-bridle-JvyNCTst/clearance.csv). For a speaker 1.74 meters away, the test samples horizontal distances from the mounted animal’s head mesh vertices to the vertical line through the speaker’s eyes five times during the third second. The smallest sample across three approach angles and three frame rates was 0.5339 meters. Blank baseline cells indicate approaches omitted from the original 27 mounted checks. These measurements cover the settled pose at one distance. They do not measure collisions during a turn or include the speaker’s arms.

## December 17 · Listening to residents

Alden [looks down from the saddle](proofs/expedition-turn-gjRW8Giy/mounted.webp) and [lowers his arms on foot](proofs/expedition-turn-gjRW8Giy/standing.webp) while Warden Elin speaks. The left side shows the previous build and the right shows the new one. The headless Chrome check used node client/e2e/expedition-council.mjs 21201 alden --mounted --keyboard and included clicking Elin, dismissing the conversation, speaking on foot, mounting again and accepting the offer. The weapon uses the same visibility change as gathering. There is no sheath animation yet.

Run godot --headless --path godot --script "$PWD/scripts/field_jump_test.gd" -- --conversation-only for the [54 measurements](proofs/expedition-turn-gjRW8Giy/turns.csv). Each hero started facing away from a fixed speaker on foot and on their own mount at 30, 60 and 120 Hz. The test measures the angle between the head’s forward axis and the speaker from the eye mesh during the third second. The maximum was 0.0626 radians (3.6 degrees). For the earlier build the same target was measured without the new listening input. The old character stayed facing away. The ankle columns measure horizontal and vertical displacement between consecutive planted samples for walking rigs. They are blank for mounts and the swimmer. An intermediate version rotated without stepping. The test now requires both feet to lift in turn, one foot to stay planted, and the turn to finish before the final hold. It also checks attachment alignment, weapon visibility, dismissal and combat interruption.

The stride, dialogue and --contacts-only jump checks passed. The regular export decoded 46 scenes and 1,620 surfaces. Native rendered review and mounted clearance at very short conversation distances remain open.

## December 17 · Conversation view

The minimap covered part of Elin’s hat at close range and the game kept asking the player to talk to her while the quest was open. The [conversation view](proofs/expedition-saddle-4pYhcMnk/speaker.webp) clears the field controls, minimap, quest markers and selection rings while retaining the current camera angle. [Dismissal restores the controls](proofs/expedition-saddle-4pYhcMnk/controls.webp). Verified in headless Chrome on build 21199 with expedition-council.mjs using alden --mounted --keyboard and fenn --homecoming. The touch run reopened the reward through the restored tracker.

## December 17 · Talking from the saddle

The first server reproduction dismounted Alden on use:warden. Riding now continues through conversations with Vale NPCs and wilderness quest hosts, topic changes, acceptance, reward collection and tracking a follow-up. The normal range, combat and riding area checks still apply. The server tests include all district hunt hosts. The mount suite and TestValeConversation passed, along with go vet, make balance-sim and the full make test run for 4acd0ec0.

In headless Chrome, run node client/e2e/expedition-council.mjs 21197 alden --mounted --keyboard against a regular export on that port. The isolated save starts beside Warden Elin with a Riverfolk Bay already owned. The test uses F4, clicks Elin, dismisses her offer, dismounts and reopens it with F. It mounts again and clicks Accept quest. [Elin looks up at the rider and levels her head when he dismounts](proofs/expedition-saddle-4pYhcMnk/elin.webp). [The quest changes to In progress while Alden stays mounted](proofs/expedition-saddle-4pYhcMnk/accepted.webp). Both captures show the previous field prompts.

## December 17 · Eye contact

A resident speaking to the party now follows the current leader’s face. The eyes lead and recenter as the head turns. The neck compensates for the resident’s proportions, including Brin’s shorter build. Ending dialogue or entering combat releases the gaze. This applies to world characters linked to a conversation. The portrait keeps its own animation and motion preference.

[Measurements](proofs/expedition-listeners-iwaYL2FY/gaze.csv) from field_civic_test.gd cover nine ancestries, six roles and 30, 60 and 120 Hz. The visitor stood 2 metres ahead and 0.8 metres to the side. The target moved from 1.25 metres above the resident’s eyes to 0.65 metres below while the camera target stayed on the other side. The largest head direction error at the ends of those two holds was 0.0612 radians (3.5 degrees). The highest measured pitch speed during tracking was 3.6 radians per second. The eye column records the peak blend weight. Field dialogue tests raised a hero rig by 1.25 metres and checked that the speaker looked up, then stopped tracking on combat or farewell.

For the browser study, export with FIELD_PROFILE=1 and run expedition-benchmark.mjs with FIELD_CONVERSATION=1. The controlled visitor changes height at frames 0 and 40. Read the [Glasshouse Hollow](proofs/expedition-listeners-iwaYL2FY/fenn.webp) and [Ashfall Orchard](proofs/expedition-listeners-iwaYL2FY/rook.webp) stills from left to right, ten simulation ticks apart. Inspected both sequences and [the two regions with and without the HUD](proofs/expedition-listeners-iwaYL2FY/regions.webp). These are scripted poses. On regular build 21196, expedition-council.mjs --homecoming reopened the Rook reward with a mouse and the Fenn reward with touch emulation. These object interactions check the dialogue fallback. The mounted check above covers Alden in the Vale. Native visual review remains open.

## December 17 · Quest captions

[Sela’s prompt](proofs/expedition-tracker-X48LQyrF/sela.webp) used to run through the field guide beneath the quest tracker. World signs now reserve the same area as cast warnings, including the expanded guide and HUD scale. If only the gold marker fits, it remains clickable. The regular browser export passed expedition-council.mjs for Fenn with --homecoming both with --keyboard and with [touch emulation](proofs/expedition-tracker-X48LQyrF/touch.webp) at 1280 × 720. Both reopened the reward after dismissal. Headless field_sign_test.gd, field_reticle_test.gd and field_quest_hosts_test.gd passed, including 13 hosts with offers, active quests and completed objectives.

## December 17 · Reef glass

The Glasshouse and Dispensary used the cliff texture across the entire building. Their authored pigments now separate cool glass and bronze ribs from the rough foundation. The glass uses an opaque, view-dependent reflection with moving highlights. You cannot see through it. Compare the [Glasshouse entrance](proofs/expedition-glass-3YsmQ2Vb/glasshouse-entry.webp), [dome](proofs/expedition-glass-3YsmQ2Vb/glasshouse-roof.webp), [Dispensary entrance](proofs/expedition-glass-3YsmQ2Vb/dispensary-entry.webp) and [lantern](proofs/expedition-glass-3YsmQ2Vb/dispensary-roof.webp). Earlier views are on the left.

With FIELD_PROFILE=1 at export and FIELD_GLASS=1 in expedition-benchmark.mjs, headless Chrome recorded the four angles and [both regions with and without HUD](proofs/expedition-glass-3YsmQ2Vb/regions.webp). Draw calls held at 118, 106, 50 and 53 for the close views. Across all eight views the final median was 16.6–16.8 ms and p95 was 18.1–18.8 ms. First frame took 10,933 ms versus 8,693 ms before and the Fenn transition took 3,344 ms versus 2,109 ms. Repeating in reverse order with fresh browser profiles gave 8,329 ms and 2,076 ms with the change versus 8,349 ms and 2,023 ms without it. The earlier slowdown did not repeat. Native visual review remains open. The regular export decoded 46 scenes and 1,620 surfaces and passed the Fenn keyboard test for reopening the reward after reload. Headless field_exterior_test.gd checked all 27 roofs and material assignment. The full Go suite passed for starter rewards at 4161cebc.

## December 17 · The Vale ferry

The full make test run at b8aa39ff passed, including 908.787 seconds in cmd/mill_preview.

On seed 2048, Alden left the starter story with 10 gold. Two flax at the market cost 14. Completing Elin’s first patrol funded the purchase. The solo route continued through the workbench, Tess’s first reward, the watch patrol, both roosts and local turn-in. Six reloads preserved progress. Both crossings were free. At the end Alden was level 5 with 53 gold after 18 encounters, 1,190 metres walked and no downs.

Set KITHLANDS_FERRY_FIXTURES to an empty absolute directory. From server run `go test ./cmd/mill_preview -run '^Test(SoloFerryJourney|FerryPassage)$' -count=1 -v`. From the repository root with the same variable set, run `node client/e2e/expedition-trails.mjs 21187 alden --ferry=closed` and `node client/e2e/expedition-trails.mjs 21187 alden --ferry=open --touch`. Chrome showed the [quest and giver](proofs/expedition-landings-kPR7pFI1/locked.webp) and [free destination](proofs/expedition-landings-kPR7pFI1/free.webp) without issuing movement or boarding commands. The headless atlas test also checks that the far shore remains hidden until explored.

## December 17 · Returning to a starter reward

All nine final locations lacked a ready marker. Closing the reward left a map button even within reach. TestHomecomingTracker reproduced this across the roster and now checks dismissal, reload, nearby interaction and marker removal on completion. TestOriginHomecomingRequiresLocalConfirmation checks stale replies and duplicate payment. Both passed with `go test ./cmd/mill_preview -run '^Test(HomecomingTracker|OriginHomecomingRequiresLocalConfirmation)$' -count=1` from server.

On build 21186, `node client/e2e/expedition-council.mjs 21186 rook --homecoming --keyboard` clicked [Rook’s tracker](proofs/expedition-return-QKiiB2HS/rook-dismissed.webp) to [review the reward](proofs/expedition-return-QKiiB2HS/rook-reopened.webp). The same command with `mira --homecoming` tapped [Mira’s tracker](proofs/expedition-return-QKiiB2HS/mira-dismissed.webp) and [reopened the reward](proofs/expedition-return-QKiiB2HS/mira-reopened.webp). Both Chrome sessions resumed a saved final step and dismissed the first preview before reopening it.

## December 17 · Jumping across bridge edges

A moving mount used to gain or lose vertical speed when the ground changed slope under it. The jump now follows a line between takeoff height and the predicted landing surface, with gravity applied above that line. If the player brakes, the mount adjusts its descent over the remaining flight. The shadow stays on the deck.

Run `godot --headless --path godot --script "$PWD/scripts/field_jump_test.gd" -- --bridge-only` for 216 cases across nine mounts, both ends of the Kest grade, both directions, continued travel and a midair stop at 30, 60 and 120 Hz. A 12 cm deck sits above the grade. Between 18% and 82% of flight the maximum deviation of the mount’s vertical acceleration from gravity was 0.025 m/s² at speed and 10.436 m/s² when stopping. These measurements cover the body during flight. They do not measure individual hoof impact or seat contact.

The headless Chrome tour on profile build 21183 captured 13 frames in each direction with `FIELD_BRIDGE_JUMP=1 node client/e2e/expedition-benchmark.mjs 21183`. The [climb](proofs/expedition-bridge-z9jaRtvf/climb.webp) and [descent](proofs/expedition-bridge-z9jaRtvf/descend.webp) show the first ten samples at 150 ms intervals through recovery. The downhill camera loses the feet later in the run. These clips cover Alden on the bay. Native Metal review remains open.

## December 17 · Lateral jump checks

Run `node client/e2e/expedition-mount.mjs PORT --side-jump` against a regular build. The option now includes the strafe sequence automatically. The isolated Chrome run on build 21180 captured [both directions](proofs/expedition-rider-grade-su8HwYMs/side-jumps.webp) before pressing Space, in the air and on landing. The test checked movement, purchase, dismount and ownership after a server restart. Jump posture was checked visually.

## December 17 · Rider balance on slopes

On the Kest crossing the saddle tilts 10.64°. The old rider followed that tilt with the whole body. The rider now counters the grade at the hips and neck while retaining the lean into turns and the saddle motion during a jump. In the [front](proofs/expedition-rider-grade-su8HwYMs/front.webp), [rear](proofs/expedition-rider-grade-su8HwYMs/rear.webp), [uphill](proofs/expedition-rider-grade-su8HwYMs/uphill.webp) and [downhill](proofs/expedition-rider-grade-su8HwYMs/downhill.webp) comparisons the original is on the left. Both versions used Alden on the bay in isolated headless Chrome sessions. The camera and crop match within each pair.

The [measurements](proofs/expedition-rider-grade-su8HwYMs/measurements.csv) cover nine default pairs on 226e566d and 54 runs on the revised version. The default pairs ran at 30, 60 and 120 Hz. Three more builds per race ran at 60 Hz. After the standing and moving jumps and the turning run, the test sampled the two edges of the slope at four headings, resetting the confirmed position for each sample. It measured deviations from the flat stance in world space. The largest torso tilt was 4.04° and the largest head tilt was 1.42°. Maximum gaps at the rein, stirrup and expected seat position stayed under 0.05 mm, including the jump sequence. These are rig measurements. They do not rule out visual clipping with every outfit.

Run `godot --headless --path godot --script "$PWD/scripts/field_jump_test.gd"` for the full test or append `-- --contacts-only` for the default pairs at 60 Hz. On an isolated profile export run `FIELD_RIDER_GRADE=1 node client/e2e/expedition-benchmark.mjs PORT`. Continuous riding over uneven ground, moving jumps on grades and native camera comparisons remain open.

## December 17 · Workers in the square

The previous animation required 2 mm of travel in one frame. At 0.20 m/s a worker stepped at 60 Hz and slid at 120 Hz. Workers now blend their motion by speed, keep breathing as they reverse direction and take short steps when their stance stretches or twists. The boots stay planted between steps. The weaver’s and miner’s trousers also fit inside their coats during the exchange.

[Compare the original on the left with the revision on the right](proofs/expedition-square-qx5AtmH8/square.webp). Both headless Chrome captures use the same Ashfall Orchard festival watch with 16 samples from four seconds of motion. In the [72 headless simulations](proofs/expedition-square-qx5AtmH8/contacts.csv), the eight booted races showed at most 2.3 mm of heel drift during a single plant. The swimmer has no heel measurements. Each race traded and performed the festival exchange at 30, 60 and 120 Hz, then on a slope with frame intervals alternating between 55% and 145% of a 60 Hz frame. The full civic test passed, including 54 fittings and 162 conversations. Other workers, camera angles, crowds and native rendering still need visual review.

Run `godot --headless --path godot --script "$PWD/scripts/field_civic_test.gd" -- --square` for the isolated regression. On an isolated profile export run `FIELD_SQUARE=1 node client/e2e/expedition-benchmark.mjs PORT` for the orchard comparison.

## December 17 · Camera motion through the reef

The [headless Chrome sweep](proofs/expedition-square-qx5AtmH8/reef.webp) moves the camera from 3.5 to 5 metres from the foreground coral over 181 rendered frames. The 16 samples show the whole colony coming into view gradually. The stone ledges remain visible until the branches physically cover them. The transition still uses a dotted pattern within the fade band. Run `FIELD_REEF_SWEEP=1 node client/e2e/expedition-benchmark.mjs PORT` on an isolated profile export to repeat it. The native comparison remains open.

## December 17 · Reef visibility

The canopy fade left [holes through the stone and coral](proofs/expedition-reef-view-O3EzYOuB/atoll-1350.webp). Giving shelves and sea arches their own material [restored the rock](proofs/expedition-reef-view-O3EzYOuB/atoll-1460.webp). Making the coral fully opaque [blocked the camera](proofs/expedition-reef-view-O3EzYOuB/atoll-1461.webp). The [revised view](proofs/expedition-reef-view-O3EzYOuB/atoll-1464.webp) fades each coral colony together as the camera crosses a 0.65 m band around it. Close walls and the line of sight to party members and targets still use the shared clearance shader.

Inspected [Glasshouse Hollow](proofs/expedition-reef-view-O3EzYOuB/fenn.webp) and [Ashfall Orchard](proofs/expedition-reef-view-O3EzYOuB/rook.webp) in headless Chrome, including HUD on and off, three geology close-ups and four camera rotations per region. The hero stayed visible at all eight angles. The reef close-up used 168 draw calls with a 16.7 ms median frame interval on both runs. These samples do not measure the full cost of lava reflections. The material test and the exported scene check passed. Native Metal comparison and continuous camera motion through the fade band remain open.

## December 17 · One pickup notice

Build 21168 shows a single result inside [Crafting](proofs/expedition-notices-hjRVJPBz/craft-receipt.webp), [Bags](proofs/expedition-notices-hjRVJPBz/crafted.webp) and [the equipped view](proofs/expedition-notices-hjRVJPBz/worn.webp). The field notification timer continues while the window is open. A fresh headless Chrome run grew two flax and equipped River bindings of the Kingfisher. The Godot pickup test also checked that the hidden icon cannot accept a click or complete a press started before opening Bags.

## December 17 · Inspecting crafted gear

A fresh healer learned Weaving, grew two flax and made [River bindings](proofs/expedition-crafted-Yk0riYLx/craft-receipt.webp) at the camp workbench. View in Bags selected [the new pair](proofs/expedition-crafted-Yk0riYLx/crafted.webp) and Equip Alden put [the same item](proofs/expedition-crafted-Yk0riYLx/worn.webp) on the empty wrist slot. The roll added 3 Power, 1 Armor and 1 Mana per second. The headless Chrome run used build 21167. The exported scene check decoded 46 scenes and 1,620 surfaces. The HUD also repeated the pickup behind the open windows, which needs a separate fix.

## December 17 · Searching the workbench

The Crafting header now filters the current tab by name, trade, station and ingredient. All words must match, in any order. Enter or Escape leaves text entry without discarding the results. Clearing the text or switching tabs restores the list.

Headless Chrome at the camp bench found three recipes for “TiMbEr logging” on [desktop](proofs/expedition-search-MruGVdLM/keys1451-timber.webp) and [portrait](proofs/expedition-search-MruGVdLM/portrait1451-timber.webp). “nettle ashwing” returned the Wind veil and Ember trousers on [desktop](proofs/expedition-search-MruGVdLM/keys1451-nettle.webp) and [portrait](proofs/expedition-search-MruGVdLM/portrait1451-nettle.webp). A miss cleared the selected recipe and action on [desktop](proofs/expedition-search-MruGVdLM/keys1451-empty.webp) and [portrait](proofs/expedition-search-MruGVdLM/portrait1451-empty.webp). Neither run sent gameplay commands during typing. Portrait used touch to focus and simulated keyboard input. A physical tablet keyboard remains untested.

The trade test covers mixed case, extra spaces, combined ingredient, profession and station terms, an empty result and a tab reset. Headless bag navigation, bag order and exported scene checks passed.

## December 17 · Timber and nettles

A logger without Herbalism could follow a recipe link to a nettle, harvest timber and spend the node’s cooldown without receiving the ingredient. Recipes now link only the trade that supplies the missing material. The Logging guide keeps the shared plants as visual references. Timber names the three sites as players see them in the game.

In Chrome a fresh level 1 character learned Logging and Blacksmithing. At the workbench, K → Trades → Logging → Split fallen timber showed [Track Logging](proofs/expedition-logging-R5HyVsKM/stage10.webp). Clicking it sent a single survey command and confirmed [both maps](proofs/expedition-logging-R5HyVsKM/stage11.webp). The [Ashwing Wind veil](proofs/expedition-logging-R5HyVsKM/stage15.webp) linked Herbalism for Lantern nettle and explained what Logging would yield instead.

TestLoggingRecipeTracking followed the timber markers to two plants, verified the timber-only harvest and made a plank. The headless trade test checks the specimen list, recipe links and filters. Go vet, the targeted Logging and recipe tests, data validation and the 46-scene export check passed.

## December 17 · Patrol warnings at turn-in

A level 2 hero who finishes The night watch now sees the level 4 Copper Thief on the way to Miner Linn and the level 3 Briar Wolf on the way to Old Tor. Tess’s road has no warning. TestWatchFollowupPatrols checks that the wolf warning clears at 3 and the thief warning at 4. The patrols retain their own levels. TestWatchFollowupPriority checks order and tracking.

The [first Chrome check](proofs/expedition-patrols-aYmYZBSG/wide1445.webp) showed part of Elin’s closing line and the reward twice. The HUD now skips an exact match when the quest receipt already shows both. The [keyboard run](proofs/expedition-patrols-aYmYZBSG/wide1447.webp) used 2 to track the mine. The [portrait touch run](proofs/expedition-patrols-aYmYZBSG/touch1447.webp) tapped the orchard. Both used separate copies of the same ready-to-turn-in save and sent only the interaction, completion and selected tracking commands. Headless field_notice_test.gd also checks that a different message and combat feedback still appear.

## December 17 · Turning before the first step

A or D used to spin both boots on the ground until the character walked or engaged an enemy. Manual steering now starts a pivot before either event. The trailing foot finishes its step when the player releases the key. The character stays in place and keeps a relaxed stance. Mounted turns use the mount’s footwork.

Compare the first A turn in Chrome [before](proofs/expedition-first-turn-po4BQ4Av/old1440-a.webp) and [after](proofs/expedition-first-turn-po4BQ4Av/new1442-a.webp), then D [before](proofs/expedition-first-turn-po4BQ4Av/old1440-d.webp) and [after](proofs/expedition-first-turn-po4BQ4Av/new1442-d.webp). Each strip shows seven frames during the turn and one after release. Browser sampling varies between runs.

The [48 paired measurements](proofs/expedition-first-turn-po4BQ4Av/turns.csv) use the previous and updated exported packs with the same one-second input at 2.4 radians per second. All eight walking races turned both ways at 30, 60 and 120 Hz. Both ankles previously stayed at 0.114 m in rig space. Each now rises by 56–61 mm, with at least one ankle within 6 mm of its resting height each frame. Peak world-space movement between consecutive supported samples dropped from 20.8 mm to 4.5 mm. Headless field_stride_test.gd, field_pivot_test.gd, field_jump_test.gd and the exported scene test passed.

## December 17 · Riding past Hearthvale houses

The [previous bay landing](proofs/expedition-pushoff-zYem4d5F/wall.webp) put its head through the lodge. The [bay](proofs/expedition-walls-3d04RQf0/bay.webp) and [Moonclaw](proofs/expedition-walls-3d04RQf0/moonclaw.webp) now finish the same Chrome ride outside the wall. Both runs bought the mount, backed away, jumped in place, pivoted both ways, jumped while moving, dismounted and remounted. The lodge’s east edge for riders is x = −37.035. The two landings finished at −37.035 and −37.013 respectively, rounded to the nearest millimetre.

Ten houses have mounted clearance based on a 2.25 m turning radius, trim and the two projecting porches. Bram now stands 1.3 m farther into the square. A player saved against a building can walk away to mount. The clearance covers heads and bodies. Extended wings and tails can reach farther. Walking routes and lines of sight still use the original obstacles.

TestMountCatalog rides all nine mounts from Bram to the inn. TestMountHouseClearance checks the lodge on foot and mounted, including switching mid-route and remounting on the boundary. TestMountVillageRoutes checks nine destinations and the pedestrian lane. TestMountLootInNarrowLane reproduced a stop over four metres from the pile. If the mounted route cannot reach a clicked pile, the rider dismounts and walks there. In Chrome, expedition-loot.mjs 21160 --click-loot left both piles alone until a click, showed the selected gold and gear briefly, and preserved the other pile through the first pickup.

## December 17 · Starting with a healer or damage dealer

TestBacklineFounderJourney starts two fresh companies on seed 2048. Mira recruits Rook first. Rook recruits Mira first. Both add Alden last, so the tank takes the first party slot while the original founder stays in command. The test plays each introduction locally, saves and reloads after each recruitment, checks role order and leadership, applies party orders and follows the Vale route through the first guardian.

Both companies reached Amber Court at level 8 with 283 gold and no downs or wipes. Mira led 52 encounters over 2,964 metres with a low of 43% health. Rook led 54 over 2,969 metres with a low of 44%. This covers the two default backline starts on one seed. The 38-start recruitment check still ends at camp.

## December 17 · Jumping during a stop

Pressing Space while a mount slowed down discarded the current foot placements. The bay could move a grounded foot about 39 cm in one frame at 60 Hz. The legs now keep their braking positions and rotate out of the loaded pose as each pair lifts.

The [Chrome side view](proofs/expedition-pushoff-zYem4d5F/bay.webp) compares the previous pose on the left of each pair with the corrected pose on the right. Read across the rows. The bay stopped for 100 ms before jumping. Compare the last braking frame with the next 120 Hz step, then the crouch, push and two airborne poses. These matched frames use isolated rigs.

The [paired measurements](proofs/expedition-pushoff-zYem4d5F/braking.csv) use the same starting pose for each revision. The full field_jump_test.gd run also tested after the other movement cases. Both checks covered nine mounts, three frame rates, forward, reverse and lateral travel, and six delays between releasing movement and jumping. The full run measured at most 0.0118 m/s of planted slide. The previous Go regression run passed all packages, including mill_preview in 747.737 seconds.

## December 17 · Rising in the stirrups

The rider now shifts forward and rises as the mount pushes off, then settles during landing compression. The saddle fitting accounts for the distance from the hip to the stirrup and keeps a small bend in the knee. Fenn has no stirrups and keeps a seated tail pivot. Compare the [previous fixed seat](proofs/expedition-standing-X2LCMjsa/profile.webp) and [new rise](proofs/expedition-rider-TmTPxsG4/profile.webp) from the production browser build. Both runs use the side camera and live Space input. Capture timing and positions vary.

The [54 contact runs](proofs/expedition-rider-TmTPxsG4/riders.csv) cover nine riders at 30, 60 and 120 Hz and three additional builds each at 60 Hz. Full rise varied from 1.58 to 9.04 cm across booted riders. The short stag rider needed the smallest movement. A reduced standing jump reached 44% of the normal moving rise within 2 mm. Maximum hand, foot and pelvis deviations from their animated targets stayed below 0.01 mm. The swimmer has no boot or rise targets.

Headless Godot passed field_jump_test.gd and the exported field_scene_test.gd. The headless Chrome run of expedition-mount.mjs 21158 --standing-jump --close --profile --pivot covered purchase, stationary and moving jumps, turns, dismount, reload and remount. Native visual review and broader outfit comparisons remain open.

The production browser check with expedition-mount.mjs 21159 --standing-jump --close --profile --pivot passed through remount. In the moving jump sequence the [bay’s head crossed a house wall](proofs/expedition-pushoff-zYem4d5F/wall.webp) after the turn. The rider remained outside. Check collision clearance separately from the camera fade.

## December 17 · Standing mount jumps

The bay slid its loaded hind feet about 43 cm backwards before a standing jump. Each leg now extends as it leaves the ground and comes back under the body before bearing weight. At speed the running stride takes over. The leading foreleg still reaches ahead before contact.

In the paired Chrome studies each frame shows the old pose on the left and the new pose on the right. Read across each row from rest through push, ascent, descent, first contact and compression. Compare the [bay in profile](proofs/expedition-standing-X2LCMjsa/mount-0.webp), [ram from behind and to one side](proofs/expedition-standing-X2LCMjsa/mount-1.webp) and [drake from behind](proofs/expedition-standing-X2LCMjsa/mount-2.webp). These use matched animation times. The production export shows the rider in [ordinary play](proofs/expedition-standing-X2LCMjsa/field.webp) and [close profile](proofs/expedition-standing-X2LCMjsa/profile.webp). Those shots follow actual Space input, so capture times vary.

The [contact traces](proofs/expedition-standing-X2LCMjsa/contacts.csv) cover nine mounts at 30, 60 and 120 Hz, full and reduced motion, plus an uneven sequence of 9, 21, 8 and 29 ms steps on a dock per mount. The largest measured drift at a planted sole rounded to 0.1 mm and peak slide to 0.0112 m/s. Only flat runs have a recorded baseline. The full headless field_jump_test.gd suite passed. Both expedition-mount.mjs 21157 --standing-jump and the same run with --close --profile --pivot passed, including a running jump, dismount and save reload. Native motion comparison remains open.

## December 17 · Light at Gull oven

An upstairs window lights the shutters, timber frame, bread and paving as the family opens up. The light follows the uncovered width, fades out between 21 and 28 metres and uses no shadow map. The glass has a quieter amber glow and wider diagonal bars. A delivery or reset outside the camera range updates the shutters too.

I replayed the first delivery with F in isolated Chrome saves at the same location and time of day. Compare the [closed shop](proofs/expedition-bakehouse-AuiQFulE/closed.webp), [previous rainy night](proofs/expedition-bakehouse-AuiQFulE/alden1409.webp) and [revised rainy night](proofs/expedition-bakehouse-AuiQFulE/alden1410.webp). The [previous morning](proofs/expedition-bakehouse-AuiQFulE/day1409.webp) and [revised morning](proofs/expedition-bakehouse-AuiQFulE/day1410.webp) show the effect in sunlight. The HUD advances to the next harvest in both cases.

Headless Godot checked shutter clearance, brightness and reset in all three houses with field_oven_test.gd. Field_outpost_test.gd covered all eight signal combinations at nine outposts with the camera away. Field_scene_test.gd decoded 46 exported scenes and 1,620 surfaces. Native visual comparison remains open.

## December 17 · The last survey choice

Kest and Sol can prepare two sites before finishing either. The old notice only explained the reward when preparing a site after finishing the first. The final action now shows the refuge, seed and Farming level until the player decides. Moving away leaves the choice open. Rewards still arrive at turn-in.

In isolated headless Chrome sessions, both heroes resumed from staged saves at the second site. Sol [lit the lamp](proofs/expedition-refuges-rV1gx3co/sol-choice.webp) with F and [returned to the Vael objective](proofs/expedition-refuges-rV1gx3co/sol-spared.webp). Kest [tapped the ribbon prompt](proofs/expedition-refuges-rV1gx3co/kest-choice.webp) in portrait orientation and [received the return instruction](proofs/expedition-refuges-rV1gx3co/kest-spared.webp). Both server responses identified the advertised third site as the refuge.

The Go detour tests covered all 38 founders and 12 survey routes across both visit orders. Each choice survived reloading, paid once and yielded a usable seed. Headless Godot checked overlapping loot controls, notices and the exported scene pack. The first Chrome pass shortened Moonblossom seeds on desktop. The final label fits the Farming level as well.

## December 17 · Resident greetings

The waving hand used to turn black as the arm rose. The right hand now reflects the finger shapes with the rest of the mesh and rotates around the forearm to show the open palm. Guides relax the hand when they leave mid-wave.

Matched Chrome studies show the previous greeting on the left and the revised pose on the right at 0.48 and 1 second. Compare [Alden raising the hand](proofs/expedition-greeting-19Qr0BEY/wave-0.webp) and [waving](proofs/expedition-greeting-19Qr0BEY/wave-1.webp), [Mira raising the hand](proofs/expedition-greeting-19Qr0BEY/wave-2.webp) and [waving](proofs/expedition-greeting-19Qr0BEY/wave-3.webp), and [Rook raising the hand](proofs/expedition-greeting-19Qr0BEY/wave-4.webp) and [waving](proofs/expedition-greeting-19Qr0BEY/wave-5.webp). The [town visit](proofs/expedition-greeting-19Qr0BEY/arrival.webp) shows the production browser scene before the escort reset. Native visual comparison remains open.

Headless Godot verified 54 civic fittings, 162 conversations, guide departures during greetings and 38 career fittings in field_civic_test.gd and field_mantle_test.gd. The browser council visit completed training with Mira.

## December 17 · Shoulder plates and wings

Mirroring a double-sided surface through a negative scale left one side dark. The renderer now reflects the geometry, corrects winding and tangent orientation, keeps the original materials and reuses one reflection per mesh. The raw browser pack changed from 11,677,296 to 11,677,264 bytes. No second set of art files is shipped.

On Choose Your Hero, checked [all 38 outfits](proofs/expedition-mirrors-oZpUyweb/roster.webp) and compared Alden’s Mill Warden [before](proofs/expedition-mirrors-oZpUyweb/cleave-before.webp) and [after](proofs/expedition-mirrors-oZpUyweb/cleave-after.webp), Pine Hunter [before](proofs/expedition-mirrors-oZpUyweb/chain-before.webp) and [after](proofs/expedition-mirrors-oZpUyweb/chain-after.webp), Springkeeper [before](proofs/expedition-mirrors-oZpUyweb/spring-before.webp) and [after](proofs/expedition-mirrors-oZpUyweb/spring-after.webp), and Oathkeeper [before](proofs/expedition-mirrors-oZpUyweb/oath-before.webp) and [after](proofs/expedition-mirrors-oZpUyweb/oath-after.webp). Idle pose timing varies slightly. The shoulder fittings still disappear under replacement gear and return when removed.

In the isolated Chrome study, each row shows the old model on the left and the same pose with corrected lighting on the right. Compared birds [in flight](proofs/expedition-mirrors-oZpUyweb/wings-0.webp) and [perched](proofs/expedition-mirrors-oZpUyweb/wings-1.webp), moths [in flight](proofs/expedition-mirrors-oZpUyweb/wings-2.webp) and [folded](proofs/expedition-mirrors-oZpUyweb/wings-3.webp), and local insects [in flight](proofs/expedition-mirrors-oZpUyweb/wings-4.webp) and [at rest](proofs/expedition-mirrors-oZpUyweb/wings-5.webp). The comparison uses enlarged models under one directional light. It does not test native lighting or changing weather.

Ran `godot --headless --path godot --script "$PWD/scripts/field_mantle_test.gd"`, the same command with field_civic_test.gd, `FIELD_PORT=21151 bash scripts/expedition.command build`, field_scene_test.gd on the exported pack and `node client/e2e/expedition-headwear.mjs 21151 --paths` through creation, entry, save and reload. Checked positions and normals on both sides of every winged flock and all 38 mantle fittings.

## December 17 · Spread at the chain bridge

Follow-up at 47e5915d fixed a back wall case where the full Spread gap ruled out every flank. Allies now try a tighter flank before shortening their shot. TestCombatPositionBackWall, TestSpreadAtSpan and all three TestReturnVoyage scenarios passed.

The full run after the counter deadline fix exposed an early wipe in TestReturnVoyage/recover. With Spread selected, the back line accepted the same minimum spacing as Wedge when terrain closed a lane. Rook and Mira stood 1.768 m apart. A Daze at the exact Aftershock deadline could previously save both. Spread now looks for sight lines with at least the aftershock radius plus 0.1 m between party members. The narrow passage fallback remains available. No changes to boss stats, deadlines or the recovery scenario.

Loaded the same disposable level 13 save at 1239.1 simulation seconds in two isolated Chrome runs with no combat inputs. [Before](proofs/expedition-spacing-qslLkqHN/1389-21149-warning.webp), Hollow note hit Rook for 39 and Mira for 42, [triggering Aftershock](proofs/expedition-spacing-qslLkqHN/1389-21149-impact.webp). [After](proofs/expedition-spacing-qslLkqHN/1391-21150-warning.webp), they opened a 3.459 m gap before the mark. [Rook lost 39 and Mira stayed at 100](proofs/expedition-spacing-qslLkqHN/1391-21150-impact.webp). No Aftershock.

From server, `go test ./cmd/mill_preview -v -count=1 -run '^Test(SpreadAtSpan|MobileFiringLane|Formation.*|ReturnVoyage|TideTactics|WildfireCounterDeadline)$'` passed, including all three return-voyage scenarios. TestSpreadAtSpan reproduced the 1.768 m spacing before the fix. It now checks separation, range, line of sight and stable positions. Go vet and make balance-sim passed.

## December 17 · A trader on a slope

Before turning to greet a visitor, a resident kept a flat stance even on a bank. All 48 sloped runs failed with up to 41.6 mm between a sampled sole and the plane. The new stance follows the grade from the first frame. The largest measured gap on either slope was 1.7 mm. [72 runs](proofs/expedition-stance-dgkFUqRS/contact.txt) include flat ground, opposite slopes and 30, 60 and 120 Hz on eight walking models. Fenn's swimming turns run separately.

In a headless Chrome comparison scene, the previous Alden trader is on the left and the revised one on the right. [Standing](proofs/expedition-stance-dgkFUqRS/step-0.webp), [lifting](proofs/expedition-stance-dgkFUqRS/step-1.webp), [transferring weight](proofs/expedition-stance-dgkFUqRS/step-2.webp), [following through](proofs/expedition-stance-dgkFUqRS/step-3.webp) and [planting again](proofs/expedition-stance-dgkFUqRS/step-4.webp) are 11 frames apart at 60 Hz. Mirrored civilian shoes and sleeves now use reflected geometry with consistent surface orientation. Both boots show the grain of the leather. The trouser hem sits inside the cuff through the turn.

Ran `godot --headless --path godot --script "$PWD/scripts/field_civic_test.gd"`, `FIELD_PORT=21149 bash scripts/expedition.command build`, the exported field_scene_test.gd on 46 scenes and `node client/e2e/expedition-council.mjs 21149 alden --visit` through [arrival](proofs/expedition-stance-dgkFUqRS/arrival.webp) and training. The close-up uses a controlled plane. Uneven steps, other lighting and native motion still need review.

## December 17 · The first available sprig

On the Long Road a trained herbalist could see the wolf’s return time even when the nettle would grow back first. The tracker now shows the earlier usable source nearby. Unclaimed quest loot still takes priority. Older one-sprig saves show the earliest local patrol return when every eligible foe is down.

Headless Chrome with the 21147 server and unchanged web export loaded a disposable level 3 herbalist at 1/2. The tracker [counted down nine seconds](proofs/expedition-regrowth-PCrICNBv/waiting.webp), [offered gathering when the plant appeared](proofs/expedition-regrowth-PCrICNBv/ready.webp) and [pointed back to Old Tor at 2/2](proofs/expedition-regrowth-PCrICNBv/collected.webp) after F. The pickup notice confirmed one nettle.

From server, `go test ./cmd/mill_preview -run '^Test(Nettle.*|Wick.*|ValeSalvage|LegacyNettlePatrolReturn|GathererRecovery|CompanionSupply.*|LegacySprigDrops)$' -count=1` and `go vet ./cmd/mill_preview` passed.

## December 17 · Wildfire at the deadline

A Daze received 100 ms after impact could erase Wildfire. The old late-response simulation stopped sending inputs when the warning disappeared. TestWildfireCounterDeadline sends Daze and Guard through the field command path at 2300, 2500, 2599, 2600 and 2700 ms, with 150, 200 and 300 ms between the prior snapshot and the command. The encounter level is raised to exercise aftershocks. A command arriving at the 2600 ms deadline or later leaves the hit and follow-up intact without spending mana or starting a cooldown. The server uses elapsed simulation time. An ordinary Daze when no wind-up is active still stuns.

In the unmodified level 7 court, [keyboard](proofs/expedition-deadline-wT5FqThZ/1365-briar_fire-warning.webp) and [portrait touch emulation](proofs/expedition-deadline-wT5FqThZ/1366-briar_fire-warning.webp) let the first phase hit, then used the highlighted fifth slot with 0.60 and 0.70 seconds left on Wildfire. The [keyboard](proofs/expedition-deadline-wT5FqThZ/1365-briar-broken.webp) and [touch](proofs/expedition-deadline-wT5FqThZ/1366-briar-broken.webp) casts removed the warning. No second wave arrived through the original deadline plus 350 ms on [desktop](proofs/expedition-deadline-wT5FqThZ/1365-briar-suppressed.webp) or [portrait](proofs/expedition-deadline-wT5FqThZ/1366-briar-suppressed.webp).

Run `node client/e2e/expedition-party-battle.mjs 21146 --court --briar --wildfire` and repeat with `--tall`. The isolated server used the rebuilt Go binary and unchanged 21145 web export. The timing cases cover server behavior, with automated browser input for successful counters. Human reaction time and physical tablets remain open.

## December 17 · Three roads after the night watch

Elin offered The tainted shallows at level 2, but the completed journal page showed only the first two entries in the data file, levels 4 and 6. The journal now uses its usual quest ordering and shows all three levels. Viewing a quest opens its details. Acceptance still happens in person.

In isolated headless Chrome, reopened [The night watch](proofs/expedition-branches-pqxVoUQV/waterline-parent.webp) under J → Done on a level 2 save. Clicked [The tainted shallows](proofs/expedition-branches-pqxVoUQV/waterline.webp), The missing shift and A hive without bees. In [portrait touch emulation](proofs/expedition-branches-pqxVoUQV/portrait.webp), tapped [the level 6 offer](proofs/expedition-branches-pqxVoUQV/portrait-orchard.webp). The coordinates and pin stayed unchanged. All three remained offers. No movement or action requests were sent while browsing.

TestWatchFollowupPriority checked the original offer order. Headless field_bag_navigation_test.gd clicked all three buttons with an existing pin, changed the level and marked one follow-up complete. The journal, equipment comparison and 46-scene export checks passed. The pending full Go regression run also passed, including mill_preview in 1,093 seconds.

## December 17 · Kelp clearance and reflected lava

Kelp used to grow through the [Glasshouse shelf](proofs/expedition-geology-oQpIUqFI/after-fenn-atoll.webp). Each bed now checks its root and full sway against the projected rock outline before the game bakes ground contact. A headless count in the original district found 527 clusters. Of those, 346 kept their size, 109 shrank at the same root and 72 had too little space to grow. A second pass produced the same transforms. The clearance test includes a rotated shelf, plants in another cell, reversed placement order, buried roots and room for wave motion.

The first experiment softened the glow but emphasized the repeated V shape on the [original basalt](proofs/expedition-geology-oQpIUqFI/after-rook-basalt.webp). The revised seams vary in width, direction and temperature. Ashfall uses the lava flow to light the lower stone faces. The rocks remain faceted and the camera fade still leaves dots across some foreground objects.

Inspected seven 1280 × 720 views with FIELD_GEOLOGY=1 node client/e2e/expedition-benchmark.mjs 21143 in isolated headless Chrome. Draw calls matched the earlier study. These short runs reached 59.9–60 FPS but some frames exceeded the 16.7 ms budget. The last column shows the 95th percentile frame interval. Native Metal comparison is still open.

| View | Draw calls | Frame interval |
| --- | ---: | ---: |
| [Glasshouse Hollow](proofs/expedition-shores-jev2I9ob/fenn.webp) | 347 | 17.0 ms |
| [Glasshouse without HUD](proofs/expedition-shores-jev2I9ob/fenn-clean.webp) | 265 | 17.1 ms |
| [Reef shelf](proofs/expedition-shores-jev2I9ob/fenn-atoll.webp) | 168 | 18.3 ms |
| [Ashfall Orchard](proofs/expedition-shores-jev2I9ob/rook.webp) | 287 | 18.4 ms |
| [Ashfall without HUD](proofs/expedition-shores-jev2I9ob/rook-clean.webp) | 208 | 18.2 ms |
| [Basalt](proofs/expedition-shores-jev2I9ob/rook-basalt.webp) | 73 | 18.4 ms |
| [Steam vent](proofs/expedition-shores-jev2I9ob/rook-caldera.webp) | 79 | 19.2 ms |

Blender 4.2.2 reproduced the GLB byte for byte with python3 scripts/rebuild_field_art.py --only region_origins. Basalt rose from 624 to 788 triangles. All 280 other meshes retained the same vertex and index buffers. The source grew by 4,728 bytes. The world index showed 1,315 additional download bytes for Ashfall and 826 for the frontier with ten unchanged archives. Headless field_botany_test.gd and field_exterior_test.gd passed the imported geometry, material isolation, weather and district checks.

## December 17 · Hearthvale fountain

A bright triangle floated across the roof when the camera clipped the fountain. Removing only the spring at (−34, 2) from an isolated browser response identified the source. The spring now shares the high foreground fade while retaining its stone surface. The headless material check in field_botany_test.gd verified isolation from ordinary rock.

Headless Chrome replayed Fenn's saved position (−37.8273, 4.7592) with the same four zoom steps and camera drag. Compare [before](proofs/expedition-fountain-1iec13TX/before.webp) and [after](proofs/expedition-fountain-1iec13TX/after.webp) at the upper right. The [wide view](proofs/expedition-fountain-1iec13TX/wide.webp) retains the crystal, basin and streams. The house at lower left still has a visible dotted edge where it fades.

## December 17 · Loading the travel camera

Native Godot rejected the frontier and wilderness scripts because their follow methods lacked the visitor bounds accepted by the base region. Both now pass the party and mount footprints to residents. The exported field_scene_test.gd loads all three scripts and verifies they can be instantiated in addition to decoding the 46 scenes.

Ran field_travel_camera_test.gd on the imported stage with a disposable TestMountFixture after buying Alden's mount. The headless test passed bystander clearance, camera rotation, dismount, touch and handoff. It now unloads the scene before exit. The same isolated server supplied the init frame for field_exterior_test.gd, which passed 27 roof checks, district transitions, previews and interior protection. Both verbose logs were clear of script errors and shutdown leaks. Native rendering remains unverified.

## December 17 · Native cast markers

The dictionary used in the reticle test accepted a second argument to get. The actual HUD node rejected it on native startup. Cast markers now read the HUD's info property directly. The headless field_reticle_test.gd runs the split-target placement against a real HUD at three viewport sizes. In headless Chrome, expedition-party-battle.mjs 21139 --split-cast showed [Rook casting at Scrip](proofs/expedition-cast-wtbgqwHi/split.webp) and [the marker clearing](proofs/expedition-cast-wtbgqwHi/resolved.webp) while Alden kept the Ink moth selected. Wildfire hit Scrip for 65. Native Metal appearance still needs inspection.

## December 17 · Pickup feedback

In headless Chrome, Alden [harvested flax](proofs/expedition-pickups-cv9xzdz2/partial.webp), planted another crop, [watered it](proofs/expedition-pickups-cv9xzdz2/watered.webp) and harvested again to unlock the weaving step. The bag card shows the item once. The notice keeps the Farming gain and any seed bonus. The quest tracker and nearby action show the live timer.

With auto-loot enabled, a right-click on the wolf [left the bat untouched](proofs/expedition-pickups-cv9xzdz2/receipt.webp). Collecting the bat [kept both pickups visible](proofs/expedition-pickups-cv9xzdz2/combined.webp). The receipt cleared and stayed gone after reconnecting. Checked with expedition-loot.mjs 21138 --click-loot --consecutive. Separate headless Godot tests in field_finds_test.gd and field_notice_test.gd covered power unlocks during pickup, upgrades and level gains during a receipt, and matching the card to the exact pickup. TestValePatchFromGarden checked watering and the next quest step. The exported scene check decoded 46 scenes.

## December 17 · Using the garden for crafting orders

With seven gold and sage in the garden, The blue bottles previously sent Alden fishing to cover a six-gold shortfall. The journal now checks planted quantities when estimating what the next batch will cost. Ripe ingredients lead to the bed. While they grow, the tracker can direct the party to other supplies. An empty plot does not count toward an order. Only harvested inventory can be spent.

In an isolated Chrome save, the [first journal view](proofs/expedition-harvest-budget-0dMo4enm/journal.webp) shows two sage ready near Kingfisher Camp and a seven-gold budget. After pressing F to harvest, the [next view](proofs/expedition-harvest-budget-0dMo4enm/remaining.webp) shows five gold for mint and two for Tess. Server tests cover planted ingredients for five crafting orders, partial yields, multiple beds, unharvested stock, commission payment and existing market and gathering routes. The targeted tests, Go vet and balance simulator passed.

## December 17 · Finding flax for Tess

Cloth for the ferryman used to point to Sunspool Fields even when the player had planted squash there and flax was ripe in the camp bed. The tracker now prefers ripe flax, then a growing crop, then the closest empty flax bed. If both default beds are occupied and there is no flax growing elsewhere, it checks whether the market can sell the remaining quantity within the player's budget. Otherwise it tells the player which crop to harvest first. Kest and Vara can use the same supply directions and still need to inspect the original field when they have enough flax.

The [camp view](proofs/expedition-flax-xVRQPOBn/ripe.webp) and [journal](proofs/expedition-flax-xVRQPOBn/journal.webp) show the first harvest after reloading a staged save. Chrome used F to [pick one bundle](proofs/expedition-flax-xVRQPOBn/partial.webp), plant and water a second crop, then harvest it when ripe. The [workbench marker](proofs/expedition-flax-xVRQPOBn/weave.webp) appeared without moving the player. The server tests cover a reload with one bundle, weaving, turn-in, legacy deliveries, companion inspections and occupied beds. Existing save data keeps the previous message, but a restored session suppresses that old notification until new feedback arrives. Active resonance warnings remain visible. Targeted tests, vet and the balance simulator passed.

## December 17 · Room for mounts

The courier could walk through a horse’s head while the rider stood a meter outside the lane. Couriers now account for the animated bounds of the mount’s torso, head, tail and appendages. The [overhead Chrome study](proofs/expedition-mount-clearance-26snUu2B/mounts.webp) shows the bay, drake and lynx without riders to expose the crossing. The old route in the upper row put the courier underneath each animal. The lower row shows where the courier waits with the new clearance checks.

[36 headless runs](proofs/expedition-mount-clearance-26snUu2B/clearance.csv) cover both walking directions with the front or rear of each mount across the lane. Each mount pivots into position, holds and moves clear. The courier resumed and reached the opposite stop in every run. At frame 110 the shortest horizontal distance from the courier’s center to a sampled mesh vertex below two meters was 32 cm beside the drake. This is a single pose measurement on level ground. It cannot rule out contact between clothing and a sweeping wing or a mount backing into a waiting courier.

The first packaged build tried to load the town meshes before downloading the region archive. The startup check now tests for this dependency before mounting any archives. It failed on that build and passed with the lookup moved to the loaded region. Headless Chrome verified purchase, riding, turning, dismounting and remounting across reload with [Kest on the Cloudbreak Drake](proofs/expedition-mount-clearance-26snUu2B/drake.webp). The wing hides part of the tail in this view, so wall clearance remains unverified.

## December 17 · Crossing a courier route

A visitor entering the lane after the last planned stop could pass straight through a courier. Couriers now check the visible, standing members of the party and brake for the closest obstruction ahead. During a short stop the knees stay bent while the raised foot comes down. In the [Chrome study](proofs/expedition-crossing-dAEcnsEw/couriers.webp), the top row shows the original overlap and the bottom shows Alden and Fenn stopping for the same visitor. The right column shows the route after the visitor steps aside.

[216 headless checks](proofs/expedition-crossing-dAEcnsEw/routes.csv) cover all nine courier models at their street scale, both directions and 30, 60 and 120 Hz. The 54 late crossings include a second person ahead and another behind the route. Each courier stopped 56 cm short of the crossing visitor. Across the eight booted models, the largest measured heel or toe error during that wait was 0.00216 local units. Fenn uses a tail. The other 162 checks cover three stationary positions. The exported game also passed the Chrome party handoff check. After switching from Alden to Mira with F3, Alden resumed the boss profile. This checks the integrated party flow separately from the staged courier scene. These are center distances on level ground. A character walking directly into a stopped courier can still overlap, and the tests do not establish clearance for every backpack or mount.

## December 17 · Yielding to a visitor

Plaza couriers now use the player’s position to slow down before an occupied part of the route. The [headless Chrome comparison](proofs/expedition-yield-f4HsBGrT/couriers.webp) shows the previous route above the revised route. Alden and Fenn wait clear of the visitor in the first two columns. In the third column the visitor has moved aside and Alden is back on the route. The comparison stages the two scripts with the same rigs and timing in an isolated WebGL scene.

The [36 route checks](proofs/expedition-yield-f4HsBGrT/clearance.txt) cover three positions, both directions and 30, 60 and 120 Hz. Center distances at rest were 75, 83 and 88 cm. Alden’s boots held within 1 mm during the wait. Both couriers reached the far stop after the player cleared the lane. The civic suite also passed its unblocked route, grade, conversation and turn checks. A visitor entering after the last safe foothold, multiple walkers and narrow spaces still need review.

## December 17 · Wolf bite alignment

The wolf could face its target while the shoulders twisted and the snout still looked aside. During a targeted bite, the torso and snout now settle onto the attack line and ease back into the gait during recovery. The [original](proofs/expedition-bite-ADD8vlOI/1277.webp) and [revised](proofs/expedition-bite-ADD8vlOI/1278.webp) overhead browser studies freeze the large wolf at contact after a turn from each side and a straight attack. Each white line runs from the attacker toward its mark.

[36 headless runs](proofs/expedition-bite-ADD8vlOI/contact.csv) checked two sizes, standing and moving, at 30, 60 and 120 Hz. The worst lateral offset of the jaw joint at contact fell from 25.7 cm to under 0.01 mm. Each strike emitted one contact. The creature and actor contact suites passed. The measurement covers level ground and a fixed mark. It does not measure how deeply the teeth meet a moving character or the height of the bite.

## December 17 · Boots and saddle contact

Sol’s sole ran about 8 cm below the Moonclaw tread. Compare [before](proofs/expedition-stirrups-xT1s6kDj/old-moonclaw.webp) and [after](proofs/expedition-stirrups-xT1s6kDj/moonclaw.webp) at the brass footrest. All eight booted riders now place the ball of each foot on the corresponding tread. The pose accounts for rider proportions and Kest’s raised sole. Fenn’s [old pose](proofs/expedition-stirrups-xT1s6kDj/old-nightfin.webp) let the tail joint move 5.6 cm from its seat. The [new pose](proofs/expedition-stirrups-xT1s6kDj/nightfin.webp) pivots there and lets the fluke trail turns and lift on jumps. These are browser side views from separate stable visits. Timing and nearby actors vary.

[54 Godot contact runs](proofs/expedition-stirrups-xT1s6kDj/contact.csv) trace rest, running, jumping and turns in both directions. Every default pair ran at 30, 60 and 120 Hz. Three additional body builds per pair ran at 60 Hz. Both palms, sole targets and seat pivots stayed within 0.01 mm of their anchors. The 60 Hz checks also intersected the actual saddle and boot triangles within 2 and 3 mm of those points, respectively. Fenn has no stirrups. The test samples one point under each foot and does not rule out other mesh intersections. Jump, stride, archery and swimming suites passed. The native visual comparison, mounted terrain coverage across body builds and a foreground fade artifact near the spring remain open.

## December 17 · Holding the reins

At 60 Hz the old running pose missed the grip by up to 16.7 cm on the stag and 13.6 cm on the bay. The forearms now follow each modeled cord through the neck, head or saddle joint that carries it. Headless Godot checked the grip against nearby mesh vertices and measured both palms at idle, at speed and through a moving jump. All nine pairs stayed within 0.01 mm of their grip centers at 30, 60 and 120 Hz. This measures the palm center, not individual fingers. The shared arm solver also passed the archery suite.

Headless browser checks cover the [original stag](proofs/expedition-reins-zTTKe23U/old-stag.webp), [revised stag](proofs/expedition-reins-zTTKe23U/stag.webp), [bay](proofs/expedition-reins-zTTKe23U/bay.webp) and [Nightfin](proofs/expedition-reins-zTTKe23U/nightfin.webp). The stable route verified purchase, mounting, turning, jumping, dismounting and reloading. The roof partly obscured the airborne view. Native Metal and closer views of the other six pairs remain open.

## December 17 · Rock formations

[Seven matched browser views](proofs/expedition-geology-oQpIUqFI/README.md) cover Glasshouse Hollow and Ashfall Orchard with and without the interface plus three close-ups. The reef has scalloped ledges and the basalt has sloping caps and broken seams. Foreground dithering, intersecting kelp, repeating fracture shapes and native Metal comparison remain open. The browser rebuilt all 11 world archives. Headless Godot verified 447 models and two guardian rigs and decoded 46 scenes with no failures. A second Blender build reproduced the source GLB byte for byte.

## December 17 · Vesper’s Wildfire timing

Six parties that struggled with Vesper on seed 9107 each earned a checkpoint through recruitment, crafting and travel. For each party we reloaded the same checkpoint six times, kept the boss healing threshold at 60%, and let the party fight with companion skills and the leader’s basic attack. The leader tried the first available counter once per Wildfire warning at the assigned delay. The [36 replays](proofs/expedition-vesper-delay-TQaOhQwq/results.csv) measure from the first visible warning in 100 ms simulation steps.

All six parties won without knockdowns at 0, 700 and 1,500 ms. All six still won at 2,300 ms, though Alden and Sol each lost one party member with Kest and Oren. At 2,700 ms the 2.6-second cast had finished. All six wiped with the same timing and tank damage as their no-input controls. Earlier responses sometimes used Guard while Interrupt was unavailable. This selected sample measures the server’s response window. Human reaction time, network delay and other equipment rolls remain open.

Run `KITHLANDS_WILDFIRE_DELAYS=1 go test ./cmd/mill_preview -run '^TestVesperWildfireDelay$' -count=1 -v -timeout=25m` from `server`.

## December 17 · Casting at a second enemy

Companions face their own spell target. When that enemy differs from the selection, a small blue pointer shows the caster, spell icon and progress. The gold brackets stay on the selected enemy. The pointer clears at release or when the target dies, retreats or loses line of sight. It is omitted if no label fits beside the enemy. Damage numbers reserve space for the pointer label.

In [desktop Chrome](proofs/expedition-cast-target-PdPZwpJG/1236.webp) and [touch emulation](proofs/expedition-cast-target-PdPZwpJG/1237.webp), Rook cast Wildfire at Scrip while Alden kept the Ink moth selected. The server confirmed the hit against Scrip and cleared the cast target. The [manual handoff](proofs/expedition-cast-target-PdPZwpJG/handoff.webp) kept the spell on the Ink moth after Mira took control. Reproduce with `node client/e2e/expedition-party-battle.mjs PORT --split-cast`, then add `--touch` or replace `--split-cast` with `--channel`.

Headless checks covered labels at three screen sizes, Oathkeeper facing through release, recovery, missing targets, blocked sight, expired casts, non-hostile skills and changing orders during a cast. Native and physical touch review remain open.

## December 17 · Safe damage priorities

A damage companion with threat protection enabled now checks the next eligible enemy when a preferred strike would pull aggro. For example, if Lowest health % picks a nearly dead enemy that the tank has yet to engage, the companion can cast on a safer wounded enemy or the current target. Leader’s target keeps the companion on the selected enemy. If every option is unsafe, the companion holds the cast and spends no mana.

TestProfileSafeStrike checks missing tank threat, the configured threat ceiling, ranked alternatives, caster priority, explicit Focus, no safe target, an unsafe chain bounce, a mana reserve and unrestricted attacks. The successful casts also change leaders halfway through to check the selected recipient and mana cost.

The Black Flood [combat drill](proofs/expedition-strikes-8Blovslx/flood.webp) in Chrome checked manual control separately. Alden interrupted Borrowed Breath while Rook finished Wildfire. The [second attempt](proofs/expedition-strikes-8Blovslx/retry.webp) restored the original party and boss state. The drill save was unchanged. Target selection under threat was verified in Go.

## December 17 · Leaving room at the stall

A returning guide now checks the path past the player. When a visitor stands in the way, the guide looks for space on either side within the walkable area. When the visitor occupies the destination, the guide waits nearby. In [Splitstone Pass](proofs/expedition-clearance-s0f8RWll/brin.webp), Pell waited 1.20 m from Brin, then finished the walk when Brin moved aside. The reward stayed complete throughout.

TestFellowshipPersonalSpace reproduced collisions in all 12 cases on the previous implementation. The same cases passed with clearance checks at 50, 100 and 400 ms per update. The test covers a visitor on the destination, an offset visitor, a visitor across the route and a route with one flank blocked by a wall. It checks intermediate positions, walkable segments, movement limits, stable waiting and resuming. The browser check uses the same fixture command as the return test below with `--occupied` in place of `--return-guide`. It covers a stationary player followed by a sidestep. It does not establish general crowd or prop avoidance.

## December 17 · Returning after a reward

Claiming a reward while a guide is still walking leaves the quest complete. The server continues to send the guide’s position until arrival. The character finishes the last step and turns to greet the visitor. TestFellowshipClaimDuringReturn checked pause, resume, immediate payout, save and reload during the walk, a repeated claim and a clean idle save. No save format changed.

[Headless Godot results](proofs/expedition-arrival-2qfvS3vR/arrival.txt) cover all nine lineages at 30, 60 and 120 Hz. The guide received position updates every 100 ms for an 8 m return at 4.85 m/s. Peak rendered speed was 5.134 m/s. Each guide resumed the home pose within 2.44 seconds and the quest label and ring stayed hidden.

[Chrome frames](proofs/expedition-arrival-2qfvS3vR/brin.webp) show Surveyor Pell returning to Brin in Splitstone Pass after loading a test save. The first three frames cover approach and arrival. The final two show braking and turning. The test starts the player 1.65 m from the stall. It does not test collision when the player stands directly on the destination.

To reproduce with an unused fixture directory, set KITHLANDS_RETURN_FIXTURE to the absolute path of client/tmp/expedition-PORT/arrival and run `go test ./cmd/mill_preview -run '^TestFellowshipClaimDuringReturn$' -count=1` from server. Run `node client/e2e/expedition-turn.mjs PORT --return-guide` from the repository root with the same export port. Chrome uses a private copy of the save.

## December 17 · Companions at corners

A guide now rounds a wall even when the player is within the usual following distance on the opposite side. If the player has reached a lead objective and the guide cannot see it, the guide routes toward the station. Selecting the station at a distance keeps the guide with the player. At the last stop a guide can walk home with the reward already available and the delivery timer stopped.

TestFellowshipCorner checks a distant selection, a blocked approach less than 1.24 m from the player and a station hidden around a corner. TestFellowshipWalkHome checks the return of a timed parcel through a walled test map. Both tests check the speed limit and clearance of each movement segment. All 18 authored routes passed TestFellowshipRoutes. These checks cover obstacles on the server navigation mesh. Decorative props and the final transition after accepting a reward still need visual review.

## December 17 · Escort turns and stops

Walking guides keep a supporting foot in place as their bodies turn, then take a short settling step when they stop. The test follows both ends of each sole on the same sloping route at 30, 60 and 120 Hz. Across 24 walking runs, peak horizontal drift fell from 3.679 to 0.110 m/s through the bend and from 4.396 to 0.200 m/s during braking. See the [prior build](proofs/expedition-corners-rVo0h0qC/before.txt) and [new build](proofs/expedition-corners-rVo0h0qC/after.txt).

The bend measurement covers 672 paired samples in the middle of stance. Braking uses consecutive frames with both ends of a shoe within 10 mm of the surface. The new step lifts the feet clear for longer, leaving 2,208 qualifying pairs compared with 2,600 before. The swimming rig has no shoe measurements.

Headless Chrome ran expedition-turn.mjs --guide --escort --bend for [Alden](proofs/expedition-corners-rVo0h0qC/alden.webp) and [Fenn](proofs/expedition-corners-rVo0h0qC/fenn.webp). Each strip shows the prior build above the new one, using W then E. Frame timing varies. Both guides changed direction and stopped. Alden’s guide overlaps the banner in projection and the stall obscures the final pose. The strips alone cannot establish clearance or measure foot slip. Native motion review remains open.

## December 17 · Walking with a guide

Active guides now use the instructor’s distance-based stepping and turn limits with a longer stride. A guide slows as reports settle, turns in place when waiting and releases the walking pose on return to the original post. Fenn’s guide uses the tail and fluke through the turn. The server still owns routes and success conditions.

Headless field_civic_test.gd ran [27 escort routes](proofs/expedition-escort-QdOHg9Xg/contacts.txt) across the nine lineages at 30, 60 and 120 Hz on a grade. Position reports arrived at intervals of 100, 133 and 67 ms. The route included a right-angle turn, speeds of 3.14 and 4.85 m/s, a stop, restart and relocation. Peak turn rate was 3.8 rad/s and peak lag was 1.038 m. During straight runs the largest measured planted sole gap was 6.2 mm and peak heel drift was 0.142 m/s across 1,928 paired samples. Those contact measurements exclude bends, starts, stops and the swimmer.

Chrome ran node client/e2e/expedition-turn.mjs with ports 21113 and 21114 and flags --guide --escort. [Alden](proofs/expedition-escort-QdOHg9Xg/alden.webp) and [Fenn](proofs/expedition-escort-QdOHg9Xg/fenn.webp) each show the prior build above the new build. These are normal camera crops of the first three samples of a 1.65 m return, with independent browser frame timing. Side, rear and native comparisons remain open.

## December 17 · Finding a decision on the map

An unanswered pledge or guardian plan now has a separate [journal map link](proofs/expedition-notes-WvOAGCrE/1174-decision.webp). The [pin and map card](proofs/expedition-notes-WvOAGCrE/1174-location.webp) use the name from the conversation. The party stays put and the prior objective remains tracked. Choosing a plan replaces the link with the [trial](proofs/expedition-notes-WvOAGCrE/1171-contract.webp) or [combat](proofs/expedition-notes-WvOAGCrE/1174-contract.webp) contract bonus. Later clues can change the description without erasing the bonus.

Chrome ran node client/e2e/expedition-council.mjs 21113 alden --approach --keyboard --watch --locate=760,386. The test clicked the journal link, checked that the original action survived with no conversation or walking path, closed the map and confirmed combat. The keyboard trial ran on export 21112. Headless atlas_test.gd, field_journal_test.gd and field_dialogue_test.gd passed. TestGuardianAgreements and TestChronicleChoices checked both return links across nine origins. Guardian victories, patrols, the Moonfen opener, pledge recovery, contract previews, turn-ins and go vet ./cmd/mill_preview passed.

## December 17 · Planning a guardian encounter

At Ada’s chart, selecting a response now highlights the plan. The player can switch plans or close the conversation before confirming. Closing leaves the decision open. Winning the encounter by force still earns the combat bonus. The [trial preview](proofs/expedition-plans-zGCoucFJ/1165-plan.webp) shows the reduction in contract waves and [confirmation](proofs/expedition-plans-zGCoucFJ/1165-agreed.webp) gives the puzzle instruction. The [combat preview](proofs/expedition-plans-zGCoucFJ/1166-plan.webp) and [confirmed plan](proofs/expedition-plans-zGCoucFJ/1166-agreed.webp) name the material paid on each local contract.

Chrome ran node client/e2e/expedition-council.mjs 21111 alden --approach --keyboard for the trial and repeated it with --watch --click=650,194 for combat. Both checked that selecting a plan alone left the guardian unchanged. Headless field_dialogue_test.gd checked switching plans, dismissal and one confirmation. TestGuardianAgreements, TestGuardianVictoryNotice, TestGuardianPatrol, TestMoonfenGuardianOpener, TestContractBonusPreview, TestContractTurnIn and go vet ./cmd/mill_preview passed. The turn-in test compared material counts before and after two claim requests for each of the nine homelands.

## December 17 · Finding an unanswered choice

After Escape, [Ada’s river chart](proofs/expedition-review-zMU2J604/1161-dismissed.webp) keeps a question mark and a clickable label while the tracker points to Siltbell. Clicking [Review your approach](proofs/expedition-review-zMU2J604/1161-reopened.webp) reopened the decision. Choosing [the local trial](proofs/expedition-review-zMU2J604/1161-agreed.webp) removed the marker. Rook returned to [an unanswered pledge](proofs/expedition-review-zMU2J604/1160-dismissed.webp) and confirmed [the keeper’s route](proofs/expedition-review-zMU2J604/1160-answered.webp) in portrait touch mode.

Browser checks used node client/e2e/expedition-council.mjs 21110 with alden --approach --keyboard, alden --approach --keyboard --click=650,194 and rook. The keyboard and mouse runs each completed. An immediate keyboard answer after a mouse click timed out. With --key-answer the test waited for the reopened panel to render, then pressed 1 and verified that the local trial began. TestGuardianAgreements, TestChronicleChoices and TestPledgeRecovery passed 27 origin cases, plus TestPledgeReload and go vet ./cmd/mill_preview.

## December 17 · Returning to a teacher

A visiting party can now open the local trainer’s dialogue. Returning to [Ferryman Ivo](proofs/expedition-tutor-Ythyxcog/paths.webp) shows the available techniques without announcing a second equipment reward. The first conversation reports the actual item awarded. Closing a lesson, opening offer or homecoming ends that conversation. Reloading preserves recruitment progress and leaves the final reward with the quest giver.

Chrome ran node client/e2e/expedition-council.mjs 21109 alden --visit --keyboard. F opened training, Escape dismissed it, an outdated lesson request had no effect and F reopened the panel. Pressing 1 [taught Hold the ford](proofs/expedition-tutor-Ythyxcog/trained.webp). TestResidents, TestHomelandVisit, TestHomelandTraining, TestStarterInspection, TestReserveHomecomingTraining and TestOriginHomecomingRequiresLocalConfirmation cover local selection, late replies, saved training, the opening offer and recruitment after loading. Headless field_dialogue_test.gd and the 46-scene pack check passed.

## December 17 · Closing a story choice

Rook [reviewed both promises](proofs/expedition-pledge-S4n6Cp9O/paths.webp) in Ashfall Orchard, highlighted the keeper and [closed the conversation](proofs/expedition-pledge-S4n6Cp9O/dismissed.webp). Chrome sent the keeper’s answer again. The server left the promise empty. Rook spoke to Seta again, chose the children, [received Sunfibre](proofs/expedition-pledge-S4n6Cp9O/answered.webp) and [checked the journal](proofs/expedition-pledge-S4n6Cp9O/journal.webp). Reproduce with node client/e2e/expedition-council.mjs 21107 rook --keyboard.

TestChronicleChoices, TestGuardianAgreements and TestPledgeRecovery check dismissal, late replies and reopening across all nine origins. Existing completed pledges still load their original answer and journal reward. Headless field_dialogue_test.gd checked dismissal and confirmation. The exported pack decoded 46 scenes and 1,620 surfaces.

## December 17 · Stepping away from a guide

Ground clicks at a waiting guide now use the same approach distance as a conversation with a merchant. All nine origins reached speaking range from their starter positions and stopped at least 1.2 meters away. Direct keyboard movement is unchanged. Escape and the close button dismiss a guide’s offer or unpaid reward on the server. Opening the conversation again is required before a new reply can take effect.

Chrome ran node client/e2e/expedition-turn.mjs 21106 --guide. [Alden](proofs/expedition-conversation-AXk6Rm2S/alden.webp) and [Fenn](proofs/expedition-conversation-AXk6Rm2S/fenn.webp) walked to their guides without overlapping. The test observed the dismissal response, sent the old answer again and verified that the journey stayed inactive. F reopened the conversation and Enter confirmed the second path. Headless field_dialogue_test.gd verified a single dismissal. All 18 TestFellowshipRoutes cases closed the reward panel, tried an outdated claim, then reopened it and collected exactly once. Field routes, service approaches, detour and ranged quest approaches, guide saves, receipts and go vet ./cmd/mill_preview passed.

## December 17 · Local guide conversations

The server previously accepted a path choice while standing near a guide without speaking. TestFellowshipOptIn reproduced this in all nine origins. An offer now requires an interaction with that guide. Moving even a small step invalidates the previous answers. Accepting the quest clears the meeting. All 18 TestFellowshipRoutes journeys passed with the new requirement, as did the fellowship supply, save validation and receipt tests.

Chrome ran node client/e2e/expedition-turn.mjs 21105 --guide with server movement to the guide position. Alden [arrived](proofs/expedition-guide-wuZvOW6r/alden-nearby.webp), opened the conversation with F, [previewed the first option](proofs/expedition-guide-wuZvOW6r/alden-preview.webp), pressed Escape, reopened it and [selected the second option](proofs/expedition-guide-wuZvOW6r/alden-second.webp). Only Enter [started the journey](proofs/expedition-guide-wuZvOW6r/alden-confirmed.webp). Fenn repeated [arrival](proofs/expedition-guide-wuZvOW6r/fenn-nearby.webp), [preview](proofs/expedition-guide-wuZvOW6r/fenn-preview.webp), [selection](proofs/expedition-guide-wuZvOW6r/fenn-second.webp) and [confirmation](proofs/expedition-guide-wuZvOW6r/fenn-confirmed.webp). The original run exposed overlap and a local-only dismissal. Both are addressed in the follow-up above.

## December 17 · Changing direction on a mount

On a quick reversal the next landing could cross the supporting foot. The turning leg now reserves space for the opposite foot. Long-legged mounts lead the turn by a smaller angle. [Before and after measurements](proofs/expedition-reversal-c4FE23iU/reversals.csv) cover 81 cases with alternating short and long frames, direction changes about every 0.37 seconds and both starting directions. Minimum distance between sole centers rose from under a millimeter to 0.180 m. Peak foot speed fell from 10.79 to 8.88 m/s. The checks measure the rig and do not rule out mesh clipping.

Chrome ran node client/e2e/expedition-mount.mjs 21104 --pivot --close --reverse on [Oren’s Elder Groveback](proofs/expedition-reversal-c4FE23iU/turn-1127.webp) and added --profile for [Mira’s Brightleaf Stag](proofs/expedition-reversal-c4FE23iU/turn-1132.webp). The camera stayed fixed while the rider changed direction four times. Both mounts held position through the turns and could jump, dismount and remount after reload. The stag’s side view shows the leg motion better than the rear view of the Groveback. Native captures remain open.

The previous camp and profession revision passed make test, make balance-sim and go vet ./cmd/mill_preview. The mill_preview run took 1,103 seconds including pauses while the desktop was running browser checks.

## December 17 · Mounts turn in place

Stationary mounts step with alternating diagonal pairs. The outer feet move first so that a narrow stance has room for the next step. Holding A or D turns the rider with the saddle. Stopping returns each pair to its resting position. A sharp camera turn on a stationary mount now rotates the animal at up to 2.6 radians per second. Travel and jump steering are unchanged.

[Foot measurements](proofs/expedition-steps-29BOaVvP/contacts.csv) cover both directions at 2.4 radians per second, nine mounts and 30, 60 and 120 Hz. Peak planted foot speed fell from 2.2963 m/s to below 0.0001 m/s on level ground and from 2.3072 to 0.0001 m/s at a dock edge. The new Kest incline cases reached 0.0055 m/s. At least two feet supported each pivot. Minimum distance between sole centers was 0.163 m. These are rig measurements, not mesh clearance guarantees.

In Chrome, node client/e2e/expedition-mount.mjs 21103 --pivot checked the [play camera](proofs/expedition-steps-29BOaVvP/turn-1116.webp). Adding --close held a [fixed camera](proofs/expedition-steps-29BOaVvP/turn-1117.webp) while Rowan turned the Riverfolk Bay in both directions. The rider stayed in the saddle and the server position stayed within one millimeter. Rows show A and D, ending at rest. Both runs also covered riding, jumping, dismounting and remounting after reopening the save. Native visual review and close views of the other mounts remain open.

## December 17 · Facing after a strafe

The renderer keeps the final movement response associated with the input that requested it. Releasing S, E or Q while that movement is still arriving no longer turns the leader toward the direction of travel. The next clicked route can still turn the party leader.

Headless field_stride_test.gd measured 179.89 to 179.93 degrees of unintended yaw on Alden before the fix. All nine races stayed within 0.01 radians at 30, 60 and 120 Hz after it. The following direction change passed in each case. The stride suite also checked foot support, cadence, pivots and creature falls.

Chrome ran node client/e2e/expedition-turn.mjs with --brake on builds 21101 and 21102. Compare Alden [before](proofs/expedition-braking-dS7FioNS/alden-1105.webp) and [after](proofs/expedition-braking-dS7FioNS/alden-1107.webp) and Fenn [before](proofs/expedition-braking-dS7FioNS/fenn-1105.webp) and [after](proofs/expedition-braking-dS7FioNS/fenn-1107.webp). Rows show S, E and Q in order. Left shows movement and right shows the settled pose. Input duration varies with capture speed. These are rear camera checks, with native comparison still open.

## December 17 · From flax to wrist armor

F offers watering or harvest ahead of Rest when both are in reach at Kingfisher Camp. Rest remains clickable. The standing point for crafting sits southwest of the [table](proofs/expedition-workbench-QVLRtWJQ/workshop.webp). Clicks on the table or awning now use the model’s position, while arrival and crafting still use the server’s standing point.

Chrome passed node client/e2e/expedition-gather.mjs 21101 --craft on a new healer. The player learned Weaving, tracked herbs, grew two flax, [harvested](proofs/expedition-workbench-QVLRtWJQ/harvest.webp), checked the map, clicked the table, [made River bindings](proofs/expedition-workbench-QVLRtWJQ/bench.webp) and [equipped the result](proofs/expedition-workbench-QVLRtWJQ/worn.webp). TestGardenCampPrompt checks the order of nearby actions. Headless field_pick_test.gd checks the table and awning from three angles and misses outside the model.

The prior gathering and pickup revision passed make test, make balance-sim and go vet ./cmd/mill_preview. The new camp changes have a separate run.

## December 17 · Changing a profession

At a rest stop, Review release shows the active hero, lost access and skills still covered by another trade. Confirm release sits above the original button. Clicking the same spot again keeps the profession. Specialty links use the same review. Changing leaders cancels the quote, and the server rejects a release meant for another hero.

In Chrome, node client/e2e/expedition-gather.mjs 21100 --release used a disposable save to double-click the right edge, cancel a [review](proofs/expedition-professions-wtbFvr5I/review-release.webp), [release Herbalism](proofs/expedition-professions-wtbFvr5I/released.webp), relearn it and [gather mint](proofs/expedition-professions-wtbFvr5I/done.webp). TestReleasePreview covers shared gathering access. The headless field_trade_test.gd checks button overlap, specialty links, stale hero selection and repeated confirmation.

## December 17 · Hearing a pickup

A confirmed loot receipt now plays one foreground sound. Gold or mixed pickups use a short coin sound. Item-only pickups use a leather strap. Both reuse existing audio on the Effects channel. A kill, a balance change without a receipt and a reconnect leave these cues silent. The headless field_audio_test.gd checks routing, voice count, mute and cleanup.

In Chrome, node client/e2e/expedition-loot.mjs 21097 --click-loot --audio used a disposable company with only Effects enabled. The browser analyser measured peak amplitudes of 0 before the right-click, 0.176 on pickup and 0 after the receipt cleared. A server restart retained the first pickup and left the bat’s gold available. No system volume changes were used.

The full Go suite passed on the instructor revision, including 715 seconds for mill_preview. The gathering changes have a separate full run.

## December 17 · Reaching the first mint

From [Kingfisher Camp](proofs/expedition-mint-VXvN2WKo/field.webp), the first mint is about 2.09 m from Alden, outside the 1.9 m interaction radius. The old browser test assumed he could already reach it. Clicking the flower now brings up [Herbalism on arrival](proofs/expedition-mint-VXvN2WKo/trade.webp) and leaves both slots empty until the player confirms. The gathering shortcut checks nearby requirements and the current leader’s choices, including directly learned gathering professions. Chrome reopened the [field guide](proofs/expedition-mint-VXvN2WKo/field-guide.webp) and right-clicked the flower after the camera moved. [One mint](proofs/expedition-mint-VXvN2WKo/done.webp) reached the bag.

Verified with node client/e2e/expedition-gather.mjs 21096, field_trade_test.gd, TestGatherReviewOnApproach, the school and gathering tests, go vet and 46 exported scene decodes. The server test checks that the review happens once, supplies no free herb and grants practice only after training and harvest.

## December 17 · The return trip

[Instructors turn before leaving](proofs/expedition-return-puOIbOOO/README.md). At 30, 60 and 120 Hz, simulated backward travel across nine lineages dropped from a maximum of 0.447 m to below the recorded precision. The 40 shifts passed departure checks in both directions. A lesson accepted at home or on the way back now allows 2.4 seconds for turning. Active outward walks continue. Reloading during the first turn preserved position and heading in all ten settlements. The targeted Go tests, data validation, balance simulation, vet, headless civic suite, 880 client tests, client build, 46 scene decodes and browser pickup and restart flow passed.

## December 17 · Traveling instructors

[Matched poses and measurements](proofs/expedition-instructors-QblQmeQP/README.md) cover a sloping walk, stop and quarter turn with position updates every 100 ms. Across eight walking lineages and three frame rates, peak support foot speed during steady travel fell from 3.960 to 0.087 m/s. The ninth lineage swims. Smoothing increased the worst measured distance behind a reported position to 0.364 m. Check reversals and irregular updates next. The headless civic suite, 880 client tests, client build and 46 web scene decodes passed.

## December 17 · Save and recovery audit

[Expanded comparisons](SAVE_MIGRATION_SOAK.md#december-17-loot-and-recovery-checks) passed on all 856 snapshots and 64 starter checkpoints continued through handoff. The full-bag test now reloads before and after collection. All 12 Vesper rematches passed again with the stronger comparison on each fallen party. The full Go suite and balance simulation ran on the gameplay revision. Targeted loot, storage, graveyard, archive and Court runs and go vet covered the subsequent test changes.

## December 17 · Pickup messages after reconnecting

A saved pickup message could appear as an ordinary notice on login after the original receipt had faded. The headless notice test reproduced the duplicate and now checks both pickup formats. [Chrome before and after a server restart](proofs/expedition-click-oljAbAzB/README.md) shows the receipt only on pickup, with the nearby bat still available. The 880 client tests, client build and 46 scene decodes passed.

## December 17 · Returning to the Amber Court

[Second seed and graveyard rematches](proofs/expedition-wildfire-9KGReY4T/README.md#recovery-after-defeat) covered 216 fights on seed 9107 followed by both recovery choices for each of the six defeated parties. The campaign driver now counts entry into the fallen state once and the Court test enables the same graveyard rules as live adventures. Twelve rematches passed without a knockdown. The archive check on 8cb0114e resumed 856 historical saves and checked 57 fixed quest levels.

## December 17 · Vesper’s second phase

[Wildfire trials](proofs/expedition-wildfire-9KGReY4T/README.md) on seed 7331 tested eight player and healer policies with each of the 27 default trios. Adding three impact power to the 2.6 second Wildfire warning lowered median minimum health from 32% to 20% for the basic attack driver using default automatic companions. All 27 still won. The regular, slower, Guard and Daze groups each won without knockdowns. Six extra power wiped five default groups, all with Oren, so the encounter uses three. Starter damage, enemy levels and the ordinary strike remain unchanged. The no-counter policy continues using other skills and counts opportunities skipped by the player.

## December 17 · Damage follows the announced attack

A health threshold during a windup previously changed damage without changing the warning. In the matched Briar Circle test, crossing into Wildfire left the three heroes at 50/39/42 HP versus 54/43/46 at the original phase. Six crossing cases failed on the previous code. Vesper, the Queen and the Archivist now keep the announced attack’s power, radius, effect and warning through release. The opening Flood pulse can no longer acquire life drain. Current phase timing still governs the next attack. Tempest and overlap remain additive.

From server/cmd/mill_preview run `go test . -run '^Test((Vesper|Queen|Archivist)Release|FieldArchiveWard|GuardianResonance.*|TempestPressureAndRewards|WildPursuit|CourtFight)$' -count=1`. The matched cases compare HP to a second run that holds the boss at the original threshold. They also check a partial step inside the warning, clean escapes, interruptions and a distinct follow-up.

## December 17 · Impact markers under the party

[Touch and desktop comparison](proofs/expedition-shields-q1Wd3Ecb/README.md). Each threatened hero has a separate countdown rim for the last two seconds and a shield when Guard covers impact. In portrait combat, instructions move beside the joystick. Tests covered three heroes sharing one point, Bulwark, an interrupted aftershock and a paused replay. All 880 client tests and the client build passed.

## December 17 · Manual campaign through Black Flood

From server run `KITHLANDS_PILGRIMAGE=2048/manual KITHLANDS_PILGRIMAGE_LOOT=manual go test ./cmd/mill_preview -timeout 35m -run '^TestPilgrimage$' -v -count=1`. The automated driver sent explicit nearby pickup commands with auto-loot disabled. The route unlocked all nine heroes, cleared every wild road and cache, finished Black Flood and completed all third contracts. It made 451 local quest approaches and 20 save and reload checks. The largest save was 200,385 bytes. The party finished at level 15 with individual levels from 10 to 15.

The driver fought 386 encounters without a knockdown. Minimum health stayed at 68% through Amber Court and reached 19% later. Combat occupied 25.9% of simulated time. The party returned with 4,857 gold. Check ordinary player difficulty and currency sinks against additional routes. This one automated route does not establish quest quality, alternate choices, manual inventory UI coverage or compatibility with historical saves.

## December 17 · Changing target during a bite

[Matched WebGL frames and live fight](proofs/expedition-aggro-FLxWN8CE/README.md). Wolves stay aligned through the initial recovery, then follow the new target. Peak measured toe speed stayed below 12 m/s for the normal wolf throughout the retarget tests. Both sizes and directions passed at 30, 60 and 120 Hz. The browser party interrupted Vesper and won. The server test suite, balance simulation and mill_preview vet passed on the targeting changes.

## December 17 · Wolf turns before a bite

[Matched WebGL frames](proofs/expedition-aggro-FLxWN8CE/pivot.webp) show a reversal over 436 ms with alternating paw support. Aligned bites still reach contact in 115 ms. The stationary tests cover both turn directions from rest and one reaction per bite at 30, 60 and 120 Hz. Moving reversals passed for both tested wolf sizes. Interrupted turns, other animal families and native visual review remain open.

## December 17 · Enemy targeting during party handoffs

[Browser fight and wolf comparison](proofs/expedition-aggro-FLxWN8CE/README.md). Scrip held Alden as his target after Mira took control. The moth dealt 14 and Scrip dealt 22, taking Alden from 89 to 53. Each foe now faces its own threat target while attacking, follows its path during pursuit and keeps aiming at committed ground casts. Basic melee reactions follow the lunge without moving server damage. The stepped wolf and goblin each fired once at 30, 60 and 120 Hz. The reversal study exposed a fast pivot with sliding paws. Native review remains open.

## December 17 · Moving landings and downhill braking

[The bay’s lateral landing](proofs/expedition-touchdown-a2FF47ho/README.md) now reaches into the direction of travel before the forefoot plants. The largest planted slide in 216 fixed-heading jumps was 0.0116 m/s. All 54 downhill stops passed, along with the full Godot jump test, 46 packed scenes and Chrome riding flow. Midair turns, jumping over changes in grade and native visual review remain open.

## December 16 · Mounts settling at a halt

[Stopping the bay](proofs/expedition-braking-qxAIRVau/README.md) keeps a supporting foot planted while its partner lands. Across 432 level ground stops the largest planted slide fell from 29.0786 to 0.0195 m/s. Restart tests covered immediate reversals and interrupted stops. The headless Godot movement suite, 46 packed scenes and Chrome riding flow passed. Sloping stops and sideways landings remain open.

## December 16 · Clean asset imports

Godot 4.7.2 crashed during two clean headless imports at KithlandsSymbols.ttf. The second log reported two worker threads calling scene tree notifications. The project now disables [parallel editor imports](https://docs.godotengine.org/en/stable/classes/class_projectsettings.html#class-projectsettings-property-editor-import-use-multiple-threads). A fresh browser build and two additional independent empty-cache imports passed without warnings or errors. Runtime worker settings are unchanged. The engine fault has not been isolated further.

## December 16 · Mounted turns

[The bay turning at a canter](proofs/expedition-bend-diLpZigA/README.md) keeps the planted forefoot inside the gold marker. The worst measured center drift was previously 3.1485 m/s. The new test includes the toe and peaks at 0.0012 m/s across all nine models and three frame rates. The fresh import, 46 scenes, headless jump suite and mounted Chrome test passed. The earlier import crash did not recur. Braking and transitions between turns remain open.

## December 16 · Hooves at the crest

[Mount contact on inclines](proofs/expedition-crest-Y0Uebt7c/README.md) follows each foot across the start and end of a grade. The largest center marker gap fell from 77.93 mm to 0.01 mm in 7,706 samples. Headless Godot jump tests passed. A fresh import for build 21079 crashed at the start of asset import. Build 21080 reused the preceding import cache and passed 46 scene checks and the Chrome purchase, ride, strafe, jump and restart test. The import crash remains unexplained.

## December 16 · Mounted strafing and reverse travel

[The bay’s sidestep](proofs/expedition-sidestep-vug2dM4D/README.md) shows how the feet follow sideways movement. Peak planted drift across 27 steady travel checks fell from 9.4328 to 0.0052 m/s. The preview uses the same forward axis as the field. Headless jump tests, the 46 packed scenes and Chrome riding checks passed. Abrupt turns, uneven ground and sideways landings remain open.

## December 16 · Consecutive pickups

[The wolf and bat receipts](proofs/expedition-pickups-shJ7znhf/README.md) now share the panel when looted in quick succession. Gold keeps the previous item available for inspection. Full pages advance on schedule. The Go loot suite, headless HUD test, 46 packed scenes and Chrome selection test passed.

## December 16 · Speaker reactions

[Five speakers in Chrome](proofs/expedition-speaker-nJqTUBaI/README.md) relax their work expression when addressed and nod when a council choice resolves. Still portraits remain fixed. The headless dialogue test and all 46 packed scenes passed. Fenn confirmed Dewheart in Chrome. Native visual review remains open.

## December 16 · Replay keeps the accepted companion quest

[Alden’s journal](proofs/expedition-replay-lsdGj09V/README.md) retains one of three wild sage and the pinned Water on credit after choosing a different pledge on replay. Completed quests take priority, then accepted or partially completed openings. New openings still follow the chosen pledge. The fix reads existing save markers.

## December 16 · Following a promised path

[Fenn’s journal](proofs/expedition-promise-jgmxMcYe/README.md) keeps the reef nets as the immediate objective and distinguishes the future path reward from the material received for the choice. The server derives the preview from the current pledge and chapter. Tests cover reloads, both routes in each starter story, second chances and clearing a finished reward.

## December 16 · Starter paths on touch screens

[Both choices and rewards](proofs/expedition-tablet-7EuFxc2q/README.md) fit for all nine starter stories in 108 headless layout checks. Headless Chrome completed second-path selections in Glasshouse Hollow and Ashfall Orchard with touch emulation. Fenn received Dewheart and Rook received Star slate.

## December 16 · Both paths visible at 720p

[Diver Kes’s quest](proofs/expedition-choices-vGFZxctp/README.md) shows both explanations and the reward line at 1280 × 720. Confirmation stays separate. The new landscape test reproduced the earlier overflow and passed with the revised spacing.

## December 16 · Swimming residents follow a turn

[Fenn’s turn](proofs/expedition-fluke-SyrdElqX/README.md) now builds speed and trails the fluke behind the tail. The trader finishes facing a visitor who moves behind them. Across six headless visitor trials the highest measured angular speed fell from 11.264 to 3.300 radians per second. The courier also sweeps the tail toward both turns.

## December 16 · Turning toward a visitor

[The trader’s stance](proofs/expedition-visitor-eY8JQpPD/README.md) stays steady as the head follows small changes in direction. A visitor moving behind the resident prompts alternating steps. The largest measured drift of the supporting foot fell from 3.135 to 0.088 m/s across 24 level-ground trials. The dialogue test also opens a portrait after the host turns.

## December 16 · Residents pause to talk

[Six residents before and during dialogue](proofs/expedition-listening-2cuBK6nB/README.md) show how the selected speaker stops work and turns toward the visitor. The civic test covered 162 combinations of ancestry, role and frame rate. Rook spoke to Kiln Keeper Seta, dismissed the conversation, returned and collected Sunfibre in headless Chrome.

## December 16 · Stepping into a turn

[Brin facing the shop](proofs/expedition-pivot-RIn5uf9D/README.md) shows the head and shoulders leading two alternating steps. Couriers settle before checking their dispatch and step back into the return direction. Across 144 headless route trials, the largest measured drift of a supporting boot on flat ground at daytime pace fell from 1.801 m/s to 0.054 m/s. The existing 72 straight crossings passed alongside the new turns.

## December 16 · Courier boots on sloping roads

[Matched uphill steps](proofs/expedition-grade-vPCcoEGG/README.md) show Brin’s trailing boot following the incline. The gait uses the same terrain samples as the contact shadow to adjust ankle pitch, leg reach and hip height. Across 72 headless crossings the worst heel or toe error fell from 0.0964 to 0.0052 in rig coordinates. These checks cover planar grades and straight travel.

## December 16 · Solo story training

[Brin’s homecoming](proofs/expedition-training-1HV0roDe/README.md) now grants the participant personal training before restoring the party. The offer and journal distinguish that award from the veteran company’s reduced XP. TestReserveHomecomingTraining reproduced zero training before the fix and verified 12 personal XP and 2 company XP after it. Previously claimed rewards stay claimed.

## December 16 · A wider step through a reversal

[Wolf pursuit in Chrome](proofs/expedition-chase-uwcpPlhV/README.md) shows the slower turn. Both sizes kept each paw on its own side through two reversals and four attacks at three frame rates. The contact, motion and stride suites passed.

## December 16 · Wolf recovery steps and braking

[Compare the lunge and stop](proofs/expedition-lunge-nvwvW1XM/README.md). The larger wolf’s peak paw speed on the attack route at 120 Hz fell from 32.317 to 16.157 m/s. Both scales passed the turn and stop checks with and without the lunge. Headless creature contact, contacts, motion and stride tests passed.

## December 16 · Wolf paw contact on bends

[The same turn before and after](proofs/expedition-paw-VcdUtn6l/README.md) shows the front paw holding a marked point while the body turns. Headless checks at 30, 60 and 120 Hz found less than 0.01 mm of drift at the measured point during stance. The faster recovery swing remains open. Creature contact, contacts, motion and stride suites passed.

## December 16 · Uneven frames on slopes

The headless scripts/field_jump_test.gd run added 192 uphill and downhill jumps with alternating 8.33 and 25 ms frames in both orders. The 81-degree turns and stops passed at early and late inputs. Peak ankle speed was 15.747 m/s, maximum landing gap was 7.33 mm and maximum fixed ankle drift was 0.17 mm. The suite now measures elapsed time for contact checks and per-frame speed. The 288 constant-rate slope cases and 384 straight jumps also passed.

## December 16 · Smoother steering on descent

[Matched frames of Sol turning](proofs/expedition-steering-PVikOa6G/README.md) show the leading foot approaching its landing position over several frames. The highest ankle speed measured during late inputs at 120 Hz fell from 60.505 to 14.839 m/s. The headless jump and stride suites passed with the same maximum touchdown gap and planted ankle drift on slopes.

## December 16 · Turning and stopping midair

[Compare Mira’s landing](proofs/expedition-hillside-osLtueWx/README.md). A jump now releases old foot anchors and takes the new heading into account before planting. The jump suite passed 288 slope cases and 384 straight running jumps. The headless stride suite also passed. The largest touchdown gap on the grades fell from 37.73 to 7.33 mm.

## December 16 · A foot on the ground before takeoff

[Compare Kest’s push-off](proofs/expedition-takeoff-eJRHy4yI/README.md). The running jump now adjusts the last step before takeoff as well as the first step after landing. The largest prelaunch sole gap across 384 straight running jumps dropped from 100.46 to 7.26 mm. The headless stride and jump suites passed.

## December 16 · Running jump contact

[Matched touchdown frames](proofs/expedition-landing-k6BXaxGI/README.md) show the boot reaching the ground as the landing event fires. Across 192 running jumps, the largest measured sole gap dropped from 105.76 to 7.26 mm. The headless jump and stride suites passed.

## December 16 · Rider balance at speed

[Three matched stride positions](proofs/expedition-riding-PGKNfIoB/README.md) show Alden leaning into the faster gait while his elbows flex. The headless stride and jump suites passed. All nine riders absorbed saddle pitch at 30, 60 and 120 Hz. Hand and stirrup contact across every build still needs inspection.

## December 16 · A planted foot on the courier route

[The old and new stride](proofs/expedition-footfalls-ZDr7UDhh/README.md) shows how the ankle now flexes through the step. The largest ground contact error measured at the sole markers dropped from 0.0813 local units in the earlier 60 Hz probe to 0.0039 across 24 tests at 30, 60 and 120 Hz. The headless Chrome comparison covers one side view. The new motion applies to walking couriers. Fenn retains the swimming motion. The headless stride and jump suites passed. Full make test passed on the preceding selection-based loot build.

## December 16 · A smoother stop on the courier route

[The old and new stop](proofs/expedition-dispatch-dSriHFLd/README.md) show the difference between straightening the leg in one frame and easing into the pause. Headless checks cover both directions at 30, 60 and 120 Hz, all 54 civic fittings and nine night shifts. Boot contact during the stride remains open.

## December 16 · Select a fallen enemy to collect

[Auto-loot now takes one selected drop](proofs/expedition-click-oljAbAzB/README.md). The receipt lists gold, names and quantities for about three seconds per page. Previous notes about automatic collection on approach describe older builds. Headless Chrome checked a live kill, two nearby drops, the preference toggle, partial pickup and a restart. TestLoot, go vet for mill_preview, the 46-scene export and make balance-sim passed.

## December 16 · Orders at the workshop

[The first blade goes to Linn](proofs/expedition-orders-uRPb02xT/README.md). Workshop orders now reserve cooked dishes, iron ink and equipment as well as potions. All eight orders still give trade practice. A meal meant for a villager no longer heals or strengthens the party. The trade preview, two field campaigns and the seed 2048 pilgrimage passed before changing automatic pickup. Full make test passed for the preceding potion change.

## December 16 · Set aside the medicine

[Juniper Apothecary](proofs/expedition-bottles-RmFoZcB1/README.md) now sets aside potion batches as it credits orders. A pinned order gets priority and only surplus potions land in bags. The preview names each recipient. Changing priority invalidates the previous bulk confirmation. Existing credits still count and turn-in leaves personal supplies alone.

Headless Chrome confirmed a 3 / 6 / 3 split for Tess, Fenn and the company. Targeted order, commission and guild lot tests, go vet for mill_preview and make balance-sim passed.

## December 16 · Custom face shapes

[27 portrait comparisons](proofs/expedition-contour-HtGu7aEY/README.md) show how the cheek, jaw and oval options affect each race. Custom faces now shade the changed surface during expressions. The jaw widens less at the ears, and the oval preserves more width at the mouth. The 38 fittings, grooming, inspections and exported scenes passed headless checks. Full make test passed for the preceding guardian change.

## December 16 · The guardian reward

[Guardian encounters](proofs/expedition-rescue-CKsWmxdt/README.md) now retain the combat XP, rested bonus and loot notice. The journal carries the story forward. Rescue puzzles show the one-time XP reward before the first move and distinguish it from the mastery earned for solving the puzzle without help. In Chrome, both Rook routes earned the promised 19 XP from the same save. The unaided solution added five mastery. Alden saw 13 XP including three rested points and could loot the potion.

All nine TestGuardianAgreements and TestGuardianVictoryNotice cases failed on the previous implementation and passed after the change. The targeted run also passed patrols, the Moonfen opener, early kills, veteran receipts, first unlocks and trial controls. field_trial_input_test.gd, the 46-scene check, go vet for mill_preview and make balance-sim passed.

## December 16 · Keep the seal in view

[Seven headless Chrome runs](proofs/expedition-watchseal-mvN88bzh/README.md) covered all six watch chests and a second view at Lantern Ruins. A clear close view stays put while the hero crouches. If the hero blocks the seal the camera still moves to include it. The 46-scene export and nine-hero field_inspection_test.gd passed. Full make test passed after the chest state change.

## December 16 · Tor’s stamp under the lid

[Opening and inspecting the Reliquary](proofs/expedition-watchseal-mvN88bzh/README.md) now look different. A chest with gold and equipment starts closed and swings open. A previously emptied chest that Tor wants checked starts open with his seal visible. Confirmed both with F in Chrome from isolated saves, including a December 15 save. The first yielded 18 gold and a rare item. The second gave quest credit only.

## December 16 · Walking the full campaign by default

KITHLANDS_PILGRIMAGE=2048 go test . -run '^TestPilgrimage$' -count=1 previously stalled at Tor after the queen because the test driver tried the watch chests out of range. With ground movement enabled by default, the same route passed with 442 local approaches, all nine origins, Black Flood, all third contracts and 20 save checks. The party reached level 15 with one knockdown during 375 encounters. This is an automated assisted run. Player movement and quest rules are unchanged.

TestMountSavings used to pass without reaching either Vale chest. It now requires both and uses the same movement as the campaign. The seed 42 trio earned 30 gold by recruitment and held 167 after the Vale, up from the incomplete run’s 131. A three-gold potion sale and 100-gold mount left 70 on reload. TestMountFixture, TestMountSavings, TestWatchChestInspections and TestRemoteQuestChests passed together.

## December 16 · Comparing the same warning

[Black Flood counter review](proofs/expedition-counter-opeIZ9q2/README.md) now identifies the attack alongside elapsed and remaining time for both attempts. The headless clock check unloads the scene after the snapshot signal completes and allows audio playback to finish shutting down. Verbose and normal reruns exited cleanly.

The full server suite passed on e892f726. The separate browser package initially failed TestCourtFixture twice. Its Vesper party attempted all four watch chests from out of range. The setup now walks to quest interactions. All seven browser fixtures then built successfully. The field export decoded 46 scenes and 1,620 surfaces with zero failures.

## December 16 · Turning on a hillside

Ran nice -n 15 godot --headless --single-threaded-scene --path godot --script "$PWD/scripts/field_stride_test.gd". All 32 diagonal crossings passed. Each of eight booted starters walked, stopped, faced back up or down the incline, then ran to the far landing at 30 and 60 Hz. The lower boot vertices cleared the grade in every sampled frame. Maximum planted clearance was 7.6 mm and maximum ankle drift was 0.2 mm. A preliminary rectangular probe suggested penetration at corners outside the actual boots. No animation changes were needed. This checks the elevation profile alone. Deck decoration, gear variants, Fenn’s fins and visual review are separate.

## December 16 · The patrol I already defeated

[Glasshouse Hollow and Ashfall Orchard](proofs/expedition-early-Vj4DgynT/README.md) now show the local creature’s name and time until it returns when the player has already defeated it. The wait drops to at most nine seconds when the step becomes active, including on an older save. The journal keeps the task. A fresh kill gives credit, retains the XP and loot notice and respects hidden tracking. Seven starter objects now say Inspect while Elin and the court informant keep Talk to.

TestEarlyStoryPatrol failed in all nine homelands on b0f9524d, first on the timer and then on lost reward notices. The corrected build passed that test plus 14 other targeted Go tests, including TestOriginsAsFirstUnlock, go vet, make balance-sim, field_sign_test.gd and the 46-scene check. Inspected the Fenn and Rook flows in headless Chrome on separate saves. Native visuals remain pending.

## December 16 · What happened along the patrol route?

[All 27 starter sites](proofs/expedition-patrols-PPtVjMuH/README.md) now show parts of the local story in place of the sun and tide discs. The first pass put reeds and lily pads directly on top of Oren’s boardwalk. The second pass gives them shallow wooden tubs. The regular export grew by 23,211 compressed pack bytes since the camera fix, including the new surface lighting.

Ran make test, the 22 client tests for the journal, settlement map and shop comparison, the client build and Prettier checks on both browser tests. Headless Godot verified 27 different patrol meshes against an isolated initialization response and decoded all 46 scenes. Inspected all 27 views twice in headless Chrome and checked attacks on fresh Rook and Fenn saves using node client/e2e/expedition-landmarks.mjs 21045 --battle. The new scenery does not change combat or quest credit. Native images for this change are pending.

## December 16 · Creature surface lighting

The [guardians at both bridges](proofs/expedition-hide-suDwczOX/README.md) now keep the direction of each texture sample when a surface faces two or three axes. A seven-pixel WebGL check exercises the actual lighting function, including rotated and scaled meshes. The short headless Chrome comparisons held the same draw counts. Inspected both HUD and clean captures. Native frames are pending.

## December 16 · The courier in front of the camera

At Starfall Hospice, pressing H then Z after the bell hunt put [a courier’s scroll](proofs/expedition-courier-nAEgFo7a/portrait624.webp) between the lens and the party. [The same frame](proofs/expedition-courier-nAEgFo7a/portrait627.webp) now shows the leader, Neri and the restored bells. Another resident’s hand remains at the right edge. Merchants and quest hosts stay available for interaction with the interface up.

Replayed the same save in isolated headless Chrome, including payment and reload. Ran field_travel_camera_test.gd with TestMountFixture after purchasing the mount on an isolated server. Checked bystanders, interactions, orbit, changing leaders, riding, dismounting and touch. The old test still aimed at the mounted formation after companions moved. It now checks the orbit survives dismount and then aims at the companion’s new position. Headless Godot decoded 46 scenes. Native rendering remains pending.

## December 16 · What the hunters brought home

[Four workshop comparisons](proofs/expedition-workshops-jfrqmDX8/README.md) show the first catch, honey cart, kiln delivery and ridge bells. Completed journal entries keep each host’s closing words. Existing saves use the original completion marks. TestHuntWorkshopAccess covers saves inside the new obstacles and a route back to each host.

Ran TestWildJourney with a test overlay to capture pre-payment saves. The scripted party reached the ferry after 5,658 m and 67 encounters with no downs. Also checked TestWildDistrictHunts, TestWildHuntingGrounds, TestWildSharedPatrolNotice, TestWildStories, TestWildSecrets and TestFarRoadsTurnInWaypoints, go vet ./cmd/mill_preview, make validate-data balance-sim, 22 client tests and the client build. Headless Godot checked road geometry and decoded 46 scenes. The compressed core pack grew by 21,636 bytes. One Chrome startup timed out before the first Sootscar interaction. A fresh isolated run passed. Cloudbreak’s Z view revealed a foreground character blocking the hero. Native inspection remains pending.

## December 16 · Shared patrol credit

A single Brine Wolf can advance both Night of the Lanterns and Before the nets go out. With the [supply quest pinned](proofs/expedition-candlefen-E1r8XyKd/route.webp), the notice shows one of two patrols toward a night reed. With the [hunt pinned](proofs/expedition-candlefen-E1r8XyKd/hunt.webp), it shows both species. With [tracking hidden](proofs/expedition-candlefen-E1r8XyKd/hidden.webp), the player still sees XP and loot. Belfry verse and boss notices now preserve the kill reward and honor hidden tracking too.

Inspected these three fights in isolated headless Chrome profiles using a level six party near Candlefen’s level two patrol. TestWildSharedPatrolNotice, TestWildDistrictHunts and TestBellKillTracking failed on a640c9b3 and passed with the fix. The targeted Go run covered the four districts, both Bell routes, manual pickup, legacy hunts and the earlier keepsake change. Also ran go vet ./cmd/mill_preview, make balance-sim and headless field_notice_test.gd. The full make test run passed at a640c9b3. Native visual checks remain pending.

## December 16 · Keeping companion gifts

All nine companion finales offer two keepsake choices. An ordinary charm with the same stats could put the chosen keepsake on the merchant’s surplus list. Bulk sale and salvage now skip the gift. Individual [sale review](proofs/expedition-candlefen-E1r8XyKd/sale.webp) and salvage still work and warn that the reward is unique. The rule uses the same names as save restoration, so existing gifts qualify.

TestCompanionKeepsakesSurviveBulkDisposal failed against a640c9b3 and passed for both choices on each companion after the fix. Tested stale approvals, normal duplicates, individual warnings, mail and save restoration. In headless Chrome I selected the Supper Token at Bram’s shop on an isolated company and checked the confirmation without selling it.

## December 16 · Find the soil

Open Bags → Menus → Garden. The [crop description](proofs/expedition-garden-6OPtIfxr/remote-crop.webp) tells you what to look for near [camp or Tess](proofs/expedition-garden-6OPtIfxr/plot-landmark.webp). Walk back to [water](proofs/expedition-garden-6OPtIfxr/water-action.webp) or [harvest](proofs/expedition-garden-6OPtIfxr/harvested.webp). A late water request cannot harvest a newly ripe crop.

Ran targeted Garden, croft and regional seed Go tests, make validate-data balance-sim, headless Godot trade, journal, atlas and scene tests, the client build and 22 client tests. Inspected the headless browser run of node client/e2e/expedition-party.mjs 21037 --garden --headless --mouse. The preview preserved fog, quest pin and party position. Watering persisted through a reload. Native visual verification remains pending while desktop windows are off limits.

## December 16 · Directions from a recipe

Press K or choose Bags → Menus → Crafting. Choose [Map station](proofs/expedition-services-ev6Ay9SQ/alden-recipe.webp) to see the [station and bearing](proofs/expedition-services-ev6Ay9SQ/alden-bench-map.webp). Close the map, walk there, then press F or tap the nearby action. The bench remembers the recipe. When [ingredients run low](proofs/expedition-services-ev6Ay9SQ/alden-crafted.webp), [Map merchant](proofs/expedition-services-ev6Ay9SQ/alden-merchant-map.webp) shows where to restock. The preview ends when the map closes. Nearby services open directly.

Ran expedition-trails.mjs with sol --lesson and alden --touch --lesson in separate headless Chrome sessions. Sol cooked mint broth at the [Tidepool hearth](proofs/expedition-services-ev6Ay9SQ/sol-bench-map.webp) and checked [Salt wife Ione](proofs/expedition-services-ev6Ay9SQ/sol-merchant-map.webp). Alden cooked herbed trout at Millstone oven and checked Baker Lin. Both gained one bonus Cooking XP. The test checks that the atlas actually opened and closed, with no movement or use request, quest pin change or survey revision during each preview. The test supplied a separate movement command to approach the bench.

Headless Godot passed atlas, trade and journal checks and decoded all 46 exported scenes. The client build and 22 journal, map and shop tests passed. The full Go suite for the preceding batch allocation change passed. Native visual comparison remains pending.

## December 16 · One batch per order

When two quests need the same recipe, [pin one in the journal](proofs/expedition-orders-XT9GpLdl/journal.webp) to choose who gets the next batch. With neither pinned, village orders take priority. At [Hearthvale Kitchen](proofs/expedition-orders-XT9GpLdl/kitchen.webp), making one pot for Elin filled Something warm and left A seat at supper at zero of two. The [recipe panel](proofs/expedition-orders-XT9GpLdl/served.webp) switched to Alden’s order. [Pinning Alden’s quest first](proofs/expedition-orders-XT9GpLdl/companion.webp) instead credited one of two for Alden and zero of one for Elin. Both headless Chrome runs consumed one Brook trout and one River mint. Neither paid a quest reward.

TestOverlappingOrders reproduced double credit on the previous server for broth and potions. Both now pass with a reload between batches and a change of pin. TestCraftOrderPriority, TestCraftOrderCommission and TestCraftOrderOverflow cover the kitchen label, a paused companion, explicit payment for a different order, excess production and the lifetime craft count. The targeted run also passed offer migration, companion branches, keepsakes and both solo commission routes. The balance simulator completed through level 20. The full Go run for the preceding spare fish and chest changes passed.

## December 16 · Selling spare fish

The journal now checks the bag before sending anyone fishing. It sets aside fish for accepted deliveries and unfinished cooking batches when suggesting a sale. The player can still choose what to sell. TestCommissionSpareCatch covers a mixed sale, saving a Brook trout for Elin, selling a spare and using a Silver pike to cover the entire shortfall.

TestSoloFishingCommission starts with an empty roster and reloads before selling and after payment. Alden sold the Brown trout from home, walked 563 m and finished with 21 gold. Brin caught a Brook trout, walked 575 m and finished with 20 gold. Both reached level three solo without falling. The earlier Alden fishing example below remains an optional route. In headless Chrome, [selling the Brown trout](proofs/expedition-catch-VB1ELBn2/sell.webp) took the balance from ten to fourteen gold. [View in Buy](proofs/expedition-catch-VB1ELBn2/sold.webp) previewed the next ingredient without purchasing it.

TestRemoteQuestChests checks all six watch chests during Hoard of the lost watch, including alternatives away from the journal marker. Players must approach a chest before inspecting it. TestWatchChestInspections covers previously opened chests and older accepted orders.

## December 16 · Fishing in clear water

A ferry covered the Brook trout and a [foreground fir](proofs/expedition-shoals-Z7CG5BAA/obstructed.webp) hid the Brown trout. Look for overlapping ripples and flashes of scales. Walk to the bank and click the ripples to cast toward the shoal.

In isolated headless Chrome sessions, one click caught one [Brook trout](proofs/expedition-shoals-Z7CG5BAA/shore.webp), [Brown trout](proofs/expedition-shoals-Z7CG5BAA/crossing.webp) or [Silver pike](proofs/expedition-shoals-Z7CG5BAA/jetty.webp) and raised Fishing by one. Each pool then went inactive. Headless Godot checked three banks for ferry and bridge clearance, compared seven woodland seeds and loaded all 46 exported scenes. Earlier Metal captures confirmed all three catches. The final foliage and approach changes still need native visual review.

## December 16 · Trading after the last fish

Selling the last item used to select the next row and offer it for sale under the cursor. The Sell tab now waits for a selection. When selling a fish suggested by the tracked quest, the offer clears immediately, even before the next server frame. [After the sale](proofs/expedition-sales-WAQKYPqV/mac-sold.webp), View in Buy opens [the next ingredient](proofs/expedition-sales-WAQKYPqV/mac-preview.webp). In Chrome, [selling one Brook trout](proofs/expedition-sales-WAQKYPqV/web-sold.webp) and [opening the River mint preview](proofs/expedition-sales-WAQKYPqV/web-preview.webp) sent only use:market and sell:brook. The balance stayed at 13 gold and Brown trout stayed in the bag. Trade tests covered repeated activation, a depleted stack and another merchant. Field journal and all 46 exported scenes passed.

## December 16 · From the riverbank to Tess

TestSoloFishingCommission starts with character creation and completes Alden’s homeland. At Tess’s offer he has ten gold. The [journal](proofs/expedition-trout-jjY8Ng7n/journal.webp) suggests fishing for the missing three. [Show on map](proofs/expedition-trout-jjY8Ng7n/map.webp) points to Kingfisher Camp without issuing a move. At the [bank](proofs/expedition-trout-jjY8Ng7n/mac-before.webp) press F. The [first catch](proofs/expedition-trout-jjY8Ng7n/web-caught.webp) moves the lead to Bram. Open [Sell](proofs/expedition-trout-jjY8Ng7n/mac-sell.webp) and choose [Sell one](proofs/expedition-trout-jjY8Ng7n/web-sold.webp). The ingredient list resumes once the shortfall is covered. No sale runs on opening the shop or changing tabs.

The solo route covered 616 m and three encounters. Reloading after fishing kept the catch. Buying both herbs and paying Tess left zero gold. The separate turn-in and second reload ended at level three with 20 gold and no downs. Inspected native Metal and Chrome captures. Trade, journal, scene pack, solo route, quest supply and commission tests passed, along with go vet ./cmd/mill_preview and make balance-sim.

## December 16 · Paying for a crafting order

Press J after accepting The blue bottles from Tess. A novice with seven gold needs eleven for herbs and two for the commission. Two Brook trout sold at Bram’s cover the six-gold gap. Inspected the [Mac journal](proofs/expedition-budget-aSqMWfvz/mac.webp) and [Chrome journal](proofs/expedition-budget-aSqMWfvz/web.webp) at 1087 × 843. The quote uses the current bag, professions and market prices. The fishing suggestion skips the recipe’s own fish. TestCommissionBudget caught and sold both fish, bought the herbs and paid the fee. TestCraftBudgetReservesIngredients checked the alternative fish for broth and the gatherer’s zero-cost route. The quest supply, solo patrol, abbey, orchard and commission tests passed, along with go vet ./cmd/mill_preview, make validate-data and make balance-sim.

## December 16 · Loading an older gathering order

The loader now checks each reserved drop against its quest and patch. TestLegacySprigDrops saved both sprigs with only Lantern Ruins harvested, reloaded twice, picked up the Long Road sprig and verified a single turn-in. The archive test resumed 14 historical saves and one reconstructed stale save across 30 fixed quest levels. In the reconstructed save [Metal](proofs/expedition-reload-bwmqs6O6/mac.webp) and [Chrome](proofs/expedition-reload-bwmqs6O6/web.webp) showed 2/2, the route to Old Tor, ten gold and a Stonecut edge. No quest marker remained on the ordinary loot. Go vet and targeted loot and gathering tests passed.

## December 16 · One sprig per patch

On the Long Road, the [wolf's unclaimed sprig](proofs/expedition-sprig-Ersc4Jsx/web-before.webp) carried a quest marker. Pressing F at the plant gave the second sprig, sent the tracker back to Old Tor and [left the wolf's ten gold and Stonecut edge](proofs/expedition-sprig-Ersc4Jsx/web-after.webp) for manual pickup. Matched [before](proofs/expedition-sprig-Ersc4Jsx/mac-before.webp) and [after](proofs/expedition-sprig-Ersc4Jsx/mac-after.webp) on Metal. TestHarvestAfterQuestDrop reproduced the stale drop at Lantern Ruins before the fix. It now covers a mixed pile and a body with only a sprig left. Vale salvage, nettle, loot and memory delivery tests and make balance-sim passed.

## December 16 · Independent checks for regional XP

TestEveryJournalLevel now compares all 86 journal rewards at each level from 1 to 15 against a separate [quest payout table](https://vanilla-wow-archive.fandom.com/wiki/Experience_point). TestFixedWorldAcrossLevels checks the [gray enemy thresholds](https://github.com/vmangos/wiki/blob/master/docs/XP-and-Leveling.md) for 178 patrols alongside fixed health, power and level. Both passed, as did regional quest difficulty, 14 rare hunts, contract kills and mixed-party rewards. Kithlands uses [fixed regional ranges](https://www.wowhead.com/classic/guide/classic-wow-leveling) with its own base XP amounts and rounds fractional quest XP up to whole points.

## December 16 · Closing distance on a patrol

The target frame shows the distance to the enemy. Strike shows how much closer to move. On [Mac](proofs/expedition-approach-WGykVc8v/mac-short.webp) and [Chrome](proofs/expedition-approach-WGykVc8v/web-short.webp), Alden tried Strike from 3.9 m away. He stayed put until Enter ordered an [approach](proofs/expedition-approach-WGykVc8v/web-engaged.webp). Both runs ended with [Barley ford credit](proofs/expedition-approach-WGykVc8v/mac-after.webp) and a pointer to Lower spring. Chrome recorded no mana or cooldown cost on the failed attempt. The field notice and party lesson tests, 46 exported scenes and make test passed.

## December 16 · Patrol credit after combat

A qualifying kill now shows the count at that hunting ground alongside XP and loot. [Barley ford on Mac](proofs/expedition-patrol-credit-EUbnMJBd/mac-0.webp) and [Chrome](proofs/expedition-patrol-credit-EUbnMJBd/web-0.webp) led to Lower spring. The [second kill](proofs/expedition-patrol-credit-EUbnMJBd/web-1.webp) directed the player to Elin. [The tainted shallows](proofs/expedition-patrol-credit-EUbnMJBd/waterline.webp) showed 1/2 locally and 1/4 overall while the patrol returned. Both clients used a click on the target portrait to close to melee range against a ranged jelly.

The race-enabled TestSoloDroverRoad completed 33 fights and 1,034 metres on foot without a knockout. TestValePatrolChain covered all seven Vale patrol quests. TestMemoryBranches covered both branches for every companion. TestSharedPatrolNotice confirmed a single kill advances both Mira’s and Tess’s quests while displaying the pinned quota. TestHiddenPatrolNotice checked credit with tracking disabled. The balance simulator and go vet passed.

## December 16 · First Vale leads

The level 2 founder used to see a [crafting commission](proofs/expedition-return-hUMa7E3G/mac-ready.webp) before meeting Warden Elin. The [Mac](proofs/expedition-vale-offers-krbSG3uI/mac.webp) and [Chrome](proofs/expedition-vale-offers-krbSG3uI/web.webp) tracker now lead to her patrol offer. The same save showed one recommended offer and no pin or automatic acceptance. Movement remained manual.

The five quests from A bell beneath the river to The inverted belfry take precedence over other offers once the hero reaches their authored level and for two levels afterward. The tracker still honors explicit pins, ready turn-ins and active quests in the same level band. TestCampaignOfferPriority checked levels 2–4 and a pinned cooking offer. TestWatchFollowupPriority kept the lower-level Waterline lead ahead of the level 4 mine at level 2. The journal, exported scenes, race-enabled priority checks, Vale tests, data validator and balance simulator passed.

## December 16 · Return to camp

The last starter conversation now uses the quest sheet. [Ada on Mac](proofs/expedition-return-hUMa7E3G/mac-preview.webp) showed the exact rare ring, +2 power and +3 armor before confirmation. [Closing the sheet in Chrome](proofs/expedition-return-hUMa7E3G/web-declined.webp) left the hero at the mill. Reopening and pressing Enter submitted one reply, awarded 10 gold and returned the hero to [camp](proofs/expedition-return-hUMa7E3G/web-ready.webp). One W press [moved Rowan](proofs/expedition-return-hUMa7E3G/web-moved.webp) 1.11 metres. Story and contract introductions remain. Exiting either no longer puts a second panel over camp.

TestFounderFirstReload matched the preview against the saved reward and verified that replaying shows a collected reward. TestOriginHomecomingRequiresLocalConfirmation covered recruiting, leaving and stale replies. TestCareerOrigins and TestOriginsAsFirstUnlock passed for 38 founder choices and nine recruit stories. Godot field_dialogue_test.gd and quest_sheet_test.gd passed, and field_scene_test.gd decoded 46 exported scenes.

## December 16 · First homecoming

The founder already belongs to the company, so the old recruitment check skipped XP and gold. The [opening offer in Chrome](proofs/expedition-homecoming-9yw68hFn/web-preview.webp) and the [return conversation on Mac](proofs/expedition-homecoming-9yw68hFn/mac-preview.webp) now show the heirloom, level-adjusted XP and 10 gold for the first completion. Declining in Chrome and reopening left the quest untouched until [acceptance](proofs/expedition-homecoming-9yw68hFn/web-ready.webp). Both the mouse and the 1 key completed the [Mac handoff](proofs/expedition-homecoming-9yw68hFn/mac-ready.webp) in separate saves.

KITHLANDS_CAREERS=1 go test . -run '^TestCareerOrigins$' -count=1 -v confirmed all 38 founder combinations reached camp at level 2 and retained the 12 XP, 10 gold and heirloom receipt after reload. TestFounderFirstReload checked a full replay without a duplicate payout. Earlier completed stories do not pay retroactively.

## December 16 · Champion pouches after reinforcements

Mira, Kest, Vara and Oren could leave a champion’s pouch behind when later enemies took over its patrol slot. Unclaimed drops now stay at the kill site until successful turn-in, then move to camp. Abandoning the contract leaves its drops in the region. Older saves that had already lost the link to an earlier wave cannot reliably distinguish that loot from an abandoned run.

All nine contracts passed TestLootChampionReturnsToCamp with a reload before manual turn-in and a separate auto-loot run. TestLootAbandonedWave verified that winning a later contract leaves an abandoned pouch alone. The race-enabled loot and contract suite passed 25 top-level tests.

KITHLANDS_VETERAN_PRESSURE=1 go test . -run '^TestVeteranPressureMatrix$' -count=1 -v completed 108 runs. Vara was the only wipe on the current Tempest rules, in column formation with standard orders on all three seeds. A local test overlay separated the two tactical changes across 54 more runs. Spread alone kept the lowest health at 39–40% on Vara. Evasive orders alone kept it at 61–62%. Both together kept it at 78–79%.

## December 16 · Wilderness guardian impacts

Saltmaw’s [Breaking wave](proofs/expedition-guardians-YouNJubs/mac-salt-0.webp) and [Shipwreck](proofs/expedition-guardians-YouNJubs/web-salt-1.webp) now show where the cast lands. The Hart of Ash follows [Stag Rush](proofs/expedition-guardians-YouNJubs/mac-rowan-0.webp) with a [swarm over a honeycomb ring](proofs/expedition-guardians-YouNJubs/web-rowan-1.webp) and a separate wing sound. [Reduced motion](proofs/expedition-guardians-YouNJubs/quiet-568.webp) keeps the swarm low. Inspected both phases for all four guardians on Metal and Chrome. TestWildPursuit checks one impact at the announced position and radius when staying, guarding or dodging. The Godot audio, rupture and exported scene tests passed.

The progression checks covered 86 journal entries, 178 patrols and 14 rare hunts across levels 1–15, plus 180 contract spawns across nine regions. Kithlands uses its own base XP values with the [Classic level differences for kills](https://github.com/cmangos/mangos-classic/blob/master/src/game/Tools/Formulas.h#L282-L335) and [quest reward percentages](https://github.com/cmangos/mangos-classic/blob/master/src/game/Quests/QuestDef.cpp#L158-L190). The optional veteran pressure matrix was disabled.

## December 16 · Strafing under pressure

Moving Alden sideways used to recall both companions into melee. In the [old Chrome run](proofs/expedition-strafe-VXrfKOZb/old.webp) the closest sampled distance was 1.39 m from Scrip. In the [new run](proofs/expedition-strafe-VXrfKOZb/web-strafe.webp) Rook and Mira stayed at least 6.37 m away and [finished on their original sides](proofs/expedition-strafe-VXrfKOZb/web-after.webp). The [Mac run](proofs/expedition-strafe-VXrfKOZb/mac-strafe.webp) reached 5.99 m with [no wing swap](proofs/expedition-strafe-VXrfKOZb/mac-after.webp). Both runs used Shift and E, Q, E in spread formation, with the Steward and scribe stunned and attacks delayed. These measurements isolate movement. They do not measure dodging an active boss.

TestCombatPositionStrafe checks keyboard and click movement at 50 ms intervals. In wedge, spread and column the old minimum gaps were 0.68, 0.12 and 1.61 m by keyboard. The revised gaps were 5.61, 6.03 and 5.51 m with either input. TestCombatPositionMovingCaster checks the tank keeps fighting during a caster’s sidestep and follows a retreat at walking or running speed. A move ordered beyond attack range still recalls the party.

Ran make balance-sim and go vet . plus go test -race . -run '^Test(CombatPosition|Formation|Backline|Tactics|GuardPost|IncomingMend|ProfileTarget|EnemyRange|StormbreakInterception|SupportShield|Aid|Graveyard)' -count=1 -v in server/cmd/mill_preview. All 64 top-level tests passed.

## December 16 · Rescue and Sustain

With Alden at 16/35 and Rook at 11/25, only Rook was under Rescue’s 45% threshold. Mira used to choose Alden because he lacked 19 health to Rook’s 14. In a saved Barley ford encounter [before](proofs/expedition-rescue-6T4HgQrM/mac-before.webp) and [after](proofs/expedition-rescue-6T4HgQrM/mac-after.webp) on Mac, Mira healed Rook to 23/25. [Chrome](proofs/expedition-rescue-6T4HgQrM/web-before.webp) showed the [same result](proofs/expedition-rescue-6T4HgQrM/web-after.webp). The patrol was stunned to isolate the heal. The party uses the regular instant basic Mend. Manual casts still choose the biggest visible deficit.

Ran go vet . and go test -race . -run '^Test(IncomingMend|TacticsMend|HybridIntercede|ProfileTarget)' -count=1 -v in server/cmd/mill_preview. TestTacticsMendThreshold compares Rescue, Sustain and Lifeline with manual control. TestIncomingMendRescue temporarily gives basic Mend a cast time to check the party frame forecast before payment lands.

## December 16 · Vale wheel tracks

Compare the [previous roads](#december-16--signs-of-a-lost-shipment) with Barley ford on [Mac](proofs/expedition-cartways-emKlnkrN/mac-barley_ford.webp) and [Chrome](proofs/expedition-cartways-emKlnkrN/web-barley_ford.webp), Quarry road on [Mac](proofs/expedition-cartways-emKlnkrN/mac-quarry_road.webp) and [Chrome](proofs/expedition-cartways-emKlnkrN/web-quarry_road.webp), and Reed bend on [Mac](proofs/expedition-cartways-emKlnkrN/mac-reed_bend.webp) and [Chrome](proofs/expedition-cartways-emKlnkrN/web-reed_bend.webp). The road distance travels in the fourth vertex color channel. The worn earth and raised grass use the existing stone and turf maps. In the rain preview on [Mac](proofs/expedition-cartways-emKlnkrN/mac-wet.webp) and [Chrome](proofs/expedition-cartways-emKlnkrN/web-wet.webp), look for broken stretches of water collected in the ruts. The reflection is a view-dependent approximation. Chrome has deeper shadows, especially in the quarry.

Ran python3 scripts/rebuild_field_art.py --only region with Blender 4.2.2. All three files matched. Compared with 49942784 the terrain GLB shrank by 405,712 bytes as Blender wrote four normalized 16-bit color components instead of three floats. Position, normal and index buffers matched byte for byte. FIELD_PORT=21027 bash scripts/expedition.command build produced a 12,682,048 byte region pack (+39,286) and 11,573,832 byte main pack (+3,824). No additional terrain textures.

Ran field_scene_test.gd with the exported main pack and matching web packs directory. All 46 scenes loaded. The 64 tiles contained 201,600 triangles, 2,441 samples within the wheel bands and 5,517 along the shoulders. Ran field_ground_weather_test.gd and field_road_test.gd on source and export. The latter used shared/field_wilderness.json and the archive from world_index.json. Passing the directory instead of the archive now fails immediately.

## December 16 · Homeland training previews

A level 10 Alden replayed two level 1 turn-ins with a level 15 company. [Kit on Mac](proofs/expedition-home-training-Gf40LSjp/mac-kit.webp) and [Kit on Chrome](proofs/expedition-home-training-Gf40LSjp/web-kit-offer.webp) showed 5 training XP and 3 company XP. The [paid receipt](proofs/expedition-home-training-Gf40LSjp/web-kit-paid.webp) kept the same values after selecting gloves. [Bren on Mac](proofs/expedition-home-training-Gf40LSjp/mac-bren.webp) and [Bren on Chrome](proofs/expedition-home-training-Gf40LSjp/web-bren-offer.webp) showed 2 and 1. The Chrome test checked both paid values in Recent rewards after [claiming the flax](proofs/expedition-home-training-Gf40LSjp/web-bren-paid.webp).

Ran go vet . and go test -race . -run '^Test(HomelandTrainingReceipt|PersonalTrainingReceipt|MemoryTrainingPreview|BakeryHarvest|Fellowship)$' -count=1 -v in server/cmd/mill_preview. Ran go test . -run '^Test(FellowshipRoutes|FellowshipSaveValidation|HomelandVisit|GuidePinResume)$' -count=1 separately. Chrome used 720 × 1280 touch emulation.

## December 16 · Signs of a lost shipment

The three supply patrols now have permanent landmarks. Compare Barley ford’s drying rack on [Metal](proofs/expedition-patrol-cargo-liwrcOaT/mac-barley_ford.webp) and [Chrome](proofs/expedition-patrol-cargo-liwrcOaT/web-barley_ford.webp), Reed bend’s mint baskets on [Metal](proofs/expedition-patrol-cargo-liwrcOaT/mac-reed_bend.webp) and [Chrome](proofs/expedition-patrol-cargo-liwrcOaT/web-reed_bend.webp), and the spilled ore on Quarry road on [Metal](proofs/expedition-patrol-cargo-liwrcOaT/mac-quarry_road.webp) and [Chrome](proofs/expedition-patrol-cargo-liwrcOaT/web-quarry_road.webp). Defeat the local patrol and collect the drop. The scenery has no interaction or collision.

Ran FIELD_PORT=21025 bash scripts/expedition.command build and inspected all three sites at 1087 × 843 in both renderers with isolated saves.

## December 16 · Supplies without a trade

Alden can recover sage at Barley ford, Kest can collect mint at Reed bend, and Rook and Brin can recover iron on Quarry road. [Tess’s offer on Mac](proofs/expedition-sage-2dMhOZq0/mac.webp) and [accepted quest in Chrome touch emulation](proofs/expedition-sage-2dMhOZq0/web.webp) show the hunt and optional purchase price. Approaching Bram brings up the cost for the missing quantity. A dropped quest item takes precedence over shopping.

Ran KITHLANDS_INVESTIGATIONS=untrained go test . -run '^TestFounderInvestigations$' -count=1 -v -timeout 45m in server/cmd/mill_preview and repeated with mixed. The 18 fresh runs in each mode reached turn-in. Without training, 14 routes needed 43 marked pickups. The mixed group used 22 pickups on 13 routes. Fishing and farming remained available to all.

Ran make validate-data, make balance-sim, go vet . and go test -race . -run '^Test(MemoryDeliverySalvage|CompanionSupplyJournal|CompanionSupplyDirections|GathererRecovery|PinnedSupply|AftershockDelay|MemoryTrainingPreview|MemoryBranches)$' -count=1. The previous full test loaded a draft apple hunt during a combat replay. That draft was removed and the replay passed.

## December 16 · Training on quest receipts

Elin showed 2 company XP and 3 XP for Brin in the [preview](proofs/expedition-training-fKnZoouz/mac-after.webp) and [receipt](proofs/expedition-training-fKnZoouz/mac-paid.webp). Chrome showed the same [offer](proofs/expedition-training-fKnZoouz/web-after.webp) and [payment](proofs/expedition-training-fKnZoouz/web-paid.webp). After a reload, [Recent rewards](proofs/expedition-training-fKnZoouz/history.webp) retained the original split. Older receipts without a breakdown keep their existing values.

Tess showed 4 training XP and 2 additional mastery with six points left before Alden’s cap. The [portrait panel](proofs/expedition-training-fKnZoouz/portrait.webp) now fits a tall screen with larger text and buttons. Chrome touch emulation at 720 × 1280 sent one talk command to [review the quest](proofs/expedition-training-fKnZoouz/touch-offer.webp) and one reply to [accept it](proofs/expedition-training-fKnZoouz/touch-accepted.webp). These checks used isolated saves with controlled training and party composition.

Ran go vet . and go test -race . -run '^Test(MemoryTrainingPreview|MemoryBranches|PersonalTrainingReceipt|MixedVeteranQuestXP|PaidQuestJournal|ContractReceipts|DetourBakery|BakeryHarvest|RemoteQuestAction|QuestSiteReach|EveryJournalLevel)$' -count=1 in server/cmd/mill_preview. Ran scripts/field_dialogue_test.gd and scripts/quest_sheet_test.gd in headless Godot, then FIELD_PORT=21024 bash scripts/expedition.command build.

## December 16 · Working from the tracker

Kit’s tracker offers [Cut wheat](proofs/expedition-bakery-5tzCyDBf/web-wheat-before.webp), [Grind flour](proofs/expedition-bakery-5tzCyDBf/web-mill-before.webp), [Bake bread](proofs/expedition-bakery-5tzCyDBf/web-oven-before.webp) and [Deliver bread](proofs/expedition-bakery-5tzCyDBf/web-deliver-before.webp) when the server lists those actions nearby. Movement between stations is manual. If the action changes between press and release, the click is ignored.

Isolated saves placed Alden beside each station. On Metal the first click left [four sheaves](proofs/expedition-bakery-5tzCyDBf/mac-wheat-after.webp). The mill used three for [one flour](proofs/expedition-bakery-5tzCyDBf/mac-mill-after.webp). The [loaded basket](proofs/expedition-bakery-5tzCyDBf/mac-oven-after.webp) pointed to Gull oven. Delivery earned [one of three](proofs/expedition-bakery-5tzCyDBf/mac-deliver-after.webp) and restored map guidance. Chrome sent a single use command for each click. Ran godot --headless --path godot --script "$PWD/scripts/field_journal_test.gd" --quit-after 220 and godot --path godot --script "$PWD/scripts/field_quest_hosts_test.gd" -- "$PWD/shared".

## December 16 · High Water at Ilyra's span

The first knockdown on both companion routes came when Rook and Mira stood together. On Mac, Shift+F moved the party from [Column](proofs/expedition-ilyra-P42a6qdZ/mac-column.webp) into [Spread](proofs/expedition-ilyra-P42a6qdZ/mac-spread.webp). Chrome showed the same [starting formation](proofs/expedition-ilyra-P42a6qdZ/web-column.webp) and [separation](proofs/expedition-ilyra-P42a6qdZ/web-spread.webp). Both checks used a copy of the seed 2048 in-combat checkpoint.

[48 simulated fights](proofs/expedition-ilyra-P42a6qdZ/timing.csv) started from the High Water checkpoint on each seed. The party spent one tick selecting a formation and kept the same 900 ms attack cadence. On each warning the driver either ignored it or tried the highlighted counter once after the stated delay. In Column, six fights had knockdowns and four ended in a wipe. Wedge had four fights with knockdowns and no wipes. Spread had no knockdowns. Every formation survived without a knockdown when the counter check happened in the first 1.5 seconds. These measurements cover one trio with scripted inputs.

From server/cmd/mill_preview, ran KITHLANDS_SPAN_REPLAY=1 KITHLANDS_WALK_QUESTS=1 KITHLANDS_PILGRIMAGE=2048/bonds go test . -run '^TestPilgrimage$' -count=1 -v -timeout 45m and repeated with 9107/bonds-alt. Both campaigns finished. The original Archivist trial also passed with KITHLANDS_WARNING_DELAYS=single KITHLANDS_WALK_QUESTS=1 KITHLANDS_PILGRIMAGE=2048/profiles-archivist. Ran go vet . and go test . -run '^Test(WarningClock|WarningExpired|AftershockDelay)$' -count=1.

## December 16 · Local recruitment and quest travel

The recruitment simulation now checks the same distance rule as the live server before sending each interaction. All 38 recruits walked up to ten objectives each, returned to camp and rejoined after a reload. The same 38 choices finished from empty founder slots. Neither set recorded a knockdown.

From server/cmd/mill_preview, ran KITHLANDS_CAREERS=1 go test . -run '^TestCareerOrigins$' -count=1 -v -timeout 45m and KITHLANDS_CAREERS=1 go test . -run '^Test(RecruitAcrossCareers|WildSupplyRegrowth|WildSupplyRecovery|RemoteQuestAction|QuestSiteReach)$' -count=1 -v -timeout 45m. Fourteen separate legacy, migration and turn-in tests passed, including partial patrol credit, boosted hunts and an in-progress recruit.

Ran KITHLANDS_WALK_QUESTS=1 KITHLANDS_PILGRIMAGE=2048/bonds go test . -run '^TestPilgrimage$' -count=1 -v -timeout 45m and repeated with 2048/bonds-alt. Both fresh companies cleared all 17 Vale quests, Black Flood and the third contract for every homeland, with 29 save and reload checks each. The branches required 578 and 591 local approaches. Both lost Rook at Ilyra’s span in High Water and recovered. These server simulations use scripted input. They do not measure how easily a new player can find each objective.

## December 16 · Quest training in mixed parties

The [Classic quest reward curve](https://github.com/cmangos/mangos-classic/blob/master/src/game/Quests/QuestDef.cpp#L158-L190) applies independently to active heroes. The shared company track and the cap on catch-up training are specific to Kithlands. A level 10 companion can earn all 10 training XP on a level 6 quest even when the level 15 company earns 2. Rest stays available for kills. The [play guide](EXPEDITION.md) explains the distinction.

TestMixedVeteranQuestXP used both leaders, completed Elin’s quest, saved, reloaded and checked a repeat claim. Ran go vet . and go test -race . -run '^Test(MixedVeteranQuestXP|MixedVeteranKillXP|VeteranCatchUpLimit|VeteranValeRewards|ContractKillExperience|EveryJournalLevel|RegionalQuestDifficulty|FixedWorldAcrossLevels|EveryQuarryAcrossLevels|FixedDifficultyExperience|VeteranWaveLevels|ReducedQuestXPRoundsUp)$' -count=1 in server/cmd/mill_preview and make balance-sim. Additional checks covered 13 turn-in, dialogue, route and equipment cases. The full make test passed with the new reward logic. Subsequent recruitment and formation test changes ran separately. KITHLANDS_INVESTIGATIONS=mixed go test . -run '^TestFounderInvestigations$' -count=1 -v -timeout 45m completed all 18 companion openings without a knockdown. Seven parties accepted above their own level and two below. TestWildJourney reached the Sunwash ferry. The level comparisons covered 86 journal entries, 178 patrols and 14 rare hunts across levels 1 through 15.

## December 16 · The Undertow Archivist

The Archivist opens with a [breaker](proofs/expedition-undertow-yLNbItaR/web-0.webp), draws [golden script](proofs/expedition-undertow-yLNbItaR/web-1.webp) into the current and finishes with a [whirlpool](proofs/expedition-undertow-yLNbItaR/web-2.webp). The [aftershock](proofs/expedition-undertow-yLNbItaR/echo.webp) lands separately. Only health actually restored draws a trail from a hero. The drain cue ends before the second impact.

Inspected [flood](proofs/expedition-undertow-yLNbItaR/mac-0.webp), [drain](proofs/expedition-undertow-yLNbItaR/mac-1.webp), [undertow](proofs/expedition-undertow-yLNbItaR/mac-2.webp) and [reduced motion](proofs/expedition-undertow-yLNbItaR/quiet.webp) on Metal. Isolated saves controlled health and positions before a server windup. Chromium recorded zero, two and two drains. Ran go test -race . -run '^Test(FieldArchiveWard|ArchivistRelease|QueenRelease|VesperRelease)$' -count=1 in server/cmd/mill_preview, make validate-data, make balance-sim, scripts/field_rupture_test.gd, godot --headless --path godot --script "$PWD/scripts/field_audio_test.gd" and FIELD_PORT=21021 bash scripts/expedition.command build. The final audio change was checked again in the second phase on Chromium.

## December 16 · Bells in the Inverted Belfry

Each cast resolves at its original warning center and radius even if the Queen changes phase. Bell of dusk rings in brass on [Mac](proofs/expedition-toll-6vbsL64y/mac-0.webp) and [Chrome](proofs/expedition-toll-6vbsL64y/web-0.webp). Shattered chime breaks into blue fragments on [Mac](proofs/expedition-toll-6vbsL64y/mac-1.webp) and [Chrome](proofs/expedition-toll-6vbsL64y/web-1.webp). Final toll rises into eight points on [Mac](proofs/expedition-toll-6vbsL64y/mac-2.webp) and [Chrome](proofs/expedition-toll-6vbsL64y/web-2.webp). Compare the [warning](proofs/expedition-toll-6vbsL64y/warning.webp) to the [reduced-motion release](proofs/expedition-toll-6vbsL64y/quiet.webp). One shared mesh uses 3,024 triangles and one surface. The low-motion version holds the rim near the floor and removes airborne fragments. Frontier elites that borrow the Queen’s timings keep their own effects.

The three isolated saves used a party checkpoint with controlled health and positions and a server-generated windup saved 1.4 seconds before impact. Each ran on Metal and WebGL. TestQueenRelease, TestVesperRelease and TestQueenIsolation cover phase changes, dodges, interrupts, aftershocks and other encounters. Ran make validate-data, make balance-sim, go vet and targeted race tests. The Metal field_rupture_test.gd check also rendered all three effects with a second warning on a slope. The headless field_audio_test.gd verified pitch, position, routing, level and cleanup. Godot crashed on a threaded font import during the audio rebuild. A clean FIELD_PORT=21019 bash scripts/expedition.command build completed.

## December 16 · Ingredients before the bench

The journal points to a Vale source the leader knows how to use or to a merchant with the ingredient in stock. It lists what is missing for the remaining batches and offers the bench as soon as one batch is possible. Sol can train Cooking with a lower-rank dish before making the pies. Leaders without the requested primary trade can still bring supplies to the host for a commission. The tracker only gives directions.

In isolated quest saves on Mac, Bram’s shop marked [mint](proofs/expedition-orders-TkSQOSjW/shop-station.webp) and then [sage](proofs/expedition-orders-TkSQOSjW/shop-after.webp) after a confirmed purchase. The kitchen opened on Sol’s recipe on [Mac](proofs/expedition-orders-TkSQOSjW/mac-station.webp) and [Chromium](proofs/expedition-orders-TkSQOSjW/web-station.webp). One click produced one pie and a new lead for the second batch on [Mac](proofs/expedition-orders-TkSQOSjW/mac-after.webp) and [Chromium](proofs/expedition-orders-TkSQOSjW/web-after.webp).

Ran go vet . and go test -race . -run '^Test(VillageCommission|MemoryCommission|EveryJournalLevel|CraftQuestDirections|PinnedSupply|CompanionSupplyDirections|CompanionSupplyJournal|GathererRecovery|InvestigationAdvice)$' -count=1 in server/cmd/mill_preview and FIELD_PORT=21016 bash scripts/expedition.command build. The previous wayside race run passed all selected homeland, heritage, route, graveyard and journal tests.

## December 16 · Examine the trail marks

Crossing a mark no longer adds a clue. Stand within 1.9 metres and press F when Examine is the first prompt, tap the prompt, click the mark or open Journal → Trails and select Examine. Already collected clues stay in the journal. The server checks the party’s current homeland, distance, leader health, gathering and combat before recording a clue. The first interaction at another nearby quest or gathering site keeps priority.

TestWaysideWalk walked the 26 stops in all nine homelands, tried remote and wrong-region inputs, checked combat and repeated presses, saved and reloaded after every clue and answered each mystery. These were navigation tests with combat isolated. Mac Metal captured [Willow Bank](proofs/expedition-examine-7iJMsRP8/mac-before.webp) and [the first finding](proofs/expedition-examine-7iJMsRP8/mac-journal.webp) with F and completed [Nursery Shoal](proofs/expedition-examine-7iJMsRP8/shoal.webp) with a click. Chromium used [Examine in the journal](proofs/expedition-examine-7iJMsRP8/web-inside.webp) to [read the evidence](proofs/expedition-examine-7iJMsRP8/web-after.webp). A portrait touch test at [Cinder Saddle](proofs/expedition-examine-7iJMsRP8/touch-before.webp) sent [one command](proofs/expedition-examine-7iJMsRP8/touch-after.webp). The first automated tap hit the ground below the prompt and earned nothing.

Ran go test . -run '^TestWaysideWalk$' -count=1 and go vet . in server/cmd/mill_preview, make balance-sim and FIELD_PORT=21014 bash scripts/expedition.command build.

## December 16 · Honeyhill between harvests

Rowan can follow the honey lead back to the shelter even when the hive is gone. The empty stand marks the point where the hive returns. The three smaller hives on the shelf are scenery. The shelter shares one mesh and the bees use the same instancing code as the road quest. Inspected [Mac empty](proofs/expedition-honeyhill-C8csmP5r/mac-empty.webp), [Mac full](proofs/expedition-honeyhill-C8csmP5r/mac-full.webp), [Web empty](proofs/expedition-honeyhill-C8csmP5r/web-empty.webp) and [Web full](proofs/expedition-honeyhill-C8csmP5r/web-full.webp) after manually looting the first and second marked drops from separate copies of a fresh campaign.

Ran FIELD_PORT=21012 bash scripts/expedition.command build, field_labor_test.gd and field_contacts_test.gd under headless Godot, plus the Mac Metal and browser pickup and journal flows. Rechecked all journal levels, regional difficulty, quarry levels, kill and quest XP, veteran rewards and homeland revisits with targeted go test -race runs in server/cmd/mill_preview. The full make test run started at 6b3609ea also passed.

## December 16 · Harvest and hunt

Fourteen companion deliveries now support a local hunt while a trained gatherer’s node replenishes. Near the site the journal compares actual timers. Check [the next source on Mac](proofs/expedition-supply-tSe8IpqB/mac-wait.webp) and [Chrome](proofs/expedition-supply-tSe8IpqB/web-wait.webp). A marked [Mac](proofs/expedition-supply-tSe8IpqB/mac-loot.webp) or [browser](proofs/expedition-supply-tSe8IpqB/web-loot.webp) drop takes priority until collected. The [final honey pickup on Mac](proofs/expedition-supply-tSe8IpqB/mac-next.webp) and [Chrome](proofs/expedition-supply-tSe8IpqB/web-next.webp) returns Mira to her investigation. A shared patrol supplies the pinned quest first. Reserved goods have no sale value.

Run `KITHLANDS_INVESTIGATIONS=mixed go test . -run '^TestFounderInvestigations$' -count=1 -v` in server/cmd/mill_preview. Compare with guided and solo. All 54 starts on seed 2048 reached hand-in. With the same preparation, mixing 17 marked pickups on nine routes with gathering reduced total simulated time after acceptance from 2,412.6 to 1,752 seconds, a 27.4% reduction. Both groups had zero defeats. Mira’s honey delivery dropped from 147.9 to 74.3 seconds. A solo fern hunt in an earlier build exposed the level 3 wolf patrol. The revised journal recommends a companion on Pine Trail.

Ran `make validate-data`, `make balance-sim`, `go vet .` and `go test -race . -run '^Test(GathererRecovery|PinnedSupply|CompanionSupply.*|CompanionSharedField|Memory.*|QuestSiteReach|EveryJournalLevel|Wick.*|.*Nettle.*|FieldRoutes|FieldSectionInvalidation|QuestTopicPriority|InvestigationAdvice|ApproachPractice|RemoteQuestAction)$' -count=1 -v`.

## December 16 · The road to Old Tor

A level 3 Briar Wolf patrols the road to Tor. Rook’s apple quest now shows level 3. The journal suggests unfinished patrol work at Elin before the trip, then removes the warning at level 3 or on arrival. Compare [Mac](proofs/expedition-approaches-6R51nCMG/mac-apple.webp) and [Chrome](proofs/expedition-approaches-6R51nCMG/web-apple.webp). The other pledge sends Rook to the [level 5 quarry](proofs/expedition-approaches-6R51nCMG/web-iron.webp). A [solo warning](proofs/expedition-approaches-6R51nCMG/mac-iron.webp) names the fixed patrol at five guarded locations. These are recommendations. They do not lock a route, accept work, change an enemy or move the hero.

The remaining four companion deliveries also need a finding. [Rook](proofs/expedition-approaches-6R51nCMG/rook.webp) listens for a resonance in the bark. [Vara](proofs/expedition-approaches-6R51nCMG/vara.webp) reveals the hidden lettering in the mould. [Sol](proofs/expedition-approaches-6R51nCMG/sol.webp) answers the flashes. [Oren](proofs/expedition-approaches-6R51nCMG/oren.webp) checks whether a floating lantern stays lit.

In server/cmd/mill_preview run `KITHLANDS_INVESTIGATIONS=solo go test . -run '^TestFounderInvestigations$' -count=1 -v`, then replace solo with guided. Each test starts 18 new characters on seed 2048. Both routes finished every opening. The direct route recorded five defeats on Rook’s first pledge, nine on the second and one on Fenn’s first pledge. Following the recommended patrols and filling the party for guarded locations produced zero defeats. These are deterministic runs with the default classes. They do not establish a general player success rate.

Both `KITHLANDS_WALK_QUESTS=1 KITHLANDS_PILGRIMAGE=2048/bonds go test . -run '^TestPilgrimage$' -count=1 -v` and the bonds-alt variant finished Black Flood and all third contracts with 29 save checks each. Ran `make validate-data`, `make balance-sim`, `go vet .` and `go test -race . -run '^Test(ApproachPractice|InvestigationAdvice|SoloOrchardApproach|EveryJournalLevel|QuestTopicPriority|BossQuestAdvice|Memory.*|CompanionSupply.*|CompanionSharedField|RemoteQuestAction|RegionalQuestDifficulty|LegacyQuestActionsOpenDialogue)$' -count=1 -v` using an isolated copy of the same shared data. Full `make test` passed on f6bcdc9f.

## December 16 · Investigating a companion’s lead

All 18 companion openings require the named companion and a local action after assembling supplies. A merchant, an earlier harvest or a fallen enemy can provide ingredients. Only the investigation reveals the clue. Revisit the resident with the supplies to get paid. Previously accepted jobs retain their original requirements. Party changes, selling supplies, a shared crop plot, early inspection, depleted nodes and saves on either side of the finding have targeted coverage.

Kest at the depleted mint bed on [Mac](proofs/expedition-inquiries-CR3qkcVL/mac-before.webp) and in [Chrome](proofs/expedition-inquiries-CR3qkcVL/web-before.webp). F on [Mac](proofs/expedition-inquiries-CR3qkcVL/mac-found.webp) and a click on the [browser prompt](proofs/expedition-inquiries-CR3qkcVL/web-found.webp) yielded the same finding. The journal preserved the clue and named Elin on [Mac](proofs/expedition-inquiries-CR3qkcVL/mac-journal.webp) and in [Chrome](proofs/expedition-inquiries-CR3qkcVL/web-journal.webp). The test used an isolated campaign checkpoint with a 25-second refill timer.

Both fresh campaigns reached Black Flood and all third contracts with 29 save and reload checks each. Ran `KITHLANDS_WALK_QUESTS=1 KITHLANDS_PILGRIMAGE=2048/bonds` and `2048/bonds-alt` with `go test . -run '^TestPilgrimage$' -count=1 -v` and a checkpoint capture overlay. Subsequent checks cover the final labels, suppression of surplus quest drops and the resource inspection poses. Ran `make validate-data`, `make balance-sim`, `FIELD_PORT=21011 bash scripts/expedition.command build`, `go vet .` and `go test -race . -run '^Test(Memory.*|CompanionSupply.*|CompanionSharedField|EveryJournalLevel|QuestSiteReach|RemoteQuestAction|.*Salvage.*|LegacyQuestActionsOpenDialogue)$' -count=1 -v` in the preview package.

## December 16 · Returning to a crowded market

A level 15 party from seed 57 grand-alt left 888 piles on the ground with quest-only pickup. For the same stationary frame with 268 nearby piles, a warm response fell from 183,860 to 95,858 bytes uncompressed and from 37,125 to 23,985 bytes compressed. This measures response bodies only. Saves retain every unclaimed pile. Loading repairs stale drop counters, and collecting clears unused slice entries.

Both [Mac before](proofs/expedition-lootcache-d28LLgOL/mac-open.webp) and [Chrome before](proofs/expedition-lootcache-d28LLgOL/web-open.webp) show Bell ash. Shift+Y took drop-326 and left 267 nearby piles in [Mac after](proofs/expedition-lootcache-d28LLgOL/mac-taken.webp) and [Chrome after](proofs/expedition-lootcache-d28LLgOL/web-taken.webp). Chrome resumed reusing the list after refreshing the pickup.

Verified with `go vet .`, `go test -race . -run '^Test(FieldSection.*|Loot.*|FieldWire.*|QuestLoot.*|OldHuntLevel|RegionalGuardian.*)$' -count=1 -v` in server/cmd/mill_preview, `godot --headless --path godot --script "$PWD/scripts/field_sections_test.gd"` and `FIELD_PORT=21010 bash scripts/expedition.command build`. The full `make test` passed on 00a970c2 before this cache change.

## December 16 · One pile at a time

Press Y to inspect [the wolf](proofs/expedition-quickloot-feP3y2uH/wolf.webp), Y again to select [the bat](proofs/expedition-quickloot-feP3y2uH/bat.webp), then Shift+Y to take [only the bat’s seven gold](proofs/expedition-quickloot-feP3y2uH/single.webp). Shift-clicking the wolf brings the total to [18 gold and one item](proofs/expedition-quickloot-feP3y2uH/both.webp). Neither pickup changes Auto-loot. [A distant attempt](proofs/expedition-quickloot-feP3y2uH/range.webp) sent no command and left both the hero and the drops in place. [Metal](proofs/expedition-quickloot-feP3y2uH/mac.webp) took the wolf first and left the bat available.

Three seed 57 campaigns used the same companion choices, local interaction rules and workshop goals. The table shows the wallet after selling surplus gear, before buying workshop supplies. The manual driver took one reachable pile at a time while stationary outside combat and conversations. It made 168 pickups worth 1,927 gold by that point. The quest route collected what it needed for objectives. Auto-loot collected drops within reach while the party travelled.

| Collection | Gold before workshops | Unclaimed piles | Extra mining laps for all tools | Largest save in bytes |
| --- | ---: | ---: | ---: | ---: |
| Quest objectives | 2,191 | 391 | 52 | 443,277 |
| Manual | 4,307 | 228 | 16 | 303,710 |
| Auto-loot | 6,954 | 9 | 0 | 201,133 |

All three reached level 15, cleared Black Flood and finished all nine third contracts. Pickup timing changes combat and travel, so the differences include the extra work each party did. To repeat from server, run `KITHLANDS_WALK_QUESTS=1 KITHLANDS_PILGRIMAGE=57/grand-alt KITHLANDS_PILGRIMAGE_LOOT=manual go test ./cmd/mill_preview -timeout=25m -run '^TestPilgrimage$' -count=1 -v` with manual, auto and quest in turn.

Exported with `FIELD_PORT=21009 bash scripts/expedition.command build`. Ran `node client/e2e/expedition-loot.mjs 21009 --quick`, `node client/e2e/expedition-loot.mjs 21009 --cycle --inspect --return`, both Godot scripts `field_loot_select_test.gd` and `field_loot_window_test.gd` headlessly, and `go vet .` and `go test -race . -run '^Test(Loot.*|QuestLoot.*|RemoteQuestAction|QuestSiteReach)$' -count=1 -v` in the preview package. The fixture used its own disposable save.

## December 16 · Choosing a companion reward

The journal now shows the two stat choices for a named trinket. Compare the Supper Token in the [Mac journal](proofs/expedition-prizes-Rm4rwajG/journal.webp) and [Chrome journal](proofs/expedition-prizes-Rm4rwajG/journal-web.webp) with [Tess’s offer](proofs/expedition-prizes-Rm4rwajG/choices.webp). In a 720 × 1280 touch browser, selecting [Minnow](proofs/expedition-prizes-Rm4rwajG/selected.webp) left the quest open. Confirming sent one claim and [paid the selected token](proofs/expedition-prizes-Rm4rwajG/paid.webp). At the Ninth Lock, [Senn’s reward](proofs/expedition-prizes-Rm4rwajG/senn.webp) and [receipt](proofs/expedition-prizes-Rm4rwajG/helmet.webp) use the head slot emblem. Mira’s vestment uses the equipment portrait on [Mac](proofs/expedition-prizes-Rm4rwajG/vestment.webp) and [Chrome](proofs/expedition-prizes-Rm4rwajG/vestment-web.webp). Exported with `FIELD_PORT=21008 bash scripts/expedition.command build`. The preview package passed `go vet .` and `go test -race . -count=1 -run '^Test(CareerRewards|ErrandGearAcrossCareers|NinthLockOffer|NinthDockCompass|ReadyQuestGearPreview|MemoryBranches|KeepsakeDelivery|ContractTurnIn|ValeConversation|QuestRewardSlots)$' -v`.

The full `make test` run on c24fea27 passed. Two fresh campaigns on c5fdcb0c used `KITHLANDS_WALK_QUESTS=1 KITHLANDS_PILGRIMAGE=24/grand` and `KITHLANDS_WALK_QUESTS=1 KITHLANDS_PILGRIMAGE=57/grand-alt` with `go test ./cmd/mill_preview -timeout=25m -run '^TestPilgrimage$' -count=1 -v` from server. They made 641 and 653 local approaches, saved 45 times each, cleared Black Flood at level 15 and finished all third contracts. Both had one party member fall. The second run left most loot behind and needed 52 extra mining laps to fund every workshop tool. The two runs used different seeds and story choices.

## December 16 · Reading the reward before claiming

[Quaymaster Senn on Mac](proofs/expedition-turnin-5vgwOUHF/senn.webp) and [in Chrome](proofs/expedition-turnin-5vgwOUHF/senn-web.webp) preview the exact headpiece for the current leader. Changing the leader before claiming can change the item. Homeland contracts instead compare the relic against the contracted hero’s gear, even when another hero leads. Check Mira’s Lantern vestment of the Kingfisher and the Moonblossom in [Metal](proofs/expedition-turnin-5vgwOUHF/relic.webp), [desktop Chrome](proofs/expedition-turnin-5vgwOUHF/relic-web.webp), [portrait Chrome](proofs/expedition-turnin-5vgwOUHF/portrait.webp) and the [payment receipt](proofs/expedition-turnin-5vgwOUHF/paid.webp). Previewing a reward leaves the item roll untouched. Before the fix all ten comparisons against awarded items failed.

The old Crafting link sent a distant interaction that the server rejected. In Ashfall Orchard the [Mac](proofs/expedition-turnin-5vgwOUHF/workshop-mac.webp) and [Chrome](proofs/expedition-turnin-5vgwOUHF/workshop.webp) workshops now point east toward the Ash Nursery. Selecting the technique at the workshop sent no action. At the [entrance](proofs/expedition-turnin-5vgwOUHF/nearby.webp), clicking Read restoration clue sent one local interaction and displayed [the ash, soil and coal instructions](proofs/expedition-turnin-5vgwOUHF/clue.webp).

The regular Ninth Lock campaign test now walks to each distant objective before interacting. A local overlay saved and reloaded seeds 1 through 60 before assembling the party. All 60 completed without a wipe, with 13 or 15 separate approaches per run. The deliberate defeat case still tests returning through the lift after saving and reloading. Preview tests ran in the Go preview package with `go test . -run '^Test(NinthDockCompass|ContractTurnIn)$' -count=1`. Exported with `FIELD_PORT=21007 bash scripts/expedition.command build`. Inspected the same isolated saves in Godot 4.7.2 Metal and the exported WebGL game. The portrait check used keyboard controls in a touch-enabled browser viewport.

## December 16 · The Steward’s vanguard

The Keel runner met the party behind the Iron Steward. With both escorts alive, lightly equipped heroes could spend the entire fight on the Steward while the runner and moth attacked. Moving the runner to the approach gives the party a shorter first fight. The three defenders retain the same patrol group, level, damage and health. The player can select the Steward at any point.

The ordinary Ninth Lock campaign ran on seeds 1 through 60 using a local Go test overlay that saved and reloaded each world before assembly. Seeds 24, 27, 51, 57 and 60 exhausted their retries with the original formation. All 60 cleared with no defeats after the change. All five old checkpoints also cleared on replay. The [Metal](proofs/expedition-vanguard-9B9VXftP/native.webp) and [Chrome](proofs/expedition-vanguard-9B9VXftP/web.webp) captures show the same seed 24 fight with a level 10 party targeting the level 8 runner.

Verified with `make validate-data`, `make balance-sim`, `go vet ./cmd/mill_preview`, `go test . -run '^TestNinthLockVanguard$' -count=5` in the preview package and both ordinary and forced-defeat runs of `TestNinthLockParty` under the race detector. The journal, regional difficulty, fixed XP, reduced quest rewards, legacy dialogue, mixed parties, contracts and hunts passed eight targeted tests. The [VMaNGOS reference](https://vmangos.github.io/wiki/XP-and-Leveling/) documents the relative XP rules used here. Kithlands has its own base rewards and fifteen levels.

## December 16 · Nine belt trinkets

[Tess’s reward and the fitted Supper Token](proofs/expedition-keepsake-art-rHTeiUDn/tess.webp) show the same bowl and steam from the offer to the equipment slot. The first close-up revealed that the bottom of the disc sank into mail. The new models hang farther forward and tilt away from the coat. Zoom follows the pendant as the wearer moves. Ordinary trinkets retain their existing role medals.

Inspected the nine worn models on [Mac Metal](proofs/expedition-keepsake-art-rHTeiUDn/metal.webp) and [Chrome](proofs/expedition-keepsake-art-rHTeiUDn/chrome.webp) in party order by row. Alden, Rook and Mira wear the token, apple and verse. Brin, Kest and Fenn wear the bell, ribbon and seal. Vara, Oren and Sol wear the ring, lantern and chart. Used earned companion saves on Metal and opened those equipped saves in a clean Chrome profile per hero. The new trinkets share the forged surface texture. Each model uses one cached mesh with one surface. The compressed starting pack grew from 10,892,656 to 11,076,176 bytes between local builds 21004 and 21006.

Passed `FIELD_PORT=21006 bash scripts/expedition.command build`, `python3 scripts/expedition_assets.py`, `make validate-data`, `go vet .` in mill_preview, `go test -race . -run '^Test(Memory.*|KeepsakeDelivery|QuestTopic|ValeConversation|ReadyQuestGearPreview|QuestRewardSlots|EveryJournalLevel|StorageTownMail|ReworkInvestment)$' -count=1 -v` and `godot --headless --path godot --script "$PWD/scripts/${i}_test.gd"` for field_gear, quest_sheet, field_satchel_compare, gear_tooltip and field_journal. The mail test loads a trinket with its earlier generic icon and verifies its saved identity, affix and receipt.

## December 16 · Companion keepsakes

Each of the nine companion finales offers two versions of a named trinket. Tess gives the Supper Token and Tor returns Fern’s Last Verse. [Mac Metal](proofs/expedition-keepsakes-gPZG0h20/metal.webp) uses 1 or 2 then Enter. [Chrome](proofs/expedition-keepsakes-gPZG0h20/chrome.webp) chooses the opposite versions by mouse. [Portrait touch](proofs/expedition-keepsakes-gPZG0h20/touch.webp) shows the Black Apple before selection, after selection and on the receipt. These are earned checkpoints from the first companion campaign. The item uses the companion’s class set and the existing affix budget. Already awarded gear stays unchanged.

Both `KITHLANDS_PILGRIMAGE=2048/bonds` and `KITHLANDS_PILGRIMAGE=2048/bonds-alt` passed `go test . -run '^TestPilgrimage$' -count=1 -v` with a local overlay saving extra pre-claim checkpoints. Each completed 27 personal quests, reloaded 29 times and reached level 15. At Black Flood the routes recorded 450 and 464 encounters with one down each. TestMemoryBranches exercises both options and rejects missing, invalid and duplicate claims. TestKeepsakeDelivery checks a mailed trinket and receipt after reload.

Passed `make validate-data`, `make balance-sim`, `go vet .` and `go test -race . -run '^Test(Memory.*|KeepsakeDelivery|QuestTopic|ValeConversation|ReadyQuestGearPreview|QuestRewardSlots|EveryJournalLevel|StorageTownMail|ReworkInvestment)$' -count=1 -v`. The full `make test` pass covered the previous dialogue and armor changes. A fresh run started for the trinkets.

## December 16 · Elin’s hand-in

The older quest commands now open a nearby resident’s conversation. The server only accepts the choice shown for the selected topic. In Chrome, two archived saves showed [the offer and acceptance](proofs/expedition-elin-29bGvoR3/letter132.webp) and [the return and receipt](proofs/expedition-elin-29bGvoR3/warden219.webp). The journal sent `talk:letter` in both cases. Only the second click sent `reply:accept:letter` or `reply:complete:letter`. Acceptance paid nothing. The finished job took the second company from zero to 12 XP and 8 gold. [Mac Metal](proofs/expedition-elin-29bGvoR3/metal.webp) exercised the legacy command and selected the completion reply without moving the hero.

Campaigns now read the available replies and compare the offered XP and gold to the signed-off job. Passed `go vet .`, `go test -race . -run '^Test(LegacyQuestActionsOpenDialogue|QuestTopic|ValeConversation|SoloPatrolArmor|HomecomingCeremony)$' -count=1`, `go test . -count=1 -run '^Test(LegacyQuestActionsOpenDialogue|QuestTopic|ValeConversation|Homecoming.*|SoloDroverRoad|SoloAbbeyRoute|FieldCampaign.*|NinthLockParty|WildJourney)$' -v` and `KITHLANDS_PILGRIMAGE=2048/bonds go test . -run '^TestPilgrimage$' -count=1 -v`. The last replay covered 27 companion jobs and 29 save cycles. It reached level 15 with one down by Black Flood. The alternate companion choices remain a separate check.

## December 16 · Heavy hits against armor

Equal raw power against an armored solo hero produced 18 damage from a guardian and 19 from a patrol. The same protection now applies to both. TestSoloPatrolArmor reproduces this across party sizes one to three, guard on and off, basic and heavy attacks, and enemy levels 2, 3, 4 and 10. Guard still protects the full armor contribution. Level 1 and 2 attacks are unchanged.

Passed `make balance-sim`, `go vet .` and `go test . -run '^Test(SoloPatrolArmor|FieldBelfryBalance|FieldTelegraphDodge|Guardian.*|WildPursuit|WildJourney|Tempest.*|Resonance.*|FixedDifficultyExperience|ContractGuardianPhases)$' -count=1 -v` in mill_preview. The Sunwash journey ended with 67 encounters and zero downs. All 54 runs cleared in `KITHLANDS_VETERAN_PRESSURE=1 go test . -run '^TestVeteranPressureMatrix$/./^(normal|mobile)$' -count=1 -v` covering nine boards and three seeds on normal and mobile Tempest tactics.

## December 16 · Distant guardian attacks

[Mac Metal](proofs/expedition-pursuit-3QsMn2f3/metal.webp) and [Chrome](proofs/expedition-pursuit-3QsMn2f3/chrome.webp) show the Hart, Slag King and White Howl marking an exposed target and striking that patch of ground. In [Chrome](proofs/expedition-pursuit-3QsMn2f3/counter.webp), pressing 5 for Daze stopped Stag rush before impact. Saltmaw keeps its level 2 opening.

In matched replays of one party, lowest health without player commands went from 90%, 73% and 18% to 38%, 34% and 8%. Active play kept those lows at 100%, 84% and 83%. Solo Alden survived all three road sections with lows of 13%, 10% and 35%. These are samples from local replay fixtures. TestWildPursuit covers both phases, evasion, guard and the low-level exception.

Passed `make validate-data`, `make balance-sim`, `go vet ./cmd/mill_preview`, `go test ./cmd/mill_preview -run '^Test(Wild.*|RegionalGuardian.*|Guardian.*|Sunwash.*|FixedWorldAcrossLevels|EveryQuarryAcrossLevels|Resonance.*)$' -count=1 -v` and `go test -race ./cmd/mill_preview -run '^Test(WildPursuit|WildRoads|WildStories|RegionalQuestDifficulty|RegionalGuardianReturn|GuardianResonanceUsesCreatureLevel|ResonanceCounterplay|FixedWorldAcrossLevels)$' -count=1 -v`.

## December 16 · Older rare hunts

The archive test found a level 12 Aurik in a level 4 district. Four historical files had the numeric level 12 active and four used the older boolean. [Mac Metal and Chrome](proofs/expedition-aurik-jpO3HRMK/hunt.webp) show the tracker and journal after loading a copy of the first failing file. Both reported level 4 and 470 maximum HP for the hunt with the company at level 15. The test for all 14 legacy summons checks health, progression and paid calls across two loads and verifies an unclaimed trophy still points to the body. The migration keeps the fraction of remaining health to the nearest whole point and keeps living enemies alive.

Passed `go vet ./cmd/mill_preview` and `go test -race ./cmd/mill_preview -run '^Test(LegacyScaledHunts|OldHuntLevel|HomelandHuntGuide|EveryQuarryAcrossLevels|HuntFromBoss|SunwashGuardianReturn|SunwashOldLoot|FixedWorldAcrossLevels|EveryJournalLevel)$' -count=1 -v`. A copy of the current development save also passed TestSaveArchive with nine quest levels.

## December 16 · Sunwash sluice

A delayed return to Lockjaw reproduced a second fight after credit. The tracker now counts down a prior kill before credit. After credit the patrol waits for the player to open the grate. [Mac Metal](proofs/expedition-sluice-979rXfXu/metal.webp) and [Chrome](proofs/expedition-sluice-979rXfXu/chrome.webp) show the closed gate, lift, current and reload. The gate click sent one site action, left the party still and made Fen the turn-in. [Portrait Chrome](proofs/expedition-sluice-979rXfXu/touch.webp) shows separate interactions. A tap on Loot sent one approach command. The leader detoured 2.45 m sideways around the wall, reaching Lockjaw’s 64 gold. An older drop under the structure moved onto reachable ground and could only pay once.

Ran `make test` through the initial guardian fix and `make balance-sim`. After the navigation change, passed `make validate-data`, `go vet ./cmd/mill_preview`, `go test ./cmd/mill_preview -run '^Test(Sunwash.*|FieldRoutes|FieldNavigation|WildJourney)$' -count=1 -v` and `go test -race ./cmd/mill_preview -run '^Test(Sunwash.*|Loot.*|FieldRoutes|RegionalGuardian.*|Crossing.*)$' -count=1 -v`. Headless field_loot_select, field_loot_window, field_finds, field_notice and field_action_tip checks passed. One export crashed during font import. A fresh `FIELD_PORT=21004 bash scripts/expedition.command build` completed and supplied the browser proof.

## December 16 · Fixed contract waves

TestVeteranWaveLevels now checks every combat stage and wave in the nine homelands. It compares 180 enemy slots, including partners and champions, at company levels 6 through 15. The three tiers stay at 6, 8 and 10 with the same monster type, health, power and base XP. The test calls the wave spawner directly. The [play guide](EXPEDITION_DELIVERY.md#december-16--choosing-a-region) explains how to unlock each tier.

The [Classic kill XP calculation](https://github.com/cmangos/mangos-classic/blob/master/src/game/Tools/Formulas.h#L319-L335) and [quest calculation](https://github.com/cmangos/mangos-classic/blob/master/src/game/Quests/QuestDef.cpp#L158-L190) are community implementations. Kithlands uses its own base payouts and level curve. Verified with `go vet ./cmd/mill_preview`, `go test ./cmd/mill_preview -run '^Test(VeteranWaveLevels|ContractKillExperience|EveryJournalLevel|RegionalQuestDifficulty|FixedWorldAcrossLevels|EveryQuarryAcrossLevels|FixedDifficultyExperience)$' -count=1 -v` and `make balance-sim`. The journal, patrol and quarry checks covered 86 entries, 178 patrols and 14 rare hunts across 15 levels. The full `make test` run passed with the Cloudbreak changes. It started before the test expansion, which also passed separately under `go test -race ./cmd/mill_preview -run '^TestVeteranWaveLevels$' -count=1 -v`.

## December 16 · The choir at Cloudbreak

[Mac Metal](proofs/expedition-cloudbreak-jupiCeAT/metal.webp) compares the old lens and stair with the restored constellation and arch. [Chrome](proofs/expedition-cloudbreak-jupiCeAT/chrome.webp) shows the fork, lens and stair before and after pressing F on separate saves. Each interaction emitted one site cue and left the hero in place. The fork leads to the west stair hunting ground before the lens. The first browser test incorrectly expected to skip that hunt. The corrected test passed. The last interaction leaves the reward with Iria.

Passed `go vet ./cmd/mill_preview`, `go test -race ./cmd/mill_preview -run '^Test(WildStories|RegionalGuardian.*|WildSupplyRecovery)$' -count=1`, `make validate-data`, `python3 scripts/expedition_assets.py`, the headless field_road_test.gd and field_audio_test.gd checks and `FIELD_PORT=20999 bash scripts/expedition.command build`. Verified cue selection and audio levels programmatically. Listening review remains open.

## December 16 · The pipe to Flue No. 6

[Metal](proofs/expedition-sootscar-lorrGO4Y/metal.webp) shows the glass column at Brann before and after heating, the foundry connection and the relit furnace. [Chrome](proofs/expedition-sootscar-lorrGO4Y/chrome.webp) shows the cold pipe from two camera angles, the furnace and the return to Brann. The first browser run hid the pipe when the camera was far from its midpoint. The visibility distance now includes half its span. All three site interactions kept Alden in place. Chrome paid once and kept the glass hot after reload. [Weather samples](proofs/expedition-sootscar-lorrGO4Y/weather.webp) show the softened particle edges in rain, storm, ash and snow.

Starting from Sable’s turn-in, a solo level 5 Alden walked 594 m through eight encounters. Without Mining he recovered iron from patrols. He reached 13% health during the run and finished at level 7 with 100 quest XP, 78 gold and Stonecut edge of the Minnow. A separate Cloudbreak run ended in defeat at the White Howl. Retrying from Brann with seven earned upgrades equipped cleared ten encounters in 696 m, with a low of 35% health. No encounter stats changed.

Passed `make validate-data`, `go test ./cmd/mill_preview -run '^Test(Wild|EveryJournalLevel|JournalDistrict|RegionalGuardian)' -count=1`, `FIELD_PORT=20992 bash scripts/expedition.command build`, field_ground_weather_test.gd and field_road_test.gd on source and exported assets. The route runs used temporary Go campaign fixtures. Chrome checked three isolated Sootscar saves.

## December 16 · The Last Blue Hive

[Hartwood on Metal](proofs/expedition-hartwood-z2w99YxN/metal.webp) compares the old and new antler stones and Orphan Oak. [Chrome](proofs/expedition-hartwood-z2w99YxN/chrome.webp) shows both interactions. Pale flowers and drifting petals mark the stones. Searching reveals a single blue wing. Charred roots smoke until planting, then shoots grow around an oak sapling. Recovery clues now name each district’s enemies. The Cloudbreak clue points to the unlit stair.

From Lio’s completed save a solo Alden walked 421 m through Sable’s turn-in, fought five encounters, gathered Lantern nettle, reached 37% health at the lowest point and earned 76 XP, 59 gold and Bracken mail of the Fox. Chrome issued only use:rowan_0 and use:rowan_3 in the two isolated checkpoint runs and kept both positions unchanged.

Passed `make validate-data`, `go test ./cmd/mill_preview -run '^Test(Wild|EveryJournalLevel|JournalDistrict|RegionalGuardian)' -count=1`, `FIELD_PORT=20984 bash scripts/expedition.command build` and field_road_test.gd with source meshes and the exported frontier pack. The full XP run caught four stale expectations in veteran receipts, previews and turn-ins. After updating them, `go test ./cmd/mill_preview -run '^Test(ContractTurnIn|Veteran.*|ReducedQuestXPRoundsUp)$' -count=1` passed.

## December 16 · Time to read the bells

Dawn and Dusk previously let the sentry return during the riddle, so combat could swallow the answer while the puzzle was still on screen. The selected sentry stays down until the bell is tuned. A false note still brings it back immediately. Old saves that recorded a returning sentry while the bell was quiet now restore the cleared approach without awarding another kill.

Passed `go test -race ./cmd/mill_preview -run '^Test(Bell|RegionalGuardian|WildStories)' -count=1`, `go vet ./cmd/mill_preview` and `make balance-sim`. The test advances combat beyond each respawn, tries a false note, fights the sentry again, waits a second time and answers correctly. It checks that the patrol returns after tuning.

## December 16 · The seventh light

[Quay comparison](proofs/expedition-lio-vVmg4PSp/quay.webp) and [lantern detail](proofs/expedition-lio-vVmg4PSp/window.webp) on Metal show a continuous boardwalk and six small lamps around the Cricket’s larger lantern. The central glass stays dark until the bell rings. [Chrome](proofs/expedition-lio-vVmg4PSp/chrome.webp) shows the return, explicit claim and reload. The browser sent only use:brine_home and reply:complete:brine. Alden stayed at the quay. His receipt and save held 52 XP, 40 gold and Weir vambraces of the Fox. Repeating the reply after reload paid nothing.

Passed `make validate-data`, `FIELD_PORT=20979 bash scripts/expedition.command build` and `godot --headless --path godot --script "$PWD/scripts/field_road_test.gd" -- "$PWD/shared/field_wilderness.json"` with source meshes and the exported frontier pack. The test checks the lamp before and after the bell, after turn-in and on a fresh quest.

## December 16 · Fractional quest payouts

The [Classic server quest calculation](https://github.com/cmangos/mangos-classic/blob/master/src/game/Quests/QuestDef.cpp#L158-L190) rounds reduced XP up. A level 8 hero turning in a level 1 quest worth 12 XP now receives 8 instead of 7. Kithlands uses its own base rewards and level curve. Completed receipts remain unchanged.

Passed `go test ./cmd/mill_preview -run '^Test(ReducedQuestXPRoundsUp|FixedDifficultyExperience|EveryJournalLevel|FixedWorldAcrossLevels)$' -count=1 -v`, `go vet ./cmd/mill_preview` and `make balance-sim`. The checks cover 86 journal entries and 178 patrols at levels 1 through 15.

## December 16 · A guardian kill survives the trip home

[Metal](proofs/expedition-bell-AC7vYlK2/metal.webp) and [Chrome](proofs/expedition-bell-AC7vYlK2/chrome.webp) show the chapel bell before and after F. From the font, a solo Alden walked 132 m, survived three encounters with a low of 34% health and saved after Saltmaw. Chrome issued only use:brine_3. Alden stayed at (69, 160) while the tracker switched to Lio. The bell played two pitched voices on Metal.

All four regional stories hold a credited guardian until the site action. Before credit, the objective shows the remaining respawn time if the guardian is already down. TestRegionalGuardianReturn reproduced the extra fight in all four regions before the fix. Passed `go test -race ./cmd/mill_preview -run '^Test(WildStories|RegionalGuardian.*|EveryJournalLevel)$' -count=1`, `go vet ./cmd/mill_preview`, `make validate-data`, `make balance-sim`, `FIELD_PORT=20975 bash scripts/expedition.command build` and field_road_test.gd against source and exported assets.

## December 16 · The shell font at Candlefen

[Mac Metal](proofs/expedition-font-FqKmwPj9/metal.webp) shows the old and new finishes, then an empty basin and a restored lantern. The water follows the floating raft, and a broken gold reflection extends east toward the bell. A staged copy of Alden’s harvest consumed one night reed and moved route:brine from 3 to 4. On reload the supply count stayed at zero and the light followed the raft in three samples. [Chromium](proofs/expedition-font-FqKmwPj9/web.webp) recorded one use of brine_2. The next action was brine_3 at the eastern bell. The leader stayed at (−63.1, 154.4) through a camera turn.

Passed `FIELD_PORT=20973 bash scripts/expedition.command build` and `godot --headless --path godot --script "$PWD/scripts/field_road_test.gd" -- "$PWD/shared/field_wilderness.json"` against the source and with the exported frontier zip as the second argument. Added checks for the empty basin, the wake’s position and resetting the quest. The compressed browser package grew by 1,196 bytes.

## December 16 · The Cricket at Candlefen

[Mac Metal](proofs/expedition-cricket-iSdTeUtf/cricket.webp) shows the wreck before and after, then from two other angles. The torn sail streams north toward Pearl Cut. Cork floats, a torn fishing net, a coil of line and tide debris remain when the lantern lights. [Chrome](proofs/expedition-cricket-iSdTeUtf/lantern.webp) recorded one use of brine_0 and a new objective to read the tide marks. The hero remained at (−69.1, 160.4) after the interaction and a camera turn. Both clients used isolated copies of an accepted quest. The Brotli browser package grew by 4,763 bytes.

Passed `FIELD_PORT=20970 bash scripts/expedition.command build` and `godot --headless --path godot --script "$PWD/scripts/field_road_test.gd" -- "$PWD/shared/field_wilderness.json"` against the source and with the exported frontier zip as the second argument. The test checks all sixteen landmarks, alignment of the net with the hull and presence of the sail. The full `make test` through the quest preview and regrowth changes passed with mill_preview at 648.102 seconds.

## December 16 · Night reed

[Metal before and after, then Chrome harvesting](proofs/expedition-reedbed-uu1EC8e9/harvest.webp) shows the Candlefen patch beside ordinary rushes. The [pale wicks and folded leaves](proofs/expedition-reedbed-uu1EC8e9/wick.webp) distinguish it without labels. A new 144 × 144 recipe image uses the same plant. Both clients collected a reed with F, gained Herbalism and switched to the shell font on separate copies of a trained Alden save.

Ran `/Applications/Blender.app/Contents/MacOS/Blender -b -t 2 --factory-startup --python-exit-code 1 -P art/specimens.py`, `godot --headless --path godot --import`, `FIELD_PORT=20965 bash scripts/expedition.command build` and `go test ./cmd/mill_preview -run '^Test(RecipeGuide|WildSupplyRegrowth)$' -count=1` from server for the tests. Compared index and attribute buffers for twelve meshes. Only marsh changed, from 1,056 to 3,278 triangles. Smooth normals kept the GLB increase to 35,512 bytes. The exported specimen scene in the browser pack grew by 27,125 bytes.

## December 16 · Quest gear comparisons

[Elin’s turn-in on Mac](proofs/expedition-comparison-UfThXdy4/metal.webp) shows Alden’s gloves, +2 power and +2 armor before and after payment. [Chrome at 720 × 1280](proofs/expedition-comparison-UfThXdy4/touch.webp) used touch to speak, claim and pin Old Tor without travel. The preview uses the next equipment roll without consuming it. Leaving and collecting other gear before returning can change the next roll. The comparison includes set thresholds, the intended wearer, slot and any level minimum above one.

Passed `go test -race ./cmd/mill_preview -run '^Test(ReadyQuestGearPreview|ValeConversation|MemoryBranches|WildDistrictHunts|WildStories|QuestRewardSlots|ErrandGearAcrossCareers|GearChangeMatchesActualStats|DetourHostConversation)$' -count=1 -v` and `go vet ./cmd/mill_preview` in server. TestReadyQuestGearPreview checked repeated inspection, the actual affixed award and equipped stats with an upgrade and a matching piece. The earlier `make test` through the navigation change passed in 664.477 seconds for mill_preview. A new full run includes the formation and quest changes.

## December 16 · Regrowth and patrol recovery

[The Candlefen tracker](proofs/expedition-regrowth-1V1sQ5D2/tracker.webp) shows a trained herbalist after spending the last night reed. The top pair is Mac Metal and the lower pair is Chromium. Each started with six seconds left on the same harvest cooldown. The browser switched from Pearl Cut to the night reed without any player action. A dropped supply still takes priority until collected.

TestWildSupplyRegrowth reproduced the unavailable node before the fix. Passed `go test . -run '^Test(WildSupply|WildStories|JournalDistrict|FarRoadsTurnInWaypoints)' -count=1` in server/cmd/mill_preview including all four regions.

## December 16 · Regroup after revival

The leader keeps the exact reclaim point or graveyard position. Companions take their normal formation slots immediately, with the usual fallback in confined spaces. [Mac Metal](proofs/expedition-regroup-z1KLABpv/metal.webp) shows Mira reclaiming and the same company after rotating the view. The travel camera hides Rook when he directly covers Mira. [Chrome touch emulation](proofs/expedition-regroup-z1KLABpv/touch.webp) shows the same cutaway, a keyboard camera turn and the retreat after protection expired. The Queen stayed out of combat and the quest stayed pinned. These isolated replays used the same low-health trio and separate save copies.

Passed `go test -race ./cmd/mill_preview -run '^Test(Graveyard.*|Formation.*|SpiritDetour|FieldRoutes)$' -count=1 -v` and `go vet ./cmd/mill_preview` from server. The open-ground test covers three leaders, three formations and both revival choices. The dungeon routes cover four encounters. Native captures used Godot Metal at 1087 × 843 and the 412 × 915 Chromium run used the browser pack with the rebuilt Go server.

## December 16 · Party travel and fixed quest levels

The server now looks first in the map strips under a moving party member. Off-road points still use the nearest walkable cell. The same cell and coordinates matched the full search on 4,389 points across blocked ground, boundaries and separate islands. On an M1 Max, two runs of `go test ./cmd/mill_preview -run '^$' -bench '^BenchmarkFieldFrame$/^simulate$' -benchmem -benchtime=3s -count=2` with CPU and memory profiles averaged 0.962 ms per simulation step before and 0.842 ms after. Allocation counts stayed at 3,021 per step.

Checked the [vanilla XP formulas](https://github.com/vmangos/wiki/blob/master/docs/XP-and-Leveling.md) again. No leveling changes were needed. Passed `go test -race ./cmd/mill_preview -run '^Test(ProjectionMatchesNearest|FieldRoutes|SpiritDetour|FixedDifficultyExperience|FixedWorldAcrossLevels|RegionalQuestDifficulty|EveryQuarryAcrossLevels|EveryJournalLevel|HomelandDamageAcrossVisits|MixedVeteranKillXP|VeteranValeRewards|FarRoadsTurnInWaypoints|GuidePinResume)$' -count=1 -v` and `go vet ./cmd/mill_preview` from server. The tests covered 86 journal entries, 178 patrols, summoned quarries, veteran rewards, manual waypoints and spirit recovery.

## December 16 · Retreat after reclaiming

[Mac Metal](proofs/expedition-retreat-6ozZ0DHs/metal.webp) shows the blue spirit bearing and gold retreat bearing. Walk to body stops just inside the three-metre reclaim radius when the final stretch is clear. Direct movement still works inside that radius. The on-screen distance follows the walkable route and the arrow points to its next turn. While protected and in patrol range, the gold bearing points back toward the graveyard. Movement remains manual. The arrow does not predict where roaming patrols will be later.

[Chrome at 412 × 915](proofs/expedition-retreat-6ozZ0DHs/escape.webp) shows touch release, return and reclaim on a staged trio save. The party stayed still until Q and S were pressed. They left the Queen’s range with 2.9 seconds of protection remaining. The arrow cleared and the party stayed out of combat after protection expired with the Queen quest pinned. TestGraveyardDungeon checks four reclaim points and both boss withdrawals. TestSpiritDetour checks an obstructed return and manual control inside reclaim range.

Passed `go test ./cmd/mill_preview -run '^Test(Graveyard.*|SpiritDetour|FieldRoutes)$' -count=1 -v`, `go test -race ./cmd/mill_preview -run '^Test(GraveyardDungeon|GraveyardGrace|SpiritDetour|FieldRoutes)$' -count=1`, `go vet ./cmd/mill_preview`, `make balance-sim` and `FIELD_PORT=20951 bash scripts/expedition.command build`.

## December 16 · One cast, three heroes

[Chrome at 412 × 915](proofs/expedition-shared-cast-BkCh5ZWi/portrait.webp) shows the previous recap, the updated card, the spirit return and five seconds of protection. In a staged low-health group the Queen’s Bell of dusk removed 11, 8 and 13 HP from Alden, Rook and Mira in one cast. The recap keeps separate damage amounts under one heading. The buttons grew from about 15 to 48 pixels high. Three taps sent release, walk and reclaim. [Mac Metal](proofs/expedition-shared-cast-BkCh5ZWi/metal.webp) shows the same saved defeat before and after using F. The Queen quest stayed pinned.

Passed `go test ./cmd/mill_preview -run '^TestGraveyard' -count=1 -v`, `go test -race ./cmd/mill_preview -run '^TestGraveyard(SharedCast|Recap.*|Party|Revive)$' -count=1`, `go vet ./cmd/mill_preview`, `make balance-sim` and `FIELD_PORT=20948 bash scripts/expedition.command build`. TestGraveyardSharedCast keeps simultaneous hits from different enemies separate, even with matching names. Old saves without grouping data keep separate hits. Portrait testing used touch emulation in Chrome on Mac.

## December 16 · Last hits before a wipe

The graveyard screen shows up to three hits from the last ten seconds of combat, with the announced cast, affected hero, timing and HP actually lost. The final hit is highlighted. Combat history stays in memory until defeat. A fallen save keeps its recap through reload and discards it on release or revival. Older saves with no recap still show the original choices.

Isolated runs resumed the solo Queen and Vesper quests at the speakers. Both fights ended in defeat with graveyards enabled. After saving and reloading, both runs reclaimed the body with five seconds of protection and the unfinished quest still pinned. [Mac Metal](proofs/expedition-recap-aVy8Dt8Q/spirit.webp) shows F to release, walk and reclaim after Vesper. [Chrome and an older Mac save](proofs/expedition-recap-aVy8Dt8Q/queen.webp) show the Queen’s 28 HP Bell of dusk, a final 2 HP hit, graveyard revival with weakness, and the same fight saved on the earlier build without a recap.

Passed `go test ./cmd/mill_preview -run '^TestGraveyard' -count=1 -v`, `go test -race ./cmd/mill_preview -run '^TestGraveyard(Recap.*|Walk|Revive|Dungeon|Grace|Possessions)$' -count=1 -timeout=25m`, `go vet ./cmd/mill_preview`, `make balance-sim` and `FIELD_PORT=20944 bash scripts/expedition.command build`. The final non-race run includes a phase change during a lethal windup.

## December 16 · Preparing for the Queen and Vesper

[Elin on Mac and Tor in Chrome](proofs/expedition-boss-party-B2RVzkRY/advice.webp) show a solo offer and a party returning with the quest active. Boss advice follows the current lineup in dialogue and in the journal. The offer stays open to solo heroes. TestBossQuestAdvice covers both bosses, a second recruit, full strength and post-kill turn-in. TestBondBossDirections checks the three companion versions.

Two isolated command simulations started from the same level 7 solo save made after The second toll. The hero completed the orchard puzzle and the two bells on separate routes but fell to both bosses. Replaying each route with Rook and Mira recruited through their stories before the boss fight ended at level 8 with no knockdowns. The lowest health across the orchard route was 68%, and the vault route reached 9%. The campaign driver used regular skill inputs and default equipment. Recruitment added experience. These runs do not isolate party size or test graveyard recovery.

Passed `go test ./cmd/mill_preview -run '^Test(BossQuestAdvice|BondBossDirections|WatchFollowupPriority|EveryJournalLevel|NinthLockOffer|BossHuntCredit)$' -count=1 -v`, `go test -race ./cmd/mill_preview -run '^Test(BossQuestAdvice|WatchFollowupPriority|QuestTopicPriority|NinthLockOffer|NinthLockParty|BondBossDirections|BossHuntCredit|CourtJournalRoute)$' -count=1`, `go vet ./cmd/mill_preview` and `make balance-sim`.

## December 16 · Three roads from the night watch

Elin now names each available quest, its level and the person to ask. [Metal and Chrome](proofs/expedition-fork-54KhzHPp/roads.webp) show the level 2, 4 and 6 leads on a prepared turn-in. Pressing 2 selected Miner Linn on Mac. A mouse click selected Old Tor in Chrome. A [portrait touch](proofs/expedition-fork-54KhzHPp/touch.webp) selected Tess. Each closed the page and changed the tracker. The player must still walk to the quest giver and accept.

TestSoloDroverRoad started a fresh solo Vale session, completed Elin’s first two assignments, selected Tess, saved and reloaded beside Elin with no path or acceptance. The character finished The tainted shallows, A road for the flock, The missing shift and The second toll in order. The run covered 1,033.5 m and 34 fights, reaching level 7 with a low of 49% HP. This automated route uses the campaign skill cadence. TestWatchFollowupPriority checks that a locked contract cannot be selected and the second offered lead works without travel.

Passed `go test ./cmd/mill_preview -run '^TestSoloDroverRoad$' -count=1 -v`, `go test -race ./cmd/mill_preview -run '^Test(WatchFollowupPriority|ValeConversation|QuestTopicPriority|QuestTopic|RemoteQuestAction|Wild.*Lead.*|QuestSiteReach)$' -count=1`, `go vet ./cmd/mill_preview`, `make balance-sim` and `FIELD_PORT=20938 bash scripts/expedition.command build`. The full suite passed before the lead changes and is rerunning.

## December 16 · Lantern nettle in bloom

[Before and after on Metal, then gathering in Chrome](proofs/expedition-lantern-lkkmcQb5/bells.webp) shows the hanging flowers, hooked stems and folded, toothed leaves. The recipe illustration uses the Long Road patch photographed in the game. Both patches were inspected at field distance and up close. In separate staged saves, pressing F at the Long Road advanced Tor’s quest from 1/2 to 2/2 and left Lantern Ruins available.

Rebuilt with Blender 4.2.2 using `/Applications/Blender.app/Contents/MacOS/Blender -b -t 2 --factory-startup --python-exit-code 1 -P art/specimens.py` and compared the index and attribute buffers of all twelve models. Only moss changed. The GLB shrank from 1,410,736 to 1,387,120 bytes. Passed `godot --headless --path godot --import` and `FIELD_PORT=20935 bash scripts/expedition.command build`.

## December 16 · One nettle species, two patches

The full suite caught a missing Herbalism illustration in TestRecipeGuide. The Long Road now references the Lantern Ruins specimen. The initial world response maps both to the moss illustration. The Vale renderer resolves the same specimen reference when it picks a mesh.

[Gather on Mac and Chrome](proofs/expedition-sprig-U1PJf2Ek/gather.webp) shows staged level 3 saves with one sprig already collected. F at the Long Road advanced Tor’s order to 2/2 and left the other plant available. Native Metal also checked mesh identity and independent visibility. Chrome sent only `use:moss_east`. Passed `go test ./cmd/mill_preview -run '^Test(RecipeGuide|Nettle.*|ValeSalvage|SoloAbbeyRoute|WildSupplyRecovery|MemoryDeliverySalvage|QuarryJournal)$' -count=1 -v`, `make validate-data`, `make balance-sim` and `FIELD_PORT=20934 bash scripts/expedition.command build`.

## December 16 · Returning for quest loot

[Lantern Ruins](proofs/expedition-unclaimed-qRj2Qs7B/abbey.webp), [Sunwash Delta](proofs/expedition-unclaimed-qRj2Qs7B/delta.webp) and [Candlefen](proofs/expedition-unclaimed-qRj2Qs7B/reed.webp) show staged unlooted enemies on Mac Metal and Chrome. The map points at the body in the current district and uses the regular crossings when the party is away. The Far Roads tracker now shows the enemy name and a single distance.

[Clicking the tracker](proofs/expedition-unclaimed-qRj2Qs7B/click.webp) opened the map in Chrome. The party stayed at (−49, 29) and the drop at (−49, 39) remained intact. In a [nearby pickup](proofs/expedition-unclaimed-qRj2Qs7B/item.webp) the only action was `loot:drop-1:moss`. The map marker cleared and the journal advanced to the Long Road with the gold and equipment still on the body.

Passed `go test ./cmd/mill_preview -run '^Test(ValeSalvage|Nettle.*|Wick.*|HomecomingWick|MemoryDeliverySalvage|Wild.*|QuarryJournal|HomelandQuarries|EveryJournalLevel|SoloAbbeyRoute)$' -count=1 -timeout=25m -v`, `go test -race ./cmd/mill_preview -run '^Test(ValeSalvage|MemoryDeliverySalvage|WildSupplyRecovery|QuarryJournal)$' -count=1 -timeout=25m`, `go vet ./...`, `go build ./...` and `make balance-sim`. After `FIELD_PORT=20932 bash scripts/expedition.command build`, rebuilt the Go server and repeated Candlefen on both renderers to verify the distance correction.

## December 16 · A light in the ruins

Old Tor needs one sprig from the Lantern Ruins and one from the Long Road. Pick each plant with Herbalism or loot the local moss jelly and briar wolf. The order counts each source once, in either order, after acceptance. [Native Metal](proofs/expedition-abbey-C7JH4vpV/native.webp) and [Chrome](proofs/expedition-abbey-C7JH4vpV/web.webp) show staged level 3 saves at the offer, second patrol and turn-in. The 22 XP, 19 gold and rare necklace are unchanged at level 3.

[Earlier orders](proofs/expedition-abbey-C7JH4vpV/old.webp) still accept one ordinary nettle. On a separate copy with three sprigs already in the bag, the previous server accepted the quest at 1/1. The updated server retained 1/1, paid 19 gold and reported Complete with 19 gold after a second reload. In the fresh solo campaign, the first two patrol jobs took a level 1 hero to level 3. The hero completed Tor’s order at level 4 after 506.4 m and eight encounters across the three jobs. Lowest health was 57%.

Passed `KITHLANDS_WALK_QUESTS=1 KITHLANDS_PILGRIMAGE=2048/fieldwork go test -count=1 -timeout=25m -v ./cmd/mill_preview -run '^(TestFieldCampaign|TestFieldCampaignRelaxed|TestPilgrimage)$'` and `go test ./cmd/mill_preview -run '^Test(SoloAbbeyRoute|TorTurnInStaysPeaceful|QuestTopicPriority|Wick.*|Nettle.*|Vale.*|HomecomingWick|FieldRoutes|QuestSiteReach|EveryJournalLevel|FixedWorldAcrossLevels|RegionalQuestDifficulty|OfferMigration|LocalPatrolMigration)$' -count=1 -v` from server. Also passed `go vet ./...`, `go build ./...`, `make validate-data`, `make balance-sim` and `FIELD_PORT=20929 bash scripts/expedition.command build`.

## December 16 · Compare counter inputs across retries

[Native Metal](proofs/expedition-retry-uUUASk7W/native.webp), [Chrome keyboard](proofs/expedition-retry-uUUASk7W/browser.webp) and [portrait touch emulation](proofs/expedition-retry-uUUASk7W/touch.webp) show the last highlighted input of two attempts. Try Daze during Wildfire and then as soon as the warning appears. F8 shows the time remaining on each press. Only the previous attempt survives a retry. No timing information goes into saves.

The current campaign reaches the Pilot at level 13 and finishes the voyage at 14. The briefing now describes the fight without promising a level. Across [28 scripted replays](proofs/expedition-retry-uUUASk7W/pilot.csv) of one opening, both counter rotations won with all seven profiles. Active skills without manual counters won three fights. Basic attacks lost all seven. None of the 28 trials triggered a follow-up. The full campaign encountered five. This does not establish human response times or outcomes on different gear rolls.

Passed `KITHLANDS_PILOT_STUDY=1 KITHLANDS_PILOT_SAVE="$out/flood.json" go test . -run '^TestReturnVoyage$/^recover$' -count=1 -v` in server/cmd/mill_preview, `go test ./cmd/mill_preview -run '^Test(DrillReplay|CounterDuringChannel|WarningClock|WarningExpired|SingleWarningPress|CounterHint|ReckoningDrillSave)$' -count=1 -v` in server, `FIELD_PORT=20928 bash scripts/expedition.command build`, `node client/e2e/expedition-flood.mjs "$pkg" --desktop` and `--touch`. Both browser runs compared fixture bytes after retry. Native ran `godot --path godot --resolution 1280x720 --rendering-method forward_plus --rendering-driver metal --max-fps 60 --script "$PWD/scripts/field_flood_capture.gd"` with a separate drill server and fresh capture directory.

## December 16 · Fixed regional difficulty audit

The [Classic zone list](https://warcraft.wiki.gg/wiki/Zones_by_level_%28Classic%29) shows overlapping level ranges. The [vanilla server reference](https://github.com/vmangos/wiki/blob/master/docs/XP-and-Leveling.md) describes yellow enemies within two levels and the gray cutoff. The [quest XP reference](https://warcraft.wiki.gg/wiki/Experience_point) describes reduced returns for older work. Kithlands uses its own 15 levels, base awards, shared company progression and personal training. Candlefen, Hartwood, Sootscar and Cloudbreak have level 2, 4, 6 and 8 work respectively. This check originally missed [older summoned enemies](#december-16--older-rare-hunts).

TestRegionalQuestDifficulty checks authored patrols, including dormant guardians, against quest and district levels. TestEveryQuarryAcrossLevels calls all 14 rare hunts at each level and checks journal level, health, power and base XP. These checks exercise combat data directly without bypassing prerequisites in play. The existing checks covered 178 patrols and 86 journal entries. The full `make test` run passed before adding these two tests. Passed `go test ./cmd/mill_preview -run '^Test(RegionalQuestDifficulty|EveryQuarryAcrossLevels|FixedDifficultyExperience|FixedWorldAcrossLevels|EveryJournalLevel|VeteranWaveLevels|ContractKillExperience|RemoteQuestAction|QuarryJournal|HomelandHuntGuide)$' -count=1 -v`, `go vet ./cmd/mill_preview` and `make balance-sim`. No runtime changes were needed for these checks.

## December 16 · Two rare silhouettes

[Aurik](proofs/expedition-quarry-art-FmjAJqPR/mine-native.webp) carries stacks of coins and a crown. [The Walking Kiln](proofs/expedition-quarry-art-FmjAJqPR/clinker_pack2-native.webp) wears a brick shell with two chimneys that stay rigid as the body compresses. Native close views include posed attacks and falls. [Chrome combat](proofs/expedition-quarry-art-FmjAJqPR/browser.webp) shows both encounters with and without the HUD on isolated saves.

Blender 4.2.2 preserved all 48 original mesh nodes, their transforms, material definitions and geometry buffers. The GLB grew by 192,392 bytes. The complete Brotli pack measured 10,756,445 bytes versus 10,773,763 in the previous build. Passed `FIELD_PORT=20923 bash scripts/expedition.command build` and `godot --headless --path godot --quit-after 600 --script "$PWD/scripts/field_motion_test.gd"` on source and staged game. The motion check covers rare variants returning to ordinary patrols.

## December 16 · Five apothecary hunts

All five calls use authored search grounds. The journal preserves multiple active hunts and tracks the current crossing until the party reaches the right region. [Mac and Chrome maps](proofs/expedition-quarry-y663pG6g/route.webp) show Quarry road, the Far Roads ferry, the West stair trail and the Ice crown drop from staged saves. [Crafting](proofs/expedition-quarry-y663pG6g/craft.webp) lets the party track a paid call even after a leader change. Chrome selected the Crown of Sleet call and opened its map. The only command issued was `pin:hunt_rime_pack2`.

TestQuarryCrossings traversed the ferry and three district crossings using campaign controls, then returned to the Vale. TestQuarryJournal verified each call with a veteran party, a reload and a trophy pickup. Passed `go test ./cmd/mill_preview -run '^Test(Quarry|Hunt|HomelandQuarries|HomelandHuntGuide|TravelForRareHunts|Wild|EveryJournalLevel|RemoteQuestAction|Loot)' -count=1 -timeout=25m -v`, `go vet ./...`, `go build ./...`, `make validate-data`, `make balance-sim` and `FIELD_PORT=20919 bash scripts/expedition.command build`. Rebuilt the Go executable after correcting a misleading profession prompt and repeated the crafting check.

## December 16 · Returning for a hunt trophy

The journal tracks a hunt landmark, then the fallen creature’s actual loot pile. Pinning a hunt preserves the Vale pin. All nine tests left the trophy behind, saved at camp, reloaded and returned without paying again. A staged Miller’s Ghost fight used party commands to reach the workshop, call the creature and win. Inspected [explored ground on Mac and Chrome](proofs/expedition-trophy-Q1ViorDE/return.webp) and [fog on Chrome](proofs/expedition-trophy-Q1ViorDE/pin.webp). Chrome used Y and [took only the Hush membrane](proofs/expedition-trophy-Q1ViorDE/pickup.webp). The six gold remained while the journal lead cleared.

Passed `go test ./cmd/mill_preview -run '^Test(Homeland|SurveyHomecoming|Loot|EveryJournalLevel|TravelForRareHunts|GuidePinResume|DetourPin|RemoteQuestAction)' -count=1 -v`, `go vet ./...`, `go build ./...` in server, `make balance-sim` and `FIELD_PORT=20913 bash scripts/expedition.command build`. The fixture-only loot generator skips without an output path.

## December 16 · Planning the return trip

R → Homelands shows [the call ingredients and the paid trail](proofs/expedition-homecoming-HfyfMcG8/hunts.webp) on Mac and Chrome. Chrome selected Visit homeland in both states and arrived with three members at Kingfisher Weir. New hunts stay at level five across all nine homelands. An older paid call displays its saved level. The [survey return trips](proofs/expedition-homecoming-HfyfMcG8/return.webp) used Chrome copies of two campaign saves made by walking to the stations, claiming the reward, recruiting heroes and travelling back with a full party.

Passed `go test ./cmd/mill_preview -run '^Test(SurveyHomecoming|HomelandHuntGuide|HomelandQuarries|TravelForRareHunts|HomelandVisit|HuntFixedLevelAndTiming)$' -count=1 -v`, `go vet ./...`, `go build ./...` in server, `make balance-sim` and `FIELD_PORT=20909 bash scripts/expedition.command build`.

## December 16 · The peak and gate you leave alone

The saved survey marks determine which of three sites the birds occupy. The remaining site appears in the journal when the second mark is placed. No change to XP or rewards. Verified [all six sites](proofs/expedition-roost-PxrtIqRe/stations.webp) with staged saves on Mac. Native close views used simulated approaches for the [kestrel](proofs/expedition-roost-PxrtIqRe/kest2-native.webp) and [gull](proofs/expedition-roost-PxrtIqRe/sol2-native.webp). In Chromium, W and Q triggered takeoff and both birds returned to their eggs. See the [peak](proofs/expedition-roost-PxrtIqRe/kest2-web.webp) and [gate](proofs/expedition-roost-PxrtIqRe/sol2-web.webp). The birds stay perched with reduced motion.

Passed `go test ./cmd/mill_preview -run '^TestDetour' -count=1 -timeout=25m -v`, `go vet ./...`, `go build ./...` from server, `make validate-data`, `make balance-sim`, `FIELD_PORT=20903 bash scripts/expedition.command` and `godot --headless --path godot --quit-after 300 --script "$PWD/scripts/field_outpost_test.gd"`. Repeated the outpost test on the staged game with exported packs.

## December 16 · Harvesting both sides of Kit’s quay

Each wheat bed holds five sheaves. The quest uses nine. Cutting changes one row to stubble, the prompt counts down, and the tracker skips spent beds. Historical saves keep their stock, flour, loaded basket and delivered loaves. Since those saves have no per-bed history, both beds start visually full and the old stock still counts toward the nine-sheaf limit.

Inspected five cuts on [Mac](proofs/expedition-wheat-pDIU7DmE/native.webp) and [Chrome](proofs/expedition-wheat-pDIU7DmE/browser.webp) using an isolated pre-change save. Chrome began with a click and continued with F. The hero stayed in place, the mill became the objective after three cuts, and the prompt disappeared after five. The first close camera check showed a caption under the minimap. The second export reserved the map bounds and kept the caption clear.

Passed make validate-data and make balance-sim. From server, passed go test ./cmd/mill_preview -timeout=25m -run '^Test(BakeryHarvest|Detour.*)$' -count=1 -v including all 38 founder paths, go test ./cmd/mill_preview -run '^Test(Bakery.*|DetourBakery|DetourCargoReload)$' -count=1 -v, go vet ./... and go build ./.... Passed godot --headless --path godot --quit-after 300 --script "$PWD/scripts/${scene}_test.gd" for field_quay, field_outpost, quest_sheet, field_sign and atlas, then FIELD_PORT=20901 bash scripts/expedition.command build.

## December 16 · Gear previews and travel receipts

Checked the Ninth Lock from the journal to the final reward on [Mac](proofs/expedition-prize-j6X107Z1/lock-mac.webp), [Chrome](proofs/expedition-prize-j6X107Z1/lock-web.webp) and [portrait Chrome](proofs/expedition-prize-j6X107Z1/portrait.webp) using keyboard input on staged save copies. Alden’s level 8 quest preview showed an epic mail helm wearable at level 6. The final receipt named the rolled Kingfisher affix. The journal shows the current recipient before turn-in and the saved payout afterwards. Previewing does not roll a new item.

The Fifth Crossing promises and records both shortcuts on [Mac](proofs/expedition-prize-j6X107Z1/crossing-mac.webp) and [Chrome](proofs/expedition-prize-j6X107Z1/crossing-web.webp). A River Divided shows packet boats on [Mac](proofs/expedition-prize-j6X107Z1/river-mac.webp) and [Chrome](proofs/expedition-prize-j6X107Z1/river-web.webp). Older journal receipts retain their original loot and show the unlock once.

Passed godot --headless --path godot --quit-after 400 --script "$PWD/scripts/field_journal_test.gd" and FIELD_PORT=20897 bash scripts/expedition.command build. Paired the export with the final Go build on 20898. From server, passed go test ./cmd/mill_preview -run '^Test(CareerRewards|QuestRewardSlots|EveryJournalLevel|Journal.*|PaidQuestJournal|WildDistrictHunts|NinthLockOffer|Crossing.*|Sunwash.*|MemoryBranches|VillageJournal|QuestTopic|FixedWorldAcrossLevels)$' -count=1 -timeout=25m -v, including all 38 careers, plus go vet ./... and go build ./.... The prior make test for a3a0f148 passed.

## December 16 · Contract totals

Inspected the Roster → Contracts screen on [Mac](proofs/expedition-bonus-rrPTepqD/native.webp) and [Chromium](proofs/expedition-bonus-rrPTepqD/browser.webp). The level 10 Tempest offer for Alden showed 143 gold including 26 for bringing him, with artifact gear at the cap. Brin’s level 6 offer showed 39 gold and epic gear without him, with an extra 26 gold and legendary gear available for bringing him. The browser proof harness needed the world index copied into its test build. A new preview test initially tried to populate an uninitialized marks map and now constructs it explicitly.

Passed go test ./cmd/mill_preview -run '^Test(ContractBonusPreview|ContractTurnIn|ContractDeparture|Tempest.*|FellowshipContractSupply)$' -v -count=1, go vet ./... and go build ./... from server.

## December 16 · Contract and bell approaches

Both ordinary and relaxed TestFieldCampaign now walk to remote quest sites. They reached Confluence at level 11 after 165 and 162 encounters respectively, with no downs. TestBellReturn walked both routes from a post-Queen fixture. All nine contracts passed on each of three tiers with parties starting at levels 6, 8 and 10, using explicit ground movement, local actions and a mid-combat reload. These are simulated runs.

Passed go test ./cmd/mill_preview -count=1 -run '^Test(FieldCampaign.*|BellReturn|Field(Second|Veteran)?Contracts)$' -timeout 30m -v from server.

## December 16 · Far Roads supplies

Inspected the patrol target at one of two night reeds and the resulting quest loot with auto-loot off on [Mac](proofs/expedition-reed-eIhIMupJ/native.webp) and [Chromium](proofs/expedition-reed-eIhIMupJ/browser.webp) using staged save copies. The browser fixture needed its world index restored before both checks passed. All four districts use the same supply check. It excludes items reserved for other deliveries.

Passed go test ./cmd/mill_preview -run '^Test(WildSupplyRecovery|WildDistrictHunts|WildHuntSpecies|ValeSalvage|Focus|Loot|MemoryDeliverySalvage)' -v -count=1, go vet ./... and go build ./... from server.

## December 16 · Walking to each quest giver

TestWildJourney took a fresh Alden through four Far Roads stories, all district hunts and caches, the Sunwash locks and the ferry. The party earned both companions, reached level 10 and fought 67 encounters. TestCareerOrigins passed all 38 starts. Archive checks loaded 14 save copies and resumed nine distinct starter checkpoints. These are headless Go simulations with known destinations.

The first strict TestPilgrimage run skipped the Second Tide midfight save because the walking helper finished the battle. Returning control at combat entry preserved the assertion. With KITHLANDS_WALK_QUESTS=1, 2048/grand passed with 636 local approaches and 7331/grand-alt with 652, each with 45 saves. Both standard runs, regional route tests, go vet ./... and go build ./... passed.

## December 16 · Read-only district inspection

On [Mac](proofs/expedition-preview-tVYP07Rc/native.webp), [Chromium](proofs/expedition-preview-tVYP07Rc/desktop.webp) and [portrait touch emulation](proofs/expedition-preview-tVYP07Rc/touch.webp), selecting explored terrain in the overview opened Sunwash Delta. The party stayed in Candlefen. Show my party restored the local chart. Preview ground cannot issue movement. The chart still accepts movement on known local ground.

Passed godot --headless --path godot --quit-after 300 --script "$PWD/scripts/atlas_test.gd" and FIELD_PORT=20884 bash scripts/expedition.command build. The map test checks local travel, fog, remote ground, preview and return. The earlier make test run for bf8ababf passed.

## December 16 · Comparing Far Roads districts

[Mac survey comparison](proofs/expedition-districts-2lojWQVM/survey.webp) shows the same party in Candlefen with only its current district visible and with all five landings surveyed. The overview reports the hero's level. Each visible district reports the same fixed patrol range as its local chart. Unlocked coaches identify the district from the actual landing, including the Sunwash connection. Colors follow the closest level in each range.

[Chromium district preview](proofs/expedition-districts-2lojWQVM/road.webp) and [fare review](proofs/expedition-districts-2lojWQVM/coach.webp) left both position and gold unchanged and sent no action. Fixture saves simulated unlocks and survey history. The Sunwash fare preview compared patrol levels 7–9 to a level 1 hero. Mac and Chromium both showed the preview before travel.

Passed godot --headless --path godot --quit-after 300 --script "$PWD/scripts/atlas_test.gd", go test ./cmd/mill_preview -run '^Test(Coach|WildRoads|FarRoads|Survey|FixedWorldAcrossLevels)' -count=1, go vet ./..., go build ./... and FIELD_PORT=20883 bash scripts/expedition.command build.

## December 16 · Two drops within reach

A [nearby pouch and Moss Jelly](proofs/expedition-loot-uJmMmlch/priority.webp) shared the same interaction radius on Mac. Y opened the farther quest drop first. In [Chromium](proofs/expedition-loot-uJmMmlch/cycle.webp), Y cycled to the pouch and back. Taking the nettle removed the badge and left both piles. [Portrait Chromium](proofs/expedition-loot-uJmMmlch/touch.webp) opened the Moss Jelly from a tap on the badge. These were copied fixture saves, with a synthetic pouch at the hero’s feet.

Passed FIELD_PORT=20880 bash scripts/expedition.command build and Godot headless field_loot_select_test.gd, field_loot_pose_test.gd and field_loot_window_test.gd, including overlapping clicks, range priority, explicit choices, panel sizing and ten enemy families.

## December 16 · Lantern nettle on a Moss Jelly

[Mac target and body prompt](proofs/expedition-nettle-SWMjwKcP/target.webp) and [Chromium before and after pickup](proofs/expedition-nettle-SWMjwKcP/pickup.webp) used separate test saves for the approach and the fallen enemy. With automatic loot disabled, Y opened the body. Taking only the nettle advanced A light in the ruins to 1/1 and left seven gold and the Stonecut edge of the Fox. The trigger for a guaranteed quest drop now also supplies the target preview. Loot labels use the active journal and disappear once enough materials are collected.

Passed go test ./cmd/mill_preview -run '^Test(ValeSalvage|Loot|Homecoming|Focus|Patrol|Quest|Memory|WildHunt|EveryJournalLevel|FixedWorldAcrossLevels|HuntFixedLevel|ValePatrol)' -count=1, go vet ./..., go build ./... and FIELD_PORT=20877 bash scripts/expedition.command build with the final Go server rebuilt before client checks. Tested regular and site-specific nettle, hidden objectives, duplicate prevention and twelve companion deliveries. The earlier full make test for 82809ded passed.

## December 16 · Which enemy counts?

[The second toll on Mac and Chromium](proofs/expedition-targets-zeNbaNAz/patrol.webp) shows three Copper Thieves needed at this patrol and six across the quest. Tab selected the enemy without moving the hero. The first capture revealed a combat notice covering the count. The new layout leaves room for both and gives cast warnings priority.

The server checks local patrol limits, companion availability and regional hunt species quotas. The indicator disappears when that part is full or tracking is hidden. This covers kill objectives, not chances of finding materials on corpses. No map markers or save fields were added.

Passed go test ./cmd/mill_preview -run '^Test(FixedDifficulty|MixedVeteran|VeteranVale|Focus|Patrol|Quest|Memory|WildHunt|EveryJournalLevel|FixedWorldAcrossLevels|HuntFixedLevel|ValePatrol)' -count=1, go vet ./..., go build ./..., make balance-sim and FIELD_PORT=20875 bash scripts/expedition.command build. Both clients ran against independent copies of a test save.

## December 16 · Choosing a supply on the map

[Mac Metal and Chrome](proofs/expedition-bearings-sNkoslgm/map.webp) show the same objective before and after exploring the iron wedge site. The second Mac checkpoint uses the survey from a later pickup. The journal names the other material even when the site is unknown. The map offers a second shortcut once that ground is explored. [Portrait touch emulation](proofs/expedition-bearings-sNkoslgm/touch.webp) and desktop Chrome each sent only guide:track:aid_alden_5 and guide:track:aid_alden_2. The hero remained stationary and both materials stayed available. These captures use prepared saves.

The atlas test checked discovery and both tracking switches. TestGuideSupplies checked selection, rejection of an unrelated target and preference recovery for all nine gathering routes. TestFellowshipRoutes, TestEveryJournalLevel, TestSaveArchive and TestResumeArchivedStories passed. Also passed FIELD_PORT=20872 bash scripts/expedition.command build, make validate-data, make balance-sim, go vet ./... and go build ./.... The full make test on 0b19a4d8 passed. A new run includes the guide materials and map controls.

## December 16 · Gathering on the guide routes

[Route offers on Mac Metal and Chrome](proofs/expedition-supplies-JZC8S8Ed/routes.webp) show three flax for saving the grain and five iron ore for saving the tools. The lower row shows supplies in Fenn’s and Rook’s homelands on Mac. The nine longer paths require two local materials before one of the existing tasks. The materials belong to the quest and need no gathering profession. Older accepted routes retain the original work and three supplies. The contract bonus stays at one.

[Live clicks in Chrome](proofs/expedition-supplies-JZC8S8Ed/quay.webp) show the ash haft and the iron wedge before and after collection. Each view started from a separate checkpoint positioned beside the supply. The first run sent use:aid_alden_2 and the second sent use:aid_alden_5. Bren initially stood on top of the wood. The guide now moves aside at the work site. The five original meshes share a small pool of instances. The supply itself remains visible when tracking is off.

TestFellowshipRoutes played all 18 choices from fresh solo starts, with real ground movement and local actions. The nine longer paths took 95.9 to 114.9 simulated seconds and the shorter paths took 62.4 to 80.4. TestGuideSupplies placed the player at each site in reverse order, handled fights, interrupted work, saved each pickup, resumed and checked the final task. The archive checks used 14 historical solo saves. The Godot pick, dialogue and journal checks passed, plus make validate-data, make balance-sim, go vet ./..., go build ./... and FIELD_PORT=20866 bash scripts/expedition.command build.

## December 16 · Taking a break from an escort

[Mac Metal and Chrome at 1087 × 843](proofs/expedition-resume-D6PHKIhZ/escort.webp) show Bren’s escort before and after pausing. J → Active keeps the chosen supply, payout and objective visible. Resume quest follows the guide again, even if a local errand was pinned during the break. The roster still provides Leave story. [Two resumed saves](proofs/expedition-resume-D6PHKIhZ/parcel.webp) show Mira at 3/5 with instructions for a new parcel and Alden at 5/5 with the reward still waiting. After clicking Resume quest, the three browser sessions reported lead, retry and claim respectively.

TestFellowshipRoutes checked the pause and resume controls through all 18 routes, including a reload before each pending claim. TestGuidePinResume, TestEveryJournalLevel, TestDetourPin, TestJournal, TestShelf, TestSaveArchive and TestResumeArchivedStories passed using the 14 historical solo files for the archive checks. The journal, quest hosts, bag navigation, satchel comparison and class picker Godot scripts passed, along with go vet ./..., go build ./... and FIELD_PORT=20864 bash scripts/expedition.command build. The earlier make test passed on 6ff63e19. A separate run covers the new journal changes.

## December 16 · Finding the guides

[The Last Dry Boat on Mac and Chrome](proofs/expedition-offers-UaeXLneF/guides.webp) shows the two supplies and the recurring bonus in the journal. At Kit’s quay the player pressed J, selected Bren’s offer and clicked Pin quest. The only action Chrome sent was pin:aid_alden_0. The HUD and map showed northwest at 53 metres. Pinning leaves the hero in place. The guide takes a decision only in person. Finished routes appear under Done. The nine offers have the same escort and timed delivery structure, with different paths and local outcomes.

TestGuidePinResume checked an offer saved with a Vale pin underneath, the resume description and return to camp. TestFellowshipRoutes switched pins and checked the journal before and after all 18 choices. TestEveryJournalLevel checked 86 entries over 15 levels, up from 77 before adding the guides. TestSaveArchive and TestResumeArchivedStories passed on the 14 solo files. The Godot field_journal_test.gd script, FIELD_PORT=20858 bash scripts/expedition.command build, go vet ./... and go build ./... passed. The full make test run started before this change.

## December 16 · Returning to the guide

[Lockhand Bren on Mac and Chrome](proofs/expedition-guides-mbyU0QDL/bren.webp) shows the chosen route, its outcome and the supply earned on future local contracts. The top row has a permanent receipt but no recent history. The lower row simulates an older save with neither record. F opened both conversations at 1087 × 843. Older saves with a matching recent receipt keep the original amount.

TestFellowshipRoutes walked both paths with each of nine guides. It checked the live distance rule before using each site, moved with ground commands and returned to the guide for confirmation. All 18 paths paid once, including after reloading and repeating the reply. These runs took 61.6 to 88.7 seconds of simulation with 29 to 38 inputs, including pauses, retries, saves and repeat visits. They include zero to two encounters. The sealed route through Vara’s homeland avoided combat. The test uses a fresh solo company for each route and does not cover every class.

On codex/old-mill-3d, go test ./cmd/mill_preview -run '^Test(Fellowship|PaidQuest|DetourBakery|DetourCampaign|SaveArchive|ResumeArchivedStories)' -v -count=1 passed with KITHLANDS_SAVE_ARCHIVE pointing to 14 historical solo saves. The archive check found 16 fixed quest levels. All nine local errands passed in the same run, including Kit’s bakery.

## December 16 · Quest directions and keyboard hints

[Bag and class comparisons](proofs/expedition-symbols-Z0rhJiWR/arrows.webp) show the browser upgrade before and after the font fix, then the class panel in Mac Metal and Chrome. [Quest and crafting directions](proofs/expedition-symbols-Z0rhJiWR/directions.webp) cover Trails, Trade orders and the completed quest. The formation button spells out Shift+F. The four missing symbols take 1,008 bytes before import.

At 1087 × 843 the two clients used isolated saves. The symbols, class_picker, bag_navigation, bag_order and credits Godot checks passed. The asset audit covered 401 files. A second font build matched byte for byte. The Go checks for fixed world levels, journal levels, XP and experience passed again.

## December 15 · Patrol armor and party size

Adding Rook to Alden reduced an ordinary level 3 patrol’s heavy hit from 19 to 18 under identical gear. The party calculation subtracted armor twice. TestSoloPatrolArmor now checks solo, duo and trio outcomes, plus guard and level 2 protection. The change only affects unguarded heavy hits from ordinary level 3 and higher enemies. The enemy’s level, damage rating and health stay fixed. No elite or boss formula changed.

[Mac Metal above and Chrome below](proofs/expedition-patrol-MNmX6LCH/guard.webp) show the Mill Bat’s Diving strike followed by Bulwark during the Copper Thief’s Rockfall. Two runs of the same lookout save per client used W to approach. In the second run, pressing 2 during the first warning showed Guard on all three portraits. The lowest observed Alden health went from 36 to 48 on Mac and 36 to 40 in Chrome. Input and capture timing differ. In the repeatable TestReedWatchCombat fixture the idle trio fell from a minimum of 25% to 22% and the active trio retained 67%. The solo results matched.

KITHLANDS_FOUNDER_PRESSURE=1 with TestFounderPressure and TestThirdLevelPressure covered 38 builds. All won the single starter pull. At level 3 every build beat the wolf with active input and lost while idle. The slower slime was survivable idle on all 38, with average minimum health of 43% versus 74% with input.

KITHLANDS_VETERAN_PRESSURE=1 with TestVeteranPressureMatrix ran 108 trials per revision across three seeds and nine boards. Normal cleared 27/27, the old Tempest opening 24/27, current Tempest in column 24/27 and mobile 27/27. Five column trials changed minimum health. No clear flipped. These runs use set gear and formations.

TestPilgrimage on seed 2048 compared two decision cadences before and after the change. The regular profile finished 382 encounters at a minimum of 34% HP in both runs. With slower reactions the party skipped 92 interrupt opportunities before and 97 after, finishing 385 and 384 encounters respectively at a minimum of 46%. The slower runs diverged in timing and enemy pulls. Neither profile recorded a down or wipe. The optional profiles-only replay failed on both revisions. The controller left specials to companions and the Undertow Archivist wiped the party in encounter 245 at 4706.2 simulated seconds in both runs. This comparison does not establish a target wipe rate for human players.

On codex/old-mill-3d, 616 field tests passed and 20 skipped across seven groups. Also passed make validate-data, make balance-sim, go vet ./..., go build ./..., the other server packages, TestSaveArchive and TestResumeArchivedStories. The separate runs used go test -c ./cmd/mill_preview with -test.run for the pressure tests and KITHLANDS_PILGRIMAGE set separately to 2048/profiles, 2048/profiles-relaxed and 2048/profiles-only.

## December 15 · Tess’s awning

For new orders of Cloth for the ferryman, two flax reveal a [one-time recipe at the camp workbench](proofs/expedition-awning-vS6N5cNd/bench.webp). In Mac Metal and Chrome, F opened Here, clicking Craft consumed the flax and J showed the return to Tess. The server holds the finished patch as quest progress. It takes no bag space, teaches no profession and survives reloading. [Tess’s new dialogue and older orders](proofs/expedition-awning-vS6N5cNd/orders.webp) show the two handoff paths. [Chrome turn-in](proofs/expedition-awning-vS6N5cNd/paid.webp) paid a cloak, 18 gold and 15 XP at level 1. A roof for the crossing remained optional.

On codex/old-mill-3d the field suite passed 616 tests with 20 skips. TestValePatch covered purchased and stored materials, too little flax, duplicate requests, remote actions, persistence and spending materials exactly once. TestValePreparedDelivery covered earlier orders and TestFerryPassage checked the follow-up. After adjusting the handoff copy, go test ./cmd/mill_preview -run '^Test(Vale|Ferry|Village|Quest|Wick)' -count=1 -v, make validate-data, make balance-sim, go vet ./..., go build ./..., other server packages, TestSaveArchive and TestResumeArchivedStories passed. KITHLANDS_PILGRIMAGE=2048/profiles go test ./cmd/mill_preview -timeout 25m -run '^TestPilgrimage$' -count=1 -v completed all nine origins, the Vale quest book, the roads, contracts and return voyages. The party survived 382 encounters with no downs, no wipes and a minimum of 34% HP. This run used optimal interrupts, so it does not establish difficulty for a new player.

## December 15 · Homeland rewards

[Kit’s bread run](proofs/expedition-wages-fjYSmDXP/aldenOffer.webp) takes 37 commands, nearly twice the next highest count. Its 24 XP already covers the first level, so Kit pays eight more gold. [Mira’s garden](proofs/expedition-wages-fjYSmDXP/miraOffer.webp) asks for three observations and three brush choices. Raising the reward from 13 to 20 XP brings a known route from 11 to 17 XP per minute, close to the 18 XP per minute from Vara’s mirrors. [Inne and Linn](proofs/expedition-wages-fjYSmDXP/water.webp) pay more for a long return trip and multiple refills.

| Host | Base XP | Gold | Materials at base value | Gold plus materials |
| --- | ---: | ---: | ---: | ---: |
| Kit | 24 | 14 to 22 | 8 | 30 |
| Evre | 18 | 18 | 20 | 38 |
| Lume | 13 to 20 | 13 to 16 | 14 | 30 |
| Nell | 15 | 15 | 14 | 29 |
| Tal | 16 | 16 | 6 plus 2–4 for seeds | 24–26 |
| Inne | 17 to 19 | 17 to 20 | 8 | 28 |
| Io | 18 | 18 | 18 | 36 |
| Linn | 15 to 18 | 15 to 18 | 10 | 28 |
| Vael | 16 | 16 | 4 plus 2–4 for seeds | 22–24 |

The comparison uses the route measurements below and base material values. Merchant bids vary. The shorter surveys also let the player choose a seed by leaving one site alone. Each errand adds a choice of two uncommon level 1 pieces. The table excludes that common gear value. No payout depends on the time taken, number of inputs or distance walked.

TestFourPayouts used a temporary Go overlay with twelve pre-change saves across four errands. Each had an offer, a paid receipt and a copy with only the older quest markers. Checks covered journal and host amounts and rejected a second claim. Compare [Mira’s recorded payment](proofs/expedition-wages-fjYSmDXP/miraPaid.webp) and [Kit’s older completion markers](proofs/expedition-wages-fjYSmDXP/aldenOld.webp) on Mac and Chrome.

On codex/old-mill-3d, 615 field tests passed and 20 skipped. After adding checks against actual balances, go test ./cmd/mill_preview -run '^TestDetour(Campaign|Founders|HistoricalRewards)$' -v -count=1 passed for all nine routes, 38 starts and four historical payouts. Also passed make validate-data, make balance-sim, go vet ./..., go build ./..., the remaining Go packages, TestSaveArchive and TestResumeArchivedStories.

## December 15 · Remembering the divers’ call

[The journal on Mac and Chrome](proofs/expedition-sequence-h0lz0o14/journal.webp) shows Nell’s brake and cage, and Inne’s repeated low note. In each capture a saved attempt resumed at the station, F performed one step and J opened the journal. The first browser pass showed broken arrows. The final pass uses middle dots and fits each clue at 1087 × 843. TestDetourSequenceRecord reloads both attempts, checks the journal and host, then breaks the sequence and verifies the record clears.

For current payouts see [both starter rewards](#december-17--both-starter-rewards). TestDetourCampaign took each local errand from acceptance through one reload and a return to the host. TestDetourFounders repeated the routes across all 38 race and class choices. These times count 100 ms server ticks on a known route, excluding reading and puzzle solving. Inputs include movement commands. Base XP and gold exclude equipment, materials and seeds.

| Errand | Seconds | Inputs | Metres | XP | Gold |
| --- | ---: | ---: | ---: | ---: | ---: |
| The last bread boat | 106.8 | 37 | 288.0 | 24 | 14 |
| Breath of the caldera | 72.7 | 15 | 260.0 | 18 | 18 |
| A garden after dark | 70.0 | 20 | 207.8 | 13 | 13 |
| Under the counting house | 51.0 | 13 | 195.9 | 15 | 15 |
| The wind census | 58.2 | 16 | 175.2 | 16 | 16 |
| Names in the glass | 76.3 | 15 | 299.8 | 17 | 17 |
| The second sunrise | 59.9 | 11 | 235.6 | 18 | 18 |
| A gift for the sleepers | 69.9 | 15 | 239.5 | 15 | 15 |
| On both sides of the tide | 47.3 | 13 | 157.1 | 16 | 16 |

On codex/old-mill-3d the field suite ran in seven groups with 614 passing and 20 skipped. After revising the separator and clues, go test ./cmd/mill_preview -run '^TestDetour' -count=1 -v passed along with make validate-data, make balance-sim, go vet ./..., go build ./..., the other Go packages, TestSaveArchive and TestResumeArchivedStories.

## December 15 · Returning to Lantern Descent

The patrol attacked within a tenth of a second at both quarry arrivals. [Compare the original pursuit with the new landing](proofs/expedition-landing-KTxPiJOx/descent.webp). On Mac Metal and Chrome, a level 1 solo hero left the vault, a level 6 trio returned from the belfry and a level 10 trio surfaced during a rescue. Each used F once and opened the journal with J outside combat. TestDungeonReturnSafety checks 30 seconds of idle time, a route home and renewed danger at the gate. TestNinthLockCrews covers reentry.

On codex/old-mill-3d, make validate-data, make balance-sim, go vet ./..., go build ./..., the other server packages and archived save checks passed. The field suite ran in seven groups with 613 passing and 20 skipped. FIELD_PORT=20823 bash scripts/expedition.command built the preview.

## December 15 · Finding the person who pays

[Across the Far Roads](proofs/expedition-handoff-XEvfhwL9/roads.webp), the journal keeps Tavi’s name while the tracker points to Hartwood, then Candlefen. A native capture initially labeled the passage with Tavi’s name. The world marker now identifies the passage. [Elin and the ferry](proofs/expedition-handoff-XEvfhwL9/contacts.webp) show the final contact beside the route out of the vault and after a ferry crossing. Senn’s final dock report now counts as a ready turn-in. Delivery entries retain their material and quantity.

TestFarRoadsTurnInWaypoints followed the outbound passages to Sunwash and the way back to Candlefen. The field suite passed 612 tests with 20 skips. Data validation, balance simulation, vet, build, the other server packages, archived journeys and Godot host, sheet, journal and road tests passed. Inspected native and Chrome captures in prepared saves. In three browser runs, J and Escape left the party still. F sent one use action at each of the Hartwood passage, the Vale ferry and the vault exit. The vault exit put the staged level-one hero in sight of a level-five Copper Thief. The tracker changed to Elin, and combat prevented reopening the journal in that last capture. Review arrival safety separately.

## December 15 · What Elin actually paid

[Mac and Chrome journal pages](proofs/expedition-receipts-cwYkDpl5/earnings.webp) show a level-15 hero revisiting two level-one quests with an empty recent list and no remaining equipment. The Night Watch retains 16 XP, 12 gold and its named gauntlets. The next unclaimed offer shows 4 XP. Reading both chapters and the next offer in Chrome sent no actions and left the party in place.

The first native view repeated the old patrol instructions and pushed the equipment below the fold. Completed Vale and companion rows now skip directions, and the receipt comes before the ending. The save keeps one payout per completed journal quest alongside eight recent payouts. Legacy saves recover matching receipts where available. Missing records do not turn into current-level estimates.

The field suite passed 610 tests with 20 skips before the final layout change. Afterward 29 focused journal, receipt, Vale and companion tests passed. Rechecked 14 historical saves, archived origin journeys, nine errand hosts and receipts after eviction. Godot journal, host picking, quest sheet and road tests passed, as did Go vet, build, the other server packages, data validation and balance simulation.

## December 15 · Mixed parties and returning patrols

On [Mac and Chrome](proofs/expedition-training-Eq8w2aIN/target.webp) F2 moved control from level-14 Alden to level-10 Rook during an isolated tier-two contract. The target stayed level eight and its level badge changed from gray to yellow. In a [second Chrome fight](proofs/expedition-training-Eq8w2aIN/kill.webp), Rook and Mira gained eight training each. Alden and the company stayed at 3,920 XP. Rest follows the individual. Shared kill credit uses company level and at most one matching bonus. Quest turn-ins retain their shared reward.

Returning to an origin no longer increases ordinary patrol damage. The first check also reduced damage for contract waves using the same IDs. TestVeteranWipeMetrics caught this. The correction excludes contracts and hunts and passed three consecutive wipe checks. All nine rare hunts now show the quarry’s level through reload and restore the visit level afterward.

The field suite passed 608 tests with 20 skips. TestVeteranCatchUpLimit separately checked 20 combinations of training gap and target level. Six combat and progression tests passed with the race detector. Data validation, balance simulation, Go vet and build, the other server packages, 14 historical saves and archived origin runs passed. Godot target, patrol portrait and journal checks passed. The mixed-party captures used a staged encounter. Full route acceptance remains open.

## December 15 · A working bread quay

Kit’s tracker follows the current batch and names the destination when the basket is ready. The mill turns, flour falls into the sack and the oven lights up during work. Tested interrupted batches, saved supplies, three deliveries and the return to Kit. The preview suite passed 606 tests with 20 skips. Data validation, balance simulation, archived saves and 5,846 rig checks passed. Inspected [native work poses](proofs/expedition-quay-1JFMSvOL/work.webp) and [browser play](proofs/expedition-quay-1JFMSvOL/bread.webp) with isolated level-one saves positioned at each station. Browser clicks on wheat, mill and oven and F at Gull each sent one action without moving the hero. These checks cover individual interactions, not a fresh run across every homeland.

## December 15 · Kingfisher Bridge

[The names we carried](proofs/expedition-river-DD8FtwNq/elin.webp) asks new parties to invite the households and miners, then light their paper boats on the bridge. Two witnesses remain sufficient on already accepted saves. TestHomecomingCeremony checks early use, remote tracking, both save boundaries, guest arrival and departure, the seven persistent lights and one local payout. TestNinthLockParty and the seed 2048 Grand campaign walked from the last witness to the ceremony. The campaign reached level 15 and reloaded at 45 checkpoints.

[Chrome and Mac](proofs/expedition-river-DD8FtwNq/river.webp) show the same eddy from opposite sides. The ferry covered several boats in the first render. The shorter orbit keeps the folded hulls between bridge and ferry. Some lights can still be behind a railing or a companion depending on camera angle. Separate prepared saves checked the initial offer, the F key on Mac, clicking Light boats in Chrome, reloading after the lighting and claiming the ring. The browser sent only use:river_lights at the bridge. No camera movement or travel is scripted.

## December 15 · Three riverbanks

[Tor’s new order](proofs/expedition-sunwash-2XhHjU5x/light.webp) needs one tip from each of three Sunwash banks. At level 10 with auto-loot disabled, the Herbalism party walked 480 metres and fought eight encounters. The company without a gathering profession walked 489 metres, fought nine encounters and looted each wolf. Both returned to Tor. On the first walk the clay basin plant was beyond the navigable ground. Moving it two metres west made both routes pass.

[Browser loot and Mac gathering](proofs/expedition-sunwash-2XhHjU5x/river.webp) show the journal changing banks after a single item pickup and switching to the return route at 3/3. The screen checks used prepared saves. TestWickEarlyHunt checks the respawn hint after an early kill and reopens the save with a fresh tip still on the ground. TestWickHarvest combines gathering and salvage, revisits a bank and checks the bag after turn-in. TestWickLegacyOrder preserves accepted one-nettle jobs. TestHomecomingWick walks both routes with explicit profession choices. The level 13 campaign reached Paper boats in 288 seconds from the Iron Steward, compared with 166 seconds when the party could use stored materials.

## December 15 · From the Belfry to the Quarry

[Elin and the lift](proofs/expedition-lock-liiFkbKd/lift.webp) show a fixed level 7 quest leading to level 8 work. A short company can review the rescue and see its missing roles. Three heroes must accept in person and choose when to ride. The [Classic leveling guide](https://www.wowhead.com/classic/guide/classic-wow-leveling) informed the regional progression and the [VMaNGOS XP reference](https://vmangos.github.io/wiki/XP-and-Leveling/) informed the relative rewards. Kithlands uses its own level range and XP budget.

[At the dock](proofs/expedition-lock-liiFkbKd/dock.webp), the Mac preview names the leader’s gear and the receipt shows the rolled item. In Chromium, clicking Senn sent use:amber_lock_dock. Completing the rescue sent reply:lock:claim. Tracking Linn sent reply:track:manifest. All three boats remained visible. The party had to walk to the lift and ride up. TestNinthDockCompass checks the exit, the restored pin, duplicate claims and the change of destination. These screen checks used isolated saves at the handoffs. The full route audit remains open.

## December 15 · Choosing a road

[Tor’s offers](proofs/expedition-leads-qKr8HYxr/difficulty.webp) put the nettle job first for a new hero and the watch chests first at level 5. The lower pair shows a pinned level 6 offer at level 1 on Mac and in Chrome. Both the offer and the journal warn about difficult work. Levels and rewards follow the existing rules.

[Elin and Tavi](proofs/expedition-leads-qKr8HYxr/routes.webp) show optional leads. Completing Night Watch at level 2 suggests Tess and leaves two other offers in the journal. All four Far Roads districts now pair their local story with the hunt in either direction. Screen checks used prepared saves. Chrome sent separate completion and tracking commands, with no travel or acceptance. TestQuestTopicPriority, TestWatchFollowupPriority and TestWildLead exercise the ordering, turn-ins, pins and all eight wilderness directions.

The native district run exposed 20 script errors when the renderer treated search areas as objects. The corrected scene and host test skip scenery placement for search areas. Both source and browser packs passed the 16 landmark and 32 mesh checks. The field suite passed 599 tests with 20 optional skips. After revising Elin’s closing line, the targeted tests, shared data validation and balance simulation passed again. Go vet, build, non-field tests, save archives, Godot sheet, journal and host checks passed. The served pack, executable and shared files matched the staged build.

## December 15 · Work after early exploration

[Mac at Dawn and Elm, Chrome at the Reliquary](proofs/expedition-revisit-5cwbhFga/inspections.webp). Players who ring a bell before accepting Linn’s job must now strike both with her tuning fork. A restored Amber Court offers three sap samples in place of the switch puzzle. Tor’s watch quest accepts three distinct chests, including inspections of emptied chests. These visits leave the gates open and never pay treasure twice. Three completed but unclaimed fixtures written with server code from 64499130 still paid once. TestRevisitSolvedSites and TestWatchChestInspections cover early visits, reverse order, reloads, range and partial credit.

[Water on credit](proofs/expedition-revisit-5cwbhFga/ingredients.webp) shows the tracked merchant fallback for a leader without Herbalism. With one sage already packed, Chrome selected sage at Bram’s, confirmed two purchases and pointed back to Tess with three sage and nine gold left. TestCompanionSupplyDirections checked available alternatives across the companion deliveries. Shop selection changes no inventory on its own.

Screen checks used prepared saves. The final field suite passed 596 tests with 20 optional skips. The separate seed 2048 grand pilgrimage passed 45 checkpoints before the last animation and shop refinements. Archived saves, data checks, balance simulation, Go vet, build, non-field tests and the journal, quest host, quest sheet, inspection, trade and satchel checks passed. The local preview matched the final export and shared data.

## December 15 · Tess and the river ferry

[Closed ferry and turn-in on Mac, outbound crossing in Chrome](proofs/expedition-ferry-8nmbBez7/passage.webp). The level 4 follow-up to Tess’s flax delivery requires two level 4 Mill Bats at Ferry Landing and two level 5 Mill Bats in Briarwild. The offer, journal and receipt include free passage. Turn-in repairs both boats and leaves the party beside Tess. Click the boat or press F at the bank for an instant crossing. Screen checks used prepared saves. Chrome registered a click each way and returned to Wheelhouse Landing.

TestFerryPassage checks pre-acceptance kills, partial quotas, in-person turn-in, reload, duplicate payment, range and combat. TestEveryJournalLevel covers 77 entries at each of 15 hero levels. Both field campaigns completed. The final field run passed 592 tests with 20 optional skips. The seed 2048 grand pilgrimage completed all three voyages and 45 save checkpoints during development, before the final reward label and direct command guard. The final build passed archived save checks, Go vet and build, non-field tests, data validation, balance simulation and the Godot journal checks. The served web pack, executable and shared data matched the staged export.

## December 15 · Leave camp when ready

[Crownwater Rescue on Mac and Second Tide in Chrome](proofs/expedition-departure-k0lg3MCy/rescue.webp) show acceptance, cancellation, a second acceptance and departure from prepared camp saves. [The Journal on Mac](proofs/expedition-departure-k0lg3MCy/journal.webp) shows the voyage under Offers and then Active. The first Mac check caught Pin quest replacing Cancel trip. The journal test now protects that second button.

TestFrontierBooking and TestFrontierResumeWithoutBooking cover eligibility, commands from outside camp, pending saves, stale actions and earlier checkpoints. The field suite passed 591 tests with 20 optional skips. A separate seed 2048 grand pilgrimage completed the rescue, three voyages and 45 save checkpoints. Fourteen older solo saves loaded and nine distinct archived starts returned to camp. Go vet, build, non-field packages, balance simulation and the journal checks passed. The served executable, shared files and web pack matched the staged build.

## December 15 · Return to your guide

[Rook chooses a route in Ashfall Orchard](proofs/expedition-guides-KbDpFpME/choice.webp). [Bren on Mac and Sela in Chrome](proofs/expedition-guides-KbDpFpME/rewards.webp) show the final offer, dismissal without payment and confirmation. Screen checks used prepared saves. All nine guides now pay a base 8 XP at quest level one, 12 gold and three supplies after confirmation. The final stop pauses the timer. Saving or pausing there leaves the payment available.

TestFellowshipRoutes walked both routes in each homeland from solo spawn. The test saved and reloaded during delivery, before payment and after payment. It checked remote and duplicate replies, the displayed reward and later supply access. Three prepared completions saved with the previous Go code at 2d53c69b retained the contract supply and could not be paid again. TestSaveArchive also loaded 14 older solo saves. The field suite passed 589 tests with 20 optional skips. Go vet, build, non-field packages, data validation, balance simulation and the dialogue checks passed. Port 19728 served the verified build.

## December 15 · Experience from contract fights

[Mac and Chrome at the sluice](proofs/expedition-contract-xp-9aogRSzu/rested.webp) show a prepared level-six party fighting a level-six Mill Bat. The first kill raised XP from 350 to 374 including 12 rested points. TestContractKillExperience covers eighteen combinations of company level, contract tier and opponent. Four gray cases awarded zero and preserved the reserve. Fourteen others now pay kill XP independently of the resident’s reward. The [vanilla level factors](https://vmangos.github.io/wiki/XP-and-Leveling/) apply to Kithlands’ own base amounts.

The field suite passed 589 tests with 20 optional skips. Separate TestCareerOrigins runs completed all 38 career starts from empty creation through saving and restoring at camp. The grand campaign on seed 2048 passed all three voyages and 45 save checkpoints. Black Flood ended at level 15 with 5,789 XP compared with 5,567 in the preceding run. Both runs had a single down by then. Go vet, build, other server packages and balance simulation passed. The live preview matched the tested executable, web pack and shared files.

## December 15 · Offers at the first clue

[Mac](proofs/expedition-openings-vFvPQGdj/native.webp) shows Rook, Brin and Fenn. [Chrome](proofs/expedition-openings-vFvPQGdj/browser.webp) shows Mira, Kest, Oren and Sol. Each prepared hero inspected the clue, dismissed the offer, reopened it and accepted. The first Chrome run for Kest sent Enter too soon. The rerun waited for the sheet to render and confirmed one acceptance.

TestStarterInspection checks all nine heroes for explicit acceptance, including wrong replies and duplicate commands. TestFieldFirstStoryAuto completed all nine stories. TestSaveArchive loaded 14 historical saves. The full field suite passed 588 tests with 20 optional skips. The Godot journal check covers Inspect for the jar and Talk to Kit for the baker. Go vet, build, non-field packages, data validation and balance simulation passed.

## December 15 · A contract at camp

[Mac and Chrome at Kingfisher Camp](proofs/expedition-depart-ZK9U12xl/contract.webp) show the offer, acceptance, cancellation and later departure for The cracked sluice. Both used a prepared level-six trio. Browser requests confirmed that the first three actions left the party in camp. Depart loaded Kingfisher Weir.

TestContractDeparture covers all nine bookings, save and reload, remote departure and stale replies. TestOneContractBooking checks an unfinished origin and replacing a cancelled contract. The seven groups passed 588 field tests with 20 optional skips. The level and accepted tile assertions passed separately after the visual check. Go vet, build, balance simulation and the Godot journal, bag and quest sheet tests passed.

## December 15 · Saltwind landing

The [first rescue](proofs/expedition-tide-HYoS3hZx/beacon.webp) and [return voyages](proofs/expedition-tide-HYoS3hZx/rings.webp) now wait for a claim before sending the party home. The Mac run selected Pearl of Return on Second Tide. Chrome selected it in a different row on High Water. [Black Flood in portrait Chrome](proofs/expedition-tide-HYoS3hZx/touch.webp) used simulated taps for Sunken Star. These screen checks began at the final station with prepared saves.

TestFrontierClaim checks pending saves, combat, distance, duplicate replies and previewed gear against the award. The seven field test groups passed 586 cases with 20 optional skips. The separate grand pilgrimage driver completed three return voyages and 45 save checkpoints. Go vet, build, other server packages, data validation, balance simulation and the Godot quest sheet, dialogue and bag checks passed. The local preview on port 19728 matched the tested pack, server and shared files.

## December 15 · Returning to the contract giver

[Kingfisher Weir on Mac and Ashfall Orchard in Chrome](proofs/expedition-contracts-dmRgIaHI/return.webp) show the resident, reward and payment. [Briarwell Garden on portrait Chrome](proofs/expedition-contracts-dmRgIaHI/touch.webp) uses taps for both dialogue and claim. [Sol’s gate](proofs/expedition-contracts-dmRgIaHI/gate.webp) points back to the speaker when a reward is pending. These screen checks start from prepared saves at the end of the contract.

[The High Pines tracker check](proofs/expedition-contracts-dmRgIaHI/tracker.webp) starts at the final objective in a prepared save. Clicking the tracker opened the map without moving the leader or creating a path. A separate movement command brought the trio to Roost mother Sen. Closing and reopening the dialogue left the reward available. The seed 2048 grand campaign passed all three contract tiers with 45 saves throughout the journey.

TestContractTurnIn covers nine residents, three tiers, saved progress, explicit abandonment, remote and repeated claims, XP and equipment. TestLootChampionReturnsToCamp checks champion drops at the fight and carries unclaimed loot to camp. TestGuardianSwaps and TestResonanceTactics now require the party to return before checking the clear count.

## December 15 · Senn’s rescue

[Mac and Chrome](proofs/expedition-lift-oKZczAGZ/lift.webp) show the level-eight offer, the accepted quest at the surface and the arrival at the Pilot House. [Portrait Chrome](proofs/expedition-lift-oKZczAGZ/touch.webp) also shows the declined state. TestNinthLockOffer covers the reward preview, remote and repeated replies, saving at the surface and re-entry. TestNinthLockParty covers ordinary and regrouped rescues.

The standard campaign on seed 2048 passed with 20 saves. The extended route reached the Iron Steward at level 13, returned to Senn and finished Paper boats. These runs use a test driver. The manual control checks above use a prepared trio at the lift.

The journal sweep now accepts the underlying orders in the test setup so it can check remote interactions at shared workstations, gathering spots and chests. The server compares the action with current journal directions before it allows a remote approach. TestEveryJournalLevel still verifies 76 level and XP previews over 15 levels.

## December 15 · Fixed quest levels and XP previews

TestEveryJournalLevel checks 76 journal entries across all 15 hero levels, including both branches of each companion story. It sets prerequisites directly so that every entry appears. It compares each level and XP preview with the authored reward and the XP curve. TestFixedWorldAcrossLevels checks 178 patrols for changes in level, health and power. The [vanilla XP formulas](https://github.com/vmangos/wiki/blob/master/docs/XP-and-Leveling.md) and [quest XP reference](https://warcraft.wiki.gg/wiki/Exp) describe the relative rewards. Kithlands keeps its own base amounts and rounds to whole XP. Walking each route and judging its objectives remain separate checks.

## December 15 · Underleaf springs

[Watering and refilling](proofs/expedition-springs-BzAa4dHP/springs.webp) show the alder on Mac and the hazel in Chrome. The first cup comes from Linn. After each watering, choose a working spring to refill at. Turning in the level-one errand opens [three herb patches](proofs/expedition-springs-BzAa4dHP/herbs.webp) for trained herbalists. The images show Moonblossom on Mac and Rusted fern in Chrome. Existing progress determines which springs flow.

TestDetourRootSprings checks interrupted refills, saved progress and herb availability. TestRecipeGuide and TestFieldGathering cover the new plants. TestSaveArchive loaded 14 historical saves. The native and packed outpost checks covered nine outposts, 27 devices and all eight lighting states.

## December 15 · Lume’s pollen brush

[Sunset on Metal and Midnight in Chrome](proofs/expedition-garden-SrNrVw7F/blooms.webp) show inspection, a failed stroke with a hint, and moths after collection. [Dawn in Chrome touch emulation](proofs/expedition-garden-SrNrVw7F/dawn.webp) shows tapping through the last flower and the return to Lume. These captures use staged saves. On the server, TestDetourFounders starts from character creation, walks the routes, reloads after the first objective and returns for payment. Its driver knows the puzzle answers. It does not test how quickly a new player understands them.

The field suite passed 579 tests with 20 optional skips before the tracker change. The focused run covered unfinished blooms, leaving and resuming, wrong and stale replies, interrupted collection, all starting careers and the nine existing campaign paths. Fourteen historical saves with errand data resumed. Shared validation, balance simulation, Go vet, build and other packages passed. Godot’s quest sheet and native and streamed outpost tests passed. Verified the local server executable, web pack and shared files against the tested build.

## December 15 · Survey lights and wind ribbons

[Metal on the left and Chrome on the right](proofs/expedition-lamps-8DLXbGul/signals.webp) show the Gate of the Heron at night and Kite tooth in rain before and after the second interaction. The lamp housing stays mounted when dark. Its lit panes cast light on nearby surfaces, with a separate projection over the path. The ribbon attaches to the rotating vane. Both effects follow the server’s saved station bits. The browser shows less spill on the stone than Metal.

Ran scripts/field_outpost_test.gd against local geometry and the exported web packs. All 27 mechanisms passed across eight masks. Started from staged saves, used F twice at each site on both platforms, then reopened both native saves and checked all three sites per save, including distant ones. Reopened the night save in Chrome. Verified the live pack, executable and shared files against the tested export.

## December 15 · The unmarked peak and the dark shore

[Survey offers, second-site previews and receipts](proofs/expedition-survey-yUHj67Q8/refuges.webp) from staged saves on Metal and Chrome. The journal lists the remaining seed choices. The tracker opens explored stations until two are marked, then points back to the host. Prior completed surveys stay closed.

The field suite passed 578 tests with 20 optional skips. Shared data validation, balance simulation, Go vet, build and other packages passed. After the final preview change, reran Godot quest_sheet_test.gd, Go vet and the detour, linked station, career gear, fixed world and quest slot tests. TestDetourSurveyRefuges covers six outcomes, reloads around payout, duplicate claims, historical receipts and planting at the required Farming level.

## December 15 · Homeland equipment choices

[Inne on Metal and Kit in Chrome](proofs/expedition-prize-Yd8tsI4b/prize.webp) and [Io in touch emulation](proofs/expedition-prize-Yd8tsI4b/touch.webp) show selection and confirmation from staged turn-in saves. Only confirmation pays. Each errand offers two fixed slots and affixes for the current leader. Already completed errands stay closed. The journal retains the selected slot after the detailed receipt leaves recent history.

The field suite passed 577 tests with 20 optional skips before the receipt layout change. Afterward the focused run covered TestDetour, TestLinkedStationRecovery, TestFixed, TestVeteranValeRewards, TestCareerRewards, TestErrandGearAcrossCareers, TestQuestRewardSlots and TestFieldLootDistribution. TestFixedWorldAcrossLevels checked 178 patrols and 12 journal entries across all 15 levels. TestSaveArchive resumed 14 older files containing homeland errand data. Godot’s quest_sheet_test.gd, shared data validation, balance simulation, Go vet, build and other Go packages passed.

## December 15 · The mine cart and the second sunrise

[Mirror Sound on Metal and Chrome](proofs/expedition-clockwork-TUZOJhso/mirrors.webp) shows the dark and lit faces of the Morning mirror. Its sky is procedural, with a view-dependent ridge, hour-dependent sun and a warm light on nearby snow. The glass chord plays one note per shining mirror. [Brin’s mine](proofs/expedition-clockwork-TUZOJhso/mine.webp) shows the brake and cage on Metal and the final catch in Chrome. The cable pays out as the cage drops, the wheels roll with the cart, and Nell’s lunchbox hangs from the rim. The ratchet slows on a reset.

I used isolated saves beside the controls and pressed F. The station checks covered 27 mechanisms and all eight light patterns in native assets and streamed packs. Mine, mirror, station audio and full mixer tests passed. The Effects bus peaked at 0.389 for the glass chord and 0.274 for the cart in the dummy mixer. This measures routing and levels, not speaker playback. The Brotli pack grew from 10,650,663 to 10,661,043 bytes.

## December 15 · Hunting grounds on the Far Roads

[Chrome at Sootscar](proofs/expedition-stations-eqpGWPHX/grounds.webp) shows a level-six hero with the Cinder Ooze quota met and both Flue Thief patrols down. The local timer changes while the ground stays fixed. The test used a staged save with a 45-second wait. Twenty search areas now cover the four districts. Each hunt points to a relevant ground and moves on when a quota fills. These markers do not follow individual creatures.

The field suite passed 576 tests with 20 optional skips. The final targeted run included TestWildHuntingGrounds, TestWildHuntingGroundValidation, TestWildSupplyRecovery, TestQuestSiteReach, TestFixedWorldAcrossLevels and the detour tests. Shared data validation, the balance simulator, Go vet, build and other server packages passed.

## December 15 · Clues for four homeland puzzles

[Vara on Metal and Fenn in Chrome](proofs/expedition-stations-eqpGWPHX/stations.webp) compare explored and unexplored paths. The tracker, journal and atlas no longer identify the correct next station. Ask the speaker for one move. The reply changes neither position nor puzzle progress. Vara’s mirrors now affect their neighbors differently from Rook’s vents. Every saved combination remains solvable.

TestDetourCampaign walked all nine errands with a reload. TestLinkedStationRecovery checked every starting mask for both puzzles. TestDetourHostConversation checked hints and turn-ins. The atlas, journal and quest sheet Godot tests passed.

## December 15 · Historical quest levels

TestSaveArchive loaded, saved, played and resumed 856 historical expeditions on temporary copies. The 46 distinct journal quests represented in those saves each retained one level across the archive. The check now fails on a missing, out-of-range or inconsistent level. TestCareerOrigins and TestRecruitAcrossCareers both passed all 38 paths after the XP correction.

## December 15 · Recruitment rewards

[Vara’s veteran offer in Chrome](proofs/expedition-opening-CGsNXewa/veteran.webp) shows 1 XP and 10 gold for a level 11 company, even though Vara starts at level one. Opening, homecoming and payment now use the same company calculation. TestVeteranOpeningReward, TestVeteranOriginReceipt, TestStarterInspection, TestOriginHomecomingRequiresLocalConfirmation, TestFixedDifficultyExperience and TestFixedWorldAcrossLevels passed. The [vanilla XP tables](https://vmangos.github.io/wiki/XP-and-Leveling/) informed the percentages. Company XP and the 15-level curve remain specific to Kithlands.

## December 15 · Choosing the first quest

[Alden on Metal and Vara in Chrome](proofs/expedition-opening-CGsNXewa/first.webp) show both opening offers. Selecting the nearby tracker, closing with Escape and reopening with F left each story at zero. Accepting advanced one step without moving. Kit’s bakery remains separate. The other seven founders begin with an inspection.

The field suite passed 573 tests with 20 optional skips. TestCareerOrigins finished 38 fresh founder paths. TestResumeArchivedStories resumed 64 checkpoints. TestPilgrimage with 2048/grand reached level 15 with 45 saves. TestFixedWorldAcrossLevels checked 178 patrols and 12 initial journal entries at every level. The quest sheet, journal, atlas, 13 resident checks, shared data validation, balance simulation, Go vet, build and other server packages passed.

## December 15 · Discuss the selected quest

[The Night Watch on Mac and Chrome](proofs/expedition-talk-zafssBMJ/topic.webp) shows the new question mark, journal and conversation. The browser sent talk:watch twice, once from each control, and paid only on reply:complete:watch. [Elin on portrait touch](proofs/expedition-talk-zafssBMJ/touch.webp) opened the selected offer with talk:letter and no other action. The field suite passed 573 tests with 20 optional skips. The journal, atlas, quest sheet and 13 resident checks passed. The fresh Alden story still needs an explicit opening conversation.

## December 15 · Patrol routes and reinforcements

Brin’s Air below now visits Starfall Cut and Barrow Ridge. Oren’s A silent spring visits Silver Saddle and Black Fen. Both quests are level five. The tracker points to the closer unfinished site. [Copper turn on Mac and Chrome](proofs/expedition-patrols-FftKPe8x/relief.webp) shows the countdown at 1/6 and the previous loot still on the ground when the next thief attacks.

The ordinary campaign reached the Vale patrol checkpoint in 1,538 simulated seconds and 4,930 metres before these changes. Choosing nearby targets alone took 1,830 seconds and 3,502 metres. With nine seconds between required opponents it took 1,268 seconds and 3,508 metres. The last kill at each site retains its normal timer. TestPilgrimage on 2048/grand finished all three return voyages in 117,266 simulation ticks with 45 saves.

The archive contained no Brin or Oren second-chapter saves. A temporary test used the previous quest definitions and each hero’s completed origin to create 32 saves covering every pair of site counts from zero to three. All resumed, preserved both counts and paid once after the remaining work. TestSaveArchive passed on the same copies.

The first TestPatrolRelief check attempted to hit a returning enemy one simulation tick too soon. After correcting the test, all 83 tests in that group were rerun. Combined results covered all 592 named tests with 572 passes and 20 opt-in skips. The other Go packages, vet, build, make validate-data and make balance-sim passed.

## December 15 · Quest equipment and Sunwash nettle

[The Night Watch on Mac and Chrome](proofs/expedition-rewards-WS5wUPDY/gloves.webp) shows Elin offering uncommon gauntlets and handing over the same piece with a rolled bonus. Each of 32 equipment quests has a slot in field_economy.json. Class and armor proficiency determine the base piece. The journal shows the slot and rarity, the conversation shows the item and the receipt includes its bonus. Council and contract prizes also keep their assigned rarity.

TestCareerRewards checked all 32 slots for each of 38 careers with level-one test items. TestQuestRewardSlots exercised leader and companion targeting. TestHomecomingWick reached the level-eight Sunwash nettle from empty inventory by gathering and by wolf loot. Both routes encountered eight groups. The Grand party already had nettle and used it.

The field suite passed 571 tests with 20 optional skips. The Grand campaign and both boss retries passed. The final journal labels and reward icons were checked separately with the Vale, Sunwash, wilderness, crossing and Ninth Lock tests. The 188 affected historical saves passed TestSaveArchive. Other Go packages, vet, build, make validate-data and make balance-sim passed.

## December 15 · The missing names

[Old Tor on Mac and Chrome](proofs/expedition-roll-AJHOXuWQ/tor.webp) records Ned’s name at 1/2 and sends the party to Tess. The final roll call brings the families and quarry shift to the bridge. Each response requires a conversation in person. Older accepted roll calls remain ready. Both TestNinthLockParty routes passed the save, reload and duplicate checks. The Grand expedition reached seven boats using normal inputs and finished all three return voyages. The run covered 122,630 simulation ticks and 45 saves. Reproduce from server with `KITHLANDS_PILGRIMAGE=2048/grand go test ./cmd/mill_preview -run '^TestPilgrimage$' -v -count=1`.

TestFixedWorldAcrossLevels compared 178 patrols and 12 journal entries through all 15 levels and a reload. TestSaveArchive resumed all 188 historical snapshots containing the affected quests. The field suite passed 568 tests with 20 optional skips before adding the level comparison, which passed separately. Other Go packages, go vet, go build, make validate-data and make balance-sim passed.

## December 15 · Dungeon hunt credit

[Elin before and after acceptance on Mac and Chrome](proofs/expedition-hunts-tY5OMq8M/queen.webp) shows a previous Queen victory and a new 0/1 hunt. The Queen and Vesper return immediately if already defeated when the hunt starts. Older accepted hunts keep their credit. TestBossHuntCredit and TestVaultRewardDirections passed, including reloads and both orders of the bell and Queen objectives. The campaign drivers now return to the quest giver before beginning each boss hunt.

## December 15 · Companion deliveries without a gathering trade

Twelve companion deliveries support a second route. Bring the companion, accept the job, then fight the specified local patrol and loot its supplies. Quest supplies count only toward that delivery. Ordinary gathered materials cover the remaining amount at turn-in. Trained leaders retain their original directions.

[Starfall Cut on Mac and Chrome](proofs/expedition-leads-xZaz2cUH/crystal.webp) shows Rook’s quest at 0/3 before pickup and 1/3 afterward. The browser sent one loot request for the crystal and left six gold. TestMemoryDeliverySalvage covers all 12 branches, including a reload, automatic pickup, party presence, matching patrols, hand-in and duplicate prevention. The combined Go field run passed 567 tests with 20 opt-in skips. The loot panel layout test passed on the Compatibility renderer.

## December 15 · Choosing work by level

The journal separates [offers](proofs/expedition-leads-xZaz2cUH/new.webp) and [accepted work](proofs/expedition-leads-xZaz2cUH/old.webp) on Mac above and Chrome below. The [portrait browser](proofs/expedition-leads-xZaz2cUH/touch.webp) shows both tabs from a level-one save. The current mission and pins take precedence. Within ordinary leads, the tracker prefers local work, turn-ins, then accepted quests and offers close to the player's level. This ordering leaves eligibility, levels and XP unchanged.

The [minimap fixture](proofs/expedition-leads-xZaz2cUH/minimap.webp) shows a gold exclamation mark for offers and silver and gold question marks for active and ready quests. Map guidance respects fog and tracking. The level-five gate patrol now matches the bell quest. The Queen remains level seven. Rook and Vara get tree directions until the Amber arch opens. Reaching a boss room no longer points to the exit before victory.

Field journal, atlas and quest sheet scripts passed, along with TestJournalOfferRegions, TestVaultGateDifficulty, TestBondBossDirections and TestVaultRewardDirections. The local preview used a copy of the shared data from a4e4f5db.

## December 15 · Quest interaction range

[Kit at the quay on Mac and Chrome](proofs/expedition-ecology-60D37F0O/distance.webp) uses an older offer save. A distant click shows Move closer. Ground input followed by F opens the offer. The field now applies the same rule to fellowship, heritage and frontier objectives. In range, asking to interact does not queue a path. TestQuestSiteReach checks the world sites and TestRemoteQuestAction covers the live request boundary.

TestDetourCampaign starts each of the nine optional errands fresh, walks with ground commands, interacts locally, saves midway and reloads before finishing. The routes took 13 to 37 actions over 157 to 300 m. Kit’s three deliveries took 37 actions and 288 m. The two ordinary campaigns also reached the Confluence.

The seed 2048 alternate Grand run before the final interaction changes completed all third contracts at level 15 after 878 encounters, one down and 45 saves. Auto-loot stayed off, the party left corpses behind and spent extra time mining to buy workshop tools. This is a different economy path from the 532-encounter run. Both started fresh and exercised different pledge branches. Full coverage of older saves remains open.

## December 15 · Town projects on foot

[The floating bakehouse on Mac and Chrome](proofs/expedition-ecology-60D37F0O/town.webp) shows bearings to three assignments at once. TestTownProjects uses ground input in all nine towns. The old movement command is rejected both at the HTTP boundary and inside the project handler. The journal check covers distance, direction and unavailable links.

The preceding field suite passed 562 tests with 20 skipped. Seed 2048 grand reached level 15 after 532 encounters and 45 saves, with a largest save of 192,204 bytes. This campaign included the Vale patrol and regional enemy changes and preceded the guild and town navigation changes.

## December 15 · Guild lessons on foot

The [Emberforge lesson on Mac and in Chrome](proofs/expedition-ecology-60D37F0O/lesson.webp) shows the bearing to the final stop as Pip walks ahead. Checking the almanac leaves the party in place. Old follow actions have no effect. TestGuildRounds walks all 40 town and watch combinations using ground input and checks local claims. Pattern and migration tests also passed.

## December 15 · Far Roads patrols

Twenty patrols across four districts now have eight regional forms. Normal patrols use the district name, animated parts and portrait. Rare summons take precedence until defeat. The original 34 meshes remain unchanged. The 14 new parts add 2,916 triangles across all forms and about 45 KiB to the compressed field pack before portraits. The separate portrait source is 36 KiB. Regenerate with STUDIO_TARGETS=regional and STUDIO_OUT set to an absolute output directory when running godot --path godot --script "$PWD/art/creature_studies.gd" --rendering-method gl_compatibility.

Mac Forward+ and Chrome fights at 1087×843 show [Brine Wolf and Tide Bat](proofs/expedition-ecology-60D37F0O/brine.webp) ([web](proofs/expedition-ecology-60D37F0O/web-brine.webp)), [Hive Raider and Burr Wolf](proofs/expedition-ecology-60D37F0O/rowan.webp) ([web](proofs/expedition-ecology-60D37F0O/web-rowan.webp)), [Cinder Ooze and Flue Thief](proofs/expedition-ecology-60D37F0O/clinker.webp) ([web](proofs/expedition-ecology-60D37F0O/web-clinker.webp)) and [Rime Bat and Ice Floe Ooze](proofs/expedition-ecology-60D37F0O/rime.webp) ([web](proofs/expedition-ecology-60D37F0O/web-rime.webp)). Tests cover restored saves, summon overrides, unrelated regional identities, target highlighting, model visibility and portrait selection.

## December 15 · Vale quest counters

The falls wolf interrupted Tor after 4.2 seconds. Three patrol routes now keep clear of Tor and Linn. The roads remain guarded. [Mira’s receipt in Chrome](proofs/expedition-ecology-60D37F0O/tor.webp) shows both orders and the separate claim. TestValePatrolClearance checks every point along the patrol segments near Vale services. TestTorTurnInStaysPeaceful checks 20 seconds at Tor and engagement on the road. A resumed patrol may still start from its old saved position.

## December 15 · Fixed creature abilities

The combined supply and commission run passed 558 field tests with 20 skips. The subsequent direction fix passed the focused quest suite. Two separate combat checks failed before the difficulty fix. Guardian resonance used to depend on a full party unlocking signature abilities. Solo patrol damage also depended on the hero reaching level three. The thresholds now use creature levels alone. The two level-three patrols were cleared with active abilities across 38 builds. Basic attacks alone lost against the ravens. The two field campaigns and seed 2048 Crossing run passed.

## December 15 · Working without a profession slot

Players can [loot nettle near the abbey](proofs/expedition-workshop-5BSNXdfh/ruins.webp) for both deliveries to Old Tor. For [Tess](proofs/expedition-workshop-5BSNXdfh/brew.webp), [Linn](proofs/expedition-workshop-5BSNXdfh/smith.webp), [Mira](proofs/expedition-workshop-5BSNXdfh/mira.webp) and [Fenn](proofs/expedition-workshop-5BSNXdfh/fenn.webp), untrained leaders can provide ingredients and pay for work at the host. Each confirmation consumes one order. Replaying a stale response cannot spend the next batch. A hired worker gives no trade experience or spare item. The player still has to claim the reward.

Mac above and Chrome below show isolated saves. The Chrome run for Mira had an incoming wolf after the reward. The tests exercise untrained purchases, learning and forgetting, replayed replies, insufficient funds, reloads, manual pickup and separate local claims.

## December 15 · Recovering supplies

Characters without the right gathering profession can recover a missing quest supply from local patrols. [Candlefen and Hartwood](proofs/expedition-supplies-z2jUJnHn/brine.webp) require two and three kills, [Cloudbreak and Sootscar](proofs/expedition-supplies-z2jUJnHn/rime.webp) four and three. Chrome above and Mac below show saves one kill from the drop. The new founder test starts each counter at zero, checks reloads during the hunt and after the drop, then loots and delivers the item. Licensed gathering remains available.

[Sunwash market](proofs/expedition-supplies-z2jUJnHn/sun.webp) shows a fallback after the silver cache was spent, in Mac and Chrome. The initial alternative to mining follows a kiln stamp to the blue pot. After that, one market apple pays for replacement silver. The field suite passed 555 tests with 20 skips before the later Vale changes.

## December 15 · Leaving a homeland

All nine final stations offer a choice. [Alden at the cart](proofs/expedition-origin-XOVBilVJ/return.webp) shows the choice and the result on Mac and in Chrome from an isolated save. Farewell leaves the hero in the village. Completion grants the heirloom and returns the hero to camp. The origin tests cover leaving, reload, an incorrect hero, a distant reply and repeated claims.

Before this last confirmation change the field suite passed 551 tests and skipped 20. The seed 2048 Grand campaign completed 537 encounters with 45 save checks and one down. After the confirmation change the origin, field campaign and seed 2048 Crossing tests exercised the new reply.

## December 15 · Return to the quest giver

The Fifth Crossing begins with a [local offer at Tidemark](proofs/expedition-claims-L7oKLpkK/near.webp). The party reads three shrines and plays their notes before fighting the Toll Collector. [The Last Mooring](proofs/expedition-claims-L7oKLpkK/toll.webp) pays after confirmation. The campaign passed three seeds. A browser run exposed a prompt at two metres that the server refused. Prompts now use the same visibility and distance checks as interaction.

[Return to Ys](proofs/expedition-claims-L7oKLpkK/ys.webp) after the Queen or [report to Senn](proofs/expedition-claims-L7oKLpkK/dock.webp) after the counterweight. Reloading keeps unclaimed progress. Senn lets you leave under your own control. Images use isolated saves, with Mac above Chrome and the final Crossing receipt in Chrome. Tests include both Bell contracts and ordinary and regrouped Lock journeys.

The [Classic zone progression guide](https://www.icy-veins.com/wow-classic/leveling-guide) and [quest XP reference](https://warcraft.wiki.gg/wiki/Exp) describe the fixed ranges and diminishing rewards behind the play guide. Kithlands retains its own level cap and reward amounts.

## December 15 · Linked stations

Rook’s vents and Vara’s mirrors start dark on new journeys. Each station changes a different set of lights. Travel interrupts a turn, and the journal suggests a recoverable next step after a wrong move. The campaign drove all nine errands through reloads. Separate tests solved both puzzles from all eight saved configurations each. Godot checked the station visuals in source and packed scenes. The field suite passed 551 tests with 20 skipped. Go vet, other Go packages, data validation and balance simulation passed.

Native and browser views used isolated saves at the stations and hosts. See [Rook’s vents](proofs/expedition-links-g6Dud61o/vents.webp) and [Vara’s mirrors](proofs/expedition-links-g6Dud61o/mirrors.webp).

## December 15 · Conversations in the world

[Chrome at 1087 × 843](proofs/expedition-council-yVrdDfv9/pledge.webp) shows a right-click on Ada, a preview with no reply sent and a single confirmed pledge. [Touch emulation at 720 × 1280](proofs/expedition-council-yVrdDfv9/ulla.webp) shows a tap on Ulla, a tap on the third reply and the reward. A separate run chose the first reply to check the correction. The Vale offer at Elin still accepts a quest without moving the party.

[Mac Metal](proofs/expedition-council-yVrdDfv9/voices.webp) shows Keeper Luce, Cartwright Ulla, the bell ledger and the reed whistle. Residents use their own live portraits. A scroll marks conversations without a matching resident. A traveling guide stops taking clicks for the starting location while accompanying the party.

Godot checks covered dialogue at 390 × 844, 844 × 390, 1087 × 843 and 720 × 1280, plus quest sheets, picking, quest hosts, signs and journal behavior. The dialogue tests include leaving a permanent choice uncommitted, rapid duplicate input, lesson commands, absent reply lists, combat dismissal, reduced motion and releasing portrait viewports. Mac and Chrome used separate copies of scene fixtures. The browser build used FIELD_PORT=20696 bash scripts/expedition.command build.

## December 15 · Workshop funding

[The press at Bram’s](proofs/expedition-orders-iJK4wcxX/funding.webp) shows the native Mac offer and order, then the Chrome exchange and installation review. With 493 gold, the 500 gold press showed a shortfall of 7. Bram paid 26 gold and one seal for Weir brocade, leaving 519 gold. The suggestion disappeared during cooldown. A separate test gave the same leader a choice of two orders and checked that a mining broker could collect the displayed 60 gold without spending the brocade. Master charters use the freight payout. Hints compare single order payouts at this merchant, without deducting the value of ingredients.

The seed 2048 Grand route originally ignored corpses. It reached Paper boats with 2,142 gold and no surplus proceeds. With Auto-loot enabled by player command, the same 356 encounters left 5,566 gold plus 491 from surplus. The five tools cost 3,880 gold. After supplies, workshops and commissions the party had 1,125 gold left without any extra mining laps. The test still gathers the materials required for production. Manual pickup remains the game default.

Other tested options include 3,788 gold from 52 extra mining laps on the original route, 720 gold for the nine second contracts, and 26 gold from the garden, angling and brocade route. The mining and export journey reached Sootscar with 172 gold after local sales, story work and delivery. Those figures describe different routes and starting supplies. The 40 cooperative shifts alone paid 44 gold less than opening fees and stock purchases, before tool and commission costs.

## December 15 · The Vale and Homecoming

[Elin and Linn](proofs/expedition-vale-L8Srxix9/vale.webp) shows the right-click offer and stationary tracker in Chrome at 1087 × 843, then Elin’s reward and Linn’s patrol on native Mac. The level 1 patrol takes one Moss Jelly at each of two sites. The level 4 patrol takes two Copper Thieves at each of two sites. A lead pins the next speaker without accepting the quest. Where several quests open together, the journal lists them.

The 16 Vale quests and three Homecoming quests require acceptance before turn-in. Carried goods and permanent discoveries count once accepted. New orders count only crafting done after acceptance. Tor’s treasure hunt counts six eligible chests in the Vale and Sunken Vault and points past opened chests. Earlier saves keep prior credit for visits, crafting and treasure.

Both field campaigns passed with no downs. The assisted pilgrimage reached Home at level 15 with 356 encounters, one down and 20 save checks. Quest migration tests reload each visit and craft order twice. Chrome also covered the older turn-in and a portrait viewport at the mine. The seven Godot checks covered quest hosts, journal, quest sheet, dialogue, atlas, picking and signs. Go vet, the other server packages, make validate-data and make balance-sim passed.

The Grand playthrough initially ran out of gold before purchasing all five workshop tools. The test party now mines and sells new stock at Bram’s while preserving its existing materials. The seed 2048 run earned 3,788 gold on 52 mining laps, completed all five commissions and finished the third contracts at level 15 with 862 encounters, one down and 45 save and reload checks. The route proves the workshops are affordable, but repeating the same circuit 52 times warrants a review of other ways to earn gold. Prices and payouts are unchanged.

Run from server/cmd/mill_preview with `KITHLANDS_PILGRIMAGE=2048/grand go test . -count=1 -run '^TestPilgrimage$' -v`.

## December 15 · Companion stories

[Accept, deliver and track the next lead](proofs/expedition-bonds-LCM02gdg/lead.webp) shows Alden bringing three sage to Tess in Chrome. Even prepared goods need an explicit acceptance and a separate turn-in. Track next quest pins Warden Elin, leaves the hero in place and keeps the next quest available. The parchment shows the companion, personal outcome, actual gift and any remaining bonus mastery.

[Two hunting grounds](proofs/expedition-bonds-LCM02gdg/patrol.webp) shows the offer and tracker in Chrome, then partial progress and turn-in on Mac. The six personal patrols require both named groups. Only the correct targets count while the companion is present. Earlier saves with positive personal deed credit keep their progress, distributed across the two grounds in the old alternating order. A pinned lead alone grants no credit. A companion outside the party cannot earn or claim a chapter.

The two seed 2048 campaign runs used both pledges and covered all 36 distinct chapters. They completed the third contracts in 453 and 473 encounters with 29 save and reload checkpoints and one companion down each. The test driver learned the required professions, waited for patrols to return and trained Cooking before Sol’s pies. A separate check confirmed that Cooking ranks 2 and 3 skip the training. These command-driven tests check progression. The Mac and browser checks sampled Alden’s conversations. The Go field suite recorded 544 passes and 20 skips. The focused tests passed again after adding next-quest tracking.

## December 15 · Returning to the quest giver

[Chrome at 1087 × 843](proofs/expedition-stories-RygnCuth/web.webp) shows Lio’s offer, declining it, accepting it and a separate save ready to collect payment. Two right-clicks and both button choices left the hero at exactly the same coordinates. Lio, Sable, Brann and Iria count the four field objectives between acceptance and turn-in. Existing routes retain their saved step. Talk to the same resident to check progress or collect the reward.

[Native Mac](proofs/expedition-stories-RygnCuth/mac.webp) shows the offers at Candlefen and Cloudbreak and Fen’s payment at Saffron Quay. [Portrait Chrome](proofs/expedition-stories-RygnCuth/portrait.webp) shows the Sunwash offer and first objective. After repairing the intakes, setting the locks, defeating Lockjaw and lifting the grate, return to Fen. Completing the quest opens the packet boats. Saves from the previous version that already unlocked them keep access.

The four-road campaign completed 34 encounters with no downs. Sunwash completed 13 with no downs. The mining journey needed explicit acceptance and turn-in at Brann to unlock local trade. It passed after the command sequence changed. The seven Go test groups and targeted reruns covered 544 passing tests with 20 skips. Seven Godot suites passed, including desktop and touch picking for 13 hosts. Go vet, other Go packages, data validation and the balance simulator passed.

## December 15 · Hunting grounds and treasure

[The Night Watch and Candlefen](proofs/expedition-hunts-kZO8b9NE/hunts.webp) show Chrome offers and Mac saves partway through each hunt. [Portrait browser](proofs/expedition-hunts-kZO8b9NE/touch.webp) shows Tavi’s two quotas at 720 × 1280. Kill one Mill Bat at the bridge and another at the east road bend, in either order. The tracker points to an unfinished ground. The journal and dialogue list both counts. All four Vale patrols and four wilderness hunts cap credit separately for each target. Old Vale counts follow the previous alternating route. Old wilderness counts fill the first quota before the second because those saves lack species history.

The four wilderness guardians, Lockjaw and the toll keeper grant new quest credit only at their respective story steps. Existing credit survives. Live play rejects distant quest-site commands and the former town work travel shortcut. Explicit ground movement and practice drills retain their routes.

The 19 treasure locations use their district, homeland detour or nearest original patrol level. TestFixedTreasureLevels opens each at company levels 1 and 15 after removing live enemies and adding a level 12 patrol at the chest. The separate test for early guardian credit uses the dormant toll keeper directly because living target lookup excludes it before the bell puzzle.

## December 15 · Choosing work in person

[Elin’s quest list and follow-up](proofs/expedition-vale-HTu3cQ72/hosts.webp) show native Mac and Chrome at 1087 × 843. Right-click Elin or press F nearby. Selecting a title previews it. Complete the letter and select The night watch on the receipt, then accept it before clearing the bridge and east cut. Return to Elin for payment. Prepared goods and completed deeds can still be handed in directly. Existing patrol credit migrates once.

All seven Go test groups passed with 537 passes and 20 skips. The separate seed 2048 pilgrimage cleared the third contracts across 348 encounters and 20 reloads. Seven Godot suites covered the hosts, quest sheet, dialogue, atlas, journal, picking and signs. Native Mac checks covered Elin, Tess and Tavi. Chrome also showed Tavi’s offer and accepted hunt in a 720 × 1280 touch viewport.

## December 15 · Fixed levels and manual quest travel

[Kit’s offer, tracker, saved basket and map](proofs/expedition-questbook-TgPkSlOB/questbook.webp) show the Chrome build at 1087 × 843. Stand near Kit, click him or press F, then accept. Cut three sheaves at either patch, mill them, bake a basket and deliver it to one household. A basket carried in an earlier save still counts. Selecting the tracked destination opens the map. Open ground still supports deliberate click-to-move.

[Harvest and payment](proofs/expedition-questbook-TgPkSlOB/harvest.webp) show two isolated browser saves. On the first, three timed harvests changed the bearing to the mill. On the second, all three households had already received bread. Claiming the reward paid 14 gold and 24 XP at level 1, plus two trout. Equipment from kills and quest turn-ins now rolls at the enemy or quest level. Rarity rolls and class preferences still apply.

After The night watch, ask Tess for The tainted shallows. The next two jobs lead to the wolf trails and the toll road. Each requires accepting the job in person, clearing specific patrols and returning for payment. Candlefen, Hartwood, Sootscar and Cloudbreak have separate optional hunts that pay once.

Regions follow the [fixed zone model](https://warcraft.wiki.gg/wiki/Zones_by_level_%28Classic%29). The [vanilla server formula reference](https://github.com/vmangos/wiki/blob/master/docs/XP-and-Leveling.md) informed the relative XP factors. Kithlands keeps its own 15-level curve, authored base rewards, company XP, individual rested reserves and integer rounding. Quests pay full XP through five levels above the quest, then 80%, 60%, 40%, 20% and finally 10%, with a one-point minimum for positive base rewards. Gray enemies pay zero and consume no rest. Existing summoned quarries retain their saved stats until defeated. Future summons use their patrol level. Contract tiers are fixed at 6, 8 and 10.

## December 15 · The last bread boat

[Kit’s basket and Linn’s cup](proofs/expedition-cargo-YCi6pUoo/carry.webp) hang from the leading hero’s wrist on foot. The server reads the existing load and delivery marks. A save before handoff restores the item and a save after handoff restores the completed stop. Combat and riding put the load away without changing the quest or the player’s gear. The jump checks include stowing and restoring the basket across nine mounts.

[The three ovens on Mac](proofs/expedition-cargo-YCi6pUoo/ovens.webp) have shutters painted with a gull, wheat or a star. Each pair follows the server’s corresponding delivery bit. The close camera shows the oven before and after handoff. [Chrome mouse clicks](proofs/expedition-cargo-YCi6pUoo/deliver.webp) on the first window and third oven and [an emulated tap](proofs/expedition-cargo-YCi6pUoo/tap.webp) on the second oven each sent one interaction and removed the load. These runs used isolated saves staged near each stop. A [continuous Chrome run](proofs/expedition-cargo-YCi6pUoo/route.webp) from a loaded basket at the quay covered all three stops, both refills and the reward. The projection checks cover the 27 mechanisms at three camera angles with both native and streamed assets. The hit areas use local mesh bounds, so gaps inside a mechanism can also register a click.

## December 15 · Faces at the quay

[Kit’s offer, progress, return and payment](proofs/expedition-residents-xBmXw4RT/bread.webp) pair a native Mac offer with Chrome on a separate returning save. Kit asks about the ovens, describes the shutters to watch for, acknowledges all three deliveries and finally pays Alden. [Touch emulation](proofs/expedition-residents-xBmXw4RT/touch.webp) shows acceptance and the distance between the characters after closing. Approaches to errand hosts, NPC sites and merchants stop 1.65 metres short on a clear final stretch. A second interaction within reach leaves the party in place.

[All nine headers on Metal](proofs/expedition-residents-xBmXw4RT/hosts.webp) use the residents’ own face and wardrobe meshes. The portrait looks around, blinks and nods unless reduced motion is enabled. The dialogue test checks pose isolation and release of the portrait viewport after closing. Ten consecutive F and Escape cycles on the same Chrome save produced ten interaction orders and no browser errors.

[Native contact comparisons](proofs/expedition-residents-xBmXw4RT/contact.webp) show Kit, Inne and Linn with the contact plane hidden on the left and active on the right. The check uses a low camera and leaves idle motion running. The civic test covers all 54 combinations of ancestry and occupation on a slope. Nearby residents use one plane per visible rig and switch back to the simpler shadow beyond twelve metres.

## December 15 · Talking to Kit

[Mac and Chrome](proofs/expedition-quest-FbQ9Wdth/talk.webp) show Kit at the quay, the offer, an existing load after restarting, the return for a second basket and the final turn-in. F opened the conversation on Mac. In Chrome a left click opened the offer, a right click reopened the active quest, and the tracker returned Alden after each of three deliveries. [Portrait touch emulation](proofs/expedition-quest-FbQ9Wdth/touch.webp) covered tapping Kit and accepting. All tests used separate saves.

[All nine homeland offers](proofs/expedition-quest-FbQ9Wdth/offers.webp) opened with F on Mac and accepted with 1. A gold exclamation mark means an offer, a silver question mark means work remains and a gold question mark means the reward is ready. Talking again after completion shows the outcome. The server checks each reply against current progress and proximity.

## December 15 · Closing the gap

[Keyboard and native Mac](proofs/expedition-pursuit-8jBcVgVM/pursue.webp) and [portrait touch emulation](proofs/expedition-pursuit-8jBcVgVM/tap.webp) show Vara facing a Copper Thief. A gold arc marks basic attack reach when there’s a clear approach and no enemy is casting. Enter and the target panel use the same pursuit order. Both Chrome runs defeated the thief with 15 health left. The Mac check also opened the map and verified that Enter there kept the party stationary.

## December 15 · Three trees in Amber Court

[Metal before and after](proofs/expedition-shrines-ZZM7iS2Z/trees.webp) shows the spreading elm, burned ash and arched yew. The glowing veins and light at the prism switch off together. The stone rings no longer cross the central inlays. The [Heartwood Den exit](proofs/expedition-shrines-ZZM7iS2Z/exit.webp) has a clear landing between the pillars.

[Chrome interactions](proofs/expedition-shrines-ZZM7iS2Z/turn.webp) show the same starting pattern on three independent saves with enemies out of the way. One mouse click on Elm or Ash and one emulated tap on Yew each issued a single interaction with the intended tree. The server returned the corresponding lamp change. The picking test projects both trunks at three angles. The geometry test checks all eight lamp combinations, chamber clearance and reuse of the meshes.

## December 15 · Exploring the atlas

[Native maps before and after](proofs/expedition-fog-vFVJjYVG/native.webp) compare the Amber Court entrance and Silent Door. The server saves a trail of four-metre cells with the adventure. A fresh map reveals roughly 18 metres outdoors or 10 metres underground. A quest bearing and Follow remain available without drawing the hidden path or destination. The round minimap keeps its previous range and tracking rules.

[Chrome save and return](proofs/expedition-fog-vFVJjYVG/return.webp) starts with only the stairs visible. The middle row compares the same map before and after restarting both browser page and server with 20 cells saved. Underground enemies were disabled on this disposable save. [Far Roads](proofs/expedition-fog-vFVJjYVG/districts.webp) uses a fixture with a short prior visit to Hartwood. The other three districts stay hidden when viewing the overview from Candlefen. [Alden touch controls](proofs/expedition-fog-vFVJjYVG/touch.webp) show the trail appearing after the first walk and the subsequent reward. [Oren and Vara](proofs/expedition-fog-vFVJjYVG/trails.webp) show the ten-metre scouting rule. A trail on the distant edge of visible terrain does not grant a shortcut. All nine founders reached their caches in Chrome on the final build, including Alden and Brin in touch emulation. The trail test issues server movement and engagement commands to scout the route, then uses mouse or touch for the map and chest.

[The same journey with the map held open](proofs/expedition-fog-vFVJjYVG/continuous.webp) shows new terrain as the party walks. On an M1 Max, a headless Godot check with 1,920 surveyed cells averaged 32 ms to paint a 324 × 288 fog image and 0.052 ms to apply a new cell over eight updates. The first paint still runs when the map bounds change. These CPU measurements exclude GPU time.

## December 15 · Finding the way back

[Native maps before and after](proofs/expedition-return-l4VFoOmf/routes.webp) show the next useful tree in Amber Court and the way back to the mine after defeating the Queen. The map dims the Heartwood Den while the party is outside it. Each tree shows whether its lamp is lit.

[Chrome playthrough](proofs/expedition-return-l4VFoOmf/walk.webp) follows Yew, Ash and Elm to open the arch, then takes the stairs back to the Hermit’s area. The last row follows the completed Queen quest from the Silent Door into the mine. Both runs used disposable saves with underground enemies disabled to isolate navigation. Server tests cover all seven unsolved lamp patterns across a save and reload, both reward orders and duplicate claims.

## December 15 · Following the bells underground

[Metal before and after](proofs/expedition-inlays-xHCHBxWk/doors.webp) shows the Silent Door, the opposite arch and the treasure branch. The game reads the bell locations from the server layout. The same symbol appears on the floor and above the doorway so changing the camera angle keeps the route visible. Underground scenes now use a rock ceiling on the horizon instead of outdoor clouds.

[Chrome map and compass](proofs/expedition-inlays-xHCHBxWk/chart.webp) shows a disposable Bell Diver replay at the Sluice. A click in the disconnected Belfry left the map open. Follow started movement toward the Tollhouse guard from 36 m away. The lower row compares the accessible destinations on each side of the seal. The ordinary chest icon disappears on payout. Tracking a replay guard uses the quest icon.

The atlas regression covers 18 synthetic bell layouts, discovery, quest tracking and the disconnected map. The Godot grade check, Go Bell and Vault tests, web export, client build and 880 client tests passed.

## December 15 · Three ways through the Far Roads

[Metal before and after](proofs/expedition-passages-neq8lQu8/entrances.webp) and [the night approaches](proofs/expedition-passages-neq8lQu8/moonlight.webp) show the three Smugglers’ passes. Look for roots and shelf fungi in the grove at (66, 209), a loaded cart opposite a rope winch in the ember district at (−66, 279), and split blue ice in the archive at (72, 362). The cart and winch are scenery. These crossings use the existing seven-metre roads.

[Mounted crossings in Chrome](proofs/expedition-passages-neq8lQu8/ride.webp) used a disposable party, mouse orbit and W. Each row shows the approach, crossing and departure. The server recorded Fenn moving from z 217 to 202.30, 287 to 272.59 and 370 to 355.30. The forest run was repeated after shortening the central vines.

The clearance test checks every face against 106 lane rectangles and requires 3.4 m of headroom over the middle two metres of each passage. It caught an encroaching rock, a pulley rope and a low vine. Run scripts/field_passages_test.gd against a disposable field init frame. The nine-homeland terrain check, client build and 880 client tests also passed.

## December 15 · Checking a new look from Equipment

Press I, select Cloak, then choose Appearance. [Fenn on Metal before and after](proofs/expedition-mirror-izUmP0KE/headwear.webp) shows the same swept crest and laurel. Build shows the whole figure. Changing a face or headpiece follows the head and keeps your chosen rotation. Closing the editor restores the prior gear angle and zoom.

[Two Chrome runs on disposable saves](proofs/expedition-mirror-izUmP0KE/choices.webp) checked Cancel and Apply. Cancel issued no style command. Apply issued one for Fenn and reopening showed the saved laurel and swept crest. A separate native check with simulated combat and a pending reserve locker blocked editing until an active party member was available.

The inspection test checked nine races. Head, gear and storage tests passed, including 38 headgear fittings. The Godot export, client build and 880 client tests passed.

## December 15 · Comparing starter armor

Choose Armor in the hero preview and change classes to [compare Alden’s four outfits in Chrome](proofs/expedition-armor-nqfKvqt4/classes.webp). Face moves in for a portrait. Full returns to the turntable. [The nine native previews](proofs/expedition-armor-nqfKvqt4/races.webp) show how the camera leaves room for crests and antlers. Name errors appear above the name field at every zoom.

The Metal practice tour exercised all 38 combinations and checked class switching, reduced motion, zoom restoration and manual rotation. Chrome mouse and emulated touch runs switched Alden’s classes, opened Face, entered an invalid name and returned to Full. Both used disposable saves. Physical tablet review remains open. The web export, client build and 880 client tests passed.

## December 15 · Inspecting distant enemies

[Hartwood trail](proofs/expedition-scan-ZjDqz2v2/target.webp) shows the same 19.94 m selection on Metal before and after the change. Chrome’s first and second taps follow in the middle row. The last pair shows the controlled healer behind the tank as the thief targets Rowan. This disposable party faced a stationary patrol, with its patrol pause extended to keep the starting distance constant. The server accepts deliberate selections up to the same 26 m limit as approach. Tab still cycles within 14 m. A selected enemy stays visible if it walks past the ordinary 23 m display limit while still in selection range.

[Chrome touch emulation](proofs/expedition-scan-ZjDqz2v2/orbit.webp) shows Alden and Rook looking around while moving and again after releasing the stick. Run `node client/e2e/expedition-turn.mjs 20523 --analog` to check heading stability and unwanted movement orders. The separate `node client/e2e/expedition-party-battle.mjs 20523 --lane` drill recorded attacks in both directions at 5.4 m. Physical tablet input still needs verification.

The Godot travel camera, notice, projected picking, reticle and cast impact checks passed. The target gallery covered 26 records across ten families. Three passes over 169 enemy positions returned to 4,332 scene nodes and zero orphans. The Go regression `TestFocusDistantInspection` covers the selection limit and verifies that inspecting a distant enemy alone leaves the party in place.

## December 15 · Gathering from Crafting

[Missing ingredients and trade filters](proofs/expedition-finder-l46Khwgp/tracking.webp) show Mint Broth on Mac and Fishing with Chrome touch emulation. Each eligible trade appears once per recipe, even if several missing materials come from it. Enabling a trade also restores the gathering overlay. Muted trades stay muted until selected.

[Oren at level one](proofs/expedition-finder-l46Khwgp/ancestry.webp) can spot herbs on the way to Fallen Bough with both primary slots open. Training changes the gathering instructions and spends one slot. The first pair shows Metal and the second shows Chrome. [Portrait selection](proofs/expedition-finder-l46Khwgp/portrait.webp) shows the list before and after accounting for panel scale.

The Godot tracking and trade tests cover stale clicks, duplicate sources, missing supplies, ancestry and scrolling. The Go survey tests check save and reload, eligibility and other filters. In Chrome, `node client/e2e/expedition-gather.mjs 20519` tests [the first mint harvest](proofs/expedition-finder-l46Khwgp/first.webp). Adding `--craft` exercises tracking through Weaving, growing two flax, crafting River bindings and equipping them.

## December 15 · Keeping the rider in view

[Mounted approach to Sunwash](proofs/expedition-sight-IOoO2WL9/travel.webp). The first pair shows the same Mac camera before and after clearing the two companions from the line of sight. Chrome shows the close view and a side view with the companions back in frame. The last pair isolates the gateway cutoff on Metal at lens 0.625. The earlier comparison used different zoom levels. The pillars were being culled by distance before the fog hid them.

Run `scripts/field_travel_camera_test.gd` with Godot on the imported native stage and FIELD_PORT pointing at a disposable three-member party with an owned mount. At the meltwater road, the test checked orbit, dismount, shadow restoration and leader handoff. Companions switch visibility immediately with a small margin to avoid flicker. They retain their positions and remain visible in combat. The separate `scripts/field_ranged_camera.gd` drill on Metal kept the healer and target in frame at all four angles on an 840 × 1020 viewport.

## December 15 · Return trips and the Sunwash gateway

[The meltwater road at Z 426](proofs/expedition-gates-FQDRG888/entry.webp) shows the first view on Mac before and after loading the Sunwash pillars with their approach tile. The lower pair shows Chrome with the HUD on and off. At this distance the browser fog still obscures most of the pillars. A clean Chrome profile fetched the frontier pack followed by Sunwash once each. The rider mounted, jumped and dismounted.

Each streamed region keeps up to 48 ground meshes. Leaving still releases the tile nodes. Across seven repeat visits, median headless terrain work fell from 49.0 to 20.3 ms at Sailcloth Quay and from 22.6 to 8.7 ms in the Confluence. The first uncached visit at the quay still cost 47.1 ms. These measurements exclude drawing and network transfers.

Run `godot --headless --path "$stage" --script "$PWD/scripts/field_tile_lifetime_test.gd" -- "$frame"` with the imported native stage and a disposable field init frame. The test checks mesh reuse, node release, the gateway boundary and cache eviction. The tile normals, road rigs and pack barrier checks also passed.

## December 15 · Far Roads horizons

[Compare Sailcloth Quay on Mac and in Chrome](proofs/expedition-horizon-QarEUsVA/README.md). The extra ground and water continue beyond the closest nine tiles. Slopes keep consistent lighting across tile boundaries. The five Far Roads districts have separate atmospheric colors and ridgelines. Median Far Roads terrain re-entry rose from 29.4 to 46.3 ms in the three-run headless check. Further profiling on tablets remains open.

## December 15 · Riding across Sailcloth Quay

[Compare the ferry approach on Metal](proofs/expedition-quay-LP2oe4ws/quay.webp). The upper pair shows the skiff across the walkway and then moored to the side. Both overhead captures include the new foot placement. The lower pair uses a close inspection camera and a fill light to show how the hull intersected the Nightfin. Normal play keeps the original lighting.

[Chrome at the same quay](proofs/expedition-quay-LP2oe4ws/chrome.webp) shows the approach and a stationary jump from a low camera. The far path ends abruptly against the background at that angle. The [later camera check](proofs/expedition-horizon-QarEUsVA/browser.webp) repeats this position after extending the terrain.

At x −7 and z 164.82, the actor originally read zero height on all four paws. The local deck measured 39, 39, 9.15 and 24.86 mm above that plane. The wilderness now registers decks with the same terrain sampler used by the party. Each planted ankle matched its local sample to within 1 mm in the stationary replay. The test covers the ankle pivot. It does not guarantee that every claw or toe clears every board.

Run scripts/field_jump_test.gd with a staged Godot project and shared data beside it. Each of the nine mounts stands across a 39 mm transition at three headings. The separate gallop tests check takeoff and landing at 30, 60 and 120 Hz.

## December 15 · Try a mount before buying

[Find the stable from Party or the Vale map](proofs/expedition-stable-IeDwSbby/find.webp). The top pair shows Mac. The bottom pair shows Chrome with touch emulation. Close returns to Party when opened there. The map sends the existing merchant interaction to the server. The native keyboard tour checked that closing the preview returned to Party before entering Trade.

[Compare all nine mounts on Mac](proofs/expedition-stable-IeDwSbby/stables.webp). Drag the model to rotate it. Choose Run and Jump to see how the creature moves. Stand ends the run. The stable uses the field rig, the current leader’s jump profile and the player’s reduced motion setting. The platform remains visible at the top of the jump. A preview never starts a ride or spends gold.

[Compare Chrome and Mac](proofs/expedition-stable-IeDwSbby/preview.webp). Chrome rejected a damaged drake archive and accepted a retry. The lower pair shows purchase confirmation and the Mac keyboard jump. The native FIELD_MOUNT tour now checks gold and rider state before and after previewing. The Chrome expedition-mount.mjs run also records every mount order through purchase, riding, dismount and restart. [Listen to the five mythical mounts](EXPEDITION_AUDIO_AUDIT.md#mounted-travel).

Riders now stay in the saddle when approaching a loot pile, inspecting it or clicking a missing item. Taking gold or an item dismounts them. Auto-loot collects on arrival. Run go test ./cmd/mill_preview -run '^Test(Mount|Loot|Formation|Gather|AutoLoot)' -count=1 from server.

## December 15 · Archivist counter timing

[Compare the 648 fights](proofs/expedition-response-Ad8po01R/README.md). Basic attacks and Auto won 18 of 54 matched fights. Active play without manual counters won 53. Active play with counters won all 54. The test now moves the tank into range and requires an actual basic hit in passive replays. We still need to see where players struggle before changing the encounter.

## December 15 · Check a counter during practice

[Mac and desktop Chrome](proofs/expedition-response-Ad8po01R/timing.webp) show Alden interrupting the Nameless Pilot while Rook casts Wildfire. The menu preserves the warning clock at the last highlighted counter input, including on [emulated touch](proofs/expedition-response-Ad8po01R/portrait.webp). The reading measures the displayed time left. It cannot confirm that the server accepted the order. Regular adventures have no drill control.

Run scripts/field_flood_capture.gd on the Mac drill and client/e2e/expedition-flood.mjs against the staged browser folder with and without --touch. The native run checks the displayed value and the interrupt event separately. Browser runs confirmed the interrupt, damage, retry and unchanged fixture.

## December 15 · Click a trainer while riding

[Compare the label and open Pip’s lesson](proofs/expedition-first-Xlwdq7iT/pip.webp). The top pair shows the original and revised native views at the same angle. The bottom pair shows Chrome after restoring the HUD with H and clicking the shifted text. The test save placed Kest at Bram’s stall during Pip’s dawn stop. Eight native viewpoints covered the drake’s crest, the rider’s head and the awning. The same placement rules apply to the town circle. Check picking and hidden labels with `godot --headless --path godot --script "$PWD/scripts/field_sign_test.gd"`.

Opening an adventure and riding without visiting the stable used to leave a preview camera and viewport outside the scene tree. The stable now allocates them on first preview. The same mounted trainer visit exited cleanly on Metal. Chrome recovered from a bad mount archive, completed a purchase and remounted after restart.

## December 15 · Inspect the first crafted upgrade

[Follow the River bindings from flax to equipped wrists](proofs/expedition-first-Xlwdq7iT/wrists.webp). At levels one through three, K → Recipes brings a simple wearable recipe for each active role near the top. The detail view shows the slot, armor class, eligible wearer, existing item and base stats before spending supplies. The roll can still change the bonus.

In Chrome, `node client/e2e/expedition-gather.mjs 20505 --craft` grew two flax, learned Weaving and crafted and equipped a pair on a new Springkeeper. The server sends the recipe catalog once and updates the active wearers as the party changes. TestRecipeGearPreview and scripts/field_trade_test.gd cover the data and presentation.

## December 15 · Choose a hero

[Compare the level-one kits for Alden](proofs/expedition-first-Xlwdq7iT/founders.webp). Choose a race to see its trait, then pick a class to compare the weapon, starting armor and highest armor proficiency. Preview plays the first ability. Its rank upgrade and the signature skill’s level and party requirements appear separately. The create button explains when a name or preview is missing.

The native preview exercised 38 combinations across nine races at 1280 × 720 and 840 × 1020. Chrome desktop and emulated touch covered creation and restoring an adventure. Run `godot --headless --path godot --script "$PWD/scripts/field_class_picker_test.gd"` to check class and camp selection.

## December 15 · Mounted formations

[Compare Kest at the market](proofs/expedition-first-Xlwdq7iT/formation.webp). The left column shows the old walking distances. On the right, both companions have 2.35 m of clearance beside the drake when the stall blocks a column. The top row is native Metal. The bottom row is Chrome.

The mounted column normally trails by 2.5 m and 3.75 m. The wedge opens to 1.55 m on each side. A narrow passage without room behind or beside the mount allows the party to close ranks. Dismounting restores walking spacing. Run `go test ./cmd/mill_preview -run '^Test(Mount.*|Formation.*)$' -count=1 -v` in server. The 141, 440 and 272 m routes took 21.5, 66.2 and 41.2 seconds. Each stayed within the movement budget and the largest gap to a companion was 4.32 m.

## December 15 · Nine racial mounts

[Watch Kest, Vara and Oren jump](proofs/expedition-first-Xlwdq7iT/steeds.mp4). This studio capture uses the field rigs at 6.66 m/s and 30 frames per second. [Compare native stable previews and Chrome](proofs/expedition-first-Xlwdq7iT/stables.webp). The Cloudbreak Drake spreads and folds both wings, the Aurora Lynx trails three independent plumes and the Elder Groveback carries a sapling and six moving clusters of mushrooms. Oren’s knees and feet spread further apart to clear the shell.

All nine leaders completed preview, cancellation, purchase, movement, jump, dismount and remount after server restart in Chrome. Oren used emulated touch for the stable controls. Vara retried a deliberately damaged preview. The browser fetched only the selected leader’s mount. [Archive sizing and retry check](EXPEDITION_WORLD_PACKS.md#mount-previews-and-riding).

The 100 gold price leaves room for a first purchase during the Vale quests. TestMountSavings used seed 42, recruited Alden, Rook and Mira, and played without adding gold or teleporting. The party had 20 gold at level four and 137 at level six after gathering, crafting, buying supplies and completing quests. Selling a potion earned 3 more gold. The purchase and remaining 40 gold survived a cold reload. The earlier 80 and 261 gold sample below followed a different route. TestMountCatalog now checks every roster entry and rejects duplicate models.

Use `go test ./cmd/mill_preview -run '^TestMount' -count=1` from server and `godot --headless --path godot --script "$PWD/scripts/field_jump_test.gd"` from the repository root. Across all nine models at 30, 60 and 120 Hz the first front foot landed 67–100 ms before the first rear foot. The jump test checks for at least 55 ms of stagger in real time because each rider has different airtime.

## December 15 · Mythical mounts

[See Fenn and Sol in the saddle](proofs/expedition-first-Xlwdq7iT/mythical.webp). The upper views show the mounted actors in Godot on Metal. The lower views show the jumps in Chrome. Fenn sits sideways on the Tideglass Nightfin. Its six tendrils trail through turns. Sol’s Moonclaw Behemoth swings its segmented tail clear of the rider during jumps. Both have soft paw sounds.

Rebuild each model with `python3 scripts/rebuild_field_art.py --only mount_nightfin` or `python3 scripts/rebuild_field_art.py --only mount_moonclaw`. The six mounts passed field_jump_test.gd at 30, 60 and 120 Hz. Both new riders passed the native purchase and riding checks and the browser expedition-mount.mjs flow through a server restart. Each purchase cost 100 gold.

## December 15 · Mounted jumps

[Watch the old jump on the left and the revised jump on the right](proofs/expedition-first-Xlwdq7iT/landing.mp4). Both are in-engine side views of Alden’s horse at the same playback rate. The earlier 0.77 m arc took 0.496 seconds of flight, equivalent to 25 m/s². The new arc starts and ends 0.09 m above the resting saddle, reaches the same peak and uses 9.81 m/s² in flight. Reduced motion scales the height and acceleration together to preserve timing.

The mount gathers its legs, pushes off, reaches forward after the apex and lands on the front feet first. The rider folds forward and the mount bends under the landing load. The phase sequence follows the [rider and horse biomechanics review](https://pmc.ncbi.nlm.nih.gov/articles/PMC13663439/) and [animation principles for anticipation and follow-through](https://learn.microsoft.com/en-us/windows/win32/lwef/animation-principles). The poses and timing are artistic choices. The test in scripts/field_jump_test.gd recorded 83–100 ms from front contact to rear contact across the first four mounts at 30, 60 and 120 Hz. Collision and ground movement remain authoritative in Go.

## December 15 · First stable

[Riverfolk Bay](proofs/expedition-first-Xlwdq7iT/riverfolk.webp) shows the Mac preview and saddle fit above the Chrome jump and remount after a server restart. Alden’s horse costs 100 gold after his origin and company level four. A sample company had 80 gold at level four and 261 after trading at level six. The first bag upgrade costs 32 gold. Pricing is provisional. [Brin’s Cragborn Ram](proofs/expedition-first-Xlwdq7iT/cragborn.webp) has higher stirrups, a wider saddle and a shorter stride. Both mounts use single and paired hoof sounds. Roof cutaways now follow the rider through a jump. A later pass addressed overlapping instructor labels at the market.

Use `node client/e2e/expedition-mount.mjs "$FIELD_PORT"` after a web build. The test creates a disposable save, cancels without spending, buys once, rides, jumps, dismounts and restarts the server. Set KITHLANDS_RIDER=brin for the ram. The native proof uses FIELD_FOUNDER=1, FIELD_MOUNT=1, FIELD_PROOF and a copy of the TestMountFixture save in FIELD_SCENARIO. Go tests cover insufficient funds, repeat purchases, speed, blocked areas and automatic dismounts.

Rebuild both mounts with `python3 scripts/rebuild_field_art.py --only mounts`. The Blender source lives in art/mounts.py. Godot’s field_mount.gd animates the saddle, legs and hooves. The rider uses the saddle transform and solves each leg toward a stirrup. The bay adds about 218 KiB gzipped and the ram adds 250 KiB.

## December 15 · First session and recovery

[Mac and Chrome controls](proofs/expedition-first-Xlwdq7iT/movement.webp) show the camera and compact desktop Bags window. The top row is the local Mac release and the lower row is Chrome. The browser test reads actual movement requests. With W held, left drag keeps the heading, right drag changes it. Resetting the view in the same frame as the right button no longer loses the drag.

[First harvest](proofs/expedition-first-Xlwdq7iT/harvest.webp) shows Herbalism and the first mint. The playthrough clicked Mo, chose a conversation answer, clicked mint, learned the trade, then harvested one item. [First crafted upgrade](proofs/expedition-first-Xlwdq7iT/gear.webp) follows a level-one healer who grew two flax and equipped River bindings. [Mail and storage](proofs/expedition-first-Xlwdq7iT/town.webp) used a separate saved party, sent a helmet to Brin and moved a second piece through the inn vault. The test positioned the party at the merchant and inn separately. [Full bags and shared vaults](proofs/expedition-first-Xlwdq7iT/vaults.webp) shows both withdrawals blocked at Sailcloth Quay with 12 company and 4 personal slots full. After depositing a helm and reopening at Cinder Yard, the original stored helm could be withdrawn. All 17 gear IDs remained unique. The test relocated a disposable party between hubs and did not cover travel.

[Patrol visibility](proofs/expedition-first-Xlwdq7iT/watch.webp) compares the approach and the selected Copper Thief. The warning uses current sight lines. The bat can briefly pass behind the journal. [Spirit return](proofs/expedition-first-Xlwdq7iT/return.webp) shows release and body retrieval after a wolf defeat. [The cairn and fallen hero](proofs/expedition-first-Xlwdq7iT/cairn.webp) show Mac above Chrome. The Sunken Vault, Belfry, Amber Court and Heartwood Den use reachable exits. Go tests cover revival, reload and replay with gear, gold and materials intact. Contracts, rescues and the Ninth Lock retain their own defeat rules.

The Moonfen shuttle trial dropped two of four fast inputs during a new Treant playthrough. The browser replay used 130 ms between keys and 320 ms of simulated latency. All eight actions reached the server in order. Bags navigation also passed Tab, Shift+Tab, Escape and portrait emulation. Physical tablet play remains unverified.

[Menu shortcuts](proofs/expedition-first-Xlwdq7iT/shortcuts.webp) show the Mac party and journal above the Chrome roster and map. Both tours also exercised Bags, Crafting and Equipment. [Gathering in Moonfen](proofs/expedition-first-Xlwdq7iT/moonfen.webp) shows search area guidance and the saved harvest. Clicking a visible Moonblossom from 5.8 m away walked Oren there and collected it. The flower and seed stack remained in Bags after a cold restart.

[A 923-second browser playthrough](proofs/expedition-first-Xlwdq7iT/fresh.webp) with a fresh Treant Skald reached level four, recruited Brin, survived the first ranged pack and wiped on another. The player released, traveled 49 m to reclaim, recalled and saved with 84 gold. [Handoff and saves](proofs/expedition-first-Xlwdq7iT/switch.webp) show the corrected quest destination and Brin returning to Auto after forced leader transfer. The bottom pair show Adventures while fallen on Mac and while a spirit on the web. [Night travel in Coldwater Reach](proofs/expedition-first-Xlwdq7iT/coldwater.webp) compares the same encounter before and after changing terrain light, armor highlights and rain visibility.

All 38 career simulations completed the origin route without a knockout. A level-two Skald with a +7 bow lost 4 of 36 HP to Hushwing’s opening circle and none when moving out. The level-three wolf defeated every idle build and lost to all 38 active builds. The ranged jelly lost both ways, with mean minimum health of 42.7% idle and 74.1% active. At the linked level-five watch, idle solo and duo parties wiped, while an idle trio fell to 25%. Active play kept the three groups above 37%, 66% and 66% respectively. These are scripted comparisons. The first browser playthrough preceded the Hushwing adjustment.

[Native Moonfen](proofs/expedition-first-Xlwdq7iT/native.webp) covers the revised Hushwing opening and a second cold restart. The level-two Skald strafed 4.45 m clear of the 2.35 m warning circle and took no damage. Restarting preserved story step 8 of 10, position, 12 gold, the equipped bow and loose gear. Both first-session checks used automated inputs and isolated saves.

[Compare all nine jumps](proofs/expedition-first-Xlwdq7iT/poses.webp) on Metal. The left half uses normal motion, the right half uses reduced motion. [Chrome close camera](proofs/expedition-first-Xlwdq7iT/travel.webp) shows a human and a merfolk before takeoff and in the air. A jump keeps the ground position and shadow under the hero. Tapping Space in the air cannot start a second jump.

Reproduce from a build-only web export with the port in FIELD_PORT. These checks use disposable companies.

```sh
(cd server && KITHLANDS_CAREERS=1 KITHLANDS_FOUNDER_PRESSURE=1 go test ./cmd/mill_preview -run '^Test(CareerOrigins|ThirdLevelPressure|ReedWatch.*|GuardianSwaps|MoonfenGuardianOpener)$' -v -count=1)
export FIELD_PORT=20487
scripts/expedition.command build
node client/e2e/expedition-work-camera.mjs "$FIELD_PORT" --controls
node client/e2e/expedition-turn.mjs "$FIELD_PORT" --jump
godot --headless --path godot --script "$PWD/scripts/field_jump_test.gd"
node client/e2e/expedition-gather.mjs "$FIELD_PORT"
node client/e2e/expedition-gather.mjs "$FIELD_PORT" --craft
node client/e2e/expedition-storage.mjs "$FIELD_PORT"
node client/e2e/expedition-party.mjs "$FIELD_PORT" --workshop --headless --mouse
```

For the Mac app, launch the executable with FIELD_PROOF set to a new local capture prefix and FIELD_CONTROLS=1 FIELD_FOUNDER=1. Run the server checks with make test, make validate-data and make balance-sim. The full Go suite passed during integration. The later patrol and control adjustments were checked separately.

[December 13 pause, open issues and Mac/browser wave comparisons](EXPEDITION_HANDOFF.md)

## December 13 · Timing a guard

[Compare the Pilot's countdown with the party portraits](proofs/expedition-clock-3f2dolxA/README.md).
The Aftershock drill holds the last confirmed warning through pause
and resume. A blue Guard label means the next hit should be reduced.
A red warning can appear while a shield is active if the shield will
run out too soon. Automatic defenders use the same forecast.

## December 13 · Room for the back line

[Compare the healer's route in Chrome and on Mac](proofs/expedition-crossing-xvjHXmqz/README.md).
Ranged companions look for a way around engaged melee enemies. The
class drill opens with Kest in front and two allies at range. Try the
wide camera on a tablet to keep all three in sight during a handoff.

## December 13 · The old toll road

[Compare the road in four directions](proofs/expedition-watch-TEp2JUWE/README.md).
Use **Range drill.command** to see the Copper Thief at Brokenwatch. Look
for the broken wheel by the arch. The bottles and copper coil connect
this spot to two local stories. The chest remains a separate object.

## December 13 · Repeated journeys

[Compare Chrome memory across the same 108 stops](proofs/expedition-handles-3dv53SLp/README.md).
Reusing released WebGL identifiers reduced JavaScript heap growth by 93%
on that route. A separate 180-stop test excludes retained console logs.
The Mac application uses Metal and needs no change to its graphics tables.

## December 13 · Narrow passages

When both flanks close, ranged companions try single file behind the tank.
[Review combat views, travel memory and cooldown cost](proofs/expedition-tempo-bjxnkK83/README.md).
Browser graphics handle tables still grow during travel.

## December 13 · Following a moving target

[Compare a hit, a heal and a target marker](proofs/expedition-flight-Rubey3Ao/README.md).
A shot follows the recipient up to contact. The trail then fades in place.
Reduced motion uses a steady line for healing. When the quest panel shrinks,
the enemy below it has room for a health marker again.

## December 13 · Range practice

Try **Range drill.command** for a solo exchange at 5.4 m. Use **Class
drill.command** for party handoffs. Ranged companions look for space
when a second melee enemy closes in. The browser loads terrain after
character selection and can retry a damaged archive without repeating
creation. [See both fights and download measurements](proofs/expedition-amber-NYl0iNOC/README.md).

## December 13 · Room to cast

When a wall blocks both rows behind the tank, ranged companions try each
side. Look for Alden’s gold crest leaving the palm or shield. The three
hybrids have their own starter shoulders. Kest wears feathered plates as
an Ironbound. [Compare the outfits and check the drill](proofs/expedition-sunrise-ZcLCBZSr/README.md).

## December 13 · Ranged handoffs

[Inspect the before and after shots](proofs/expedition-range-tPoFbjGT/README.md). Once the tank engages,
switch to Brin or Alden. The camera eases back to include the target, keeping
your compass direction and zoom setting. Reduced motion skips this adjustment.

## December 13 · Reading a party fight

[Mac and Chrome captures and test commands](proofs/expedition-cadence-vitei3pz/README.md)
cover the three class icons, distinct cast sounds and overlapping effects.
Read-only browser drills can use a separate port if another version is open.
Regular adventures still keep one server per save.

## December 13 · Classes and combat distance

[Compare all 38 combinations](proofs/expedition-classes-1calfDYR/README.md). In **Class drill.command**, switch from the Ironbound to the Skald or Oathkeeper and watch the party adjust its distance. A Copper Thief, Moss Jelly or Undertow Archivist can now fire from a distance. Break line of sight to prevent the shot.

## December 13 · Healing during a handoff

[Incoming healing](proofs/expedition-triage-t9R19hWr/README.md) appears as stripes on the patient’s health bar. The number beside the spell shows the caster’s remaining mana.

## December 13 · Vesper’s thorn collar

[Three orchard spells](proofs/expedition-briar-xMuNZd7w/README.md) follow the original warning through changes in Vesper’s health. Interrupt with Daze to stop the release or move out and watch it land on empty ground.

## December 13 · Smaller landscapes

The eleven landscapes take 29.5% fewer bytes combined. Each downloads only when needed. [Browser loading measurements](proofs/expedition-launch-KSgsfR59/README.md) include cold starts, saved reloads and retry checks.

## December 13 · Returning to your adventure

The compass stays on screen until your hero or saved landscape is ready. [Compare Glasshouse Hollow and Ashfall Orchard on startup](proofs/expedition-arrival-frZL4fIF/README.md). If a download fails, use **Try again**.

## December 13 · Braids and beards

In **Choose Your Hero**, zoom in on Brin and turn him to the side. Look for three braided bundles passing over the collar. Try Mira and Vara with a different hair dye. [Compare the Metal portraits and all nine creator turns in Chrome](proofs/expedition-groom-frZL4fIF/README.md).

## December 13 · Choose your loot

Press **Y** or tap a [glowing enemy](proofs/expedition-aidline-9rRsU4JI/bat.webp). Take one row, inspect gear with **i**, or choose **Loot all**. Auto-loot starts off. Toggle it here or in **B → Satchel**. If a contract sends you straight home, look for the [champion’s pouch at camp](proofs/expedition-aidline-9rRsU4JI/camp.webp).

Direct healing now checks for walls before and during the cast. Move around the obstruction if Mend says **Blocked**. [Reproduce the loot and healing checks](proofs/expedition-aidline-9rRsU4JI/README.md).

## December 13 · Black Flood

Open **Black Flood drill.command**. Once the Pilot begins casting and Wildfire is ready, press **3** then **5**. Rook keeps casting while Alden interrupts. Try **F8 → Retry fight** and set your companions to Auto through **T**. [See the opening camera, keyboard and touch runs and 28 matched fights](proofs/expedition-captain-jYrwE1SM/README.md).

## December 13 · Stop the second hit

Open **Aftershock drill.command** and enter the fight. Use **2** to shield the party. Watch for double arrows and press **5** to interrupt, or move beyond the rim. Try **F8 → Retry fight** and interrupt the first cast instead. [Compare keyboard, touch and Mac runs](proofs/expedition-echo-Ld1l0lAo/README.md).

Auto tanks now save Bulwark when only a teammate is in danger and they have yet to learn group protection. A low-health tank can still guard. Party-wide protection needs level four and three heroes.

## December 13 · Loot and cloaks

[Try the Mill Bat drop](proofs/expedition-drape-pZ6PBEwn/loot.webp). Tap the gold sparks or press **Y**. Take one row or use **Loot all**. For automatic pickup, check **Auto-loot** here or in **B → Satchel**. It starts off.

[Compare the seven cloak cuts](proofs/expedition-drape-pZ6PBEwn/README.md). Press **Z** for close zoom, **H** to hide the HUD and drag with the middle mouse button to look from behind. Run, then stop to watch the hem settle.

## December 13 · Repeat a boss fight

Use the new Mac browser package. Open **Aftershock drill.command**, then press **2** for Bulwark. Open **Drill** with **F8**, select **Retry fight**, and try **5** for Daze. [Compare attempts and timing trials](proofs/expedition-reprise-0S1ChHaj/README.md). Each retry restores the original warning and party. The same menu is available in the Vesper and Iron Steward drills.

## December 13 · A drop at the mill and a garden at camp

[Check the Mill Bat drop](proofs/expedition-canopy-fsQfRq66/loot.webp). Press **Y**, take the coins and close the window. Look for gold sparks until you take the last item. **Auto-loot** is optional.

[Compare the camp garden](proofs/expedition-canopy-fsQfRq66/README.md). Close the Garden after watering. At close zoom, the view rises to show the seedling. Rotate to the side to see both hands on the can.

## December 13 · Keep the work in view

[Compare the approach, arrival and reaching pose](proofs/expedition-frame-gypWeMLU/README.md). Press **Z** before approaching the Last Bloom. Watch the camera include the planter and return to your chosen zoom after the puzzle. **H** preserves the tight portrait.

## December 13 · Kiln silkmoths

[See the Last Bloom in Ashfall Orchard](proofs/expedition-silk-7moOeHik/README.md). After the Cinderling, cross the eastern bridge and pause at the bronze wheel. Use the default camera to see both moths climb as you approach and descend when you leave.

## December 13 · Practice the first drop

[Start beside the Mill Bat](../README.md#practice-the-first-drop) with a separate party. Collect just the gold and check the remaining drop. The browser package passed both manual and automatic pickup across a restart.

## December 13 · Aftershock drill

[Compare Daze, Bulwark and a dodge](proofs/expedition-wounds-xnB84o82/README.md). In the Mac browser package, open **Aftershock drill.command** and press **Enter the fight** when ready. This starts a temporary party at the Nameless Pilot. If you take an unguarded blast, check the healing penalty in your party frame. Try **5** to stop the cast entirely.

## December 13 · The first drop

[Follow one drop through a restart](proofs/expedition-entry-Bb9PcisH/README.md). Tap the gold sparks or press **Y** to inspect the contents. Use **B → Satchel → Auto-loot** for automatic pickup. Eleven enemy models now download with the field, reducing the initial browser asset pack by 14.3%.

## December 13 · Shell beds and broken basalt

[Compare the reef and orchard](proofs/expedition-talus-X8pBf6Z4/README.md). Look near the dial in Glasshouse Hollow or the bridge in Ashfall Orchard. Press **Z** for a close camera and **H** to hide the HUD. Both regions use one generated tile. The smaller bake saved 156 KB over the first version and added 363 KB to the original shared scenery pack.

## December 13 · Return voyage

[Three bosses and the second circle](proofs/expedition-chorus-ixr3OeXN/README.md). The colored mark shows where the attack just landed. Watch the new red circle if several heroes were caught. Move out or interrupt before the second cast finishes. Checked Ilyra, Morr and the Nameless Pilot on Mac and in Chrome. A fresh browser can now resume directly at Ilyra's bridge without missing the Fenn model.

## December 13 · Kest and Oren

[Compare the two sculpts](proofs/expedition-wood-VrufGAfJ/README.md) in the creator and in six eye poses. Kest has a layered feather bridge and Oren's bark now curves around a moving mouth. All nine playable faces pass both glance directions at four appearance settings.

[Follow a Mill Bat drop through a restart](proofs/expedition-wood-VrufGAfJ/loot.webp). Select the glow or press **Y**. Take individual rows or **Loot all**. Auto-loot starts off and can also be changed in the Satchel.

## December 13 · Portraits and glances

[Compare the new faces](proofs/expedition-faces-U44OHObQ/README.md). Turn Mira or Vara in **Customize appearance** to see the revised crown and side locks. Seven humanoid rigs now follow their own eye sockets during a glance. Checked in Mac Metal and Chrome, including portrait touch emulation.

## December 13 · From cache to workshop

[Follow the first craft](proofs/expedition-lessons-au6Nb2m4/README.md). Open Crafting with **K** or from the Satchel. New cache lessons appear first. Review a primary trade before spending a slot, then return to the recipe and visit the bench. All nine default founders earned the bonus in Chrome. A portrait map fix kept a tap on Fathom Quarry from activating the trainer underneath.

## December 13 · Gold on pickup

[Compare manual and automatic pickup](proofs/expedition-coins-L1RA5Vpg/README.md). The bag shows new gold separately from its balance. Chrome preserved unclaimed gear and the auto-loot preference across restarts in separate runs.

## December 13 · Walk to a side trail

[Choose either named trail](proofs/expedition-trails-ff7XRNb4/README.md) on the homeland map. Both buttons leave the final discovery to the player. All nine default founders reached a cache and crafted at their workshop in server tests. All nine made the trip to the chest in Chrome, including a touch-only run for Alden and a second map selection after combat for Kest and Vara. Moving the cursor over a skill still opens its details. Closing the map over a skill leaves the reward visible.

## December 13 · Ice reader and bell founder

[Compare two revised landmarks and all nine cache approaches](proofs/expedition-frost-Gex7W2kC/README.md). Vara’s cliffs now display a broken dial and suspended name tablets. Sol’s surviving arch carries a cast bell above the tideline. The Mac and Chrome review mode now visits every cache without relocating resource nodes. See the proof for the intermittent shutdown warning and reversal timing.

## December 13 · Companions in a mixed fight

[Watch Rook change targets](proofs/expedition-priority-SuZJvi36/README.md). With Avoid aggro enabled, Rook can help on the Ink moth until Alden secures Scrip. Basic attacks now consider actual reach and threat during target selection. Focus orders, skill priorities and paid casts retain their own targeting. Checked in desktop Chrome and portrait touch emulation.

## December 13 · Preview a class in motion

[Try a level-one skill](proofs/expedition-practice-q730d8wg/README.md). Press the play symbol beside the starting skill on **Choose your hero**. Turn the model to keep a preferred angle. Only **Begin adventure** creates the character.

## December 13 · Helping companions get around a blast

[Stormbreak replay](proofs/expedition-evasion-tpuJTD4k/README.md). With **Dodge blasts** enabled, mobile companions check for room on either side of a warning. In the Iron Steward drill, Alden reached melee range before impact while Rook stayed under player control. The player must still move Rook.

## December 13 · Two hidden caches

[High Pines roost and Splitstone lift](proofs/expedition-roost-jjXJabki/README.md). Look for three pale eggs above the High courier’s trunk and a suspended load of blue ore behind the Survey crew’s strongbox. The new scenery clears the walking routes in both regions.

## December 13 · Moonwell and Watch Cord

[See the fight and the nine-hero gallery](proofs/expedition-handoff-gJd9L4TP/README.md#reading-the-floor-through-two-spells). Mira's petals and Alden's woven strands leave the center open. All nine heritage effects respect reduced motion and follow sloping ground. Enemy warnings draw above friendly effects.

## December 13 · Fast handoffs

[Switch to Mira and cast immediately](proofs/expedition-handoff-gJd9L4TP/README.md). **F3 → 9** uses Moonwell even before the hotbar has refreshed. **F1 → 9** returns to Alden for Watch Cord. Tested in a boss fight with keyboard and emulated touch.

## December 13 · Shoreline rendering

[Inspect the four districts](proofs/expedition-banks-qsoJPtMG/README.md). The renderer skips buried water and submerged ground while preserving a band around each shore. The matched Chrome views used 7.9–24.3% fewer primitives. Mac and Chrome kept similar frame rates. Physical tablet testing remains open.

## December 13 · Mill current

[Watch the wheel in motion](proofs/expedition-foam-5SV2cHV4/README.md). The lowest blade now moves downstream and the foam follows the paddles. Checked on Metal and Chrome, including a browser fight at the bridge.

## December 13 · Movement and enemy loot

[Replay the run and inspect the drops](proofs/expedition-tempo-GZph7wIz/README.md). All 120 movement timing cases passed. Tap the golden sparks or press **Y** to inspect a fallen enemy. Take one row or choose **Loot all**. **Auto-loot** starts off. Change it in the loot window or under **B → Satchel**.

## December 13 · Slow walking

[Compare the planted steps](proofs/expedition-walk-Yeo7jA5K/README.md). Hold **Shift** with WASD or the arrows, or move the touch stick slightly. Eight walking rigs passed 96 slow travel and stopping cases. Fenn swims. Chrome tests covered keyboard speed changes and emulated touch. Physical tablet review remains open.

## December 13 · Compare a drop before taking it

[Inspect the same gear on the ground and in the satchel](proofs/expedition-compare-rdhUX9PM/README.md). Hover or choose **i** to see who can wear it, stat changes and set bonuses. **Esc** or **Back to loot** returns to the list. **Take item** collects that piece alone. Checked on Metal and Chrome with touch emulation.

## December 13 · Loot within reach

[Inspect a fallen enemy](proofs/expedition-loot-kZsY9G/README.md). The prompt shows gold and remaining item counts. Tap the glow or press **Y**. Auto-loot starts off. Turn it on in the window or **B → Satchel** to collect when you get close. Partial pickup, restart and collection checked in Chrome.

## December 13 · Ashfall kiln

[Compare the revised stonework and metal inlays](proofs/expedition-kiln-hHPq2mw9/README.md). Both sizes and 16 approaches passed. Metal held 60 FPS. Chrome repeats held 30 FPS on both revisions after a 120 FPS first baseline. Browser timing remains open.

[Promises at the council](proofs/expedition-tales-LQL9IEXH/README.md) ·
All nine founders preview the two quest routes before committing. Chrome
checked every council. Metal and Chrome checked both benchmark homelands.
A full guided run followed the children's route through the orchard to
Rook joining Alden at camp. The two-slot [preview](EXPEDITION_DELIVERY.md)
uses separate staged saves.

[Settings recovery](proofs/expedition-options-XThaI05i/README.md) ·
A failed first read no longer enables a full write of temporary defaults.
A compass edit waits for the read and sends only changed fields. Chrome
verified retry and saved keys, audio and tracking. Metal verified preview
cancellation and a saved motion setting. Malformed preferences stay intact
on disk and the server accepts a repaired file on retry.

[Loot visibility and hand studies](proofs/expedition-joint-lM2T5hBO/README.md) ·
Chrome and Metal showed a wider rim at field zoom. Chrome verified a partial pickup through restart. All ten creature families passed both single-reward cases. Nine founders have continuous palms and Fenn has articulated webbing.

[Save, switch and return](proofs/expedition-haven-6UEz4zhN/README.md) ·
A rapid F2 → F8 previously dropped the handoff behind a pending step.
The saved file, its copy and the resumed party now agree on Rook.
A lost copy reply can be checked safely. Chrome verified the full
round trip between two distinct parties. Metal verified the menu,
keyboard focus and return to the den.

[Responding to Briar Circle](proofs/expedition-grove-x3h9Zmdy/README.md) ·
The action bar marks a ready response while the target threatens an ally.
The browser driver interrupted the cast and finished the fight. Metal
showed the same cue. In 126 scripted rematches with Oren, the two
default basic-only wipes occurred on seed 2048. No profile defaults
or damage values changed. A third seed added 63 fights. [Touch and
desktop pickup](proofs/expedition-grove-x3h9Zmdy/README.md#from-cast-to-collection)
verified the full title, 68 gold and both items after the fight.

[Full requirements and delivery checklist](EXPEDITION_GOAL.md) · [Play guide](EXPEDITION.md) · [Art workflow](EXPEDITION_ART.md) · [Mac distribution](EXPEDITION_SIGNING.md)

[First casts and Vesper](proofs/expedition-crest-z4BuikK6/README.md) ·
Matched Chrome and Mac hunts show the terrain under the eruption and surge.
Two runs of the 27-party comparison matched across all 81 fights. The
browser package now includes a Vesper drill with the earned checkpoint
used by the Alden, Kest and Oren group. [A separate Oren comparison](proofs/expedition-crest-z4BuikK6/bloom.csv)
found no reduction in tank knockdowns when holding offensive Bloom.
[Heartwood Den](proofs/expedition-crest-z4BuikK6/README.md#heartwood-den)
now has root-covered walls and clearer targeting cues.

[Loot shortcut and compact scenes](proofs/expedition-tiles-R9uk2EvM/README.md) ·
A live Mill Bat fight, two simultaneous drops, touch selection and save
recovery cover manual pickup and the optional auto-loot switch. The Mac
and Web release packs loaded all tested scenes. Chrome entered and resumed
the field with a separately cached landscape.

[First hero startup](proofs/expedition-arrival-MqJ3fRVV/README.md) · Original 86945e5c and
revised Mac release packs ran in five fresh processes each. The new entry
gate fails on the original and passes on the revision. Both builds completed
two Chrome creation and resume runs each. Motion tests started with four
different enemy collections. Audio routing, mixed samples, contacts, grade,
fog, all 880 client tests, Prettier and the client build passed. Browser
pack size barely changed. Full startup still takes several seconds.

[Woodland placement](EXPEDITION_ART.md#check-the-vale-woods) · After 9d464d1f,
the headless Mac comparison measured 47.85 ms for a full scan and 28.04 ms
for the column filter. Seven seeds matched exactly. Water and vegetation
checks also passed. The locally signed Mac app completed the 16-shot founder tour
(shelf-tiWuJxEL/woods.webp). The rebuilt Chrome release passed the Mill Bat
fight, loot inspection and pickup (shelf-tiWuJxEL/wood-loot.webp).
The remaining startup time needs separate profiling.

[Distant reef and rough water](proofs/expedition-shelf-tiWuJxEL/README.md) · The horizon test passed all eight final views.
Verified 28 comparison pairs, 880 client tests, the client build, 13 targeted
Go tests, imported assets, climate, water, vegetation and the Mac signature.
Manual pickup, portrait Auto-loot and a restart passed on the browser package.
After b7e579da the benchmark hero stands clear of the patrol and flower.
Real arrivals use the refuge.

[Reef light and vent smoke from above](proofs/expedition-columns-SphbuLIG/README.md) · The two effects passed camera sweeps
on Metal and Compatibility. Chrome and Mac comparisons cover 32 pairs.
The side study revealed the seabed edge addressed above.

[Choosing among fallen enemies](proofs/expedition-piles-93bGkiGj/README.md) · Desktop and touch cycling, a Mac founder run,
a live Chrome fight and full-pack overflow across a save and reload.
The latest movement order replaces stale loot approaches.

[Reef and orchard comparisons](proofs/expedition-botany-93bGkiGj/README.md) · Verified both renders with and without the HUD,
four orbit angles, two Chrome battles and the packaged Mac founder tour.
The repeat native test measured 59.5 FPS in the reef and 60 in the orchard.
Other regions and startup performance remain open.

Work continues on `codex/old-mill-3d`. The old release ledger covers the previous build. All proof files below are local to this checkout under `client/tmp/`. Use a new prefix and disposable save for every run.

## December 12 · Item names in the loot window

[Desktop, touch and scrolling](proofs/expedition-panel-qIXYEKuk/README.md)
after f36457ea. Long names wrap above the detail line. The full Go
suite, targeted loot and contract tests and balance simulation passed
for the enemy changes. The 880 client tests, build, formatting and
local Mac signature check passed for the panel.

## December 12 · Glowing fallen enemies

[Before and after, ten rigs, live touch and restart](proofs/expedition-fallen-SX2uFAaF/README.md)
after 9ed4719b. The server associates each manual drop with its fallen
enemy. A creature settles on the grade, catches gold light and holds
its pose until the last item is collected. Pouches still work with
old saves and respawned enemies. Raised glints over large bodies after
the first studio review. Mac and Chrome recorded 18 animation frames
each. The Chrome party took gold, restarted and collected the same rare
item. Native pickup and ad hoc signature verification passed.

## December 12 · Mill Warden shoulder caps and loot checks

[Creator, four camera angles and live drops](proofs/expedition-metal-bn1hl8WZ/README.md)
after 1e724d00. Forged steel on the outer shell picks up the color of each
region. The shaded side remains dark. All 27 shoulder replacements passed.
Rebuilding the asset produced identical bytes. All 880 client tests, the
client build, Go loot tests and local Mac signature check passed.

## December 12 · Reflected light and color in the benchmark worlds

[Three iterations, matching camera views and live fights](proofs/expedition-grade-9dE5o5Hk/README.md)
after e8ef58ed. Reviewed both scenes on Mac and Chrome with and without
the HUD. Added noon, night and adverse weather checks. The browser
median moved closer to native in both scenes. The darkest shoulder
still loses detail. Other regions remain open. Both grade checks, the
880 client tests, client build and Mac signature verification passed.

## December 12 · Manual loot and Auto-loot

[Browser and Mac pickup evidence](proofs/expedition-loot-vDg2eOYN/README.md)
after 16813508. Tested a real Mill Bat fight, two separate pouches,
gold before gear, portrait touch, server restart and disabling Auto-loot
from B. Manual drops keep their rolled gear across saves. A native
preview mismatch led to a regression test for every class pairing.
After 9f029739, the browser also reopened a partial pile after walking
away, saving and restarting the server. All nine rare hunt routes now
find the trophy by item ID and take its row after the fight.

## December 12 · Adventure cards and typing

[Inspected browser flows](proofs/expedition-shelf-IAbqmyNp/README.md).
F8 cards show the current party and objective. A failed save or copy
disables slot selection through a resize. Retrying succeeded. The Web
creator processed the final letters before switching focus in a
zero-delay name entry and reload.

## December 12 · Compare homelands in the creator

[All nine Mac panels, browser and portrait comparisons](proofs/expedition-homes-iqw0sfvs/README.md)
after 677d10fb. Inspected all nine cards on each layout. The Mac tour
captured 23 frames. Both final browser runs preserved a named draft through
the comparison and subsequent save and reload. The client build and all
880 tests passed. One earlier fast typing failure did not recur in isolation.

## December 12 · Finish the turn and time each step

[Mac before and after, Chrome founder checks and test commands](proofs/expedition-turn-GiQJiIiw/README.md)
after 6b9487b1. A single short reverse step now finishes turning after
arrival. Leader footfalls follow stance and moving tail beats. Verified
all nine founders at 30 and 60 Hz, plus the short reverse at 120 Hz.
Inspected the live Alden and Fenn routes and the Mac founder tour.
The 880 client tests and build passed. No save format or combat rules changed.

## December 12 · Release hidden terrain and short sounds

[Matched travel runs, tile re-entry and web audio](proofs/expedition-travel-64ivS2UX/README.md)
after 8e7fa475. The baseline visited all nine homelands 20 times per
platform. A separate test caught hidden tile rings in two other lands.
Both now release on departure. A web effect deadline protects the
12-voice budget. The no-input retest peaked at one sampled voice.
The cause of the earlier saturation is still uncertain. The normal
party and audio checks passed in party-orders-c20WhE. Inspected
travel-64ivS2UX/practice.png on the [stocked preview](EXPEDITION_DELIVERY.md).

## December 12 · Compare gathered stacks

[Chrome comparison, Go tests and Godot list check](proofs/expedition-stacks-1OCOLe/README.md)
after a0993143. Added Largest stacks and switched Value to the total
for each stack. All six sort choices passed in the workshop. Repeated
packing preserved assigned gear and the adventure reloaded in portrait.
The storage race tests, 880 client tests and Vite build passed.

## December 12 · Clear the kiln hub and vary sediment

[48 matched frames, live puzzle and combat, timings and commands](proofs/expedition-kiln-8nIMRtfA/README.md)
after 394d6a38. Moved the Last Bloom and all its visual anchors away
from the hero's standing point. Clicking the flower and solving all four
moves gave Rook three mastery points. Reused the portrait light and
existing terrain maps in the two benchmark climates. Native performance
dipped to 57.6 FPS during exports and held 60 on the isolated repeat.
Chrome stayed above 118 in these views. Client tests passed 880 and
the production build succeeded. Other climates still need review.

## December 12 · Recover the compass after defeat

[Seed sweep, matched replays and commands](proofs/expedition-packing-wNZkHIZi/README.md#return-voyage-follow-up)
after b5d1f129. Full Go tests passed once but the parallel run lost a
party. Two of 34 selected seeds reproduced the same defeat. On both,
the company cleared from the saved checkpoint after changing companion
orders. Auto from departure avoided every down. The regression now
covers both outcomes and an unaided clear. No changes to combat rules.

## December 12 · Give the boots the last space

[Original and revised bags, stacks, vault, tests and Mac tour](proofs/expedition-packing-wNZkHIZi/README.md)
after ccac5841. Go now considers competing pack assignments. A comparison
against all 4,096 eligibility combinations in the four-piece test caught
no mismatches after correcting a cycle. A level-10 buyer's level-12 boots
stay locked in the company bag. Both commission systems check the promised
destination at confirmation. The reserve replay passed on repeat after a
browser fetch error. The campaign suite exposed a separate Black Flood wipe.

## December 12 · Keep Wildfire on its caster

[Before and after, handoff events, campaign evidence and commands](proofs/expedition-guardian-gdhV6vq2/README.md)
on top of c1c79522. Corrected an extra basic hit during manual casting
and applied the speed limit to the hero casting. Verified Rook's timer
through the switch from Alden to Mira on desktop and portrait touch.
Both automatic parties avoided every aftershock. Switching off Boss
evasion produced 55 and 31 aftershocks and a recoverable wipe on 7331.
The Vesper control still passed. The client passed 880 tests and built.

## December 12 · Replay Vesper with and without player specials

[Two seeds, six journeys and paired rematches](proofs/expedition-vesper-OGXRl91V/README.md)
on the shelf build. Four active runs cleared without a down. With
companion specials alone, one seed cleared at a minimum of 7% and
another wiped after Alden fell. Replaying from the same injured party
save with player skills won. Both approaches won after camp recovery.
Late guardian pressure remains open.

## December 12 · Give shared ingredients a home

[Trade shelf picker, browser reload, native smoke and commands](proofs/expedition-shelves-OGXRl91V/README.md)
on top of db67156f. Inspected mint under Alchemy and Weaving, the
portrait reload and reset. Storage tests under the race detector passed.
The client passed 880 tests and built successfully.

## December 12 · Pack directly from B

[Satchel controls and reload proof](proofs/expedition-satchel-1vyHHC/README.md)
on top of 83c53b0e. Five sort modes, duplicate helmets, three gathering
stacks and saved preferences passed in Chrome. Inspected the portrait
reload, Mac tour and two benchmark battles. All 880 client tests passed.

[Glasshouse school](proofs/expedition-pennant-XYZcws7V/README.md) in
83c53b0e. Both GPU tests passed. Cold browser transition time remains
under review. The wildlife checklist stays open.

## December 12 · Keep shafts visible during a camera turn

[Before, first pass, tuned shader and measurements](proofs/expedition-shafts-a54hbH4E/README.md)
from 2fb6edbf. The old beam disappeared at 90 degrees. Both new GPU
sweeps passed. Inspected paired HUD and clean views at 1280 × 720.
Replayed the native comparison sequentially after two slow turns during
builds. Local evidence includes shafts-a54hbH4E/wipe.png, the viewer in
field-comparison-supor20h and battles in landmark-rook-vZVwJ7 and
landmark-fenn-HMDTPL. The 880 client tests and build passed.

## December 12 · Pack spare gear for reserves at camp

[Go rules, commands and Chrome captures](proofs/expedition-reserve-HKIuxk/README.md)
on the branch after 189a28ac. Replaced an invalid two-active-tanks test
with a recruited reserve. Brin received a helmet at camp and kept it
through reload. After a vault transfer and a walk outside camp Alden
received the same piece. Inspected party-orders-5jOmY3/trail-packed.png,
party-orders-HKIuxk/recovered.png and the separate workshop run in
party-orders-NCxFyJ. The focused storage race test, Go vet and build,
880 client tests, client build and local Mac tour passed.

## December 12 · Fit collars and custom jaws

[Model changes, commands and comparisons](proofs/expedition-mantle-4eVFQWgr/README.md)
cover 27 starter looks and both browser aspect ratios. Checked the front
and turn on each founder. The ten Blender outputs reproduced exactly.
The signed local tour completed with 14 views in mantle-4eVFQWgr/release.jpg.

## December 12 · Draw the cooldown layer independently

[Comparison, playtests and commands](proofs/expedition-hud-CGkprO4Y/README.md).
The 120-frame replay used 20 base draws and 120 overlay draws. Six
matched pairs were identical. The median draw callback time fell 39%
in the isolated test. Local evidence includes filters-CGkprO4Y/hud-release.jpg,
party-orders-JC8bg7/cooldown.png and party-battle-zbHTmk/direct.jpg.
A real mouse moved during an earlier run. Rechecked hover in headless
Chrome and holds in touch emulation. Updated the pickup test to check
Auto, Newest and Name in sequence. The 880 client tests and build passed.

The first Go run caught a time-sensitive assertion in the older trail
migration test. The revised test checks each countdown against its read
time and compares the saved deadline exactly. The focused API test passed
40 repetitions. The complete rerun with `GOFLAGS=-timeout=25m make test`
passed, including 506.033 s in mill_preview.

## December 12 · Reuse recipes while fighting

[Cache comparisons and playthroughs](proofs/expedition-recipe-cache-CGkprO4Y/README.md)
include party-battle-Fj4j1j/direct.jpg and party-orders-GM8W7c/filter-portrait.png.
The three-run median for unchanged tables fell from 339 µs to 61 µs.
Replacing recipes took 176 µs longer. One of 124 tagged battle responses
included a recipe table. No change to the save format or authority of Go.

## December 12 · Filter each personal pack

[Desktop and portrait flow](proofs/expedition-filters-0Gs1y6/README.md)
with five saved choices per hero. The first capture showed empty
descriptions and a missing glyph. Corrected the label bounds and used
a text marker. Inspected party-orders-0Gs1y6/filter-portrait.png,
filter-held.png, packed.png and the reload. The Mac tour is in
filters-CGkprO4Y/mac.jpg. Physical tablet testing remains open.

## December 12 · Remember the satchel order

[Desktop and portrait Chrome run](proofs/expedition-satchel-T8ll4E/README.md)
with a disposable save. All five display orders survive the command round
trip. Checked Newest after F8 and reload in party-orders-T8ll4E/sort-reloaded.png.
Gear routing is independent. The default for older saves is Auto.

## December 12 · Crops in raised beds

[Mac and browser garden comparisons](proofs/expedition-croplight-RQENFIt1/README.md)
cover camp and regional beds. Checked 72 combinations, older flax frames,
291,741 terrain samples, 27 roofs and 880 client tests. Local captures
include croplight-RQENFIt1/viewer/index.html and party-orders-RqJDhR/harvested.png.
The Chrome run used the normal clock and saved the watered apple before reload.

## December 12 · Gathering nodes and regional chests

[Matched images, costs, coverage and commands](proofs/expedition-roots-lJnFbfMn/README.md)
on `codex/old-mill-3d` from 67858dde. Checked all 27 hollow attachments
and inspected 16 matched Mac and Chrome views including the HUD. The
profile places local specimens beside each cache for comparison. Actual
site positions are unchanged. The new contact masks also cover the
valley mint, loose harvest props and Far Roads pickups. Raised crop beds
and sharper ledges remain open.

Local evidence under `client/tmp/` includes `roots-lJnFbfMn`,
`field-comparison-ma_wp99y/index.html`, `landmark-rook-qrjQ3Z/impact.png`
and `landmark-fenn-KMHOB6/recovery.png`.

## December 12 · Ground contact across ten creature families

[Mac and Chrome views, commands and measurements](proofs/expedition-footfall-eJcLNDfP/README.md)
on `codex/old-mill-3d` from 3ba61005. Inspected 16 matched views in
Glasshouse Hollow and Ashfall Orchard. The test now mounts both regional
guardian packs before showing the eight visiting creatures. The initial
Chrome captures lacked those models and were discarded. The single
plane approximation remains visible on sharp ledges. The browser
workshop and live party battle passed on disposable saves.

Local evidence under `client/tmp/` includes `footfall-eJcLNDfP`,
`field-comparison-8k7hyzyh/index.html`, `party-orders-0iiqoo/sort-auto.png`,
`party-orders-0iiqoo/packed-twice.png` and `party-battle-4P9zcB/direct.jpg`.

## December 12 · Reef mantis and kiln newt

[Sixteen matched captures, live encounters, timings and commands](proofs/expedition-tracks-uNxoUIJ6/README.md)
on `codex/old-mill-3d` from d7fa18dc. Inspected the 1280 × 720 views in
`field-comparison-ds6xdrrx/index.html`. Moved the review camera to clear
the rail and separated the mantis eye material after examining the first
shell pattern. Animated feet, the newt's tail and both body shadows
share one plane per animal. A sharp step still needs separate support.

The bank test covers both species at three sizes, three grades for
guardians, collapse, revival and deck clearance. Highlight, patrol,
landing and stride tests passed, along with 880 client tests, the client
build and benchmark formatting. Chrome ran two isolated battles in
`landmark-rook-L1Yr07` and `landmark-fenn-4pBgFl`. Inspected the warning,
impact and recovery frames and 14 Mac smoke screens in
`tracks-uNxoUIJ6/mac.jpg`. Local releases are `Kithlands-Browser-P9LSE9ot`
and `expedition-19924/Kithlands.app`. No campaign rules or save changes.

## December 12 · Foot placement and swimmer recovery

[Captures, limits and reproduction commands](proofs/expedition-contacts-nVP5wAZU/README.md)
on `codex/old-mill-3d` from 5cec1720. Compared the lamp baseline with
Alden at both crossings in `field-comparison-wkms27xo/index.html`.
Reviewing the landing frames caught a Frostblade balancing on one fin.
The correction passed 27,000 swimming samples, all 27 outfits in starter
and upgraded gear, stride, contacts, pivot, knockdown and landing tests.
The first native font import crashed. A separate retry passed and both
release packages were rebuilt after the swimmer correction.

Inspected 14 native app screens in `contacts-nVP5wAZU/smoke.jpg` and
Chrome's `party-battle-jQUEc8/{healer,direct,resumed,normal}.jpg`.
Rook returned to the boss profile after direct control and switched to
normal after the Iron Steward fell. The signed local Mac build is
`expedition-19914/Kithlands.app`. The browser launchers are in
`Kithlands-Browser-YyN0plW7`. No save format or gameplay rules changed.

## December 12 · Check stacks after loading an adventure

On `codex/old-mill-3d` after a7408cdb, ran
`node client/e2e/expedition-party.mjs 19908 --workshop` twice.
Inspected `client/tmp/party-orders-qcZjoD/sort-*.png`, `routing.png`,
`packed.png` and `packed-twice.png`. The second run in
`party-orders-7NNl0o` also verifies one row each for seven flax, five mint
and nine iron after F8 and reload. Packs first stayed on, with one helmet
in Alden's pack and one in the shared bag. Both Go checks passed.

```sh
cd server
go test ./cmd/mill_preview -run '^Test(CommissionOverflow|Storage.*|Charter.*|GuildPatrons|PersonalPacks|PackedKit|FieldVaultPacks|RegionalTechniqueSupplies|RegionalSeedPackets)$' -count=1 -v
go test ./cmd/mill_preview -run '^Test(FieldGathering|PrimarySchoolHandoffAndGathering)$' -count=1 -v
```

## December 12 · Reflected light on characters

[Matched crossing captures and commands](proofs/expedition-lamplight-K39q6Y8r/README.md)
compare both renderers with 0b1345de. Inspected all 16 frames in
`client/tmp/field-comparison-a6nqjhoe/index.html`. The cutaway no longer
leaves a lamp halo floating over the hero. Exterior, terrain and water
checks passed. The clean browser package and locally signed Mac app were
rebuilt with ports 19908 and 19909. The Mac founder rehearsal captured 14
screens. Client validation passed with `npm test` (880 tests),
`npm run build` and Prettier on the benchmark script.

## December 12 · Glasshouse and Ashfall lighting

[Matched images, timings, techniques and commands](proofs/expedition-lights-g714VZux/README.md).
Baseline `31740dbc` and revised frames in the
[local comparison viewer](../client/tmp/field-comparison-hzffxikw/index.html)
use the same hero, two locations, two renderers and both HUD states.
The first Mac baseline lost presentation when Chrome took focus. A
separate capture at port 19889 completed. The original Chrome baseline
used 19888. Final Metal and WebGL captures used 19896 and 19897.
Full local evidence is under `client/tmp/ember-g714VZux`, with Chrome
sets `expedition-benchmark-UKU52R` and `expedition-benchmark-S9xNIj`.
The first lamp pass showed square fog edges. Inspected the revised
falloff and paving on both renderers. Exterior, water and terrain checks
passed, as did all 880 client tests and the Vite build. Cold startup
varied substantially. These tests did not involve an Android device.

## December 12 · Automatic packing and protected deliveries

[Browser and native checks](proofs/expedition-packs-osfp7i/README.md).
The old workshop path put 15 pieces in a four-slot personal pack during
the guild test. A new test reproduced the bypass with a duplicate, a
full pack and both bags full. All three now keep a protected item in
the company bag. A charter test also verifies protection against selling,
salvaging and automatic packing. Existing saves keep their assignments.

Local Chrome capture sets were `party-orders-O4Gr9q` for materials and
`party-orders-osfp7i` for the five sorts, repeated packing, F8 and reload.
Native confirmation screens at 1280×720 and 840×1020 used Go snapshots.
Logs and original frames are in `client/tmp/departure-tqwhz058`. Inspected
the 14-frame walkthrough of the signed local Mac package (19886).
The targeted Go race tests, vet, storage controls, balance simulation,
880 client tests, client build and Prettier checks passed.

## December 12 · Creator drafts, saves and browser reload

[Class comparison, save and reload](proofs/expedition-drafts-tqwhz058/README.md).
Local Chrome runs under `client/tmp/` used `regalia-dgDKXH` for desktop,
`regalia-lBOfeA` for touch and `regalia-KM53Zu` for an abrupt refresh.
The shelf test reproduced a level-10 hero appearing as level 12 with
the wrong appearance, then passed after the fix. Mac export 19883 passed
signature verification and the 14-frame walkthrough. See
`departure-tqwhz058` for studio output, Mac frames and logs. All 880
client tests, client build and formatting checks for the two edited
browser tests passed.

## December 12 · Head proportions and eye movement

[Comparison and test instructions](proofs/expedition-gaze-TsuN2Om5/README.md).
The packaged Mac walkthrough finished 14 shots on a disposable profile.
Checked nine faces and turns in Chrome at 1280×720 and with emulated touch
at 840×1020. Original desktop and touch sets under `client/tmp/` are
`regalia-n8Uzt8` and `regalia-UZmD1F`. The normal save tests completed on
`regalia-ZpzTTY` and `regalia-hTMsuv` after an earlier abrupt refresh
showed a cancelled network request. Restored headwear matched both times.
See `gaze-TsuN2Om5` for the studio results, Mac captures and diagnostic logs.
The 36 appearance, 27 headwear, stride, knockdown, swim and support suites
passed. Also passed `cd client && npm test && npm run build` and Prettier
on the changed browser test.

## December 12 · Terrain relief

[Matched sand and glass captures, timings and commands](proofs/expedition-relief-Iw40VgBu/README.md).
Inspected 16 frames, HUD shown and hidden, on Metal and Chrome. Source folders
under `client/tmp/` are `lamplight-Iw40VgBu`, `expedition-benchmark-d0omDZ`
and `expedition-benchmark-Sath9D`. Both runs finished. The client also passed
`cd client && npm test && npm run build` with 880 passing tests.

## December 12 · Workshop, save slots and loot

[Play the workshop](EXPEDITION_DELIVERY.md) · [Guide](../README.md) · [Storage](EXPEDITION_STORAGE.md) · [Patterns](EXPEDITION_PATTERNS.md)

The browser workshop fixture starts with a practice party. A new player starts
at level one. The fixture gives the leader a simulated day of rest at camp,
then learns Alchemy and checks that Herbalism appears without animal tracking.
Seven flax, five mint and nine ore occupy three material stacks. The browser
test changes loot routing and reloads the adventure through F8, checking
the rested reserve, profession and routing preference. The server tests
cover duplicate gear, full bags, locked gear, upgrades and vault transfers.

![Material grouping](proofs/expedition-workshop-Ysv4iS/supplies.webp)
![Choosing where new gear goes](proofs/expedition-workshop-Ysv4iS/routing.webp)

Reproduce from the repository root with a free staging port.

```sh
FIELD_PORT=19870 scripts/expedition.command build
node client/e2e/expedition-party.mjs 19870 --workshop
godot --headless --path client/tmp/expedition-19870/game --quit-after 240 --script "$PWD/scripts/field_storage_test.gd"
godot --headless --path client/tmp/expedition-19870/game --quit-after 240 --script "$PWD/scripts/field_tracking_test.gd"
(cd server && go test -race ./cmd/mill_preview -run 'Test(Storage|PersonalPacks|PackedKit|TrackingFollowsControlledHero|FounderTradeTracking|SurveyPerCompany)' -count=1)
(cd server && GOMAXPROCS=2 KITHLANDS_PILGRIMAGE=7331/toolsmith go test ./cmd/mill_preview -timeout 25m -run '^TestPilgrimage$' -count=1 -v)
```

The toolsmith journey covered 381 encounters, 28 reload checks and five
commissions across three artisans. The main suite ran with `make test`
before the routing preference was added. Other checks included
`make validate-data`, `make balance-sim`, and `cd client && npm test && npm run build`.
The [Android timing runs](proofs/expedition-vesper-I2CVA77S/README.md)
predate the storage changes and used an emulator.

## December 12 · Android boss timing and cleanup

[Eight Vesper runs](proofs/expedition-vesper-ryTtZtkb/README.md) isolated
sustained combat in the same arena. Default settings averaged 17.10 FPS.
With sun shadows off at 70% resolution the average rose to 20.00 FPS,
but the 95th percentile frame time stayed near 134 ms. A separate build
that prepared combat shaders early and sampled passive HUD timers at
20 Hz also failed to improve slow frames consistently. We discarded the
experiment and kept the release settings. Next, separate the cost of
processing combat snapshots from drawing the frame. Physical tablet
performance remains unverified.

The browser check used `node client/e2e/expedition-party-battle.mjs 19860 --touch --cycle`.
The selected portrait and ring followed both targets with Alden still
in control. Inspected `party-battle-W9D9Fz/lock_captain.jpg` and
`party-battle-W9D9Fz/lock_scribe.jpg`. Removed this run’s staging files,
temporary browser profile and experimental APK. Clearing older inactive
browser and Go build caches recovered another 31.1 GiB. Keep the active
checkout, saves, live previews and evidence intact.

## December 12 · Targeting release

[Play the three 5a7064de builds](EXPEDITION_DELIVERY.md). Verified the
panel's level-one start, all 14 Mac tour frames, the browser handoff,
save/reload and the Android debug signature. The [portrait readout
correction](proofs/expedition-target-pin/README.md#protect-the-party-readout)
was verified in a later build and remains to be packaged. Physical tablet
performance and sustained combat frame times are open.

## December 12 · Banks and benchmark isolation

[Fenn’s tail and fluke](proofs/expedition-motion/README.md#fenn-on-a-diagonal-bank)
cleared all 27,000 simulated poses after a correction to gathering on slopes.
Uneven terrain and contact during real harvesting remain open for review.
The browser benchmark now checks the static shell for a timing build before
starting the game. A mock ordinary server received one GET and no gameplay
requests. An isolated profile passed all four windows in
`client/tmp/expedition-benchmark-5QiXpX/report.json`. Packaging refused the
timing build. Rebuild older timing exports before running the new harness.

## December 12 · Hero preview and repeated travel

On M1 Max Metal at 1100×700, hiding the main 3D viewport until company
creation reduced the first creator's median draw calls from 316 to 254 and
primitives from 369,694 to 106,210. A second empty slot measured 317 → 254
calls. Each sample spans 45 post-draw frames after 1.2 seconds of settling.
Inspected the Alden preview, opening story, empty second slot and restored
slot one in [the local capture](../client/tmp/creator-perf-WxUhwP1W/updated2.png).
The original and updated logs and screenshots sit alongside that capture.
Used disposable saves and a staged Mac project with the current entry script.
These counts measure work submitted, not a frame-rate gain. Web and mobile
already skipped this pass. The founder tour now checks both visibility states.

[Eight circuits of nine lands](proofs/expedition-travel/README.md) recorded
zero orphan nodes across 144 native and browser samples. Long-session memory
and browser heap usage still need measurement.

## December 12 · Ninth Lock replay

[Rebuilt all three targets](EXPEDITION_DELIVERY.md) at b26116f4. [Combat shader timing](proofs/expedition-shaders/README.md) now covers the casting ribbons and enemy dissolve. The settings work in [a4355d90](proofs/expedition-settings/README.md) adds independent reset and preview cancellation after this release. Physical touch performance and long-run memory remain open.

## December 12 · Support and first encounters

[Play the support release](EXPEDITION_DELIVERY.md). All three builds use 8cc44049. [Mira’s profile walkthrough](EXPEDITION.md#try-a-healer-handoff) covers spare mana, saving burst skills and direct control. Desktop and touch-emulated tests cover the editor and active encounters. The later regional light changes are outside this release.

## December 12 · At the mill

- [Moving reflections](proofs/expedition-millrace/README.md) at the bridge and wheel in Metal and WebGL. The new atlas imports at 87,174 bytes. Water, stream and graphics checks passed, along with 880 client tests and a client build.
- [Permanent dialogue choices](proofs/expedition-dialogue/README.md) preview the reward before confirmation. [Patrol culling](proofs/expedition-motion/README.md#patrols-outside-the-camera) keeps the animation clocks running off screen.

## December 12 · Riverfolk and regalia

[Play the combined release](EXPEDITION_DELIVERY.md). Code through bebcf26a on codex/old-mill-3d. Isolated local proof under client/tmp/part-1797107891687. Inspected the live panel at hero selection without starting an adventure.

- [Founder close-ups](EXPEDITION_CHARACTER_REVIEW.md#december-12--riverfolk-and-ceremonial-headwear) include four matched Alden angles, 72 accessory views and level-one customization. Checked 36 expression builds, 27 headgear fittings, three tangent surfaces and 27 motion routes. The browser check originally sampled an outgoing response on reload. After fixing the test, both mouse and touch-emulated users created Alden, entered the world and restored Silver wings at level one. See client/tmp/regalia-mMdjy9 and client/tmp/regalia-CRyDUd. Reviewed the desktop Dawn circlet and portrait Silver wings. All 880 tests passed under `cd client && npm test && npm run build`. Vite still warns about chunk size.
- [Grounded stops and turns](proofs/expedition-motion/README.md#restarting-during-a-turn) reduced the largest sampled ankle jump in the 60 Hz test from 519.3 to 8.0 mm. Some airborne steps remain abrupt. [Enemy landings](proofs/expedition-landings/README.md) cover ten families in 120 controlled tests. Peak sampled error was 22.16 mm during collapse and 3.46 mm at rest. Live field verification across enemy appearances remains open.
- [Loot](proofs/expedition-finds/README.md) opens the specific drop outside combat. Recent sorting is per session. Combat keeps the pickup card passive.
- The Mac launch with FIELD_FOUNDER=1 and FIELD_PROOF set to the isolated mac prefix exited successfully. Inspected mac-creation.png and mac-combat.png. Android signing passed. Physical device verification remains open.

## December 12 · verify control transfer and first harvests

Build c4b0b255 on codex/old-mill-3d. [Packages and controls](EXPEDITION_DELIVERY.md). Local log directory client/tmp/paving-1797106647529. Browser profiles and saves were isolated from the campaign.

- **Companions.** Verified the [handoff preview](proofs/expedition-party/README.md#inspect-before-switching) with mouse and touch. Ran `node client/e2e/expedition-party-battle.mjs 19752 --brief` and again with `--touch --brief`. Both drills reached Normal with the Ink moth alive after the Iron Steward fell. Reviewed healer.jpg and resumed.jpg in party-battle-N8xHJB and healer.jpg and normal.jpg in party-battle-OmEUMe. The first desktop fixture server was stopped after its assertions and events file completed.
- **World.** Inspected [the Last Bloom](proofs/expedition-rupture/README.md#the-third-coal), [Moonfen](proofs/expedition-moonfen/README.md), [regional farms](proofs/expedition-crofts/README.md) and [Powers](proofs/expedition-powers/README.md). The initial full Go run exposed TestRecipeGuide assuming equal seed bonuses at all sites. The revised check verifies both the base resource and the expected regional seed. The full `make test` rerun passed, including 479.670 s in mill_preview.
- **Gates.** `make validate-data` and `make balance-sim` passed. The balance simulation covers the original campaign. The real-time drills above exercise expedition combat. `cd client && npm test && npm run build` passed 880 tests and built with a chunk-size warning. The packaged Mac founder tour exited successfully in an isolated profile. Inspected lead-creation.png, lead-combat.png and lead-homeland.png. Android has signature checks only for this build.

The [trade review](proofs/expedition-trade-review/README.md) landed after the c4b0b255 packages. It was tested in a separate desktop and portrait browser export.

## December 12 · first benchmark pass

- [x] Record both starter scenes at 1280×720 on Metal and Chrome, including a fixed camera with the HUD toggled. The instrumented renderer uses a synthetic party snapshot for reproducible placement. Ignore its camp objective and use the live tour for story and combat acceptance.
- [x] Replace orange fish with articulated striped Pennantfish and add moving luminous ribbon kelp. Break up regular bands of sand with light pools, exposed shelf and crossed caustics. Reduce visual clutter on playable paths.
- [x] Separate molten and cold crust, illuminate shoreline geometry, add motion-sensitive heat shimmer and isolate basalt seams from sand ripples. The first pass wrongly modulated heat with dune stripes.
- [x] Add three saved graphics profiles and keep window resolution, reduced motion and shadow controls independent. Check the settings page in a real browser game.
- [x] Orbit by middle drag or brackets and rotate the minimap and movement with the camera. Verify the inverse projection, reset with Home, and check both journeys from character creation.
- [ ] Recheck instructor and puzzle labels in photo mode and confirm close-up fill lighting. Check all nine regions at landscape and portrait distances.
- [ ] Check combat in both benchmarks, atmospheric depth, silhouettes, landmark legibility and movement before broader material rollout. Inspect hero and creature models from close angles. Continue improving homes, plants, settlements and distant scenery.
- [ ] Complete the remaining requirements in sections 1–16. Equipment geometry, crafting progression, AI, onboarding, dungeons, audio listening, tablet controls, sustained frame times, save migration, Android testing and production packaging remain open for acceptance.

### Reproducible runs

Use the same revision of the profiling harness in both builds. Wait for one foreground measurement to finish before opening the other. A covered Mac window can suspend rendering. The native cap is 60 FPS. The web log reports browser callback intervals, which can exceed the physical display refresh rate. These short stationary samples do not establish sustained combat performance.

```sh
FIELD_PROFILE=1 FIELD_BENCHMARK=1 FIELD_PORT=19540 PROFILE_OUT="$PWD/client/tmp/metal-$(date +%s)" ./scripts/expedition.command mac --resolution 1280x720 --max-fps 60
FIELD_PROFILE=1 FIELD_PORT=19543 ./scripts/expedition.command web
# Visit http://127.0.0.1:19543/?benchmark=1 with a fresh Chrome profile
FIELD_PORT=19540 FIELD_ORBIT=1 FIELD_FOUNDER=1 FIELD_ORIGINS=fenn,rook FIELD_SHORT=1 FIELD_PROOF="$PWD/client/tmp/orbit-$(date +%s)" ./scripts/expedition.command mac --resolution 1280x720 --max-fps 60
```

| Local prefix | Evidence |
|---|---|
| initial-1797090490761-mac | Baseline, separate run after first capture stalled under Chrome |
| before-1797090427896-chrome | Browser baseline |
| depth-1797090552576 | Rejected excessive seabed contrast and striped fissures |
| refine-1797090699626-mac | Fenn 57.4 FPS, Rook 58.1 FPS. Both median frame times 16.7 ms, 95th percentile about 25 ms |
| polish-1797090838462-chrome | Fenn 10.1 ms and Rook 9.9 ms at the 95th percentile. First rendered frame 8.18 seconds |
| orbit-1797090893594 | New founder, both regional arrivals, close view, map and camera reset |
| shore-1797091009951 | Actual browser Fenn creation, orbit, walking and F9. Found a lingering Train label when hiding the HUD |

For benchmark PNGs append `-fenn.png`, `-fenn-clean.png`, `-rook.png` or `-rook-clean.png`. Terrain validation examined 287,784 positions, 31,660 paving faces and 22 bridge openings. Fenn's swim test covered four builds and three slopes.

### Engineering references

The [published Slopwater demo](https://games.tslop.org/slopwater/) uses Three.js r180, specialized seafloor materials, depth haze, light shafts and bloom. Kithlands uses original Godot shaders. The direct inspiration is how scattered light and sand highlight shape, with a separate dark rock response. No demo assets or source code are included.

Use [Godot instancing guidance](https://docs.godotengine.org/en/stable/tutorials/performance/optimizing_3d_performance.html) for schools grouped by room, [renderer capabilities](https://docs.godotengine.org/en/stable/tutorials/rendering/renderers.html) for the Forward+ and WebGL split and [texture import guidance](https://docs.godotengine.org/en/stable/tutorials/assets_pipeline/importing_images.html) for compression trials. The web export currently compresses opaque detail images and preserves packed data maps. Measure Basis Universal quality, transfer size and startup time before applying it to normal or mask channels.

### Second pass

- The nine-homeland tour captured arrivals and close views in `nine-1797090*` using normal story entry. Each camera reset and minimap projection check passed. A later model pass replaced the courier's angular pack with gussets, fastenings and rolled canvas. Inspect these revisions again in the integrated builds.
- The guardian simulation on seed 7331 ran 438 encounters, six observed knockdowns, a defeat and 47 save cycles. The group recovered in Spread. See `fan-tactics-1797090759.log`. Three older fixtures lost fights. They now use normal party tactics and retained their assertions. The full suite passed in `verified-tactics-1797091040.log`. Repeat after section 17.
- [Companion profiles](EXPEDITION_GOAL.md#17-live-party-control-and-companion-profiles) are now a release requirement. Keep player control responsive and check the impact on encounter difficulty.

### Web texture experiment

Run `python3 scripts/field_codec_probe.py` with Godot 4.7.2. Compare decoded RGBA against the original and measure the imported payload separately from GPU storage. Rock, sand, fissures and caustics are independent data channels. At quality 0.92, the lossy geology import measured 689,356 bytes with a peak error of 255 and PSNR 18.51 dB. Basis measured 675,782 bytes with peak error 94 and PSNR 31.99 dB. The native lossless version measured 1,635,952 bytes with zero error. Use Basis for this web mask. Retain the previous oak setting because Basis grew the asset from 633,380 to 679,588 bytes at similar fidelity. Moraine lost about 1 dB under Basis so remains unchanged. Recheck shader output after any import or engine change.

### Party control and woodland trades

Section 17 passed the following checks on December 12. Browser proof uses disposable parties. Touch input here means Chrome with touch emulation. On hardware, verify long press, gestures and latency separately.

- Run `go test . -count=1 -run '^Test(Profile|PlanGuide|Tactics)'` in `server/cmd/mill_preview` for emergency handoffs, heals, threat, secondary pulls, priorities, boss switching, cooldowns, reloads and roster changes.
- In the same directory run `KITHLANDS_PILGRIMAGE=2048/profiles,7331/grand-alt go test . -run '^TestPilgrimage$' -count=1 -v`. See `live-profiles-1797092102.log`. The first route finished 290 encounters and 20 reloads with no downs. The second finished 437 encounters and 47 reloads with five downs and one wipe. Different seeds and routes preclude comparing the effectiveness of the tactics.
- Chrome proof `engaged-1797092475753-{healing,return}.png` shows F3 and F1 during a Mill Bat fight. The names denote control of the healer and tank. Everyone was healthy at the attempted heal. `touchqa-1797092652140-{healing,return}.png` shows the same fight with taps and shared action bar portraits. Both runs engaged via the server command, then switched through the UI. The touch trace shows Alden using Strike while Oren led and Oren attacking once Alden took back control.
- `caster-1797092587733-{healer,saved,boss,takeover,back}.png` covers profile editing and shared hotkeys. The isolated spell render `glint-1797092613.png` shows the three colors of the single-strip projectile. The headless field audio test passed.
- `engaged-1797092475753-timber.png` shows Crafting → Trades → Logging. The 7331/projects route completed all twelve projects with 37 encounters.
- `storylight-1797092192688-{rook,fenn}-battle-{0,2}.png` records native combat on both routes. Check the bright Rook floor against hostile targeting cues in the next pass.

### December 12 · benchmark comparisons and first hunts

Run the Metal command above, then run the web profile and point `node client/e2e/expedition-benchmark.mjs 19543` at its port. The browser probe rejects console errors even if all four screenshots arrive. With each before/after run available, use `python3 scripts/expedition_compare.py --mac-before PREFIX --mac-after PREFIX --web-before DIRECTORY --web-after DIRECTORY`. The command prints the local HTML path. It accepts either a screenshot prefix ending just before `-fenn.png` or a directory containing `fenn.png`. Keep all 16 PNGs beside the viewer.

- Inspected the matched 1280×720 HUD and clean frames from the baseline and first revision. The basalt cooled to dark glass and the bright molten channels became distinct. Fenn's sandy floor lost its regular striping and gained moving light pools. Remaining issues included fish clipped by the visibility mask, lower light contrast in Chrome and guide labels visible in photo mode.
- Corrected the fish sight lines by lifting each animal as a unit, then adjusted the sRGB terrain path. Two early browser runs produced all four shots but failed the shader check. Discarded those builds. The rerun at `expedition-benchmark-2l5OSX/report.json` has no browser errors. The corresponding native run is `reefqa-1797093042039/rematch.log`. The clean shots preserve the fish markings and make caustics visible on WebGL. Metal still produces stronger lighting.
- `field-comparison-k9z_f4m8/index.html` compares the new runs against `initial-1797090490761-mac` and `before-1797090427896-chrome`. Chrome loaded all eight region, HUD and renderer combinations, decoded both images and moved the divider by keyboard. These are fixed rendering tests before the new enemies and shoreline additions.
- Short stationary HUD samples at 1280×720 on an M1 Max showed 60 FPS in both native scenes with 95th percentile frame intervals of 16.9 and 17.0 ms. Chrome callback intervals were 10.1 and 10.2 ms at the 95th percentile. First frame was 5.93 s on Metal and 6.07 s on Chrome. The later web hunt build transferred 31,922,619 bytes in the three main Brotli payloads, excluding subsequent packs.
- Native `creatures-1797093286994.log` reached both recruitment rewards after the new encounters. It reported unreleased resources at exit. The earlier tour revealed an outdated material property on friendly envoys. Fixed in 56b15602 and checked with `godot --headless --path godot --script "$PWD/scripts/field_envoy_test.gd"`.
- Chrome `hunt-1797093328563-fenn-Bubble_skip-2.png` shows the marked surge. `hunt-1797093328563-rook-Cooling_crust-2.png` showed the instruction covering the newt and the skill bar covering part of its follow-up burst. In `focus-1797093550346-rook-Cooling_crust-3.png` the instruction sits under the cast timer and the ring clears the action bar. Both runs started with a fresh founder, advanced via step commands and let the fight play out. The second pulse did no further damage outside its radius.
- Logging rerun passed with `GOFLAGS=-timeout=25m make test` including 380.594 seconds for mill_preview. This run predates the new encounters. Run the integrated suite again.

### Encounter checks

The integrated `GOFLAGS=-timeout=25m make validate-data balance-sim test` passed on the habitat changes, including 455.950 seconds for mill_preview in `habitat-merged-1797093271.log`. The previous 27 creation journeys and 437-encounter campaign used separate disposable profiles. Recheck after equipment work. The later verbose Metal rerun at `ashrelease-1797093616989.log` completed both regions without reproducing the exit leak.

The twelve field Foley sources were auditioned. The first shell cue had a rising whistle. The revised sample breaks up the timing into two clicks and irregular escaping bubbles. The equipment creak has less pitched resonance. The headless mixer verified per-cast suppression, interruptions, second pulses and voice cleanup. A source audition does not establish final mix balance.

### Choosing a class

On codex/old-mill-3d the shared class records now describe the learning curve and one playstyle cue. The Go founder response supplies them for every available combination. Chrome previews in client/tmp/guides-1797094033319-*.png covered all 27 choices, level, starter kit and class restrictions. After shortening the Stonebreaker and Dusk Knight text, clarity-179709*.png shows both labels fit at 1280×720. This checks the selection screen separately from completing each campaign. Focused tests from server/cmd/mill_preview passed with `go test . -run 'TestFounder|TestClass' -count=1`.

### Trinket inspection

The first build hid the effect below the fold. Chrome also rendered the arrow as a missing glyph. The revised view gives the trigger and reward their own lines. Inspected client/tmp/gemcheck-1797094465784-trinket.png and client/tmp/gemcheck-1797094465784-tablet.png from a disposable three-hero save at 1280×720 and 840×1020. Comparison with an unfinished item in client/tmp/gem-1797094374200-compare.png showed its instructions. From server/cmd/mill_preview, `go test . -run 'TestTrinket|TestGear' -count=1` passed across the four combinations.

### Whole-party shortcuts

The founder suite `GOFLAGS=-timeout=25m make validate-data balance-sim test` completed with mill_preview at 565.901 seconds in guides-1797094033319-suite.log. It predates this shortcut. The new `go test . -run 'TestPartyProfile|TestProfile' -count=1` in server/cmd/mill_preview and `godot --headless --path godot --check-only --script res://party_orders.gd` passed. With Chrome at 1280×720 and 840×1020 the three server selections agreed with the selected controls through Boss, Normal and Auto. F3 moved control to Mira and F1 back to Alden while the other frames read Auto. Inspected client/tmp/squad-1797094601790-{lead,boss,tablet,handoff,return}.png. This run took place in town, separate from earlier combat checks.

### Glasshouse depth and sediment

Native and Chrome inspections showed flat distant lanes and an almost black backlit hero. A new shallow shelf blends fractured rock, sediment, crushed shell and sand using slope textures and route wear. Camera-relative water depth keeps the focus clear on zoom and resets to exponential fog on land. See [Godot Environment fog modes](https://docs.godotengine.org/en/stable/classes/class_environment.html#enum-environment-fogmode). Water density responds to a swell. The second pass reuses the portrait light at combat distance. Web still loses some backlight and bloom.

Inspected full-size fenn.png and fenn-clean.png on both renderers. Use client/tmp/depth-1797094854229-mac and expedition-benchmark-6FyBn9 for the first pass, bounce-1797094985503-mac and expedition-benchmark-bPLJX1 for the second. The second used FIELD_PROFILE=1 FIELD_BENCHMARK=1 on 19576 and 19577 and `node client/e2e/expedition-benchmark.mjs 19577`. Native 57.4 fps with HUD, p95 20.853 ms under concurrent workload. Browser p95 10.4 ms on callback intervals. Web startup 6.568s plus 4.708s Fenn transition. The benchmark substitutes a region into a stationary snapshot. Its empty journal strip and Alden are artifacts of this setup. Use live origin journeys to check quest content.

### Sunken Vault and plaza

The Dawn and Dusk contract originally used the lead hero’s home image. At the Sluice, E now opens a card with the bronze bell over its cistern. Inspected client/tmp/bell-ui-1797094869141-{council,tablet}.png against client/tmp/belltale-1797095041610-{council,tablet}.png in Chrome. Both runs used a synthetic post-Queen save. `python3 scripts/expedition_assets.py` now covers the new SVG. See [Bell Diver’s Ledger](BELL_DIVER.md) for replay rules. The full-size second-pass Rook captures above also confirm the bridge ends now meet across a fired masonry wheel on both renderers. A small plant overlaps the plaza center in the synthetic view.

### Compass and packaged play

Zoom changes the visible radius independently from HUD scale. In Chrome, client/tmp/scout-1797095388371-{prefs,wide,near,clear,settings}.png shows three ranges plus a transparent map after reload. compass-tab-1797095482948-{options,filters}.png shows the portrait panel, the locked hunter toggle and trade filters. Passed `godot --headless --path godot --script "$PWD/scripts/atlas_test.gd"` and `go test . -run 'Test.*Prefer' -count=1` in server/cmd/mill_preview.

Packaged build prior to compass zoom and delayed contact feedback. FIELD_PORT=19579 ./scripts/expedition.command app produced a locally signed Mac bundle. Ran a separate founder QA save with FIELD_SHORT=1 FIELD_ORBIT=1 across all nine regions, arrival and orbit proof in campaign-art-1797095330971-*.png. scripts/expedition-android-qa.command build produced expedition-android-cRmI9FAq/field.apk, 87,223,560 bytes. Signature validation passed. Earlier emulator coverage does not establish performance for this revision or a physical tablet.

### Region and equipment gallery

Run `python3 scripts/expedition_gallery.py client/tmp/campaign-art-1797095330971 client/tmp/company-classes-1797095472162` with this run’s local proof prefixes. The first is the Mac app journey, the second a fresh Chrome creator pass. In client/tmp/company-gallery-kf9pi4po/index.html Chrome decoded 54 images and opened the original Pine Hunter screenshot. Inspected the gallery view in client/tmp/gallery-qa-1797095594709-index.png, all nine maps, arrival and orbit contact sheets and the Alden trio. The full atlas shows repeated corridor shapes in several regions. Rook, Fenn and Sol have very different scenery but more work is needed to differentiate their travel layouts.

### Nine alternate approaches

All nine hidden areas now have two approaches, with a separate harvest on each. Original treasure IDs, rooms and drops are unchanged. The first 3D check found that the mint on Moonwell Walk lacked a standalone model. The revised route grows sage. Three turns clipped stage scenery near the treasure and now pass around it. Field terrain validation checks mesh availability and both harvests as well as the original chest.

- `go test . -run 'Test(Homeland|Hollow|Crosscut|Detour|PresentationPreferences)' -count=1` passed from server/cmd/mill_preview, as did the final `go test . -run 'TestHollow|TestHomelandHollows' -count=1` including independent timers and save recovery.
- `godot --headless --path client/tmp/expedition-19540/game --script "$PWD/scripts/field_terrain_test.gd" -- /Users/corylanou/.codex/worktrees/oldmill/kithlands/client/tmp/byways-1797095831386-final-frame.json` passed 291,661 floor and slope checks, 36,522 paving faces, 22 bridges and 26 wayside clues.
- FIELD_SHORT=1 FIELD_OBJECTS=1 FIELD_ORBIT=1 in a fresh founder QA process completed all nine, exit 0. Inspected the nine byway views and nine maps in client/tmp/outlands-1797096009799-*.png. Revised local gallery in client/tmp/company-gallery-plrz7zlw/index.html.

### Byway corrections
The integrated suite caught paths entering Coal Shrine, the Veiled Court hall and Moonfen's workshop through walls, plus missing recipe guide sources. Rerouted these three and indexed detour supplies. Rechecked with `go test . -run 'Test(CouncilHallRoutes|RecipeGuide|WorkshopServices|HollowBranches|HomelandHollows|Heritage)' -count=1` in server/cmd/mill_preview and field_terrain_test.gd (291,741 positions, 36,648 paving faces, 22 bridge openings, 26 clues). Inspected native `client/tmp/branches-1797096594752-{rook,vara,oren}-{map,byway}.png` including the changed routes.

Chrome party regression passed with `node client/e2e/expedition-party.mjs 19586`. Inspected client/tmp/party-orders-b2WDlz/{reserve,boss,portrait,leader-2}.png. Healer Normal mana 35 → 40, Boss unchanged on reload, party overrides Boss → Normal → Auto and F3 → F1 in portrait.

### Reinforcement and starter equipment
A playthrough from planting to harvest, weaving, fishing, combat, delivery and purchasing exposed a misleading body-slot label. Thornweave boosts the first party slot. It leaves the equipped garment in place. Character sheets now identify the starting weapon and material, then explain the reinforcement included in totals. Inspected `client/tmp/weavecheck-1797096752025-sheet-6.png` from FIELD_ADVENTURE=plot,mint,harvest:plot,bench,make:coat,wear. `go test . -run 'Test(WeaveSheet|FieldRecipes|FieldAdventure|RecipeReadiness)' -count=1` passed, including the five-rank cap and slot ownership across control changes.

### Reusing profile settings
Chrome QA with `node client/e2e/expedition-party.mjs 19591` passed on the finished export. A run begun before the export completed timed out on load. Inspected client/tmp/party-orders-Jk6SMu/{copy-boss,undo,edit-boss,copy-normal}.png. Copy brought the Boss reserve of 55 into Normal, Undo recovered the unsaved 40. After saving and reloading, copying Normal into Boss matched every saved setting and preserved Auto.

### Glasshouse Tide
The previous instant heal advertised three seconds of healing. Fenn now pays out six points of base healing across three one-second pulses. The first surge still applies gear and class bonuses once. A pulse cannot revive a downed hero. `go test . -run 'Test(FieldAncestry|GlasshouseTide|BoonCards)' -count=1` passed, including a handoff, save at 750 ms, resume, expiry and recall. Shared validation and balance-sim succeeded. A separate panel party at port 19592 loaded with Alden, Rook and Mira. This practice party alone starts at level six.

### December 12 evidence review
The post-route gate `GOFLAGS=-timeout=25m make validate-data balance-sim test` passed, including 679.272 s for mill_preview. See client/tmp/corrections-1797096594030.log. This run predates the subsequent Tide, archive migration and Tempest changes. The updated checklist distinguishes implemented and tested features from whole-game acceptance in section 16.

- Section 6 uses fifteen equipment slots in field_economy.json. See gear comparisons, proficiency, ownership, loot, trinket and rework tests in server/cmd/mill_preview. The 27-path armor comparison ran on Metal and GL Compatibility. See client/tmp/homepredators-67Dsjmyp/{matched-shoulders,armorapproved-starter}.jpg.
- Sections 9 and 10 combine combat simulations, the nine homeland terrain run, the real native harvest route, the twelve guild projects, trade, garden, tools, discovery, resource, workshop and recipe tests. Glasshouse Tide and Caldera now both have verified periodic effects. See [the player guide](EXPEDITION.md) and the section 17 controls above.
- [Native fauna](EXPEDITION_NATIVE_FAUNA.md), [audio audit](EXPEDITION_AUDIO_AUDIT.md), [world packs](EXPEDITION_WORLD_PACKS.md) and [Android](EXPEDITION_ANDROID.md) contain the detailed checks behind the rendering, audio and delivery rows. Android performance remains poor in emulation. Hardware and production signing remain outstanding.
- Section 14 records which flows have been exercised at least once through real screens or the game service. It does not certify every combination in every renderer. The newest nine-region and 27-class gallery is client/tmp/company-gallery-4xsndsbr/index.html. Further portrait, extended combat balance and subjective review remain open.

### Party gestures
Inspected the first cheer in client/tmp/salute-1797097277876-cheer.png and corrected the backward prop angle. Native FIELD_ADVENTURE=salute on Metal, client/tmp/ceremony-1797097353922-{bow,cheer}.png, shows both final poses. Rebuilt port 19591 and ran `node client/e2e/expedition-party.mjs 19591`. Inspected party-orders-48Bvvj/{leader-orders,cheer}.png in Chrome. The same run passed the profile editor, portrait leader swap and reload checks.

### Hostile casts and entry into Orders
Inspected the first, middle and closing frames of both starter hazards. The inner edge now tracks the server's remaining windup, with a dark line against bright scenery. The newt and mantis cast local light as they charge. Metal proof in client/tmp/spot-1797097572081/{1,5}/cast-{0,1,2}.png. OpenGL Compatibility in client/tmp/glring-1797097606401/{1,5}/cast-{0,1,2}.png. The Mac OpenGL driver issued a one-time texture unit warning in each run. Neither cast had an obvious missing surface. Chrome party check on rebuilt port 19591 passed, including direct touch activation of Cheer on first open. Inspected client/tmp/party-orders-JKH3Fv/orders.png. The older panel build defaults to a companion. Select the leader to see the same party profile controls.

### Guides and handoffs during Stormbreak
Press / and select Take command or Heal or attack? in the Guide. Shortened the tips to fit without scrolling at 1280×720 and corrected the skill icons. FIELD_ADVENTURE=orders-guide now asserts the selection. Inspected client/tmp/notebook-1797097809707-{help-rally,help-mend}.png. The native Rook and Fenn journeys reached camp and earned both recruits and two ring rewards in clockring-1797097527605.log. In Chrome the synthetic casting.json party used real 2.2 and 3 second timers during a leader handoff. Inspected client/tmp/storm-1797097824467-0.png. In the associated log, leader switched 0 → 2 → 0, two heroes lost 30 and 19 HP, both recovered and combat ended.

### Quick orders in the field
Browser run `node client/e2e/expedition-party.mjs 19591` confirmed Shift+B, Shift+N and Shift+T in sequence, preserving leader 0 and every profile through reload. Inspected client/tmp/party-orders-xdmrn8/{orders,quick-boss,quick-auto}.png. Touch panels omit the keyboard labels. `go test . -run 'Test(PartyProfileShortcut|Profile|Guardian)' -count=1` and `go vet .` passed in server/cmd/mill_preview. The prior full GOFLAGS=-timeout=30m make validate-data balance-sim test including Tide passed (821.463s in mill_preview).

### Source-model and tool audit
See [the tool inventory and rebuild commands](EXPEDITION_ART.md#reproducible-local-tooling). Installed GDToolkit 4.5.0 and Khronos gltf-validator 2.0.0-dev.3.10 under client/tmp/field-tools. Ran gdparse on six modified interface and actor scripts. Ran the source validator, compared fifteen difficult files against the exact clipped source bytes, then ran field_tangent_test.gd on both native and WebGL staging projects. All three normal-mapped garment surfaces have finite tangent data in both. See client/tmp/gltf-1797098111094-final.log. Inspected Metal client/tmp/normalproof-1797098192827-{rook,fenn}-{arrival,orbit}.png, where saturated edges still read clearly against volcanic paving and the reef.

### Clear shallows
Inspected matching Metal wheel, shallows and current shots in client/tmp/waterbefore-1797098345037-*.png and waterafter-1797098395960-*.png via FIELD_SPECIMENS=water. Ripple normals now bend an eye ray through a water surface onto a depth-dependent gravel plane. Longer paths tint the bed, and foam occludes it. The gravel reuses moraine.png. This is an approximation of a submerged bed. It does not refract arbitrary objects or mirror individual actors. Shader sources added 1,519 bytes in the asset inventory. Re-exported WebGL and checked Chrome client/tmp/spells-1797098505401-fenn-0.png for the bridge, river, companions and paired marks.

### Storm fronts and acceptance review
Six regional schedules now include a wind-driven storm. The active weather override controls rain, drapes, plant motion and ambience together. The mixer now uses the selected volume. Ran `go test . -run '^Test(Almanac|Support|Hybrid)' -count=1` in server/cmd/mill_preview and the headless field_audio_mix_test.gd against port 19595 staging, including volume after fading. Used FIELD_SPECIMENS=weather on Metal and inspected client/tmp/rain-1797098859254-weather-{Fair-0,Storm-2,Snow-4,Ash-5}.png. Weather is forced for the comparison. The mill does not ordinarily experience ashfall.

Reviewed [equipment, party and progression](EXPEDITION_SYSTEMS_AUDIT.md), [rendering and regional coverage](EXPEDITION_RENDER_AUDIT.md), and [dodging and recovery](proofs/expedition-motion/README.md). Reopened minimum equipment levels because item scaling alone does not enforce them. The new movement proof covers nine rigs and two live encounters on Mac. See [support and hybrid play](SUPPORT_AND_HYBRID.md) for party validation.

### Start fresh without deleting a company
Ran FIELD_PORT=19591 bash scripts/expedition.command build then node client/e2e/expedition-party.mjs 19591 against a temporary three-hero fixture. Inspected client/tmp/party-orders-RZpokS/fresh-{confirm,cancel,portrait,founder,return}.png. Chrome showed a level-one creator in slot 02 after cancellation and confirmation. Slot 01 restored all three saved profiles exactly. Nine occupied slots intentionally disable fresh starts. There is no permanent deletion command.

### Outcrop projection
The Go, data and balance checks through 9ff21f8f passed, including mill_preview in 454.416 seconds. Natural rock now uses three world-aligned samples from a single packed relief map. Combined slopes are transformed into the camera frame and projected onto the actual surface. Timber and paving retain their authored grain and courses. No texture downloads were added. Metal FIELD_SPECIMENS=rock comparisons in client/tmp/rockbase-1797099069081 and ridge-1797099217226 include -silver-near.png, -crystal-near.png, -byway_rook-near.png and -upland_brin-near.png. The change is subtle at normal camera distance. An earlier shader draft reused an existing variable name and failed compilation. These captures are from the corrected run.

### Picking, equipment and per-hero recovery
Ran the headless field_pick_test.gd fixture for both input modes, both actor orders and three camera angles. Inspected Metal FIELD_PICK=1 on port 19595 at client/tmp/picknear-1797099459134-{edge,selected,rotated}.png. Both projected clicks selected mill_bat after clearing the target. A first attempt let the company advance into combat and kill the target before reselection. The revised test stops outside the fight. The off-screen marker carries a distance.

See [personal item eligibility](EQUIPMENT_RATINGS.md) and [inspection and interaction motion](proofs/expedition-study/README.md). Chrome captures in client/tmp/wearer-1797099684772-{trained-bag,untrained-open,untrained-head}.png show the level restriction and the difference between Ward and Haste. [Regional architecture and browser timing](EXPEDITION_RENDER_AUDIT.md) include the triplanar shader. The checked workstreams in section 15 indicate assignments and evidence, not art approval. Android scope is the [emulator and export](EXPEDITION_ANDROID.md). Tablet performance remains unverified. The [migration soak](SAVE_MIGRATION_SOAK.md) and [long party campaign](STORMBREAK.md) predate the new item ratings.

Ran go test . -run '^Test(HeroRecovery|Profile.*|PartyProfileShortcut)$' -count=1 in server/cmd/mill_preview. Recovery persisted through reload and handoff without consuming mana on rejection. Used FIELD_PICK=recovery FIELD_SCENARIO=$PWD/client/tmp/party-orders-RZpokS/fixture.json and inspected Metal client/tmp/recover3-1797099858872-{recovery,recovered}.png. Rush showed 7 then 6 seconds while Crescent went from a fractional timer to ready. The companion and player paths both start the same server clock. A previous staging run caught equipment.gd during a write. Restaging the populated file resolved the parse error. The automated rehearsal now moves into targeting range before cycling.

### Visible returns to Ashfall and Glasshouse
After the first rescue the mother tree sprouts and the dispensary gains shell trays. Completing the repair brings buds or a stamped seal. Returning with a company reveals flowers or two wings of stock. Go reconstructs the stage directly from the chapter or completed-origin record. No additional saved fields. In the first framing the camera clipped the upper branches. A higher aim and wider camera now show the whole crown.

* In server/cmd/mill_preview ran go test . -run '^Test(HomelandRenewal|RenewalJourney)$' -count=1. Both playable journeys completed, saved and reloaded at 5/10 and 9/10, and returned with the completed appearance. Stage zero is restored on leaving for camp.
* Native FIELD_FOUNDER=1 FIELD_SHORT=1 FIELD_RENEWAL=1 FIELD_ORIGINS=rook,fenn exercises an art-only sequence. Inspected client/tmp/canopy-1797100393732-rook-season-3.png and restore-1797100327891-fenn-season-{0,1,2,3}.png. For a fixed bank camera use FIELD_BANK=1 in Rook. Inspected client/tmp/bankside-1797100061671-bank-{bare,spill,smoke,drift}.png. The light illuminates the bank and building supports. Energy varied from 1.52 to 2.10 between the two smoke frames. The smoke uses two animated sheets per vent, an approximation of scattering.
* Fresh copies from FIELD_RENEWAL_FIXTURES=$PWD/client/tmp/returning-1797100433563 passed node client/e2e/expedition-landmarks.mjs 19591 client/tmp/returning-1797100433563 after a build-only export. Chrome loaded the actual completed returns. Inspected client/tmp/landmark-rook-eGrSoq and landmark-fenn-KKZacs clean.png and zoom.png. The progression tests play the journey, the camera fixture places the party near the finished site on the return trip.
* The previous company-only XP shortcut in TestHuntScalingAndTiming left Alden below the charm requirement. Reproduced the exact rejection and used awardXP for real hero training. The test now explicitly checks the charm is worn and the original damage assertions pass.

### Rain readability • December 12

Compared native FIELD_RAIN=1 paired arrival and orbit captures under client/tmp/mistproof-1797100852391-{baseline,candidate}-{mira,vara,kest,fenn}-{arrival,orbit}.png. Moving the start of depth fog with the camera focus clears the coat, face and ground at the player's feet in the gardens, court and forest while distant silhouettes still disappear into weather. Fenn remains the underwater control. Checked native views, browser review pending.

### Regional cast warnings

[Orchard](proofs/expedition-surge/orchard.webp) and [reef](proofs/expedition-surge/reef.webp) each show the earlier ring above the new version, early, middle and late in the cast. Progress comes from the Go snapshot. The added surface curls inward for the mantis and flickers upward for the newt. The outer edge and the radial timer stay in place. One extra transparent draw per visible active native creature cast. No combat values changed.

Inspected Metal FIELD_FOUNDER=1 FIELD_ORIGINS=rook,fenn on port 19594 ending in both recruitments, client/tmp/surge-1797101106944-{rook,fenn}-battle-2.png. Mac OpenGL compatibility at client/tmp/surge-1797101106944-glb/{1,5}/cast-{0,1,2}.png compared with glring-1797097606401. Both OpenGL runs logged the previously seen one-time sampler warning. No missing texture was obvious. This effect and the foot pivot adjustment postdate the practice panel.

### Browser arrival and combined character build

The loading shell uses a 134,068-byte project scene capture. Only network progress shows a percentage. Scene setup has an indeterminate meter. Retry remains accessible and the shell transfers keyboard focus to the game. The visual change does not establish shorter shader compilation times.

- Ran `FIELD_PORT=19702 bash scripts/expedition.command build`, `python3 scripts/expedition_assets.py` (345 entries), and `node client/e2e/expedition-arrival.mjs 19702`. The last test supplies simulated loader events and waits for two animation frames after viewport resizes. Inspected [desktop](proofs/expedition-arrival/load-1280.jpg), [portrait](proofs/expedition-arrival/load-840.jpg) and [retry](proofs/expedition-arrival/recover.jpg) plus three additional sizes locally under client/tmp/arrival-KNHsSV. The earlier immediate capture retained a stale strip along the lower edge.
- Actual WebGL runs `node client/e2e/expedition-party.mjs 19702` and `node client/e2e/expedition-party-battle.mjs 19702 --touch` used disposable saves. Inspected client/tmp/party-orders-ehAh6F/{fresh-founder,fresh-return}.png. The touch replay reached Normal after the boss fell in client/tmp/party-battle-DYv2DM. Compressed JS, PCK and WASM totalled 32,515,422 bytes before the splash artwork, shell, icons and lazy packs.
- Ran `FIELD_PORT=19703 bash scripts/expedition.command app`, `codesign --verify --deep --strict client/tmp/expedition-19703/Kithlands.app` and FIELD_FOUNDER=1 FIELD_ORIGINS=alden,fenn,rook FIELD_SHORT=1 FIELD_ORBIT=1. Inspected client/tmp/gatehouse-1797102196743-{alden,fenn,rook}-{arrival,orbit}.png. The app exited after Rook's map. Both exports include Alden's revised head, adjusted damage text, the corrected bat vanes and deforming sleeve inserts.

### Party symbols at the Old Mill

[At camp](proofs/expedition-compass/camp.png), the left image uses the old pair of dots. On the right, Rook has a lightning mark and Mira has a cross. The [portrait handoff](proofs/expedition-compass/handoff.png) starts with Mira leading before and after the change, followed by Rook and Alden leading. The tank appears as a blue shield when a companion leads. The cyan diamond always represents the player. Marks use both shape and color and occupy reserved space on the chart. Tracking permissions are unchanged.

Checked `godot --headless --path godot --script "$PWD/scripts/atlas_test.gd"` with each of the three leaders at a shared point, both chart sizes and a hidden party overlay. Ran `FIELD_PORT=19704 bash scripts/expedition.command build`, `node client/e2e/expedition-party.mjs 19704`, `python3 scripts/expedition_assets.py` (348 assets), and `cd client && npx prettier --check e2e/expedition-{arrival,party}.mjs`. Inspected client/tmp/party-orders-{ehAh6F,naKNjg}/camp-preset.png and the leader-2, leader-1 and leader-0 handoffs in naKNjg. This 32,598,605-byte Brotli export includes the new enemy crests and equipment comparisons and is separate from the running browser release.

## Party rehearsals and regional techniques · December 12

The local [play guide](EXPEDITION_DELIVERY.md) lists stage 19706 for Chrome and 19707 for Mac. The practice panel at 19712 reached Old Mill with Alden leading and two Auto labels. A cold panel launch took about a minute under load. Startup and sustained frame times remain open. The separate 19713 drill opens already in combat. Running the packaged launcher twice with separate temporary saves and a test port 19714 returned control to Alden each time after taking over Mira, without creating a campaign directory. The later camp lesson and Kest/Oren changes are not in these exports.

- `make validate-data balance-sim test` passed with the nine regional techniques and Save burst logic. The field package took 473.926 seconds. The simulator covers legacy balance, not 3D party decisions. The later change to the practice fixture passed its own `go test . -run '^TestPartyFixture$' -count=1` in both modes.
- In server/cmd/mill_preview, `go test . -run '^Test(Profile|OrdersReload|CompanionOrders|GuardianProfile|HeroRecovery|Support|Hybrid)' -count=1 -v` passed 27 top-level tests. In client, `npm test` passed 880 tests and `npm run build` passed with a bundle warning. Logs are in `client/tmp/trade-1797103197794-*.log`.
- Ran `node client/e2e/expedition-party.mjs 19706` and `node client/e2e/expedition-party-battle.mjs 19706` with keyboard and again with `--touch` for the battle. Inspected the [editor](proofs/expedition-party/burst.webp), keyboard healer frame and portrait takeover in the folders listed in the guide. These checks do not validate a physical Android device.

## Targets and action bar · December 12

The [selection study](proofs/expedition-targets/README.md) and [action cards](proofs/expedition-actions/README.md) cover live Tab and touch selection, encounter mode, the casting hero’s mana, deliberate inspection, cooldown rounding and dismissal. The Go suite with the new focus flag passed in client/tmp/crown-1797104003813-gate.log (field package 500.100 s). This precedes the separate workshop hunts. The stage 19718 profile rehearsal returned from the fresh slot. Native app stage 19719 finished creation through the roster. The local browser package and matching app are in the [play guide](EXPEDITION_DELIVERY.md). The Android package is a [host-dependent debug build](EXPEDITION_ANDROID.md).

Rechecked after splitting the action bar out of field_hud.gd with the same Chrome inspection commands at port 19720 and the keyboard cycle test. Inspected party-orders-CooOK5/portrait-healer.png and party-orders-SmeqMN/cooldown.png under client/tmp. The latter shows 7.3 seconds on both the dial and inspection card. The native action tip script and gdlint passed. These were stage checks. The packaged launchers retain the earlier equivalent drawing code.

## Saved orders and two return visits · December 12

[Play the comparison camp](http://127.0.0.1:19737/) or [enter the boss drill](http://127.0.0.1:19733/#drill). See the [current builds](EXPEDITION_DELIVERY.md) and [order summaries](proofs/expedition-party/README.md#compare-saved-orders). The earlier drill and the updated camp use independent saves. The browser package at 19735 and Mac application at 19736 include the [starter and upgraded outfit contact corrections](proofs/expedition-motion/README.md). The Android build at expedition-android-SAEVO6wt predates them.

After 43500d49 gameplay changes, `make validate-data balance-sim test` passed, including 457.284 seconds for mill_preview. Logs are in client/tmp/breaker-1797105349812/profilegate.log. The 880 client tests and production build passed. Vite still warns about the older Phaser client's large bundle. The [pressure comparison](proofs/expedition-pressure/README.md) exposes the remaining Normal route balance question. The [bench release proof](proofs/expedition-rupture/README.md) includes two real early fights with clean-dodge coverage in Go.

### Matched landscape recheck

[Offline wipe viewer](../client/tmp/field-comparison-5esahofg/index.html) · [Metal frames and timings](../client/tmp/partyproof-1797106372317.metal.log) · [Chrome report](../client/tmp/expedition-benchmark-WDsq4S/report.json)

Metal used the profile command above at 19738, 1280×720, capped at 60. Web used 19739 and `node client/e2e/expedition-benchmark.mjs 19739`. Both reached PROFILE finished. Inspected all eight new PNGs at original resolution. Verified the 16 source PNGs decode at the matched size and the viewer moves by keyboard in Chrome. The camera fixture places Alden over each zone with camp state, explaining the camp action and empty objective below the region name. Use the live stage for quest and combat verification. Weather, moving fish and suspended particles differ between samples.

| Scene with HUD | Mean reported FPS | Median interval | 95th percentile | Transition |
| --- | ---: | ---: | ---: | ---: |
| Metal · Hollow | 56.4 | 16.7 ms | 25.0 ms | 1.13 s |
| Metal · Orchard | 57.5 | 16.8 ms | 23.9 ms | 0.91 s |
| Chrome · Hollow | 120.0 | 8.3 ms | 9.9 ms | 2.29 s |
| Chrome · Orchard | 120.0 | 8.3 ms | 9.9 ms | 1.20 s |

First rendered frame after engine startup took 5.995 s on Metal and 7.589 s on Chrome. These short stationary samples report frame callbacks, including the uncapped browser, and cannot establish sustained combat performance. Native frame pacing warrants more work. Dark cloth reads more clearly under the native reef lighting. The reef’s mottled floor and the orchard's glowing grid compete with character details at this distance. The ring around the orchard hearth breaks up the former flat red surface. A stray plant rises through the paving by the center of the hearth in this view. Inspect the source before changing gathering placements.
