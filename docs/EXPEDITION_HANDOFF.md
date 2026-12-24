# Expedition handoff

Check [the current acceptance checklist](EXPEDITION_GOAL.md#16-definition-of-done) and [playtest results](EXPEDITION_PROGRESS.md) before resuming. The December 13 notes below are historical.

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
