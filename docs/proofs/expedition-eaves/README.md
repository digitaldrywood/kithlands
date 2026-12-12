# Weather on the built landscape

December 12, 2026 · Godot 4.7.2 · Apple M1 Max · isolated stage from `4ae49add`

Buildings, spans, trees and stone already responded to the sky's instant wetness setting. Only the terrain remembered rainfall, powder, ash and thaw. A single material also served an enterable building's roof, floor and fittings. The first snow experiment obscured the flagstone motifs, so the final treatment leaves less snow on walked surfaces and varies coverage over the roof pitch.

## What to look for

The left column keeps the original sky, sheen and terrain deposits. The right enables the new exterior contribution. These are matched crops from live 1280 × 720 scenes. Rain streaks, residents, fish and camera occlusion remain animated.

1. Snow drifts across the council roof in Vara, leaving its ribs and the underside visible.
2. Snow settles between the stonework details while the compass motif remains readable.
3. Rain darkens Alden's boards and brings out grazing highlights.
4. Rook's ash dulls the kiln stone while the glowing slots remain hot.
5. Vara's interior carpet, shelves and floor stay clear when the roof opens.
6. Fenn's submerged shelf retains its reef lighting after travel from Rook.

![Forward+ on Metal](metal-eBd08uEa.webp)

![Chrome WebGL 2](webgl-eBd08uEa.webp)

## Scope and cost

Five exterior materials share the original shader and textures. They receive the active terrain's deposits, interpolated at up to ten updates per second during change. A move into Fenn, a vault or a mismatched district clears the shared values. Preview overrides retain the existing sky response and suspend accumulation. The terrain's weather history remains independent per district.

The shader uses face orientation before the detail normals and backface adjustment. It varies wetting by substrate, slope and grain. Powder and ash add one noise lookup from the existing grain sampler for broad drifts. Steep faces shed them and emissive faces resist coating. There are no additional scene nodes, textures, geometry passes or physics queries. Exposure is a mesh and orientation approximation. Sheltered props on a single outdoor mesh cannot detect every overhang. Interiors retain their original ambient tone and sheen. This pass leaves foliage, characters, the valley hub and dungeon assets unchanged.

Across ten short paired windows, median frame intervals were 16.66 → 16.64 ms on Metal and 16.7 → 16.7 ms on Chrome. Worst window p95 was 18.2 → 20.8 ms and 18.4 → 18.9 ms respectively. All ten Chrome draw counts matched. Seven Metal pairs matched and the other three varied by one to four calls with live scenery. These samples compare the material contribution at a capped refresh rate. They do not establish a mobile GPU budget.

## Repeat

Use `FIELD_PORT=19808 FIELD_PROFILE=1 FIELD_BENCHMARK=1 scripts/expedition.command mac --resolution 1280x720 --audio-driver Dummy` and an isolated `FIELD_PORT=19809 FIELD_PROFILE=1 scripts/expedition.command build` stage with disposable saves. In the private profile loop, use a duplicate packet with story and sky place matching the destination. Clear combat and events, use an empty look and set the minute to 732 and change to 840. Move all party members to each anchor. After receiving the packet disable further link processing, wait 0.84 s and hide the curtain and HUD. Use the district id plus unsigned x as the label.

| Front | Anchors (x, z) |
| --- | --- |
| Vara snow | (-924,-29), (-925,-35), (-931,-24), (-876,5), (-898,-20) |
| Alden storm | (-324,-5), (-302,-17) |
| Rook ash | (-425,-28), (-400,0) |
| Fenn swell | (-824,0) |

```gdscript
var layers = game.climate.ground_weather
var old = game.region.materials.ExteriorRock.get_shader_parameter("deposits")
layers._write_exteriors(Vector4.ZERO)
await _window(place + "-base", 634)
layers._write_exteriors(old if old else Vector4.ZERO)
await _window(place, 634)
```

Chrome used a headless, worktree-local copy of `client/e2e/expedition-benchmark.mjs` accepting all 20 labels. All final paired runs completed without script or shader errors. The pre-change native survey reported two leaked objects and one resource at exit. The same short itinerary with verbose logging and all paired native runs closed cleanly. The initial shutdown warning remains unexplained.

Run against the imported native stage with a fresh field init frame:

```sh
for test in field_exterior_test field_ground_weather_test field_settlement_test field_water_test field_terrain_test; do
  godot --headless --path "$stage/game" --script "$PWD/scripts/$test.gd" -- "$frame"
done
cd client
npm test -- src/scenes/{terrainAutotile,worldTerrainVisibility}.test.js
npm run build -- --outDir "$out/vite"
```

Passed all 27 roof assignments, interior exclusions, material sharing, sky preview, thaw, vault and underwater transitions, nine market meshes, four water checks and 291,741 terrain positions. The client passed 16 tests and built with Vite's chunk-size warning.
