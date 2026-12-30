# Expedition handoff

## Current playtest

[Choose a campaign and follow the latest routes](EXPEDITION_DELIVERY.md). The regular game ends at level 15. The level 20 trial uses separate saves. [The road to 60](EXPEDITION_LEVEL_60.md) tracks the current progression goals.

## December 27 playtest

Start with [your campaign](http://127.0.0.1:19728/) or the [Mac app](../client/tmp/expedition-18768/Kithlands.app). [Your first quest](EXPEDITION_DELIVERY.md#your-first-quest) covers controls, combat and saves. There are 38 race and class combinations across nine homelands. The [playable level cap is 15](../shared/field_combat.json). Level 50 and 60 calculations test how talents scale. Repeat Vault runs change the route and riddle within a saved layout.

Compare [Glasshouse Hollow](proofs/expedition-plazas-h7Yb4Qut/fenn-clean.webp) and [Ashfall Orchard](proofs/expedition-plazas-h7Yb4Qut/rook-clean.webp) before and after, then look through [all nine settlements](proofs/expedition-daylight-bbIWqL81/paired-550.webp) and [class outfits on the same race](proofs/expedition-paired-rdtPPsaA/gallery.webp).

The first two levels are gentle. On the level-three ferry, try spreading the party before the dive. In the seed 2048 automated trial, standing idle in a column led to a wipe. Spreading out cost one hero. In a separate 100,000-kill level-one bat sample, 14,684 left loot and 1,548 dropped gear. Quest and chest rewards roll separately.

The [18 acceptance criteria](EXPEDITION_GOAL.md#16-definition-of-done) are checked. Four supporting checks remain open. Test portrait workbench interaction in motion, player reaction time in combat, physical tablet performance and loading times. The tablet check includes transfer size, memory during travel and interrupted touch gestures. The December 24 count below is historical.

[Play after recruiting a third hero](http://127.0.0.1:23420/) on an isolated save. Rook and Mira accepted Elin’s quest before Alden joined. Press J to check the objective. At Wolf rise, wait for an injury, then press 4 followed by 3 within five seconds.

[Try The second lantern](http://127.0.0.1:23419/) with a separate level-two pair at Warden Elin. Accept the quest and follow the road to Wolf rise. Save Riposte for the Briar Wolf, then use Cinder within five seconds. Watch for the stun countdown beneath the wolf’s health bar. Build 26466 keeps [Staggered visible beside the wolf](proofs/expedition-notices-jvdn3q9H/stagger.webp).

[Play a level-three party](http://127.0.0.1:23415/) on browser build 26466. [Resume your campaign](http://127.0.0.1:19728/) with your original save. The active session on 26498 has [faster Vale arrivals](EXPEDITION_PROGRESS.md#december-27--loading-the-valley-alongside-the-party). The [local Mac app](../client/tmp/expedition-18768/Kithlands.app) is build 26508 and includes [solo character deletion](EXPEDITION_PROGRESS.md#december-27--deleting-a-solo-character). The browser update to 26507 waits for the previous campaign session to disconnect. See the [release checks](EXPEDITION_PROGRESS.md#december-27--local-release-checks). [Cancelling attacks, solo saves and gathering](EXPEDITION_PROGRESS.md#december-27--cancelling-attacks-and-resuming-solo-recruits) changed in this build. Both include the [practice timer fix](EXPEDITION_PROGRESS.md#december-27--visible-time-in-combat-practice). See the [forge and archive entrances](EXPEDITION_PROGRESS.md#december-27--forge-and-archive-entrances). Both account for [healing between attacks](EXPEDITION_PROGRESS.md#december-27--healing-between-attacks) and include the [third recruit fix](EXPEDITION_PROGRESS.md#december-27--a-third-lantern-on-the-road). Both builds support [starting again after nine saves](EXPEDITION_PROGRESS.md#december-27--a-tenth-adventure).

In the [local browser package](../client/tmp/Kithlands-Browser-0D1tJlJP/), open Play.command for a separate campaign or Black Flood drill.command for a disposable fight. See [how to play](EXPEDITION_DELIVERY.md#your-first-quest), [Android installation](EXPEDITION_ANDROID.md#install-the-current-build-over-usb), [graphics and download measurements](EXPEDITION_PROGRESS.md#december-27--preparing-all-nine-homelands), [per-homeland results](proofs/expedition-arrivals-P56RL7Cs/visits.csv) and [the corrected campaign comparison](EXPEDITION_PROGRESS.md#december-27--returning-to-basic-attacks).

Browser build 26503 adds [faster homeland arrivals](EXPEDITION_PROGRESS.md#december-27--faster-homeland-arrivals). The package and [Black Flood practice](http://127.0.0.1:23418/#flood) have the update. The campaign server waits until the old session disconnects and the save stops changing before switching. In a separate Mira visit on 26503 the party appeared in 15.127 seconds cold and 5.880 seconds cached at 20 Mbps. I checked the party, objective and garden on both visits. All seven packaged saves opened on private copies. Black Flood showed the briefing and both counter timings in the retry comparison.

### What to check next

The [browser briefing](EXPEDITION_PROGRESS.md#december-27--reading-the-fight-briefing) loads game data while you read. Combat waits for Enter the fight. First, [compare two attempts at Black Flood](http://127.0.0.1:23418/#flood). Watch for Borrowed breath, press 5 to interrupt, then press F8 to see how much time remained. The automated trials show that the interrupt works. A player still needs to judge how easy the warning is to notice. Next, [measure performance on a physical Android tablet](EXPEDITION_ANDROID.md#measure-the-browser-game-on-a-tablet) and try the workshop on a slope in portrait orientation. On desktop, the next loading investigation should separate world construction, combat effects and the first draw. Even cached benchmark regions take nearly seven seconds to appear.

## December 26 playtest

The [campaign](http://127.0.0.1:19728/) and [local Mac app](../client/tmp/expedition-18768/Kithlands.app) now include [party quest previews and the Cinder road ambush](EXPEDITION_PROGRESS.md#december-26--party-quests-at-camp). First boss clears give armor your active party can wear once they meet the level requirement. [Repeated Archivist hits](EXPEDITION_PROGRESS.md#december-26--earning-and-wearing-boss-rewards) reduce incoming healing. The practice previews, [Android package](EXPEDITION_ANDROID.md#install-the-current-build-over-usb) and Mac app also include the [revised combat warning](EXPEDITION_PROGRESS.md#december-26--when-the-escape-route-closes). An existing campaign tab may still show the old prompt until it disconnects and the server updates.

The local Mac app and campaign browser both include [clickable escape arrows](EXPEDITION_PROGRESS.md#december-26--running-clear-with-one-press) from cf9061a7 on codex/old-mill-3d. The browser also includes [first arrival graphics](EXPEDITION_PROGRESS.md#december-26--first-arrival-graphics) from 9af684e6. [Resident lessons](EXPEDITION_PROGRESS.md#december-26--ingredients-from-resident-lessons) grant ingredients and recipe tips. [Returning browsers](EXPEDITION_PROGRESS.md#december-26--preparing-shaders-on-return) can prepare graphics while the world loads. All nine Mac starter quests and save reloads passed in the signed local build. [Caustic bloom](EXPEDITION_PROGRESS.md#december-26--crowding-the-moss-jelly) now punishes crowding at level three. [Ground warnings and healing timers](EXPEDITION_PROGRESS.md#december-26--reading-incoming-attacks) are easier to follow. [Chrome also handles canceled touches](EXPEDITION_PROGRESS.md#december-26--touch-cancellation-in-chrome). The December 24 and December 13 entries below describe older builds. The [goal checklist](EXPEDITION_GOAL.md) tracks unfinished work and the [test log](EXPEDITION_PROGRESS.md) records the evidence.

### Start here

[Play with a level-three party](http://127.0.0.1:23415/) on the development Mac to explore and earn rewards.

For [Black Flood practice](http://127.0.0.1:23418/#flood), click Enter the fight. When Borrowed breath appears, press 3 for Wildfire, then 5 for Daze while Rook casts. Press F8 and choose Retry fight. This time press 5 as soon as the warning appears. Press F8 to compare both results and the time you had left. A hit can land without interrupting the spell. Practice uses a disposable copy and never awards loot.

[Continue the campaign](http://127.0.0.1:19728/) to use the original browser save. An open tab can keep the older server running. Close all tabs on that port to let the local updater back up the save and swap servers while idle. The [Mac app](../client/tmp/expedition-18768/Kithlands.app) uses a separate save. For a fresh checkout see [build and play](../README.md#build-and-play-the-3d-game), [the Mac launcher](EXPEDITION.md#local-mac-application) and [Android setup](EXPEDITION_ANDROID.md).

[Your first quest](EXPEDITION_DELIVERY.md#your-first-quest) covers movement, quest pickup and saving. Press F1–F3 to take over a companion, T to edit orders and F8 to change adventures outside practice. The party level caps at 15. Personal training XP unlocks up to 51 talent points.

### Compare the art

[Glasshouse Hollow](proofs/expedition-plazas-h7Yb4Qut/fenn.webp) and [Ashfall Orchard](proofs/expedition-plazas-h7Yb4Qut/rook.webp) show December 12 at left and December 22 at right. Metal is above Chrome. See the same views without the interface in [Glasshouse](proofs/expedition-plazas-h7Yb4Qut/fenn-clean.webp) and [Ashfall](proofs/expedition-plazas-h7Yb4Qut/rook-clean.webp). For this release see [three returning heroes](proofs/expedition-deferred-oGQvEOuy/views.webp).

The daylight comparisons use a common traveler in [Alden, Rook and Mira’s towns](proofs/expedition-arrivals-4eFQy804/alden.webp), [Brin, Kest and Fenn’s towns](proofs/expedition-arrivals-4eFQy804/brin.webp) and [Vara, Oren and Sol’s towns](proofs/expedition-arrivals-4eFQy804/vara.webp). Compare [armor silhouettes](proofs/expedition-wardrobe-cMLLTsCH/outfits.webp) with [surface details](proofs/expedition-armor-nqfKvqt4/classes.webp). Mail and leather are above cloth and plate.

### What needs testing

All nine Mac starts on build 26453 passed creation, arrival, first quest and reload. Browser build 26452 decoded 55 scenes and 1,772 surfaces. See [arrival and audio measurements](EXPEDITION_PROGRESS.md#december-26--sound-after-arrival). See [campaign progression](EXPEDITION_PROGRESS.md#december-26--tank-control-through-the-vaults), [save recovery](EXPEDITION_PROGRESS.md#december-17--save-and-recovery-audit), [loot pickup](EXPEDITION_PROGRESS.md#december-26--checking-both-loot-piles) and [combat retries](EXPEDITION_PROGRESS.md#december-26--a-second-interrupt-in-chrome).

The [browser loading change](EXPEDITION_PROGRESS.md#december-26--first-arrival-graphics) is live on 19728. The [Android emulator comparison](EXPEDITION_PROGRESS.md#december-26--the-opening-seconds-of-aftershock) showed shorter pauses at the opening attack but still stalled later. Use Mac or Chrome for feedback on interrupt windows and difficulty. Next check the [tablet route](EXPEDITION_ANDROID.md#measure-the-browser-game-on-a-tablet), including workshops on slopes and controls after an interruption. [Chrome startup](proofs/expedition-arrival-field-vIVFKmjh/arrival.csv) took about 17 seconds on a simulated 20 Mbps link and about six seconds on reload. The first visit transferred about 29–30 MB before the scene appeared. Graphics settings change lighting immediately. Re-enter the region to see changes to terrain tiling and scenery batching. Crowded melee can obscure individual actors. Large warning rings can reach behind the action bar.

## December 24 pause

Resume on codex/old-mill-3d. The latest playable code is 28c1117c. The development server on port 19728 uses client/tmp/expedition-25488 and the local ad hoc signed Mac app is client/tmp/expedition-18768/Kithlands.app. Port 23410 was left on its older build for an open session. Preserve the development and practice saves. Refresh the browser to load new assets.

The checklist has 16 of 18 completion criteria checked. The two open criteria cover consistent rendering across all regions and the quality of characters, equipment and enemies in motion. There are 24 open supporting checks. Start by reviewing travel and combat at normal camera distance on both renderers, including transitions between settlements, equipment deformation, creature motion and spell readability. Record visible outliers and compare fixes at matching camera positions. Check sustained frame rate, memory, loading and physical tablet controls separately. Keep emotes behind gameplay and story.

[Five roadside hearths](EXPEDITION_PROGRESS.md#december-24--five-roadside-hearths), [blocked hits](EXPEDITION_PROGRESS.md#december-24--when-the-shield-stops-everything) and [talent mitigation](EXPEDITION_PROGRESS.md#december-24--guarding-against-small-hits) include the latest proof. Level 15 remains the playable cap. Higher level talent results are simulations.

The full make test run passed, including mill_preview in 1639 seconds. The balance simulation, 880 client tests, client build, both headless terrain checks and nine native origin checks passed. The final browser export decoded 47 scenes with 1,753 surfaces. A disposable Fenn save entered Glasshouse Hollow on cold load and reload. The live browser pack matched the tested export, the local app passed signature verification and six saves compared byte for byte after deployment.

## December 13 pause

Resume from `codex/old-mill-3d`. [Issue #347](https://github.com/digitaldrywood/kithlands/issues/347) indexes the remaining work.

Start with a fresh, unassisted 15-minute session (#346) and a party fight (#354). Check whether a tank or hybrid holds the front while healers and ranged attackers stay back against mixed enemies. Swap control, then save and resume. Compare the UI (#345) and loot loop (#355). Record defects against the same build.

Keep benchmark approval (#351) ahead of wider visual rollout. Character models, cultural identity and movement (#348–350), terrain and towns (#352–353), device profiling and physical Android verification (#356) remain open. No self-hosted runner was registered at handoff.

## Last rendering check

Ash falls back toward the bank while reef glints rise. The browser test samples the shader during drawing. The captures show similar crest phases, with some variation in earlier impact timing.

![Rook and Fenn at wave crest, Mac and web with and without HUD](proofs/expedition-spray-9h3oZr0d/frames.webp)

Rows from top to bottom show Mac with HUD, Mac without, browser with HUD and browser without. These comparisons cover two effects only.

```sh
FIELD_PORT=20372 scripts/expedition.command build
node client/e2e/expedition-landmarks.mjs 20372 --battle
node client/e2e/expedition-landmarks.mjs 20372 --battle --clean
FIELD_PORT=20373 scripts/expedition.command app
codesign --verify --deep --strict client/tmp/expedition-20373/Kithlands.app
OUT=$(mktemp -d)
for hero in rook fenn; do
  FIELD_FOUNDER=1 FIELD_RUPTURE="$hero" FIELD_PROOF="$OUT/$hero" client/tmp/expedition-20373/Kithlands.app/Contents/MacOS/Kithlands
done
```

For the native HUD-free pass use a fresh output directory and set FIELD_CLEAN=1. The local app signature was checked. Release distribution remains separate. The client suite passed 880 tests before the final capture adjustments.
