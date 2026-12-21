# Ashfall Orchard lanes

Follow the bend past the apple basket. The old path stopped beside it. The stone now runs to the kiln rim, with a border of staggered firebrick and iron diamonds set with brass. The glowing tracks belong to the cinderlings.

| Headless Chrome, 1280 × 720 | Before | After |
| --- | --- | --- |
| Orchard bend | [Before](a-rook-bend.webp) | [After](b-rook-bend.webp) |
| Ashfall Orchard | [Before](a-rook.webp) | [After](b-rook.webp) |
| Ashfall without HUD | [Before](a-rook-clean.webp) | [After](b-rook-clean.webp) |
| Glasshouse Hollow | [Before](a-fenn.webp) | [After](b-fenn.webp) |
| Glasshouse without HUD | [Before](a-fenn-clean.webp) | [After](b-fenn-clean.webp) |

Both profile builds used `FIELD_GLASS=1 FIELD_ASH_TRAIL=1 node client/e2e/expedition-benchmark.mjs PORT`. The baseline included the new camera before the scenery change. Running `FIELD_ASH_TRAIL=1 node client/e2e/expedition-benchmark.mjs --compare-buildings BEFORE/report.json AFTER/report.json` matched all [14 camera poses](views.json). The three footprint shots were outside that comparison.

I inspected the five pairs above. The bend kept 144 draw calls and gained 1,008 primitives. Median frame time went from 16.7 to 16.8 ms at the bend and stayed at 16.7 ms with the HUD at arrival. These are single runs. Fish, sparks and water move between captures. Native Metal comparison remains open.
