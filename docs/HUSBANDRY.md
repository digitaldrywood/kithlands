# From riverbank to loom

## Playing the route

Start at Kingfisher Camp. Stand beside the raised bed north of the camp and open Garden. Plant flax and open Water. Tap gates until every tile reads Wet. Each gate switches its own tile and those directly above, below and to either side. Reset restores the original pattern. Flax starts two moves from completion. Sunroot starts four moves away.

* Choose **Ripen now** to harvest immediately. A ripe crop no longer offers this option.
* Choose **Save root gold** for the rare ingredient. Harvest when ripe. Solving the channels on a different crop than the last harvest in this bed adds one extra unit of produce.
* Skipping the puzzle leaves normal growth, watering and compost available. A bed sown in an older save keeps its existing harvest. Sow again to try the new channels.

Click the blue ripple in the mill stream. The original fish is safe. At the water, open Garden and choose Fish for a second catch. Every pull shows both projected tension values. A value outside 1–7 loses this bonus fish. Steady pulls end on 3–5. At Willowbank, aim for two steady pulls out of four. Crossing and Pike deep have longer sequences and more fish to land. Each shoal keeps one opportunity until resolved or replaced by another catch there.

* **Land** gives fish for cooking or selling.
* **Release** gives practice and, with enough steady pulls, one opal scale.

At the camp workbench choose Crafting and Stocked. Make Weir brocade with flax, root gold and an opal scale. Then choose one of these uses.

| Destination | Return |
| --- | --- |
| Bram’s Provisions, Trade / Orders, The ferryman’s sash | 26 gold and a guild seal. Returns in 90 seconds. |
| Coastal merchant in Brine | 34 gold for the same cloth. |
| Workbench, Enchanting level 2 | Combine with iron ink for an epic or better Weirguard, Ashwing or Moondrop ring. |

## Verification

The real Godot web build ran on Chrome at 1280×720 with an isolated save and local web server. A solo level 2 Alden arrived with 20 gold after completing the starter story. No material grants were used in the browser. The first run planted flax, solved the channels, saved sap, harvested, clicked the water, released a bonus fish after three steady pulls, wove the brocade and exchanged the sash. Bram consumed the cloth and showed 46 gold, one seal and a 90-second cooldown. The first run identified a missing arrow glyph. A second run verified the revised labels and deliberately lost the bonus fish.

Inspected local screenshots under `client/tmp/atelier-1797042248734/` include `waters-1797058274408-{water,irrigated,sap,shore,release,weave,bram,order,sold}.png` and `waters2-1797058769654-{bank,bite,slip}.png`. The coastal sale and all three ring recipes were verified in Go with isolated materials, not through browser interactions.

Reproduce the server checks from `server/` with `go test ./cmd/mill_preview -run Husbandry -v -count=1`. The playable route with a recruited trio took 351 simulation ticks, 16 actions and 34 m. It reloads a cold save mid-cast with an irrigated crop pending. Additional checks cover all 511 unsolved boards, every shoal sequence rotation, stale or out-of-range input, combat, line failure, alternating and repeating crops, all ring tiers and the coastal bid.
