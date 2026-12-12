# Bridge lamps, pearl light and volcanic glass

Use the [local comparison viewer](../../../client/tmp/field-comparison-hzffxikw/index.html)
to slide between the baseline at `31740dbc` and the new lighting. Choose
Metal or Chrome and toggle the HUD. All 16 original frames were inspected
at 1280×720 on an M1 Max. Camera and hero positions match. Fish, particles,
caustics and idle motion advance between captures.

| Scene | Before | After |
| --- | --- | --- |
| Glasshouse Hollow · Metal | ![Flat lamp glass](mac-before-fenn.webp) | ![Cyan pools on nacre](mac-deck-fenn.webp) |
| Glasshouse Hollow · Chrome | ![Original lamp glass](web-before-fenn.webp) | ![WebGL pearl lights](web-deck-fenn.webp) |
| Ashfall Orchard · Metal | ![Original charcoal](mac-before-rook.webp) | ![Light on the rails and glass](mac-deck-rook.webp) |
| Ashfall Orchard · Chrome | ![Original web orchard](web-before-rook.webp) | ![Warm collars and fractured basalt](web-deck-rook.webp) |

## What to look for

At Glasshouse, follow the bridge past the arch. The pearl glows through
its metal cage and lights the paving below. Compare the sand around the
open shell near the bottom. At Ashfall, follow the orange bands on the
right rail and the fractures below the kiln wheel. The wider glow softens
where ash covers the hot stone. The effect is stronger on Metal.

The first additive pass caught fog across the whole square behind each
light. The revised shader fades the edges and handles its own distance
falloff. A single batch draws the active region's halos with depth testing.
These are local glow effects. They do not cast moving shadows or dynamically
light actors. A shared map supplies the reflected light to the floor and
crossings. It follows each installed section, omits removed rails at side
paths, and leaves the building material alone. The ground projection
approximates height under an overhang. The basalt band contribution is
tested in the map separately from the plaza view.

## Performance

The table shows 95th percentile intervals in milliseconds with HUD on.
The browser reports callback timing. These stationary samples do not
establish sustained performance during combat or on Android.

| Run | Glasshouse | Ashfall |
| --- | ---: | ---: |
| [Metal before](mac-before.txt) | 17.040 | 17.100 |
| [Metal after](mac-deck.txt) | 17.084 | 17.081 |
| [Chrome before](web-before.txt) | 10.1 | 10.1 |
| [Chrome after](web-deck.txt) | 9.9 | 10.1 |

Each shot gained one draw call. Godot reported about 4–5 MB more GPU
memory in Chrome and under 1.3 MB more on Metal. The compressed web
game pack measured 24,966,314 bytes before and 24,954,768 bytes after.
That difference is within export variability. No new texture ships.

### Startup variability

First frame in the matched pair went from 4.88 to 7.16 seconds on Mac
and 7.13 to 9.77 seconds in Chrome. The first Glasshouse transition in
Chrome increased from 2.06 to 4.16 seconds. A [second run](repeat-web.txt)
on the same build reached first frame in 6.91 seconds on a fresh Chrome
profile and 6.34 seconds after reopening it. Glasshouse took 2.14 and
1.80 seconds respectively. Shader compilation and competing work can
affect these timings. Keep cold startup on the performance checklist.

## Reproduce

Use separate, unused ports for each revision. Keep the native window
visible until the capture finishes. Start the browser test in another
terminal once the profile server is listening. The terrain tests use
that disposable server's initial world packet.

```sh
d=$(mktemp -d "$PWD/client/tmp/lighting-XXXXXXXX")
FIELD_PROFILE=1 FIELD_BENCHMARK=1 FIELD_PORT=19896 PROFILE_OUT="$d/deck" scripts/expedition.command mac --resolution 1280x720 --max-fps 60
FIELD_PROFILE=1 FIELD_BENCHMARK=1 FIELD_PORT=19897 scripts/expedition.command web
node client/e2e/expedition-benchmark.mjs 19897
FIELD_RETURNING=1 node client/e2e/expedition-benchmark.mjs 19897
curl -fsS -d '{"init":true}' http://127.0.0.1:19897/step >"$d/terrain.json"
for t in exterior terrain water; do
  godot --headless --path client/tmp/expedition-19896/game --script "$PWD/scripts/field_${t}_test.gd" -- "$d/terrain.json"
done
```

The rotated pearl and basalt test failed against the original material
map. The revised tests passed with 291,741 floor and slope samples,
36,648 paving faces, 22 bridge openings, 26 clues and 27 roofs across
nine homelands. The exterior test verifies that the crossing and the
ground share a texture, other buildings retain their own material and
leaving Glasshouse releases its texture from the bridge material.
