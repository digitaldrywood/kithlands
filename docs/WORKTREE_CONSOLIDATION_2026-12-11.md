# Worktree consolidation — 2026-12-11

## Integrated work

- PRs #337/#338: optional session-only Path mode and dedicated spell casting,
  including the silenced-caster guard.
- PR #341: remove Actions artifact uploads; retain evidence locally.
- PR #339: existing exploration, crafting, combat presentation, item art,
  responsive menus and quest recovery. Integration preserves shared quest
  tracking, map inspection, keyboard controls, Path mode and the spell screen.
- Retain the detached saved-build failure/retry review as
  `client/e2e/equipment-build-failure-recovery.spec.js`. It checks pending focus,
  cancellation, rejection, retry and unchanged saved gear. Comparisons exclude
  regenerated gem-preview tokens, not persisted equipment.
- Crafting navigation proof now explicitly enables Path mode.

## Old work classified

The staged-quest branch at `23a7192` has an identical tracked tree to its merged
PR #311 squash commit `b0d5814`; no further implementation needs merging.

Other historical branches are ancestors of main, patch-equivalent to merged
changes, or superseded drafts. The old battle/loot overhaul is superseded by
#274; bestiary/Old Mill proof by #302/#303; title cover by `6f822a3`. Merging
those drafts again would reintroduce old code. Local-only tips are preserved
on GitHub as `archive/2026-12-11-battle-and-loot-work` and
`archive/2026-12-11-bestiary-proof`.

Forty loose logs/review scripts were copied with a manifest into the main
checkout's `client/tmp/worktree-cleanup-20261211/` before removal from old
worktrees. Options held-key coverage already exists. The old Town overlay
probe depends on superseded Phaser text; current objective/menu browser
coverage remains. Ignored screenshots, saves and proof folders were preserved.

## Validation and limits

Integrated code passed 880 client tests, build, formatting, Go tests, vet/build,
data validation, lint (zero issues), balance smoke and 600 simulated campaigns
(all assertions passed). Native map navigation, field casting, loadout layouts
and map inspection passed (13 cases). The salvaged recovery test initially
compared transient tokens; after correction desktop and phone cases passed.

PR #339's playability tracker still records broader unfinished acceptance:
animation choreography, environment composition and unassisted first-session
pacing. Repository consolidation does not claim those finished.

General remote CI uses self-hosted runners, with no registered repository
runner. Old visual reruns failed at setup after ubuntu-latest moved beyond
pinned Playwright support. The integrated branch retains PR #339's supported
ubuntu-24.04 pin and no-upload workflow; fresh hosted checks run separately.

Final local gates: full Go race suite passed (API package 568.286 seconds),
DB integration passed and dropped its isolated database, and all 22 targeted
browser cases passed: 13 navigation/spell/loadout/map cases plus nine saved-build
recovery and gathering/crafting cases. Crafted equipment survived save/load
and real battle at 1440, 610, 390 and 800 pixel widths. Twelve walk atlases
passed their native geometry contract. Current hosted visual run: 48864506574.

Inspected integration proof includes the 390px hint map and spell screen,
all eight saved-build confirmation/pending/failure/recovery screenshots in
client/tmp/review-builds-failure-1797019268029, and crafted gear/gem/battle
proof in client/tmp/gathering-1797019278263. These remain local, not Actions
artifact uploads.
