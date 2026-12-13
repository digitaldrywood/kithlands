# Kiln silkmoths at the Last Bloom

![The bed in Metal and WebGL](bloom.webp)

In Ashfall Orchard, find the ember jar and defeat the Cinderling. Follow the next bridge to the east. Pause before the bronze wheel, walk into its centre and step away again. The two moths climb quickly, then settle more slowly. They have no combat, loot or tracking rules.

[Wing study](wings.webp) shows four samples 98 milliseconds apart. Metal is above Compatibility. The first prototype mirrored one side with negative scale and lost the light across an entire wing. The final mesh reflects positions and normals and reverses each triangle on the left. On the steep upstroke the underside still falls into shade. Both animals share five batches, one body and four independently hinged wing surfaces. They use vertex colours and existing scene lights. Beyond 18 metres the wing updates stop. Leaving the homeland releases the group.

[Orchard comparison](rook.webp) and [reef control](fenn.webp) show the HUD at left and the clean camera at right. Rows are Mac before, Mac after, Chrome before and Chrome after. Baseline 3e85e1dc. These use a fixed benchmark stand-in. The ordinary campaign has quest text and a different hero.

[Combat in the regular browser export](combat.webp) covers the Tideglass Nymph and Cinderling. The nymph dropped loot. The Cinderling began its second warning. [Rook at the flower bed](visit.webp) uses the ordinary quest after collecting the ember jar and defeating the Cinderling. The close camera can crop the flight overhead. The quest label can cross a wing in projection.

| HUD on, M1 Max | Draws before → after | 95th percentile ms before → after |
| --- | --- | --- |
| Mac orchard | 372 → 377 | 18.34 → 18.17 |
| Chrome orchard | 294 → 299 | 10.2 → 10.2 |
| Mac reef | 460 → 460 | 17.97 → 18.58 |
| Chrome reef | 358 → 358 | 10.1 → 10.2 |

Short captures averaged 60 FPS on capped Metal and 120 FPS in Chrome. These results do not measure sustained tablet performance. The browser profile index.pck.br grew from 14,140,306 to 14,147,428 bytes. Chrome reported about 4.3 MB more GPU memory in the orchard and about 4.2 MB more in the reef, where these animals never load. The measurements do not isolate memory cost.

Both renderers sampled 1,800 steps over 30 seconds. Minimum centre separation was 1.732 metres, minimum horizontal distance to the quest point 0.439 metres, and minimum horizontal heading cosine 0.99987. The approach test moves at six metres per second with 30, 60 and 120 updates per second. Both bodies must rise above 2.7 metres by arrival. This measures body centres, not collision between every wing tip and every possible hero.

## Reproduce

Use ports 20270 and 20271 on the earlier revision. Run the browser capture from a separate terminal while its profile server runs.

~~~sh
out=$(mktemp -d "$PWD/client/tmp/silk-XXXXXXXX")
FIELD_ORBIT=1 FIELD_PROFILE=1 FIELD_BENCHMARK=1 FIELD_PORT=20274 PROFILE_OUT="$out/final" scripts/expedition.command mac --resolution 1280x720 --max-fps 60
FIELD_PROFILE=1 FIELD_PORT=20275 scripts/expedition.command web
FIELD_ORBIT=1 node client/e2e/expedition-benchmark.mjs 20275
game=client/tmp/expedition-20274/game
for mode in forward_plus gl_compatibility; do
  godot --path "$game" --rendering-method "$mode" --resolution 360x240 --script "$PWD/scripts/field_ash_silk_test.gd"
  mkdir -p "$out/$mode"
  STUDIO_OUT="$out/$mode" godot --path "$game" --rendering-method "$mode" --resolution 440x370 --script "$PWD/art/ash_silk_study.gd"
done
godot --headless --path "$game" --script "$PWD/scripts/field_kiln_test.gd"
FIELD_PORT=20276 scripts/expedition.command build
node client/e2e/expedition-landmarks.mjs 20276 --battle
(cd client && npm test -- --maxWorkers=2 && npm run build)
~~~
