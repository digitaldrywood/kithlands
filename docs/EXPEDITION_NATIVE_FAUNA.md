# Glasshouse Hollow and Ashfall Orchard creature study

The reef mantis now has hooded compound eyes, independently moving feelers,
small mouthparts, layered shell ridges and six articulated legs. The kiln
newt has slit pupils, cheek and jaw folds, overlapping dorsal scales and
independent pads that stay flat as its knees turn. The newt's dark head still
loses some detail against the orchard's shadowed paving at gameplay scale.

Both rigs use the distance already measured in local body units. The mantis
alternates two tripods and the newt moves in diagonal pairs. Each leg holds
its point of contact through 56% of a stride. A two-link solve lets the body
breathe, turn and recoil independently. Both use the ground plane at the
actor, so individual toes cannot respond to separate stones or steps.

## Reproduction

Run from the repository root with the configured Blender and Godot installs.

```sh
python3 scripts/rebuild_field_art.py --only home_predators
python3 scripts/expedition_assets.py
godot --headless --path godot --import
godot --headless --path godot --script "$PWD/scripts/field_bank_test.gd"
mkdir -p client/tmp
out=$(mktemp -d "$PWD/client/tmp/creature-review.XXXXXXXX")
STUDIO_VARIANT=hunter STUDIO_MODELS=reef_mantis,kiln_newt STUDIO_OUT="$out" \
  godot --path godot --script "$PWD/art/creature_studies.gd" --audio-driver Dummy \
  --resolution 96x96 --rendering-method forward_plus --rendering-driver metal
```

The Blender rebuild produced two byte-identical GLBs. Source model sizes
increased from 145,320 to 202,376 bytes for the mantis and 242,548 to 280,948
bytes for the newt. The combined increase of 95,456 bytes describes source
files only. Export compression and the cost of extra moving parts are separate
measurements.

## Local inspection on 2026-12-12

Godot 4.7.2 ran against an isolated project copy on an Apple M1 Max.
Evidence remains under `client/tmp/homepredators-67Dsjmyp/`.

- `wildbefore.jpg` and `wildfinal.jpg` show the same hunter camera and
  lighting across the old and revised models. Inspect shell silhouette,
  eye shape and knee movement at rest, in motion and during contact.
- `wildlive.jpg` combines two fresh Mac fights. `battlefenn1/hit-1.png`
  shows the Tideglass Nymph and `battlerook1/hit-1.png` shows the Cinderling.
  Both showed the target ring and the creature's attack at close zoom.
- `wild/webtest/creatures2.png` and `creatures3.png` show two phases of
  the animated pair in Chrome WebGL 2. The temporary study used the actual
  actor and rig code with studio lights. This check covered creature rendering
  only. `wild/webtest/console2.log` reported zero errors and warnings.
- `wild/confirmed.log` records maximum support drift rounded to 0.0000 m
  over 100 steps per gait cycle for all six size and species combinations.
  The failure threshold is 0.002 m. Across flat ground and two slopes the
  lowest guardian mesh vertices sat 0.0028–0.0083 m above ground for the
  mantis and 0.0090 m for the newt.
