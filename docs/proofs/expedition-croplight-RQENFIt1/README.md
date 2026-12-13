# The garden at the valley camp

The old camp showed flax for every seed. The renderer now reads the crop
record for each bed. Water darkens the soil, a growing plant reaches out
over the ridges and the root shadow disappears with the harvest.

| Mac before | Mac after | Chrome after |
|---|---|---|
| ![](mac-base-apple-clean.webp) | ![](mac-final-apple-clean.webp) | ![](web-final-apple-clean.webp) |
| ![](mac-base-squash-clean.webp) | ![](mac-final-squash-clean.webp) | ![](web-final-squash-clean.webp) |
| ![](mac-base-sprout-clean.webp) | ![](mac-final-sprout-clean.webp) | ![](web-final-sprout-clean.webp) |
| ![](mac-base-terrace-clean.webp) | ![](mac-final-terrace-clean.webp) | ![](web-final-terrace-clean.webp) |

All 32 captures include paired HUD variants in this folder. The baseline
is 773c2fbb with the same camera harness. Profile mode stages crops, hides
actors and groups three distant beds together for the terrace view.
Timing logs cover short stationary windows only.

## Play through

![Apple planting through harvest](harvest.jpg)

The separate Chrome run used real garden controls on a disposable save.
It checked the watered apple on disk, reloaded, waited for ripeness and
verified both the empty plot and increased apple count.

~~~sh
FIELD_GARDEN=1 FIELD_PROFILE=1 FIELD_BENCHMARK=1 FIELD_PORT=19951 PROFILE_OUT="$d/final" ./scripts/expedition.command mac --resolution 1280x720 --max-fps 60
FIELD_GARDEN=1 FIELD_PROFILE=1 FIELD_BENCHMARK=1 FIELD_PORT=19952 ./scripts/expedition.command web
# In another shell
FIELD_GARDEN=1 node client/e2e/expedition-benchmark.mjs 19952
FIELD_PORT=19953 scripts/expedition.command build
node client/e2e/expedition-party.mjs 19953 --garden
# Use a /step init response from a disposable server as $frame
for name in garden terrain exterior; do
  godot --headless --path client/tmp/expedition-19951/game --script "$PWD/scripts/field_${name}_test.gd" -- "$frame"
done
(cd server/cmd/mill_preview && go test . -run 'Garden|RegionalSeed|Croft|FarmSeed|Compost|CompanionPlanting|Cuttings' -count=1)
(cd client && npm test && npm run build && ./node_modules/.bin/prettier --check e2e/expedition-benchmark.mjs e2e/expedition-party.mjs)
~~~
