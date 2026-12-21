# Nursery Shoal shell path

The seven ribs of each shell sit on dark stone. Two lines of small tiles follow the path to the crossing. The bridge border cuts the design at the deck edge. The shadow under the arch is lighter underwater.

| Headless Chrome at 1280 × 720 | Before | After |
| --- | --- | --- |
| Nursery Shoal | [Before](a-fenn-bend.webp) | [After](b-fenn-bend.webp) |
| Glasshouse Hollow | [Before](a-fenn.webp) | [After](b-fenn.webp) |
| Glasshouse without HUD | [Before](a-fenn-clean.webp) | [After](b-fenn-clean.webp) |
| Ashfall Orchard | [Before](a-rook.webp) | [After](b-rook.webp) |
| Ashfall without HUD | [Before](a-rook-clean.webp) | [After](b-rook-clean.webp) |

I inspected these five pairs. Both exports used FIELD_ASH_TRAIL=1 FIELD_GLASS=1 node client/e2e/expedition-benchmark.mjs PORT. The baseline includes the new camera. The --compare-buildings check with FIELD_ASH_TRAIL=1 matched [15 poses](views.json). The bend kept 100 draw calls and gained 2,538 primitives. Median frame time changed from 16.6 to 16.8 ms and p95 from 18.1 to 18.4 ms. These short browser samples do not establish sustained frame rate or native Metal parity.
