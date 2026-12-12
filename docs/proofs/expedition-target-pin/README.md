# Keeping a selected foe in sight

The browser baseline `mkLnQ7` shows the Iron Steward buried in a party of three. Only the unselected moth keeps its name in the world. The selected enemy now gets a matching portrait, crown for elites and a percentage next to the action. A living foe with a fraction of a percent left shows 1%. Only a full health bar reads 100%. Damage numbers reserve this space. No new radar information or game rules.

## Inspected captures

- Chrome WebGL, 840×1020, `CPpRZV`. Tap Next twice to switch from the moth to Scrip at 124/1944 (6%), then back to the moth at 214/214 (100%). Alden leads and the party remains on Boss orders. `ySXqiM` also passed the live handoff through Rook, back to Alden, then Normal orders on Scrip’s defeat.
- Chrome touch emulation at 740×1120, `pBp5oc`. Both selections readable under the collapsed panels. An unrelated unselected name overlaps the XP readout on the left when selecting the moth. These browser checks do not measure Android hardware.
- The Mac freeze frame `VdaQ6r` shows an intermediate build retaining 11% on the first Mill Bat fall frame even after the top panel cleared. HUD refresh now invalidates the reticle immediately, even if the frame loop pauses on the snapshot.

- Mac Metal `3W0ZcJ` used the same TestPartyBattleFixture in an 840×1020 window on port 19827. Two Tab keypresses yielded the same 124/1944 and 214/214 matches as Chrome.
- Mac Metal `sOhQG5` ran scripts/field_death_study.gd as the isolated field profiler at 1280×720. Both Mill Bat and Moss Jelly (reedling) are still visible at fall fraction 0.0 with no stale target arrows or health bars. Both falls completed.

## Checks

On isolated exports with disposable saves, run the following from the checkout with the staged game directory in GAME. The second Chrome size used the same cycle script with the viewport changed and the Next tap at (675,179).

```sh
godot --headless --path "$GAME" --script "$PWD/scripts/field_reticle_test.gd" --quit-after 50
godot --headless --path "$GAME" --script "$PWD/scripts/combat_text_test.gd" --quit-after 50
node client/e2e/expedition-party-battle.mjs 19826 --cycle --touch
node client/e2e/expedition-party-battle.mjs 19826 --touch
(cd client && npm test -- --maxWorkers=2 && npm run build)
```

Both Godot checks passed. The client suite passed 880 tests. Vite built with a chunk-size advisory.

## Protect the party readout

Follow-up to the 740×1120 overlap reported above. During camera motion,
nearby ordinary enemy names now yield to the party panel. The selection
pin, cast warnings and party status remain available. Floating combat
numbers use the same projected text bounds. The earlier release package
at 5a7064de predates this fix.

![Before and after the XP line correction in Chrome](xp-2tllFaQE.jpg)

![Metal Tab cycle above and Chrome Next taps below](portrait-2tllFaQE.webp)

The 740×1120 Metal keyboard test and Chrome touch-emulated test both
selected Scrip and then the Ink moth. The XP readout is clear in both
positions. The Ink moth name remains when it is outside the party panel.
Chrome also passed the landscape cycle, with Alden still in control.

Run `node client/e2e/expedition-party-battle.mjs 19841 --cycle --tall`
after a build-only export on that slot. The fixture now starts on its own
OS-assigned port. Remove --tall for desktop. Both field_reticle_test.gd
and combat_text_test.gd passed headlessly on this build, along with
880 client tests and the client build.
