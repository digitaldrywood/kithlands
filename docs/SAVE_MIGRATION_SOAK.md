# Expedition save compatibility · 12 December 2026

This is a server simulation of historical snapshots and synthetic legacy states. Each test copies input into its own temporary directory before saving anything. No production save or browser storage is required. The private local archive and raw game data stay out of Git.

## What failed and what changed

Two different checks caught problems.

* A version 2 expedition predating mastery received training credit only on the **second** load. Earning XP before reloading could suppress the credit. Migration now grants the existing capped amount once, filling both mastery and training when it creates the record.
* An Alden save held the final chapter number with the company still stowed. It had no remaining story objective. Loading now completes the roster handoff and returns to camp, without granting another payout. The check uses the current chapter, so replaying a previously completed journey still works. A synthetic Rook test exercises a new recruit, the return to camp, another reload and a voluntary replay.

The regression tests for both conditions run in the regular Go suite. The archive found one unstable save among 856 and one stranded story among 64 sampled checkpoints before the repairs in `f747c9fb`.

## Coverage

* **Version 1** — 18 synthetic combinations of party size 1–3 and legacy XP 0, 23, 24, 211, 216 and 456. Each starts in an obsolete turn-based battle with every member except the last down. Verify the survivor has control, revive at camp, fight via normal commands, gain XP, save and reload. All 18 passed.
* **Version 2** — 856 archived expeditions. The original inputs included 413 one-member companies, one two-member company and 442 trios. Load, save, load again, run 20 simulation steps of 100 ms, save and reload once more. Compare selected company, hero, quest, level, crafting, equipment, inventory, tactic, mana and cast fields at the round trips. Serialize the resumed frame and require a party of the expected size. All 856 passed after repair, covering 17,120 ticks. The resumed sample included 333 solo journeys, 14 active contracts and 57 active voyages. During those short windows, 738 companies moved over 0.1 m and 170 entered or continued combat.
* **Story progression** — sample the first filename for each distinct solo hero and saved chapter. Continue through recruitment, then checkpoint at camp. For the previously stranded final chapter, verify the repair and play a fresh replay through handoff. All 64 distinct checkpoints across all nine homelands returned to camp, spanning 33,066 ticks and 99 encounters.
* **Veteran play** — from the same completed seed-2048 pilgrimage, branch separate copies for all 27 hero and class combinations, with each hero in the matching party slot on their own repeat board. Before the subsequent Tempest tuning, prepared Normal and prepared Tempest each finished 27 contracts across 117 encounters. They took 22,039 and 22,354 simulation ticks respectively. Every win required a new contract clear.

The corrected archive run completed in 555.565 seconds. Local logs are `client/tmp/archive-repaired-1797097167.log`, `client/tmp/archive-veteran-1797096801.log` and `client/tmp/archive-tempest-1797096873.log`.

## December 17 watch chest credit

Before explicit quest offers, saves counted chest openings. Some saves also recorded which watch chests were opened. Loading those saves now remembers those locations until Tor’s offer is accepted. Unknown locations retain their original numeric credit. A chest opened after migration still needs a local inspection if the quest is unfinished. Tor pays only once. This cannot reconstruct lost locations in a file already converted by the previous migration.

`TestWatchChestOfferMigration` exercises five synthetic save histories with partial and complete progress through repeated reloads, acceptance, a later opening and payment. `TestWatchChestInspections`, `TestOfferMigration` and `TestValeChests` check current and older rules. A separate `TestSaveArchive` run resumed 14 archived solo saves, moved the character, saved and reloaded. The synthetic cases provide the evidence for this specific migration.

## December 17 loot and recovery checks

The archive comparison now includes unclaimed loot with item quantities and gold, the next loot and gear serials, Auto-loot and routing preferences, vault gear, bag tiers, filters, order, shelves, graveyard state and protection time. Across 856 snapshots, both reloads matched and the same 57 quest levels stayed fixed. During the short play sample, 169 adventures saw combat, 716 moved and the driver issued 426 skill actions.

Older saves can lack these features. TestLootAutoFullBagsReload also loads a current save with two unclaimed piles, one already missing its gold, after enabling Auto-loot with all bags full. It selects each pile, retries a stale request and reloads the result. TestCourtPressure applies the archive comparison to [six fallen parties before both revival choices](proofs/expedition-wildfire-9KGReY4T/README.md#recovery-after-defeat).

## December 16 rare hunt migration

The first full archive run stopped at an active level 12 Aurik in a level 4 region. A fresh hunt at the same site appeared at level 4. After migration all 856 snapshots passed TestSaveArchive and all 57 quest IDs present in those saves retained consistent levels. The resumed set included 170 in combat, 14 in contracts and 57 on voyages. These counts overlap. [The same saved hunt in Metal and Chrome](proofs/expedition-aurik-jpO3HRMK/hunt.webp) shows the level 15 company with a level 4 target. TestLegacyScaledHunts separately exercised partial damage across all 14 targets and a one-HP survivor.

## December 15 quest and movement checks

At 495a99bf all 856 snapshots passed the load, save, reload, play and reload checks. Six disjoint groups of copied files covered the archive. Counts overlap. There were 333 solo runs, 442 trios, 14 contracts, 57 voyages and 172 in combat. After resuming, 716 moved and 431 used skills. TestResumeArchivedStories also finished 64 distinct starter checkpoints using the whole archive.

The current class list has 38 valid combinations. TestCareerOrigins verified level-one creation, completion and camp reload for each combination. TestRecruitAcrossCareers tested each one as a recruit. Run both from server/cmd/mill_preview with `KITHLANDS_CAREERS=1 go test . -count=1 -run '^(TestCareerOrigins|TestRecruitAcrossCareers)$'`. The veteran contract results above cover the earlier class list.

## Reproduction

Run from `server/cmd/mill_preview`. The archive directory is flat and contains only expedition JSON snapshots. The career input needs a completed company eligible for veteran play on all nine boards. These optional inputs were local to this run.

```sh
go test . -run '^TestLegacyPartyResumesPlay$|^TestCompletedJourneyHandoffOnLoad$' -count=1
archive=../../../client/tmp/accords-1797065254952/historical
KITHLANDS_SAVE_ARCHIVE="$archive" go test . -run '^TestSaveArchive$|^TestResumeArchivedStories$' -count=1 -timeout 30m -v
for style in prepared tempest
do
  KITHLANDS_CAREER_SAVE="$archive/af6ae0e9b0c93818.json" KITHLANDS_CAREER_STYLE="$style" go test . -run '^TestCareerContracts$' -count=1 -timeout 20m -v
done
```

Some campaigns contribute multiple snapshots. The counts describe files. Short round trips do not prove every quest can be completed. The story and career runs supply longer progression checks. The simulation does not measure rendering, input latency or visual clarity.
