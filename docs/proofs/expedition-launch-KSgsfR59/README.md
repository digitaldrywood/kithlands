# Browser archive delivery

[Glasshouse Hollow and Ashfall Orchard](resume.webp) in Chrome on an M1 Max. Each row shows a cold start on the left and a reload on the right. The captures use isolated browser profiles and saves at 1280×720.

Godot reads browser network fragments across multiple frames. A temporary timestamp probe in the Fenn build measured 1,575 ms between the first snapshot and starting region setup, including only 34 ms for the shared archive mount and hash check. Grouping response fragments into 512 KiB blocks reduced the interval to 379 ms in a second instrumented run. The shared terrain archive totals about 8.2 MB. The stream keeps backpressure and still hands the original bytes to Godot for verification.

## Time to start fading the compass

One sample per build and region with ordinary browser caching. Excludes the 400 ms fade. Columns give cold and reload times in seconds. Local samples vary with driver caches and system load.

| Destination | [Baseline](../expedition-arrival-frZL4fIF/README.md#measuring-a-normal-reload) | Grouped reads |
| --- | ---: | ---: |
| Glasshouse Hollow | 9.478 / 6.535 | 8.429 / 6.208 |
| Ashfall Orchard | 9.977 / 6.179 | 8.105 / 5.894 |

The reload skips the landscape transfer. There is no evidence that grouping reads speeds up that part. In the instrumented baseline reload, region setup through the request to reveal took 1,987 ms and the first draw took a further 1,915 ms.

## Reproduction

```sh
FIELD_PORT=20297 scripts/expedition.command build
node client/e2e/expedition-arrival.mjs 20297
node client/e2e/expedition-return.mjs 20297 fenn --timing
node client/e2e/expedition-return.mjs 20297 rook --timing
node client/e2e/expedition-return.mjs 20297 fenn --retry
node client/e2e/expedition-headwear.mjs 20297 --retry-field
(cd client && npm test -- --maxWorkers=2 && npm run build)
```

The browser shell test checks byte order across uneven block boundaries, a 17-byte final fragment, error propagation and partial response bypass. The separate retry runs deliberately corrupt a full-sized landscape or shared terrain archive and check recovery.

## Compact landscapes

[The same four views after repacking](compact.webp) show both destinations with their party and HUD intact. Chrome reached the first reveal in 8.175 s cold and 6.236 s on reload for Fenn, 8.209 s and 6.065 s for Rook. Timing varied in both directions versus grouped reads alone.

Across the eleven separate downloads, total bytes fell from 14,104,468 to 9,941,587 (29.5%). Fenn fell from 1,680,676 to 1,191,621 and Rook from 924,216 to 614,841. The score stayed identical. Comparing builds 20297 and 20298 showed the same ZIP entry names and identical decoded bytes for all 32 scenes. Godot mounted both sets and verified 447 distinct models, two guardian rigs, eight optional heroes and 52 shared entries. The old shared asset count assertion expected 28 entries and has been replaced with named checks against the current field inventory.

```sh
python3 -B scripts/expedition_scenes_test.py
python3 -B scripts/test_expedition_homelands.py
FIELD_PORT=20298 scripts/expedition.command build
out="$PWD/client/tmp/expedition-20298"
godot --headless --path "$out/game" --script "$PWD/scripts/world_pack_test.gd" -- "$out/web/packs"
node client/e2e/expedition-return.mjs 20298 fenn --timing
node client/e2e/expedition-return.mjs 20298 rook --timing
node client/e2e/expedition-return.mjs 20298 rook --retry
```
