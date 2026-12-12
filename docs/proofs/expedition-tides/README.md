# Light above and below the water

The benchmark homelands have different interfaces. Fenn is submerged, so the light reaching its seafloor is now bent by an animated air-to-water normal and the length of the light path varies with depth. The dry stone route stays legible through the moving pattern. Rook's exposed channels carry lava and retain their existing heat refraction. The nearest test for a visible water surface is a separate district.

Sol's white flecks used to cover much of the bay. Its foam now follows the shallows and the surface shows submerged gravel, aquamarine scatter and the broken reflection of the shoreline. The open pools of Alden, Oren and Sol reflect the sky through the existing environment lighting. A second contribution traces the view reflected from crossing ripples against the existing ground-contact field at three heights. This approximates silhouettes around roots, rocks and posts. Objects outside that field and moving people cannot be mirrored. The bed is an estimated bottom plane sampled along a refracted ray. There is no second camera, depth copy or screen-space actor distortion.

![Metal Forward+ at Fenn and Sol](metal.webp)

![Chrome WebGL 2, original and changed](web.webp)

![Native Compatibility renderer, original and changed](compatibility.webp)

The same fixed camera shows less exposed water in Alden and only a sliver at the edge in Oren. Those views check that plants and paths stay readable. Sol is the useful open-water comparison.

## Recorded cost

Native Apple M1 Max, Godot 4.7.2, and headless Chromium using ANGLE Metal, 1280 × 720. The table shows the first old and new windows from each pair. Draw counts, submitted primitives and reported GPU bytes were unchanged within each pair. The last column shows wall-clock frame intervals. Neither native driver returned usable GPU timestamps through Godot's viewport measurement API. Both returned zero even on the old shader, so isolated GPU execution time remains unknown.

| Renderer | View | Draws | Primitives | Median frame ms, old → new |
| --- | --- | ---: | ---: | ---: |
| WebGL 2 | Fenn | 141 | 200,219 | 16.6 → 16.6 |
| WebGL 2 | Sol | 78 | 93,649 | 16.6 → 16.7 |
| WebGL 2 | Alden | 105 | 212,421 | 16.7 → 16.7 |
| WebGL 2 | Oren | 77 | 132,604 | 16.7 → 16.6 |
| Metal Forward+ | Fenn | 200 | 247,545 | 16.67 → 16.66 |
| Metal Forward+ | Sol | 99 | 114,265 | 16.66 → 16.66 |
| Native Compatibility | Fenn | 141 | 200,219 | 8.46 → 8.28 |
| Native Compatibility | Sol | 78 | 93,649 | 8.19 → 8.28 |
| Native Compatibility | Alden | 104 | 212,937 | 9.43 → 8.37 |
| Native Compatibility | Oren | 77 | 132,604 | 8.16 → 8.53 |

There are three additional contact texture lookups per exposed regional pool pixel and one additional swell lookup per Fenn terrain pixel. They reuse textures and the same nine material samplers. Chromium reported a 16-unit fragment limit. The eight WebGL windows completed without shader or page errors. The native Compatibility run logged the existing one-time GLD texture diagnostic on initial startup. These short fixed views do not establish a mobile frame budget or an overall speedup.

## Reproduction and coverage

Use a disposable field and profile stage as in the terrain benchmark. In a private copy of the profile tour, aim at the district centre offset (-7.8, 0.18, -6.2) and place the camera (2.6, 4.5, 6.2) above and behind that point. Hide the HUD and sky overlay. Swap the Fenn ground shader or the other districts' shared pool shader between the prior and current region shaders, restoring all material parameters each time. Allow 560 ms before each window. Native used old, new, new, old windows of 1.1 seconds, restoring the current shader before travel. WebGL used old then new windows of 1.2 seconds. The camera and loaded scene stayed fixed while water, particles and wildlife continued animating. Only the QA stage included the old shader.

```sh
godot --headless --path "$stage/game" --script "$PWD/scripts/field_water_test.gd" -- "$out/frame.json"
gdlint scripts/field_water_test.gd
```

Both passed with the disposable init frame described in the terrain test. The scene test streams four homelands and returns to camp. It checks that the current bank field, coordinate origin and estuary type survive loading, the 15 Performance tiles share a single material in Sol, no pool plane is drawn over Fenn, and the bank texture is released on departure.
