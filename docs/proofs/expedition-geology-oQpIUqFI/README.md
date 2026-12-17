# Glasshouse Hollow and Ashfall Orchard · geology

The old lava channels were complete rings around flat hexagons. First I sloped the caps, chipped the rims and broke the channels into segments. Those still looked painted on, so I cut angled, narrowing fissures across the hot faces. The rocks remain angular at close range. In Glasshouse Hollow, overlapping limestone shelves now have undercut edges, scalloped rims and shallow basins. Some kelp still intersects them. The camera’s foreground fade produces visible stippling when the player stands behind the reef.

## Matched Chrome views

Inspected at 1280 × 720 in isolated headless Chromium. The first reef viewpoint landed behind the glasshouse, so the atoll pair uses the opposite bank. The normal arrival view barely shows the reef. Fish, smoke and idle poses vary. The last column gives the 95th percentile frame interval in milliseconds for one before and one after run. Short samples at the 60 Hz cap do not establish a speedup.

| View | Before | After | Draw calls in both | Frame interval |
| --- | --- | --- | ---: | ---: |
| Glasshouse Hollow | [Original](before-fenn.webp) | [Revised](after-fenn.webp) | 347 | 18.2 → 17.0 |
| Glasshouse without HUD | [Original](before-fenn-clean.webp) | [Revised](after-fenn-clean.webp) | 265 | 18.5 → 17.3 |
| Reef shelves | [Original](before-fenn-atoll.webp) | [Revised](after-fenn-atoll.webp) | 168 | 16.9 → 17.0 |
| Ashfall Orchard | [Original](before-rook.webp) | [Revised](after-rook.webp) | 287 | 18.3 → 17.1 |
| Ashfall without HUD | [Original](before-rook-clean.webp) | [Revised](after-rook-clean.webp) | 208 | 18.0 → 17.2 |
| Basalt | [Original](before-rook-basalt.webp) | [Revised](after-rook-basalt.webp) | 73 | 18.1 → 17.0 |
| Steam vent | [Original](before-rook-caldera.webp) | [Revised](after-rook-caldera.webp) | 79 | 18.1 → 17.1 |

## Asset cost

Blender produced one surface each for Basalt (400 → 624 triangles), Caldera (660 → 632) and Atoll (2,448 → 2,688). The other 278 meshes retained the same attribute and index buffers. The source GLB grew by 59,068 bytes. The final web world index grew by 14,259 bytes of downloads for Glasshouse Hollow, 1,731 for Ashfall Orchard and 6,038 for the frontier. The other eight archive hashes stayed unchanged.

## Reproduction

Use the same profile script on both builds. The original asset is in commit 83457a62. Start the disposable server and run the capture in a second terminal.

```sh
FIELD_PROFILE=1 FIELD_PORT=21124 bash scripts/expedition.command web
FIELD_GEOLOGY=1 node client/e2e/expedition-benchmark.mjs 21124
```

Native Metal before and after captures remain pending. With a visible window approved, set `FIELD_PROFILE=1 FIELD_BENCHMARK=1 FIELD_GEOLOGY=1` and a distinct `PROFILE_OUT` prefix on each native run at 1280 × 720. Use `python3 scripts/expedition_compare.py --geology` with the four Mac and web prefixes or directories. Keep the same camera script for both versions.
