# Ashfall fruiting branches and canopy visibility

The [earlier camera](faded.webp) showed a bare tree when looking away from the hero. The [same camera after the foliage change](graft.webp) shows the red crown above a supported graft. The fruit is scenery. The attachment and roots follow each trunk’s elevation. Supports require ground clear of lava and roads.

| Browser arrival | Before | After |
| --- | --- | --- |
| Ashfall Orchard | [HUD](a-rook.webp) · [Clean](a-rook-clean.webp) | [HUD](b-rook.webp) · [Clean](b-rook-clean.webp) |
| Glasshouse Hollow | [HUD](a-fenn.webp) · [Clean](a-fenn-clean.webp) | [HUD](b-fenn.webp) · [Clean](b-fenn-clean.webp) |

The [camera records](views.json) cover 15 matched views from FIELD_ASH_TRAIL=1 FIELD_GLASS=1 and a separate pair for the canopy change alone. The [eight orbit views](orbits.webp) show the hero in each region from four angles using FIELD_ORBIT=1. All captures used headless Chrome at 1280 × 720. Ashfall added 508 rendered primitives at arrival with the same 287 draw calls. Glasshouse held at 345 calls. The median frame intervals ranged from 16.6 to 16.8 ms across the four arrival pairs. These measurements describe this browser run only. Native Metal comparison remains open.
