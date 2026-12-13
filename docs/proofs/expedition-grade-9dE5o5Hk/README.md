# Lighting the reef and kiln

Built on codex/old-mill-3d after e8ef58ed. The first two rows in each
comparison are Mac before and after. The last two are Chrome before and
after. On the left the HUD is visible. On the right it is hidden.
I inspected the sixteen original 1280 × 720 views. The sheets here are
smaller for the repository.

![Glasshouse Hollow](fenn.webp)
![Ashfall Orchard](rook.webp)

## What changed

1. The first trial pushed the reef too far toward blue. Two separate
   curves per climate let the Compatibility renderer recover more
   midtones while retaining the ACES highlights on Mac.
2. A second trial kept sand and skin warmer and moved the existing
   character fill to the other side. It left the lower armor in shadow.
3. The final version gives polished gear a reflection of the surroundings.
   In the lower half of the sky radiance map, the reef gets reflected
   daylight and the kiln gets dark stone broken by hot seams. These are
   approximations of the terrain. The sky behind buildings is unchanged.
   A single cached 256-sample gradient per visited benchmark applies to
   the 3D view. Leaving resets the curve and the default saturation.

The face, boots and belt are easier to read, especially with the camera
reversed. The darkest blue shoulder still loses detail. The orbit crops
use the same row order as above. The test freezes the usual camera
controller, so the fill light stays put as the test camera rotates.
Moving fish, flecks and water highlights vary between frames.

![Reef armor at four camera angles](fenn-turn.webp)
![Kiln armor at four camera angles](rook-turn.webp)

## Exposure and combat checks

The columns below are noon, 22:00 and severe local weather at noon.
Rows are reef Mac, reef Chrome, kiln Mac and kiln Chrome. Weather uses
Performance graphics with glow off. The other two columns use the
ordinary quality setting. The script only changes the rendered view.

![Time of day, swell and ash](sky.webp)

The fixed views use a staged Alden and retain camp actions. In the
separate live browser test Rook fought a Cinderling and Fenn fought a
Tideglass Nymph. The harness issues movement and engage commands and
waits for the server's telegraph and impact. These are combat samples,
not full campaign runs.

![Live warnings, impacts and recovery](battle.webp)

## Measurements

For each clean image, compute 0.2126R + 0.7152G + 0.0722B on the
8-bit screenshot values, then take the median. These are display luma
comparisons. They do not measure physical light intensity.

| Scene | Mac before → after | Chrome before → after | Mean absolute pixel difference between renderers |
| --- | ---: | ---: | ---: |
| Reef | 96.5 → 99.7 | 78.8 → 98.1 | 22.53 → 18.67 |
| Kiln | 57.2 → 61.4 | 46.7 → 56.5 | 16.24 → 13.50 |

The health bar sample at x 85–119, y 45–52 was identical for all four
pairs. At least 99.9% of pixels in the first action icon sample at
x 502–561, y 620–677 matched exactly. Labels use translucent panels.

Apple M1 Max, 12 short windows per run, 60 FPS cap on native. These
figures exclude initial loading. The 95th percentile column gives the
slowest window's p95 frame interval. The browser and native quality
settings differ. This is not a device comparison.

| Run | Minimum view FPS | Worst p95 ms |
| --- | ---: | ---: |
| Native before | 56.9 | 23.51 |
| Native after | 58.2 | 24.71 |
| Chrome before | 117.5 | 11.0 |
| Chrome after | 119.2 | 10.5 |

The slowest native p95 increased by 1.20 ms. One short run cannot
establish a performance trend. Both clean views held the same draw
counts on each renderer. No physical Android tablet was tested.

## Reproduction

Run the first pair at e8ef58ed, then repeat on the changed tree with
fresh ports and a new prefix. Run each renderer in the foreground
separately. Use the private profile server for the captures.

```sh
d=$(mktemp -d "$PWD/client/tmp/grade-XXXXXXXX")
FIELD_ORBIT=1 FIELD_PROFILE=1 FIELD_BENCHMARK=1 FIELD_PORT=20051 PROFILE_OUT="$d/before" scripts/expedition.command mac --resolution 1280x720 --max-fps 60
FIELD_PROFILE=1 FIELD_PORT=20052 scripts/expedition.command web
# From another terminal with the same d
FIELD_ORBIT=1 node client/e2e/expedition-benchmark.mjs 20052 >"$d/before-chrome.log"
# After the corresponding third and third-chrome captures
python3 scripts/expedition_compare.py --mac-before "$d/before" --mac-after "$d/third" --web-before "$(head -1 "$d/before-chrome.log")" --web-after "$(head -1 "$d/third-chrome.log")" --orbit
FIELD_EXPOSURES=1 FIELD_PROFILE=1 FIELD_BENCHMARK=1 FIELD_PORT=20059 PROFILE_OUT="$d/sky" scripts/expedition.command mac --resolution 1280x720 --max-fps 60
FIELD_PROFILE=1 FIELD_PORT=20060 scripts/expedition.command web
# From another terminal
FIELD_EXPOSURES=1 node client/e2e/expedition-benchmark.mjs 20060
FIELD_PORT=20061 scripts/expedition.command build
(cd server && go build -o ../client/tmp/expedition-20061/field ./cmd/mill_preview)
node client/e2e/expedition-landmarks.mjs 20061 --battle
for method in forward_plus gl_compatibility; do
  godot --headless --rendering-method "$method" --path client/tmp/expedition-20061/game --script "$PWD/scripts/field_grade_test.gd"
done
FIELD_PORT=20062 scripts/expedition.command app
codesign --verify --deep --strict client/tmp/expedition-20062/Kithlands.app
(cd client && npm test && npm run build)
```

Local evidence lives under client/tmp. Native prefixes are
grade-9dE5o5Hk/{before,third,sky}. The Chrome folders are
expedition-benchmark-{akmVQp,OBRoBB,3Wtthg}. The local comparison is
field-comparison-nclqlj5k/index.html. Live frames are in
landmark-rook-6dFGuu and landmark-fenn-ID89Of.

See Godot's [environment color correction](https://docs.godotengine.org/en/stable/classes/class_environment.html#class-environment-property-adjustment-color-correction)
and [sky shader radiance pass](https://docs.godotengine.org/en/stable/tutorials/shaders/shader_reference/sky_shader.html)
for the engine features used here.
