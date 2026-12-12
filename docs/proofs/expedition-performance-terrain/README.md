# Performance terrain and scenery

## What the renderer was doing

In the native 1280 × 720 Performance profile, a single Fenn terrain draw submitted 28,336 triangles. Rook submitted another 28,336 for lava over the same ground. A diagnostic version of the field profiler paused the scene and masked groups by mesh or material for four post-draw frames each. Fenn's kelp, starfish and stones accounted for 14, 12 and 11 draws respectively. Rook's ember and slate batches each took 13. The party was also expensive (84 draws in each district) and is outside this terrain change.

Long strips still intersected the diagonal camera frustum. In the first experiment six Fenn strips submitted 24,288 terrain triangles. Five Rook strips submitted 20,240 per layer. With 31-cell square tiles, five visible Fenn tiles accounted for 9,486 terrain triangles. The same layout worked for Rook's ground and lava. Terrain alone now requires several small draws, so selected inexpensive fixed meshes also share larger batches. Starfish and ember litter keep the existing soil contact, skipping their individual sun shadow passes. Extending the larger cells to embers cost 5,724 additional primitives compared with the first tiled Rook trial, but saved five draws and kept both shadow modes below the original draw count.

## Final comparison

These are short native samples on a Mac M1 Max using the Compatibility renderer in Godot 4.7.2. They use the Android defaults of Performance graphics at 85% 3D scale, motion enabled, camera far plane 36 m. The matched windows below compare the original rendering scripts at 4bd0aa92 with the final ones, using the same staged assets and isolated field fixture. Each pair shows original followed by changed. Timing varies with host load. The evidence supports reduced submitted work at these views. It does not establish sustained mobile frame rate or thermal behaviour.

| Region | Sun shadows | Draw calls | Primitives | Median ms | p95 ms |
| --- | --- | ---: | ---: | ---: | ---: |
| Fenn | On | 241 → 218 | 180,326 → 158,254 | 17.04 → 16.19 | 27.07 → 21.46 |
| Rook | On | 178 → 169 | 197,430 → 159,396 | 17.18 → 15.50 | 29.24 → 22.28 |
| Fenn | Off | 139 → 126 | 130,528 → 109,624 | 16.68 → 14.38 | 22.96 → 20.58 |
| Rook | Off | 108 → 107 | 148,224 → 115,872 | 18.38 → 15.60 | 43.44 → 19.67 |

The largest observed increase in reported GPU memory was 44,472 bytes. The fixed views retained paths, contact shading, foliage, lamp spill and lava at gameplay distance. Fish, water and particles continue moving between captures.

![Native Performance with shadows](shadows-on.webp)
![Native Performance without shadows](shadows-off.webp)

## Verification

Run a private profile stage with a disposable save and `FIELD_PROFILE=1 FIELD_BENCHMARK=1`. In the staging copy of `scripts/field_profile.gd`, apply a copy of the settings with graphics 0, resolution 1, shadows 0 and motion 0 before the Fenn and Rook loop. After each transition, hide the HUD and sky overlay, call `_window(place, 1650)`, apply shadows 1, call `_window(place + "-soft", 1250)` and restore shadows 0. The profile test used `godot --path "$stage/game" --resolution 1280x720 --audio-driver Dummy --position -3000,-2000` with a loopback field server and a new output path for each run.

```sh
godot --headless --path "$stage/game" --script "$PWD/scripts/field_graphics_test.gd"
godot --headless --path "$stage/game" --script "$PWD/scripts/field_terrain_test.gd" -- "$out/frame.json"
```

Both passed. The terrain fixture checks all nine districts, including the final partial tile, original triangle order and matching positions, bank data, normals and colours. The graphics test covers live changes to scatter shadows and the heat shimmer override. Terrain layout and batch size are selected when a district streams in. Changing the preset in place leaves the existing topology until the next stream. High and Ultra still build contiguous surfaces. Rook's tiles share a single lava material. Native logs retained the occasional startup GLD texture diagnostic seen in earlier runs. No new shaders, textures, save data or launcher changes are required.
