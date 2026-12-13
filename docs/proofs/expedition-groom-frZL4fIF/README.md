# Hair and beard study

[Brin, Mira and Vara](weave.webp) · Each Metal row shows the earlier portrait at 5060f1a4, the revision, then the new side view. Look at Brin’s three beard ties and follow the lighter strand around Mira’s temple. [Alden, Sol and Fenn](locks.webp) use the same lighting changes on the original geometry.

[Desktop Chrome](web.webp) · Previous, revised and turned. [Portrait touch emulation](touch.webp) · Revised and turned. Both show Brin, Mira, Vara, Alden, Sol, Fenn, Rook, Kest and Oren from top to bottom. The browser captures are real creator crops with live breathing, glances and blink timing. Both flows chose a hero, reached the field, saved and reloaded. Rook’s basalt, Kest’s feathers and Oren’s wooden crest have separate rendering.

## Shape and shading

The Blender recipe samples the three temple strands at 67 rings apiece, with varying pitch along the braid. Brin’s three bundles use 49 rings per strand. Each crossing darkens the lock underneath. A new test checks a line of sight through the raised metal on Brin’s chest in the idle portrait. The front of the braid sits 21.28 mm ahead of the plate in head space. The original had 4.59 mm. An intermediate weave let the plate show through. The bow over the clasp fixed this while preserving the roots. This sample cannot rule out every collision during movement.

The fine ribbons on five- and seven-sided locks now follow a second line of vertices. Reusing the corners of adjacent triangles limits vertex storage. Each ribbon borrows the lock’s tangent, pigment, growth coordinates and wind shader. A whole number of texture repeats around each lock avoids a jump between its first and last column. The narrowest shading lines fade with distance. The three tied styles lose wind movement near the fixed metal fittings.

Six rigs use the hair shader. One default and five customized versions per rig checked all five dyes, all four crown shapes and the shared mesh after releasing each draft. The largest sampled distance between a ribbon vertex and its corresponding hair surface vertex was 11 mm. The tests also checked crest dye on Oren, 27 head fittings, 36 expression variants, 72 gaze comparisons and 54 civic fittings. The braids still have broad highlights and some silhouettes look faceted at close range.

## Browser cost

| File | Earlier bytes | Revised bytes | Difference |
| --- | ---: | ---: | ---: |
| Initial Brotli game pack | 14,142,905 | 14,144,347 | +1,442 |
| Brin | 1,321,712 | 1,457,758 | +136,046 |
| Mira | 1,103,691 | 1,155,941 | +52,250 |
| Vara | 1,208,849 | 1,293,676 | +84,827 |

Hero packs are downloaded separately. These are the local exports on ports 20291 and 20293, excluding engine and HTTP overhead. The full seven-hero Blender build reproduced all seven GLBs byte for byte. A partial Brin-only export had different internal mesh names and identical binary data. The shipped asset comes from the full build.

## Reproduce from the repository root

```sh
python3 scripts/rebuild_field_art.py --only forge_kin
FIELD_PORT=20293 scripts/expedition.command build
s=client/tmp/expedition-20293
test -e "$s/shared" || ln -s "$PWD/shared" "$s/shared"
for file in scripts/field_{groom,drape,head,stride,knockdown,support,swim,outfit_motion,motion_storage,civic}_test.gd art/check_{expressions,gaze}.gd; do
  godot --headless --path "$s/game" --script "$PWD/$file"
done
STUDIO_OUT="$(mktemp -d "$PWD/client/tmp/groom-XXXXXXXX")" godot --path "$s/game" --resolution 640x640 --rendering-method forward_plus --rendering-driver metal --script "$PWD/art/expression_studies.gd"
node client/e2e/expedition-headwear.mjs 20293 --faces
node client/e2e/expedition-headwear.mjs 20293 --faces --touch
(cd client && npm test -- --maxWorkers=2 && npm run build)
```

## Region checks

[Metal on the left, Chrome on the right](bench.webp). The first two rows show Glasshouse Hollow with and without the HUD. The next two show Ashfall Orchard. These are stationary scenes with the starter party, outside combat.

[Frame measurements](frames.txt) include all attempts. Chrome averaged 119.9–120 FPS in these short windows. The initial Metal run stalled for 1,025 ms in Ashfall with the HUD hidden. A second run stalled for 1,010 ms with the HUD up and had insufficient draws in the final view. With the window kept on top, all four windows averaged 58.7–60.5 FPS and the longest interval was 25.5 ms. The cause of the two stalls remains unproven. None of these results establishes sustained performance or physical tablet performance.

```sh
out=$(mktemp -d "$PWD/client/tmp/groom-scenes-XXXXXXXX")
FIELD_PROFILE=1 FIELD_BENCHMARK=1 FIELD_PORT=20294 PROFILE_OUT="$out/native" scripts/expedition.command mac --resolution 1280x720 --max-fps 60 --always-on-top
FIELD_PROFILE=1 FIELD_PORT=20292 scripts/expedition.command web
# In another terminal
node client/e2e/expedition-benchmark.mjs 20292
```
