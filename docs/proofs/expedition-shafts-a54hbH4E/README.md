# Turning through the reef light

The camera could turn an entire bundle of shafts into a hairline.
Compare the original, first revision and final fit from left to right.
The middle version veiled the player in the second row. The final
one narrows the bright core and attenuates nearby light.

![Three passes from arrival and both sides](slits-detail.jpg)

Each quad now spans the diameter perpendicular to both the viewing
direction and the sloped axis. Three openings keep their positions in
world space. Their separation changes with the view. For a radial
density that falls quadratically, the projected brightness scales
with the cube of the half chord. This gives soft edges without sampling
a 3D texture. Bounds include the sloped axis and rotating diameter.
This approximates the scattered light. It has no per-object volume
shadows and fades out when looking straight along the beam.

In Ashfall the fog follows camera focus. Watch the contrast of the far
bridge against the hot foreground. Smoke near the camera fades according
to the visible fragment, even when the source vent is farther away.
The change at the compass is subtle. The smoke remains a layered effect.

## Inspected views

- [Metal](native-orbit.jpg) and [WebGL](web-orbit.jpg) pair original and final at −80°, +120°, reverse and overhead.
- [Bridge close-ups](rail.jpg) compare the two regions on Metal.
- [Live browser battles](battle.jpg) include Rook and Fenn, enemy warnings and subsequent frames. The fixed camera benchmark places Alden in both scenes and retains his test party’s camp labels.
- [Mac package](mac-tour.jpg) shows the separate release tour on a disposable profile.

The 48 original 1280 × 720 PNGs are in the local comparison folder
`client/tmp/field-comparison-supor20h`. The arrival views include both HUD
states. The four extra angles hide the HUD. Animation time varies between
captures. Both versions of the comparison viewer passed a Chrome check
that loaded and decoded each pair and exercised the controls.

## Measurements

A single shaft against black on 24 horizontal bearings disappeared
at 90° in both [Compatibility](19982-gl_compatibility.txt) and
[Metal](19982-forward_plus.txt). The final minimum lit area divided by
maximum was [0.686](19986-gl_compatibility.txt) and
[0.690](19986-forward_plus.txt). This test isolates the shader, separate
from terrain occlusion and camera motion.

Apple M1 Max, 1280 × 720. Each cell shows the median of six per-view
95th-percentile intervals in milliseconds. The browser measures frame
callbacks. These disconnected camera shots cannot establish combat FPS.

| Run | Glasshouse | Ashfall |
| --- | ---: | ---: |
| [Metal original](old-mac.txt) | 17.08 | 17.11 |
| [Metal revised](new-mac.txt) | 17.05 | 17.02 |
| [Chrome original](flat-chrome.txt) | 10.15 | 10.20 |
| [Chrome revised](slits-chrome.txt) | 10.05 | 10.05 |

The [first revised run](slits-mac.txt) overlapped build work and reached
21.11 ms on one view versus [17.12 ms originally](flat-mac.txt). Repeated
the native pair sequentially. The highest per-view p95 was 17.24 ms before
and 17.17 ms after. Native arrival draw counts stayed at 472 and 385 with
HUD. Web arrival held at 357 and 294. One WebGL turn gained four calls.
The Brotli profile pack grew from 25,028,407 to 25,031,161 bytes.
Chrome’s first Glasshouse transition rose from 2.269 s to 2.855 s in
one pair. Cold compilation varies. No speedup is claimed. Physical
Android hardware and sustained thermal load remain untested.

## Reproduction

Branch `codex/old-mill-3d`. For the original scene use the rendering
files from 2fb6edbf with the same capture scripts. Use fresh ports,
prefixes and saves. The Mac stages were 19982 and 19986. Web stages
were 19983 and 19987. An intermediate shader used 19984 and 19985.

```sh
d=$(mktemp -d "$PWD/client/tmp/shafts-XXXXXXXX")
FIELD_ORBIT=1 FIELD_PROFILE=1 FIELD_BENCHMARK=1 FIELD_PORT=19986 PROFILE_OUT="$d/slits" scripts/expedition.command mac --resolution 1280x720 --max-fps 60
FIELD_PROFILE=1 FIELD_BENCHMARK=1 FIELD_PORT=19987 scripts/expedition.command web
# In a second shell while that isolated server runs
FIELD_ORBIT=1 node client/e2e/expedition-benchmark.mjs 19987
curl -fsS -d '{"init":true}' http://127.0.0.1:19987/step >"$d/frame.json"
for mode in gl_compatibility forward_plus
do
  godot --path client/tmp/expedition-19986/game --rendering-method "$mode" --resolution 320x320 --script "$PWD/scripts/field_beam_test.gd"
done
for file in scripts/field_{ground_weather,water}_test.gd
do
  godot --headless --path client/tmp/expedition-19986/game --script "$PWD/$file" -- "$d/frame.json"
done
FIELD_PORT=19988 scripts/expedition.command build
node client/e2e/expedition-landmarks.mjs 19988 --battle
bash scripts/expedition_browser.sh 19988
FIELD_PORT=19989 scripts/expedition.command app
codesign --verify --deep --strict client/tmp/expedition-19989/Kithlands.app
FIELD_FOUNDER=1 FIELD_PROOF="$d/release" client/tmp/expedition-19989/Kithlands.app/Contents/MacOS/Kithlands
(cd client && npm test && npm run build && ./node_modules/.bin/prettier --check e2e/expedition-benchmark.mjs)
```

For the bridge, substitute FIELD_CROSSING=1 for FIELD_ORBIT=1.
The weather and water checks originally used stage 19984 with the frame
from 19983. Both passed again on stage 19986 after the final tuning pass.
