# The ruined landing at the Pearling Shelf

Fenn's lost diver chest is at (24, 65) relative to the settlement centre in `shared/field_detours.json`. The lesson for Reed oil describes pearl divers sealing the seams of their catch bags. The former landmark had a fan of spokes, nearly invisible flat panels and a pearl that looked suspended. The replacement builds out a fractured limestone landing, a surviving arcade, a listing hoist and two bound catch bags. A fluted bivalve growing through the landing now cups the pearl. The chest still occupies the end of the path in front of it.

The initial comparison included Rook's orchard coffer. Its tree and vent columns were already grounded, so this pass changes only the Pearling Shelf. It adds no new interactions or rewards.

![Matched Mac views](mac.webp)
![Matched WebGL views](webgl.webp)

## Verification

Godot 4.7.2, isolated profile scenes at 1280 × 720. Both used the existing terrain grade at the chest, with masonry and support legs extending below the sloped seafloor. The first row uses the gameplay camera at the chest. In the second row, aim is the Hollow node plus (0, 1.47, 0), with the camera offset (3.4, 5.65, 10.6) from aim. The HUD is hidden throughout. In gameplay framing the very top of the shell can extend off the upper edge when standing directly over the chest.

Mac captures used separate runs in a private staging project. WebGL 2 in headless Chromium on ANGLE Metal switched between the previous carved mesh and the new one in the same loaded scene. The test-only old mesh and camera overrides are excluded from the game. All four web windows completed with no reported browser or shader errors. Mac logged its existing one-time GLD texture diagnostic before entering the district.

The 5,317-triangle landmark remains a single mesh with the same material. WebGL draw counts held at 165 for the approach and 172 in the close view. Total primitives increased from 233,708 to 241,222 on approach and from 254,124 to 261,638 close up. The four 44-frame windows were for visual comparison and draw counts only.

The terrain test checked the actual mesh against nearby walkable rectangles, including the alternate Nautilus approach, and passed across all nine homelands. It inspected 291,741 floor and slope positions.

```sh
godot --headless --path "$stage/game" --script "$PWD/scripts/field_terrain_test.gd" -- "$out/frame.json"
gdlint godot/homeland_hollows.gd
```
