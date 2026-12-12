# Bridge lamps on characters

The camera used to hide the foreground post but leave its halo on Alden's
legs. The halo now fades with the post. Up to three fixed sources illuminate
nearby field characters, including their equipment. The blue reflection
along the mail and the gold reflection on the gloves follow the surface.
The selection ring stays white. Chrome still renders darker faces and
sharper edges than the Mac app.

These are held 1280 × 720 views at the same post coordinates on both
platforms. The baseline is 0b1345de with the same camera script. Particles,
fish and idle poses vary. The captures use detached game snapshots and
do not demonstrate combat or tablet performance.

| Crossing | Before | After | HUD before | HUD after |
| --- | --- | --- | --- | --- |
| mac fenn | ![Before](mac-before-fenn-clean.webp) | ![After](mac-after-fenn-clean.webp) | [Before](mac-before-fenn.webp) | [After](mac-after-fenn.webp) |
| mac rook | ![Before](mac-before-rook-clean.webp) | ![After](mac-after-rook-clean.webp) | [Before](mac-before-rook.webp) | [After](mac-after-rook.webp) |
| web fenn | ![Before](web-before-fenn-clean.webp) | ![After](web-after-fenn-clean.webp) | [Before](web-before-fenn.webp) | [After](web-after-fenn.webp) |
| web rook | ![Before](web-before-rook-clean.webp) | ![After](web-after-rook-clean.webp) | [Before](web-before-rook.webp) | [After](web-after-rook.webp) |

## Timing

95th percentile intervals in milliseconds with HUD enabled, one run each.
The Mac run capped rendering at 60 frames per second. Browser timings
measure callbacks and cannot establish display frame rate.

| View | Mac before | Mac after | Chrome before | Chrome after |
| --- | ---: | ---: | ---: | ---: |
| Glasshouse Hollow | 17.038 | 17.057 | 9.6 | 10.0 |
| Ashfall Orchard | 17.079 | 17.036 | 10.0 | 9.9 |

See the [Mac baseline](mac-before.txt), [Mac result](mac-after.txt),
[Chrome baseline](web-before.txt) and [Chrome result](web-after.txt).

## Repeat

Use an unused output directory in PROFILE_OUT and run the browser command
in a separate terminal once the web export is serving. Omit FIELD_CROSSING
to return to the plaza views. Use the isolated init snapshot as FRAME.

```sh
FIELD_CROSSING=1 FIELD_BENCHMARK=1 FIELD_PROFILE=1 FIELD_PORT=19903 PROFILE_OUT="$d/fixed" scripts/expedition.command mac --resolution 1280x720 --max-fps 60
FIELD_PROFILE=1 FIELD_BENCHMARK=1 FIELD_PORT=19904 scripts/expedition.command web
FIELD_CROSSING=1 node client/e2e/expedition-benchmark.mjs 19904
for t in exterior terrain water; do
  godot --headless --path client/tmp/expedition-19903/game --script "$PWD/scripts/field_${t}_test.gd" -- "$FRAME"
done
```

The exterior test visits every placed lamp in both regions, checks the
light budget, positions, fade, indoor cutoff and departure, and checks
hero and enemy mesh layers separately from the selection UI.
