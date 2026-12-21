# Ashfall kiln thresholds

Compare the stone under the left corner and the open gap beneath the grate. The new brickwork reaches the room edge on both kiln sizes. The walking boundary is unchanged.

| Headless Chrome at 1280 × 720 | Before | After |
| --- | --- | --- |
| Firebrick | [Before](a-rook-kiln-threshold.webp) | [After](b-rook-kiln-threshold.webp) |
| Furnace | [Before](a-rook-kiln-entry.webp) | [After](b-rook-kiln-entry.webp) |
| Ashfall Orchard | [Before](a-rook.webp) | [After](b-rook.webp) |
| Ashfall without HUD | [Before](a-rook-clean.webp) | [After](b-rook-clean.webp) |
| Glasshouse Hollow | [Before](a-fenn.webp) | [After](b-fenn.webp) |
| Glasshouse without HUD | [Before](a-fenn-clean.webp) | [After](b-fenn-clean.webp) |

FIELD_GLASS=1 node client/e2e/expedition-benchmark.mjs PORT captured both sets using profile builds on ports 22341 and 22342. All 13 [camera and HUD pairs](views.json) matched. I inspected the six pairs above at full resolution. The threshold added three draw calls and 900 primitives at close range, two calls and 600 primitives at arrival. Animated fish, smoke and particles differ between frames. Native Metal comparison remains open.
