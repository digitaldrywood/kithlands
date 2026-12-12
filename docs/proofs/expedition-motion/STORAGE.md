# Animation storage and inspection rigs

Godot 4.7.2 on Apple M1 Max. This audit covers the nine founder models
and ten animated enemy bodies selected by `field_actor.gd`. A founder in
the world can also appear in an equipment inspection. The two views need
different skeletons and poses, yet can use the same weighted meshes.

## What ships

| Input | GLB bytes | Imported scene bytes | Animation clips | Morph targets |
|---|---:|---:|---:|---:|
| Nine founders | 24,599,972 | 17,876,037 | 0 | 54 |
| Ten enemy bodies | 4,210,028 | 4,079,526 | 0 | 0 |

GLB totals include embedded images. Imported scene totals count local
`.scn` files and exclude separately imported textures. Neither is a
measurement of compressed browser transfer. To repeat, read the first
GLB JSON chunk of the nine founders (Alden uses hero.glb) and all ten
`ACTOR.HEIGHTS` keys. Sum `animations` array lengths and
`meshes[].extras.targetNames` lengths. Count buffer views referenced by
primitive targets once per file, including sparse indices and values.

The nine rigs carry four face keys and two hand keys each. Of 356
morph accessors, 171 use sparse storage. Target views occupy 2,783,769
bytes against 3,979,344 bytes if stored as dense float triplets.
In the renderer, the unmodified founder meshes report 3,316,120 bytes
of blend shape data across one roster. Customized faces can allocate
additional private surfaces. Enemy recoil, movement and collapse use
procedural pivots. Founders build the skeleton at runtime. None of the
19 sources needs per-frame animation tracks or imported skins.

An isolated import changing only `animation/import` to false in all
19 sidecars yielded 17,876,027 and 4,079,525 scene bytes. The 11-byte
difference is immaterial given binary reimport variation. Both imports
passed the same buffer and pose isolation check. Keep the standard
settings so future authored animation clips are still imported.

## Weighted boots

Previously the equipment preview rebuilt each ankle's four-slot index
and weight arrays. Now the original boot stores a weak reference to its
weighted mesh and that mesh stores a weak reference to the narrowed
robe version. The two bone slots are local to each actor's own Skin.
Material overrides and garment selection remain independent. A boot
with custom source material overrides bypasses the shared stock path.
Fenn uses a tail and never enters this path.

| Sum across eight walking founders and one inspection each | Original | Shared |
|---|---:|---:|
| Full shafts, unique renderer buffer bytes | 3,022,944 | 1,511,472 |
| With both full and robe shafts requested | 6,045,888 | 3,022,944 |
| Median second actor spawn, ms | 35.91 | 13.62 |
| Median requesting both robe cuts, ms | 30.76 | 18.05 |

Each trial held the field actor alive while spawning a second copy and
then selecting the robe on each. Sum the unique Mesh instance IDs'
packed vertex, attribute, skin and index byte arrays returned by
`RenderingServer.mesh_get_surface`. No readback occurs in gameplay.
Timings use `Time.get_ticks_usec()` around the second spawn and then
around the two robe selections together, with no shader draw or mesh
readback inside the timing windows. The medians cover three alternating
Metal runs of eight founder pairs each. The original comparison used
the same models and Godot install with the previous field skeleton.
These are setup measurements. A single wearer gains no duplicate buffer
saving. The totals exclude driver padding, material resources, nodes,
skin bindings and per-instance transform buffers. This test cannot
establish overall heap stability, frame rates or Android performance.

![Original to the left and shared meshes to the right](boot-pairs.webp)

Each half shows independent full and narrowed boots in different poses.
Rows are Alden, Brin, Mira and Sol. A separate buffer comparison
matched all 1,056 hashes of the four packed array types across both
views, both cuts and eight founders. The images are visual checks,
without a requirement for pixel-identical lighting.

## Repeat the regression checks

Run in an imported project, from the repository root.

```sh
for name in motion_storage finish contacts stride motion outfit_motion landing patrol knockdown; do
  godot --headless --path godot --script "$PWD/scripts/field_${name}_test.gd" || exit 1
done
```

All nine checks passed. The storage check pairs each of the 19 actors,
tests separate pose controllers, confirms that only the required
geometry is shared, toggles the robe on one actor at a time, checks
the dye override and verifies both derived meshes become collectible
while the original stock mesh remains held.
