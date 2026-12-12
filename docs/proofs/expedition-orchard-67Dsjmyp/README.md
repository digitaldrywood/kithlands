# Ashfall Orchard paving

![Matched in-engine orchard frames](orchard.webp)

- Top row compares the same Metal camera before and after the change.
- Middle row shows the new kiln on Metal with actors hidden for diagnosis, then Chrome with actors present.
- Bottom row shows ordinary HUD visibility on Metal and Chrome.

The center flower is the Last Bloom from the Rook quest. The stationary benchmark places Alden directly above its recessed bed. Hiding the actor revealed the existing iron rim and bank of hot coals. Neither the bed nor any gathering or interaction coordinates changed.

Removed the paired brass strips across the entire walking surface, staggered the stone joints on the bridges and approaches, and gave the vent grilles the same leaf pattern as the center mosaic. The outer curb, inset threshold studs, railings, lane widths and deck heights are unchanged. The revised bridge mesh uses 105,708 bytes of buffer views, down from 122,088. Compared the raw indexed and vertex buffers for all 281 meshes in the GLB. Only KilnSpan changed.

Both matched 1280×720 Metal samples recorded 293 HUD-off draws. Submitted primitives declined from 388,960 to 385,164. Chrome recorded 202 HUD-off draws with no benchmark errors. These stationary readings do not measure sustained frame rates in combat.

## Reproduction

In an isolated checkout, run the following. The Metal fixture additionally hid actors after taking the usual two captures for the diagnostic image. Chrome used an isolated temporary profile.

```sh
blender -b -t 3 --factory-startup --python-exit-code 1 -P art/region_origins.py
FIELD_PORT=19797 FIELD_PROFILE=1 FIELD_BENCHMARK=1 PROFILE_OUT="$PWD/after" bash scripts/expedition.command mac --resolution 1280x720 --max-fps 60 --audio-driver Dummy
FIELD_PORT=19797 FIELD_PROFILE=1 bash scripts/expedition.command web
# In another terminal
curl -sf -d '{"init":true}' http://127.0.0.1:19797/step > init.json
node client/e2e/expedition-benchmark.mjs 19797
godot --headless --path client/tmp/expedition-19797/game --script "$PWD/scripts/field_terrain_test.gd" -- "$PWD/init.json"
```

The terrain suite checked 26 wayside clues, 36,648 paving faces, 22 bridge openings and 291,741 floor and slope positions in nine homelands. All passed.
