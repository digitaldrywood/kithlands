# Reading the target

![Chrome keyboard and touch selection](cycle.jpg)

The crown identifies an enemy that activates Boss orders when engaged. It follows the selected enemy while Auto follows the encounter. Scrip is crowned. The Ink moth is not. The party remained in Boss throughout both switches. Choosing the name or portrait approaches that enemy. Next and Tab change selection without ordering an approach.

The portraits identify **model families**. They do not reproduce the tint, crest or equipment of every local variant. The roundels are rendered once from Kithlands' models. The HUD samples a single 480 × 192 texture with no additional live viewport. The client receives elite status only for the selected target.

![Ten family layout studies](families.png)

The Metal plate checks 26 records across ten families. It uses the longest sampled name per family, alternating touch and keyboard labels. Level, health, crown and range are synthetic layout cases on that plate. The Chrome crops above use live game data and the disposable battle rehearsal.

## Reproduction

From the project root, create a new output directory with `out=$(mktemp -d "$PWD/client/tmp/targets-XXXXXXXX")`. Then run the following commands.

```sh
STUDIO_OUT="$out" STUDIO_TARGETS=1 godot --path godot --script "$PWD/art/creature_studies.gd"
STUDIO_OUT="$out" godot --path godot --script "$PWD/scripts/field_target_test.gd" --rendering-driver metal --rendering-method forward_plus --resolution 160x100
(cd server/cmd/mill_preview && go test . -run '^TestFocus' -count=1)
FIELD_PORT=19716 bash scripts/expedition.command build
node client/e2e/expedition-party-battle.mjs 19716 --cycle --touch
node client/e2e/expedition-party-battle.mjs 19716 --cycle
node client/e2e/expedition-party-battle.mjs 19716
```

Inspect quarry.webp before copying to godot/portraits. Use an unused staging port when rerunning. The December 12 touch and keyboard cycle runs saved lock_captain.jpg and lock_scribe.jpg in client/tmp/party-battle-xVwduq and client/tmp/party-battle-3DwgAL. Both passed the selected-elite, party-leader and Boss mode assertions. The normal handoff script also passed through the final Normal strike. Touch was emulated in Chrome.
