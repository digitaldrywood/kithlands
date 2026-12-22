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

## Follow-up at a008f97e

The same command sequence on the profile export at 23226 passed the 49 views and 435 camera samples again. Check [Glasshouse Hollow](fenn-final.webp) and [its clean view](fenn-clean-final.webp) alongside [Ashfall Orchard](rook-final.webp) and [its clean view](rook-clean-final.webp). The paired images below put 07ec164f above a008f97e, with matching camera transforms. These are separate browser runs.

- The [shell at the dispensary](fenn-dispensary-lit.webp) is clear of the green blade. Less kelp grows near the display.
- [Nearby ribs](fenn-coast04.webp) taper together as the camera passes. The returning rib looks very thin in the next frame. Some coral and kelp still have a dotted fade.
- [Basalt meets the lava](rook-coast03.webp) with a warmer edge. The silhouette is still straight and the tallest pillar extends past the top of the frame.
- [Vent crystals](rook-vent04.webp) vary in height and stay connected. The kiln roof cap and glasshouse finials remain cropped in the roof studies.

## Wildlife and residents

Run the profile browser capture with FIELD_FORAGE=1 for the [startled fox](kest224.webp) or FIELD_CROSS_SLOPE=1 for the [turn on the bridge](brin223.webp). Read the nine poses from left to right on each row. The camera now includes the fox’s muzzle throughout the escape. The trader turned through 180° after the staged visitor’s eye position followed the visitor. The original setup accidentally used the live player’s face. The headless field_contacts_test.gd measured peak head speeds of 9.76, 10.33 and 10.40 radians per second at 24, 60 and 120 Hz. Visual continuity during free play still needs review.
