# Farms along the settlement tracks

The four player seedbeds are the mill's flax bed, Sunspool Fields, Cider Row and Sage Terrace. The nine homeland gathering routes previously used wild scatter around their harvest points. Each now has a worked bed, orchard row or apiary across the verge from a matching resource. They are visual evidence of the local harvest. Players still gather from the wild patch, and sow their own crops at the four existing beds. The work adds no new player plots, rewards, save fields or timers.

![Nine settlement farm close-ups](beds.webp)

| Settlement | Existing site | Local construction |
| --- | --- | --- |
| Fenn | upland_fenn | Lantern nettles on a shell-lined nursery rack with a rope net |
| Rook | upland_rook | Cinder apple espaliers on a vented stone plinth |
| Alden | byway_alden | Apple stock trained over crossed river pilings |
| Oren | byway_oren | Moonblossoms on a braced marsh shelf |
| Mira | byway_mira | Flowering sage in terracotta |
| Kest | byway_kest | Three banded straw skeps on plank supports |
| Sol | upland_sol | Night reeds over a slatted tide barrier |
| Brin | upland_brin | Pairs of coppercaps growing on inoculated logs |
| Vara | upland_vara | Frost sage raised on pale stone |

![Normal camera at each original gathering site](lanes.webp)

## Verification

The raised bed belongs to the streamed landscape. Its produce is a child of the corresponding harvest prop, with the prop's transform cancelled. The ordinary server availability update therefore hides and restores both harvests together. Each district adds two meshes (2,174–4,054 triangles combined) and uses the existing Craft material. Bed and fruit have a 35 m visibility limit. The terrain sampler fits the height of the planting platform to the slope and the support posts extend below its banks.

The terrain test checks bed and produce triangles against every nearby walkable rectangle, then toggles harvest visibility to verify regrowth and the persistence of the supports. All nine districts passed on a disposable field init frame. The script header documents generation of the fixture.

```sh
godot --headless --path "$stage/game" --script "$PWD/scripts/field_terrain_test.gd" -- "$out/frame.json"
gdlint godot/homeland_farms.gd scripts/field_terrain_test.gd
```

Native Godot 4.7.2, 1280 × 720 on Mac. An isolated copy of the profile tour moved the party to the listed sites using the init frame. It captured the gameplay camera with HUD hidden, then set the camera to the bed's local (2.4, 4.67, 5.4) looking at its centre 0.52 m up. Fenn and Rook also show the same view with the corresponding gathering prop hidden. This isolated visual comparison models the two availability states directly. It did not exercise a complete server harvest timer or a browser build.

![Fenn and Rook with ripe produce and after gathering](gathering.webp)

The native compatibility driver logged its one-time `GLD_TEXTURE_INDEX_2D` warning on startup before the first district loaded. Earlier Mac runs also show this diagnostic. The farms introduce no shader or texture assets. No missing farm surfaces were observed in the screenshots.
