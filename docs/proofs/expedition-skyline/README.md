# Bank reflections in Alden, Sol and Oren

December 12, 2026 · Godot 4.7.2 · M1 Max · Metal Forward+ and Chrome WebGL 2 · isolated stage from `ad3e5ae6`

The prior water reflected the sky and darkened it when the mirrored ray met a nearby footprint. Beyond the lowest 2.43 metres there was no response to the bank. Oren's large elder roots were also absent from the field, leaving bright open water right beneath the buttresses.

Two higher probes of the same bank texture now extend the silhouette along the reflected view. Their longer rays follow a softened wave normal so small ripples do not fling the distant reflection across the pool. Colour is estimated from the district and height band and receives the scene's light. Foam, shallow gravel and downward views retain more of the original bed. The first Alden treatment was too orange, so the final version reserves its warmest bands for stronger contacts.

The images show the prior shader at left and the new shader at right. Inspect the broken limestone colour at Sol in sun and moonlight, the amber streaks alongside Alden's timber, the darker ripples near its crossing and the missing reflection beneath Oren's roots. The moonlight change is subtle, particularly on WebGL.

![Metal water comparison](metal-Wl15GUNu.webp)

![Chrome water comparison](webgl-Wl15GUNu.webp)

This is an approximation of static bank shapes. The contact map contains no exact object colours or heights. Moving actors, individual rooflines and openings cannot be mirrored faithfully. There is no second camera, render pass, screen copy, additional texture or sampler. The two extra filtered reads apply only to the regional water of these three districts. The lava, submerged reef, interior floors and hub water use their previous paths.

## Verification

The seven live camera pairs measured median frame intervals of 16.66 → 16.67 ms on Metal and 16.6 → 16.7 ms in Chrome. The worst window p95 was 16.91 → 16.86 ms and 18.2 → 18.7 ms respectively. Draw counts varied by at most one in either direction with live scenery. These short, capped runs do not isolate GPU duration or predict mobile timing.

The 1.84 m elder stamp follows the root flare in `art/origin_habitats.py` at authored scale. The test captured the real Oren placement batches, baked only those footprints and checked 138 in-bounds roots. Minimum clearance from navigation was 0.82 m after allowing two extra texels for rounding and filtering. The same test checked single-plane Alden and Oren, all 15 Performance tiles in Sol, no surface plane in Fenn or Rook and texture cleanup on return to camp.

```sh
godot --headless --path "$stage/game" --script "$PWD/scripts/field_water_test.gd" -- "$frame"
godot --headless --path "$stage/game" --script "$PWD/scripts/field_terrain_test.gd" -- "$frame"
gdlint scripts/field_water_test.gd godot/soil_contacts.gd
cd client
npm test -- src/scenes/{terrainAutotile,worldTerrainVisibility}.test.js
npm run build -- --outDir "$out/vite"
```

Passed both field tests with a disposable init frame, lint and all 16 client tests. Vite built with a chunk-size warning.

## Camera reproduction

Use the isolated profile workflow in [the prior water comparison](../expedition-tides/README.md) at 1280 × 720. This run used ports 19818 and 19819 and a temporary old pool shader and contact baker in the profile stage only. Keep the party at the district centre. Hide HUD and sky overlay and pause camera tracking. Use the following targets at y = 0 and camera offsets. Use the sun override except where marked. Switch the pool shader between the old and new versions, replay its saved parameters and use the prior contact field for the old Oren water. Wait 370 ms, then capture 701 ms per window. Waves and particle motion continue between shots.

| Label | Target x, z | Camera offset x, y, z |
| --- | --- | --- |
| Sol a | -1111, -4 | 2.6, 4.5, 6.2 |
| Sol b, moon | -1111, -4 | 3.4, 3.1, 6 |
| Alden a | -285, -12 | -2, 3.8, 6 |
| Alden b | -314, 6 | 3.8, 5.4, 4 |
| Oren a | -990, -7 | 5, 4.7, -4 |
| Oren b | -987, -8 | -1, 5.1, 6 |
| Oren c | -990, 13 | 5, 4, 1 |
