# Swimming in Glasshouse Hollow

![Old shape, first fan and tapered streamer in three views](fish.jpg)

Study the silhouette before adding scales. The first fan hid the back.
A narrow spine now draws a line from the head into the wake. Paired fins
paddle and the tail bends. Only the nearest views need individual scales.

![Metal before and after](mac-close.jpg)
![WebGL before and after](web-close.jpg)

At 120 samples in one lap, the minimum horizontal distance between
11 simulated centres rose from 0.123 to 0.696 metres. Every third fish
shares a lane. Their minimum went from 0.391 to 1.131 metres. Both
Godot renderers agreed. This isolates the swimming equations from random
offsets and obstacle avoidance. Fish can still overlap in projection.

![Native then web, old and new, with and without interface](hud.jpg)

Arrival draw calls stayed at 472 with the interface and 379 without on Mac,
357 and 264 in Chrome. Each fish went from 362 to 436 triangles. The first
browser transition took 3263 ms versus 2347 ms in the earlier capture.
That timing needs repeated cold runs before drawing a performance conclusion.

[Metal turns](mac-orbit.jpg) · [Chrome turns](web-orbit.jpg)

Run from the branch root with a staged project. Baseline cae00202 used
19991 and 19992. Revised runs used 19993 and 19994. Local comparison
is in client/tmp/field-comparison-7qelx95u/index.html.

```sh
d=$(mktemp -d)
FIELD_ORBIT=1 FIELD_PROFILE=1 FIELD_BENCHMARK=1 FIELD_PORT=19993 PROFILE_OUT="$d/after" scripts/expedition.command mac --resolution 1280x720 --max-fps 60
FIELD_ORBIT=1 FIELD_PROFILE=1 FIELD_BENCHMARK=1 FIELD_PORT=19994 scripts/expedition.command web
# In another terminal
FIELD_ORBIT=1 node client/e2e/expedition-benchmark.mjs 19994
for mode in forward_plus gl_compatibility; do
  godot --path client/tmp/expedition-19993/game --rendering-method "$mode" --resolution 512x144 --script "$PWD/scripts/field_school_test.gd"
done
STUDIO_OUT="$(mktemp -d)" godot --path client/tmp/expedition-19993/game --resolution 640x400 --script "$PWD/art/pennant_studies.gd"
```
