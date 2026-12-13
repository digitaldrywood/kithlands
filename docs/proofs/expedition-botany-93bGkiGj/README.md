# Sea fans, staghorn coral, kelp and cinder trees

From the top left, read across each row. The first image is Metal at
72b50aff. The second shows the first geometry pass. The last two show
the final surfaces on Metal and Chrome. Notice the root ridges on the
left of the orchard path and the open spaces between the fan branches.

![Glasshouse detail](fenn-detail.webp)
![Ashfall detail](rook-detail.webp)

## Same camera with and without the HUD

Each pair of rows shows before and after. Metal comes first, then Chrome.
The browser still shows less reflected light on the kelp and darker
trunks. In four additional camera directions in both areas the player
remained visible. These are fixed views, with no tablet timing data.

![Glasshouse Hollow](fenn.webp)
![Ashfall Orchard](rook.webp)

## Combat

Rook and Fenn during real Chrome fights. The gold glints in the last
frame mark the fallen nymph. The Mac founder run separately opened a
Mill Bat's inventory and collected six gold and a Pinewatch longbow.

![Warnings, strikes and recovery](battle.webp)

## Cost on an M1 Max at 1280 × 720

HUD visible. Each cell gives FPS and then median and 95th percentile
frame time in milliseconds. The native target was 60 FPS.

| Camera | Before | After | Repeat |
| --- | --- | --- | --- |
| Metal reef | 59.9 / 16.69 / 17.07 | 55.4 / 16.83 / 21.69 | 59.5 / 16.65 / 17.27 |
| Metal orchard | 60 / 16.68 / 17.05 | 59.8 / 16.69 / 17.15 | 60 / 16.66 / 17.14 |
| Chrome reef | 116.9 / 8.5 / 10.6 | 120 / 8.3 / 10.2 | — |
| Chrome orchard | 119.8 / 8.3 / 10.3 | 116.4 / 8.3 / 11.3 | — |

First frame on Metal took 5.65, 7.51 and 5.43 seconds. Chrome took
7.69 and 10.82 seconds. Load varied across runs. Startup remains open.
The reef gained 15,316 rendered primitives on Metal and 13,074 in Chrome.
The orchard count stayed flat. The source GLB shrank from 38,843,364
to 38,701,036 bytes. Compressed packs changed by +13,609 bytes for
Fenn, −2,119 for Rook and +4,681 for Frontier. Only four of 281 mesh
payloads changed. A second Blender export matched byte for byte.

## Reproduce

Run the following from the repo root with free ports. Run the Chrome
driver in another terminal after the web server starts.

```sh
python3 scripts/rebuild_field_art.py --only region_origins
FIELD_ORBIT=1 FIELD_PROFILE=1 FIELD_BENCHMARK=1 FIELD_PORT=20077 PROFILE_OUT="$PWD/client/tmp/botany" scripts/expedition.command mac --resolution 1280x720 --max-fps 60
godot --headless --path client/tmp/expedition-20077/game --script "$PWD/scripts/field_botany_test.gd"
FIELD_ORBIT=1 FIELD_PROFILE=1 FIELD_BENCHMARK=1 FIELD_PORT=20078 scripts/expedition.command web
FIELD_ORBIT=1 node client/e2e/expedition-benchmark.mjs 20078
FIELD_PORT=20079 scripts/expedition.command build
(cd server && go build -o ../client/tmp/expedition-20079/field ./cmd/mill_preview)
node client/e2e/expedition-landmarks.mjs 20079 --battle
```

The terrain, ground weather and world pack checks passed. The pack
test read 447 models. The client passed all 880 tests and the Vite build.
Local comparison files are under client/tmp/masonry-93bGkiGj,
expedition-benchmark-Aqwa4f and expedition-benchmark-STRRss.
