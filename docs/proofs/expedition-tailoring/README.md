# Seven regional patterns

## Choose Your Hero

![Live creator with the three Skyrill leather classes and six cloth starters](creator.webp)

Crops from an isolated Mac game with a fresh preview session, Godot 4.7.2 and Metal. The top row shows Kest as Pine Hunter, Frostblade and Fen Druid. The Hunter has split riding tails, the Frostblade wears shorter bound panels and the Druid wears long tapered leaves. All three still start in leather.

The middle row shows Springkeepers Alden, Mira and Fenn. Alden keeps the divided cream robe and Fenn keeps an abbreviated hem above the fluke. Mira has a pleated lining with a high scalloped front and separate leaves. The last row shows Ember Mages Rook, Sol and Brin in overlapping diagonal folds, alternating long points and a cropped apron respectively.

## Comparison

![Original and new fronts, new back and running view](cuts.webp)

Columns show the original front, new front, new back and a running frame. The three stationary views hide the held prop to isolate the garment. Rows are Kest's Hunter, Frostblade and Druid, then Mira, Rook, Brin and Sol. Studio renders use the real actor and equipment code. Camera and lighting match within each comparison. The running samples advance the interpolator at 60 Hz.

![Brin with the old flattened shaft, revised shaft and fitted boot](shaft.webp)

The cropped apron revealed a gap above the leading shoe. Restoring the entire boot exposed the knee through the fabric on long strides. Narrowing and shortening the calf instead preserves ankle weighting. A fitted shoe gets a separate slim shaft under cloth. These samples cover representative frames, not all possible poses or cloth intersections.

## Production and checks

- Blender 4.2.2 generated seven supplemental meshes of 528–2,028 triangles each inside the existing wardrobe. The GLB grew from 2,109,328 to 2,573,748 bytes. Its gzip size grew by 279,411 bytes. This measures the source asset only. Exported game pack transfer size depends on engine import and compression.
- The original chest and belt attachments remain independent. The new cuts use the existing knee and ankle shader. An equipped leg piece replaces the starter skirt, restoring the standard underlying lining where the fitted apron requires it. Unequipping restores the regional garment.
- All 27 starter material checks passed. Nine distinct coat geometry hashes covered the six cloth starters and three Skyrill careers. The fit test exercised belt and leg swaps, starter and equipped shaft height, and restoration. All 64 base fitting masks passed. Across 27 equipped routes maximum support drift was 11.42 mm and maximum sole error was 2.42 mm. The 27 reversal cases passed.
- Khronos validation reported zero errors and the same three generated tangent warnings on both GLBs. Godot's imported tangent test passed on all three affected surfaces.
- These images demonstrate native rendering only. The studio and creator captures were taken under separate lighting. Full-body joint deformation, every gear combination, browser motion and tablet performance remain separate review items.

From the repository root after importing the Godot project, reproduce the current studio renders and checks with the following commands.

```sh
mkdir -p client/tmp
out=$(mktemp -d "$PWD/client/tmp/region-cuts-XXXXXXXX")
STUDIO_MATRIX=lineage STUDIO_OUT="$out" godot --path godot \
  --script "$PWD/art/fittings.gd" --resolution 96x96 \
  --rendering-method forward_plus --rendering-driver metal --audio-driver Dummy
for name in finish cut tangent outfit_motion reversal
do
  godot --headless --path godot --script "$PWD/scripts/field_${name}_test.gd" || exit 1
done
```

The wardrobe recipe is `art/wardrobe.py` with `art/regional_cuts.py`. Run `python3 scripts/rebuild_field_art.py --only wardrobe` to regenerate it before reimporting. To inspect the actual creation screen, enter a fresh slot and compare all three Kest classes, then the Springkeeper and Ember Mage combinations shown above.
