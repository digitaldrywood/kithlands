# From the ferry to the skyline

At Sailcloth Quay, the three-by-three terrain grid could end 20 m from a rider entering a new cell. The lowest graphics preset draws out to 36 m. A second visit could hide a gap because the renderer retains some nearby scenery while travelling.

[Mac on Metal](native.webp) shows the original scene on the left and the revised one on the right. [Chrome](browser.webp) shows the old scene above the new one. Both start a fresh process with a separate copy of the same level 4 party at x −7, z 164.82, facing the same way with Fenn leading. On Mac the low camera has a 0.12 radian downward pitch. In Chrome the test mounts the Nightfin, zooms in, orbits left, jumps, then moves to the lowest pitch and hides the interface. The broad band of empty sky behind the path is gone. Haze can still conceal distant detail.

[Five districts in Chrome](districts.webp) shows two angles per location. [Mac lighting](skies.webp) shows sun, rain and moonlight. Both go from Candlefen through Hartwood, Sootscar and Cloudbreak to Sunwash. The Mac test uses the Almanac overrides. Browser runs use the starting weather. These are isolated positions at (−7, 164.82), (−24, 244), (15, 323), (−6, 399) and (6, 488). They do not represent a complete journey through every transition.

## Terrain and cost

The Confluence and Far Roads draw another sixteen ground and water cells without loading their incidental props. Moving into one of them keeps its meshes and adds local detail. Slopes sample one vertex beyond each boundary. The headless test measured a maximum difference of 0.000103 between the rendered and expected normal at 156 edge samples, including 65 nonflat coordinates. Only the Far Roads use the new atmospheric treatment.

Three headless Mac re-entry samples on the same init frame gave median terrain creation costs of 15.7 to 20.7 ms at (480, −120) and 29.4 to 46.3 ms at (0, 271). These are single rebuilds, separate from ongoing frame rate. The test verified that leaving releases the ground and water nodes. No physical Android device was measured.

With an imported Godot project in GAME and the initial field response from an isolated test company in INIT, run from the checkout root.

```sh
godot --headless --path "$GAME" --script "$PWD/scripts/field_tile_normals_test.gd"
godot --headless --path "$GAME" --script "$PWD/scripts/field_tile_lifetime_test.gd" -- "$INIT"
godot --headless --path "$GAME" --script "$PWD/scripts/field_reef_fog_test.gd"
godot --headless --audio-driver Dummy --path "$GAME" --script "$PWD/scripts/field_audio_test.gd"
```
