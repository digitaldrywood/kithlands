# Glasshouse Hollow at a low camera angle

Chrome showed a bright line at the end of the sea floor. On Metal the same
line appeared in a swell with Performance selected. These Chrome views
show the original, a flat fog-only experiment and the final reef.

![Three stages of the same low view](depth.webp)

The water and far fog now share a color. Depth haze reaches full opacity
before the 36 m clip plane, with a longer transition to keep the coral
visible. The background uses the existing noise texture on a 96-triangle
open cylinder. Two projected ridges shift at different rates. The shader
leaves the reflection probe alone. The cylinder only appears in Fenn.

## Repeat the check

From the repo root, set FIELD_PROFILE=1, FIELD_BENCHMARK=1, FIELD_AIR=1
and FIELD_EXPOSURES=1 on scripts/expedition.command for mac and web.
Use a distinct FIELD_PORT for each. Set PROFILE_OUT to a fresh absolute
prefix on Mac with --resolution 1280x720 --max-fps 60. Run
`FIELD_AIR=1 FIELD_EXPOSURES=1 node client/e2e/expedition-benchmark.mjs 20098`
with the matching web port. Use the first line of the Chrome log as the
directory. The Mac paths use the prefix followed by a hyphen.

```sh
python3 scripts/field_horizon_test.py "$web"/fenn-{side,noon,night,weather}.png
python3 scripts/field_horizon_test.py "$mac"-fenn-{side,noon,night,weather}.png
python3 scripts/expedition_compare.py --mac-before "$oldmac" --mac-after "$mac" \
  --web-before "$oldweb" --web-after "$web" --air --exposures
```

The table gives the strongest coherent brightness step between adjacent
rows in 280 columns of open water, out of 255. It measures this camera only.
The gate also checks three-pixel changes. All eight final views passed.
Chrome decoded both full-size images for each of the 28 comparison pairs.

| Renderer | Side | Noon | Night | Performance in a swell |
|---|---:|---:|---:|---:|
| Metal before | 1.72 | 1.65 | 1.07 | 74.77 |
| Metal after | 0 | 0 | 0 | 0.29 |
| Chrome before | 50.21 | 50.81 | 29.96 | 64.59 |
| Chrome after | 0.07 | 0.07 | 0.79 | 0.71 |

The rows follow the table order. Lighting columns show noon, night and
rough water. The arrival pairs show the interface on the left and hidden
on the right. The benchmark moves Alden to the region center, near a
patrol and a flower. Actual heroes start at the refuge.

![Matched weather](weather.webp)
![Glasshouse Hollow](fenn.webp)
![Ashfall Orchard control](rook.webp)

## Frame times

M1 Max, 1280 × 720, arrival with HUD. Median and p95 in milliseconds.
Some imports and tests ran during sampling. These runs check playability
under load and cannot isolate the shader cost. First frame took 5.62 s
on Mac and 7.84 s in Chrome. No Android hardware was measured.

| Region | Metal before | Metal after | Chrome before | Chrome after |
|---|---:|---:|---:|---:|
| Glasshouse Hollow | 16.67 / 28.74 | 16.77 / 25.04 | 8.3 / 10.2 | 8.3 / 10.3 |
| Ashfall Orchard | 16.67 / 17.14 | 16.68 / 17.22 | 8.3 / 10.0 | 8.3 / 10.0 |

## Play checks

The release browser package ran a Mill Bat encounter. The party had zero
gold while the body sparkled. Its loot window offered six gold and a
Stonecut edge. Taking both cleared the glow and updated the bag.

![Fight, gold sparks, contents and pickup](pickup.webp)

A separate test took only the gold. The legendary item remained in the
panel through portrait rotation. A touch collected it and Auto-loot
cleared the next pile. The item, currency and setting survived a restart.

![Partial pickup, portrait mode, Auto-loot and reload](auto.webp)

Reproduce on a disposable server with the release browser package or
an ordinary build-only export. Here the number names the build directory.

```sh
(cd server && go test ./cmd/mill_preview -run 'Loot|Fallen' -count=1 -v)
node client/e2e/expedition-loot.mjs 20101 --battle
node client/e2e/expedition-loot.mjs 20101
node client/e2e/expedition-landmarks.mjs 20101 --battle
```

Live encounters in Ashfall Orchard and Glasshouse Hollow used fresh
characters. The last reef frame shows the loot prompt after the kill.

![Cinderling and Tideglass Nymph](battle.webp)

## Follow-up on benchmark positioning

The benchmark now places Alden three meters west and north of each
square's center. The Tideglass Nymph and the flower stay visible. The
light and vent cameras still choose their sources relative to the square,
so the horizon regression covers the same water. Both renderers passed
the four water checks again. For comparisons with older shots, regenerate
both sides using the same version of scripts/field_profile.gd.

![New position on Mac and Chrome, HUD on and off](square.webp)

The locally signed Mac application completed the founder tour. The
Pine Hunter saw a Pinewatch longbow of the Heron in the loot window and
the same item in the Satchel.

![Mac founder playthrough](founder.webp)
