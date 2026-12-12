# Founder eye movement

Seven founders shared a blink that collapsed the eye surface into a slit.
The irises disappeared by halfway and the lid margins stayed open. The
new shape key moves two skin folds over the cornea. The upper lid travels
7.0–8.2 mm and the lower lid rises 2.4–2.8 mm at the widest point. Lash
sections follow the margins and highlights withdraw behind the lids.
Kest and Oren already use distinct feather and bark folds. Their models
are unchanged.

![Metal comparison](folds.webp)

Rows show Alden, Brin, Fenn, Mira, Rook, Sol and Vara. The first pair of
columns compares 55% closure before and after, followed by full closure
before and after. The two founders with tall crowns sit lower in frame.
Rook keeps a line of heat along the closed margin.

![WebGL complexion and expression checks](folds-web.webp)

Same rows with founder code 013000. Left to right are open eyes, 55%
closure, full closure and a glance. Moving skin takes the complexion of
the face. The eye whites, lashes and catchlights retain their original
vertex colors. Chrome on ANGLE Metal captured all 28 views from a fresh
Web export on localhost port 19777, pausing until each screenshot was
complete. These are isolated field actors in the portrait studio using
controlled blend values. The images do not measure the timing of a
natural blink in combat.

Blender 4.2.2 rebuilt seven GLBs with a combined increase of 100,512
bytes. A binary comparison of the glTF position buffers found changes
only in Cowl and Expression. Skin folds move from Cowl into Expression.
The UV marker shifts repeating grain by four tiles without adding a
material. The character tests exercise lid travel, selective tinting,
36 appearance and gesture combinations, 27 headgear fits and 27 outfit
motion routes.

Run from the repo root with an imported Godot 4.7.2 project on Mac.

```sh
out=$(mktemp -d)
for code in 000000 013000; do
  STUDIO_LIDS=1 STUDIO_APPEARANCE="$code" STUDIO_OUT="$out/$code" \
    godot --path godot --script "$PWD/art/expression_studies.gd" \
    --rendering-method forward_plus --rendering-driver metal --audio-driver Dummy
done
for study in art/check_expressions scripts/field_head_test scripts/field_outfit_motion_test; do
  godot --headless --path godot --script "$PWD/$study.gd" || exit 1
done
```
