# December 22 browser review

Chrome rendered 07ec164f in an isolated profile. Compare Glasshouse Hollow [with the HUD](fenn.webp) and [without](fenn-clean.webp), then Ashfall Orchard [with the HUD](rook.webp) and [without](rook-clean.webp). Fish, sparks and fire continue moving between captures.

The [earlier kiln](rook-kiln-entry-before.webp) had flat purple ridges. In the [new kiln view](rook-kiln-entry.webp), sunlit facets separate the peaks, although the slopes still have parallel streaks. Compare the [earlier glasshouse](fenn-glasshouse-entry-before.webp) to the [new doorway](fenn-glasshouse-entry.webp). Fine lines follow the foreground kelp but the blade still looks smooth close up. The earlier captures came from expedition-benchmark-eZhdHl. These comparisons cover Chrome only.

The [map sequence](map.webp) shows H, M and closing the map. Forward movement then worked and Rook finished Coals in the Bloom. [An overlong name](name.webp) stays selected for correction. The browser test replaced it with Rowan and restored the saved hero.

## Reproduce

Run these checks in the linked checkout with unused ports. For the benchmark command, serve the profile build on 23224 with a temporary save. The first line of the browser log names the report directory. Set REPORT to its report.json path.

```sh
FIELD_PORT=23223 bash scripts/expedition.command build
node client/e2e/expedition-work-camera.mjs 23223 --controls
node client/e2e/expedition-headwear.mjs 23223 --practice
FIELD_PROFILE=1 FIELD_PORT=23224 bash scripts/expedition.command build
FIELD_GLASS=1 FIELD_DOORWAYS=1 FIELD_COAST_MOTION=1 node client/e2e/expedition-benchmark.mjs 23224
FIELD_DOORWAYS=1 FIELD_PAIR_REVISION="$(git rev-parse HEAD)" node client/e2e/expedition-benchmark.mjs --verify-route "$REPORT"
```

The verifier matched 49 browser views and 435 camera samples to the clean revision. A matched Metal run and continuous motion review remain open.
