# Vale gathering models

12 December 2026. The Vale loads the `redcap`, `apple` and `apiary` meshes
from `specimens.glb` by site ID before consulting the general gathering kit.
The separate `Shrooms` mesh in `region.glb` covers the fallback. Both
mushroom meshes now use the same canopy and stem recipe.

* Coppercaps grow from tapering curved stems with pleated undersides,
  uneven rolled margins and scattered pieces of pale veil. Young caps keep a
  tighter dome. The larger caps flatten and dip in the center. Fallen leaves
  make the rooted edge less abrupt.
* Windfalls have a lobed skin, stem recess, shaded blush and individual tilt.
  Fallen leaves also pick up some of the green in the attached ones.
* The hive has coiled straw, woven willow ties, a lift loop, a dark entrance
  and a landing board with braces.

The surfaces interpolate vertex color and share normals. There are no new
textures or materials. Each local detail pass uses its own seeded generator.
The main kit still advances three draws per mushroom. The ID-specific kit
retains the phase draw and seven size draws. This keeps subsequent scenery
and mineral placements reproducible.

## Asset comparison

| Mesh | Vertices before → after | Triangles before → after |
| --- | ---: | ---: |
| Shrooms | 3,840 → 1,954 | 1,968 → 3,336 |
| redcap | 2,821 → 1,676 | 1,351 → 2,862 |
| apple | 1,464 → 1,134 | 744 → 1,912 |
| apiary | 6,156 → 2,030 | 3,192 → 3,080 |

The two source GLBs fell from 6,828,600 to 6,582,708 bytes together.
Sharing vertices saves storage even though the four meshes use 3,935 more
triangles in total. These are source sizes, not a measured web download or
frame-time gain. Nodes and materials were identical. The index and vertex
attribute payloads of all 52 other named meshes matched by SHA-256.
Regenerating the terrain and vault produced byte-identical GLBs.

Blender 4.2.2 LTS, Godot 4.7.2, macOS on Apple M1 Max. Rebuild and validate
from the project root after setting up the [local validator](EXPEDITION_ART.md).

```sh
nice -n 15 python3 scripts/rebuild_field_art.py --only region --only specimens
nice -n 15 node scripts/field_validate_models.cjs
uvx --offline ruff check art/region.py art/specimens.py
uvx --offline ruff format --check art/region.py art/specimens.py
```

Four GLBs rebuilt identically. The validator reported zero errors in 46
models and three existing tangent warnings in wardrobe.glb. Neither changed
model reported warnings.

## Visual review

A temporary copy of the specimen tour under `client/tmp/expedition-19668`
focused the existing world meshes with a private local server, a disposable
save, dummy audio and a 1280 × 720 viewport. The fallback was temporarily
shown at the Coppercap site. Characters, markers and the HUD were hidden to
inspect the models. No gathering rules or resource locations changed.

For repeat views, aim 0.23 m above the site mesh origin, or 0.39 m for
the hive. The field shot uses a 37° field of view and a (3.4, 7.5, 8.5)
camera offset. Close and low shots use 18° at (1.56, 2.36, 3.88) and
(−2.28, 0.66, 3.26). This keeps the model outside the nearby scenery
cutaway distance without disabling that shader.

Local captures under `client/tmp/` use the following prefixes with
`-<redcap|Shrooms|apple|apiary>-<field|close|low>.png` appended.

| Renderer | Original | Revised |
| --- | --- | --- |
| Metal Forward+ | wildpre-1797099925869 | wildmetal-1797100060006 |
| OpenGL Compatibility | wildglpre-1797100130918 | wildgl-1797100099594 |

At field distance the orange caps still contrast with the road. At close
range the staggered crown sizes and pale lips are easiest to see against
the shaded stem bases. The hive entrance and landing board read best from
the front. Apple leaf and color variation is subtle at field distance.
Both OpenGL runs emitted the same one-time macOS unloadable texture warning
on startup, before visiting a gathering site. The inspected models rendered
in both runs. This pass did not test browser WebGL or physical Android.
