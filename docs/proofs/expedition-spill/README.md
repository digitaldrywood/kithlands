# Light from coals, votives, glowcaps and azurite

December 12, 2026 · Godot 4.7.2 · M1 Max · 1280 × 720 · isolated stage from `ba5f5d24`

At night, fixed luminous props looked disconnected from the earth. An instrumented survey of the streamed batches counted 494/535 azurite clusters, 138/328 ember patches, 9/20 glowcap clusters and 4/8 votives more than four horizontal metres from the nearest regional OmniLight3D. This distance is a screening heuristic. The existing village beacons and spirit lamps already had local lights nearby. Sol’s unlit wax candles stay dark.

Left and right are matching crops at gameplay scale with the new terrain contribution disabled and enabled. Look at the moss under the caps, the cracks between Sol's flagstones, the path in front of Brin and the pockets of ash among the small coals. The coals are deliberately subtle beside larger lava fissures. Brin’s dithered foreground is the existing camera visibility effect.

![Metal comparison](metal-mZvT4q7p.webp)

![Chrome WebGL 2 comparison](webgl-mZvT4q7p.webp)

## Implementation and cost

The regional contact field keeps red for shadows and adds a signed green channel only where emitters exist. A compact falloff stamp follows each fixed prop’s transform, then the contact stamps occlude that light. The existing terrain sample tints the underlying material. Water continues to use red. The first Chrome pass underexposed the pools. The final compatibility shader lifts their contribution on floors without an existing emission adjustment.

- The 576 × 960 mipmapped field is 737,270 bytes in five homelands and 1,474,540 bytes in four. Only the active district retains it. The extracted red bytes including mipmaps matched the previous implementation for all nine districts.
- Seven paired headless CPU bakes per actual streamed batch, median milliseconds before → after, measured at stream time. Oren 3.85 → 4.97, Sol 3.46 → 4.63, Rook 6.05 → 8.40, Brin 9.70 → 15.66. This excludes upload and shader compilation.
- No additional draw pass, light, sampler or per-frame script. Across seven short pairs the median of the frame interval medians was 16.65 → 16.64 ms Metal and 16.7 → 16.6 ms Chrome. Draw counts matched for every Chrome pair and six Metal pairs. Live Rook scenery varied from 318 to 320 in the seventh. Worst individual window p95 was 40.7 → 18.4 ms Metal and 18.4 → 18.5 ms Chrome. These capped samples show no clear steady-state slowdown. They cannot resolve small GPU costs or predict Android performance.
- Static terrain bounce only. It does not cast moving shadows, illuminate characters or ray-trace walls. Harvestable props do not leave persistent light.

## Repeat

Use a disposable `FIELD_PROFILE=1` build, an isolated save and the existing benchmark loop in `scripts/field_profile.gd`. For each row set story and sky place to that district, set weather to Fair, look to moon, minute to 1320 and change to zero. Move all party members in the copied snapshot to the anchor, clear combat and events, call receive, disable link processing, wait 0.84 s and hide the curtain and HUD. Keep the camera and scenery live. The anchors are Oren (-1033, -53), (-1000, -45), Rook (-405, 38), (-394, 35), Brin (-600, -52), (-611, -40) and Sol (-1080, -46). Label each with its district id and unsigned x.

```gdscript
var mat: ShaderMaterial = game.region.materials[row[0]]
mat.set_shader_parameter("ground_spill", false)
await _window(place + "-base", 746)
mat.set_shader_parameter("ground_spill", true)
await _window(place, 746)
```

Used `FIELD_PORT=19778 FIELD_BENCHMARK=1 FIELD_PROFILE=1 scripts/expedition.command mac --resolution 1280x720 --audio-driver Dummy` for the survey and the same staged game with Metal and verbose logs for the pairs. Chrome used `FIELD_PORT=19779 FIELD_PROFILE=1 scripts/expedition.command build` and an isolated headless copy of `client/e2e/expedition-benchmark.mjs` accepting all fourteen labels. The initial pre-change survey reported two leaked objects at exit. The verbose repeat of that route and the final paired run ended cleanly. The cause was not isolated.

Validation with a fresh field init frame and imported assets:

```sh
godot --headless --path godot --script "$PWD/scripts/field_terrain_test.gd" -- "$frame"
godot --headless --path "$stage/game" --script "$PWD/scripts/field_water_test.gd" -- "$frame"
cd client
npm test -- src/scenes/{terrainAutotile,worldTerrainVisibility}.test.js
npm run build -- --outDir "$out/vite"
```

The terrain test checked 291,741 floor and slope positions plus signed spill, neutral borders, central occlusion and the single-channel fallback. The source checkout lacked an imported millrace texture for the water test. The imported native stage passed all four water cases and return to camp. Both client test files passed all 16 cases and Vite built with its chunk-size warning.
