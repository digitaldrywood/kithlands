# Ground contact in Glasshouse Hollow and Ashfall Orchard

The bright seafloor continued through the bases of pale shells and coral. Volcanic fissures lit the roots of orchard trees from below. The new contact field softens diffuse light, reflections and terrain glow around fixed objects. Look at the sand under the open shell and the root beside the pavers. The exposed paving and distant terrain retain their contrast.

![Mac, neutral on left, contact enabled on right](native-compare.webp)
![WebGL 2, neutral on left, contact enabled on right](web-compare.webp)

## Capture method

Godot 4.7.2, 1280 × 720, December 12 2026. An isolated staging copy of the profile scene held the same camera, hid the HUD and sky overlay and kept the same world loaded within each pair. Moving fish, particles and surface animation remain live. The three rows are matching crops of Fenn twice and Rook once.

To repeat in a disposable profile stage, use the benchmark loop in `scripts/field_profile.gd` after `game.set_process(false)`. Replace the paired HUD windows with these windows for the comparison only.

```gdscript
game.hud.hide()
game.sky.hide()
var mat: ShaderMaterial = game.region.materials[place]
var bed: Texture2D = mat.get_shader_parameter("canopy_or_bed")
mat.set_shader_parameter("canopy_or_bed", null)
await get_tree().create_timer(.28).timeout
await _window(place, 1900)
mat.set_shader_parameter("canopy_or_bed", bed)
await get_tree().create_timer(.28).timeout
await _window(place + "-clean", 1900)
```

Native used `FIELD_PORT=19725 FIELD_BENCHMARK=1 FIELD_PROFILE=1 PROFILE_OUT="$out/native" scripts/expedition.command mac --resolution 1280x720 --audio-driver Dummy --position -3000,-2000`. The web build used `FIELD_PORT=19726 FIELD_PROFILE=1 scripts/expedition.command build` and the expedition browser benchmark with headless Chrome on ANGLE Metal and an isolated loopback field save.

## Observed costs

Each pair shows neutral then contact. Both runs use the same compiled shader, so this checks the effect of the texture binding and does not isolate shader instruction cost versus a prior build. Each window contains about 115 frames. Build times cover the CPU call to `SoilContacts.apply` including texture submission, excluding completion of asynchronous work.

| Platform and place | Build ms | Median ms | p95 ms | Draws |
| --- | ---: | ---: | ---: | ---: |
| Mac Fenn | 8.90 | 16.66 / 16.65 | 16.96 / 16.87 | 377 / 377 |
| Mac Rook | 5.94 | 16.68 / 16.65 | 16.90 / 16.89 | 293 / 293 |
| Web Fenn | 12.10 | 16.6 / 16.7 | 17.5 / 17.6 | 262 / 262 |
| Web Rook | 9.70 | 16.7 / 16.7 | 18.1 / 17.6 | 202 / 202 |

Chrome reported 16 fragment texture units. The region shader still declares nine material samplers. The canopy and ground use the same slot on separate materials. Native and browser logs showed no shader errors. The active region keeps one R8 texture, 737,270 bytes including mipmaps, and frees the material reference on departure. Construction uses a temporary 2.11 MiB RGBA image plus small brushes.

## Coverage and limits

`godot --headless --path "$stage/game" --script "$PWD/scripts/field_terrain_test.gd" -- "$out/frame.json"` passed using a fresh isolated field init response. Across nine homelands it verified 6,679 plant anchors inside the footprint, all four neutral edges of every base image, R8 and mip presence, and 291,741 floor and slope samples. The 96 × 160 metre field skips stamps that could cross an edge. At extreme distances coarse mipmaps can soften the border. Visual review covered Fenn and Rook only.

This approximates static contact on the terrain using calibrated radial footprints. It leaves moving characters, harvestables, elevated structures and directional shadows to their existing systems.
