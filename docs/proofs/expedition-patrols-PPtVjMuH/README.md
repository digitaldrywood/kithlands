# What happened along the patrol route?

Look on either side of the trail. In the mill district, the ropes have snapped and a bat is circling the broken sluice. On the reef, two medicine bottles hint at the cargo you’ll find later near Glassback.

| Homeland | First encounter | Second encounter | Guardian |
| --- | --- | --- | --- |
| Alden | [Broken sluice](alden-1.webp) | [Clogged gate](alden-3.webp) | [Millwheel](alden-7.webp) |
| Rook | [Charred windfalls](rook-1.webp) | [Brazier](rook-3.webp) | [Seed basket](rook-7.webp) |
| Mira | [Choked well](mira-1.webp) | [Briar](mira-3.webp) | [Blossoms](mira-7.webp) |
| Brin | [Rail ties](brin-1.webp) | [Rope drum](brin-3.webp) | [Empty wheel](brin-7.webp) |
| Kest | [Feathers](kest-1.webp) | [Poacher’s cage](kest-3.webp) | [Dropped pack](kest-7.webp) |
| Fenn | [Fever vials](fenn-1.webp) | [Broken coral](fenn-3.webp) | [Antidote crate](fenn-7.webp) |
| Vara | [Clock](vara-1.webp) | [Sealed pages](vara-3.webp) | [Open ledger](vara-7.webp) |
| Oren | [Bent reeds](oren-1.webp) | [Lily tub](oren-3.webp) | [Woven ferry](oren-7.webp) |
| Sol | [Pillar](sol-1.webp) | [Empty lamps](sol-3.webp) | [Wick rack](sol-7.webp) |

These are controlled views of the scenery. The tour loads the actual homeland and moves the camera across the three sites. The server still decides when each enemy appears, so later frames can show an empty clearing.

In the regular game export, compare the [newt’s warning](rook-warning.webp) with [its eruption](rook-crest.webp), then [the mantis’s warning](fenn-warning.webp) with [its leap](fenn-crest.webp). These isolated fights started before accepting the story. They test visibility during combat and do not count as quest playthroughs.

## How the game places each object

The server sends patrol endpoints with the world. [Region](../../../godot/region.gd) uses that direction to turn the model, then places it at the height of the ground. [Mill](../../../godot/mill_remains.gd), [ember](../../../godot/ember_remains.gd) and [tide](../../../godot/tide_remains.gd) use the same beams and boards to build different local objects. Each encounter has one mesh and a separate contact shadow. The old sun and tide discs are gone from these encounters.

Pass a disposable field initialization response to scripts/field_patrol_sites_test.gd after -- in headless Godot. The test checks all 27 meshes for distinct geometry, correct orientation, flat ground across their footprints and an open path down the middle. The models range from 216 to 1,165 triangles. The nearest vertex is 1.15 metres from the centre line.

To repeat the browser check, set FIELD_PROFILE=1 and an unused FIELD_PORT when running bash scripts/expedition.command web. Run FIELD_PATROL_SITES=1 node client/e2e/expedition-benchmark.mjs with that port as the final argument. This runs in an isolated headless browser. Native graphics still need separate inspection.
