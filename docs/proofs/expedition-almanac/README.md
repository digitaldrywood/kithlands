# Animals of the five courts

Three starter entries in `shared/field_almanac.json` shared a Newt body and two shared a Crab. The almanac already describes what makes each distinctive. The renderer now fits two small rigid meshes to the existing body and moving joint when both the place and the shared model agree. The original shapes use vertex colours, no new images, shadow maps, collision objects or point lights. Each place reuses its pair across courts.

| Court | Detail and resting gesture | Extra triangles |
| --- | --- | ---: |
| Ashfall Orchard | Charcoal scales, rounded ember throat swelling under a raised muzzle | 696 |
| Splitstone Pass | Pale mineral ribbon following a tail flick | 640 |
| Moonfen Crossing | Seven dorsal rays and spreading gill fans on a throat call | 442 |
| Glasshouse Hollow | Ribbed blue mantle and a shell fragment turned in a claw | 468 |
| The Drowned Cloister | Amber ridges and a chip of wax examined in the pincer | 350 |

Displays intensify during the server's watch and subside during flight. The server still handles every sighting. This changes existing animals at populated sites only. It adds no wilderness spawns, quest signals or new species.

## Inspected captures

[Metal pairs](metal-ihB8q3q1.webp) · [Chrome WebGL pairs](webgl-ihB8q3q1.webp) · [Court views](courts-ihB8q3q1.webp)

Private profile builds from `9a56d0a8` with the wildlife scripts, Godot 4.7.2, M1 Max, 1280×720. Five arrival anchors in table order were (-425,-23), (-624,24), (-1000,24), (-824,0) and (-1076,24). The HUD was hidden and the sky snapshot set to fair noon. Each wide shot uses the normal camera. For the cropped pairs the animal was held at its home in the same scene, yaw −0.15, pose time 0.425 seconds. Base hides the additions. Display reveals them and applies the watch gesture. These are controlled comparisons, independent of the actual time a sighting unlocks.

The throat, tail stripe, reed fan and two different carried fragments read in both renderers. Chrome renders the faces darker. A raised claw can still partly hide the near eye in profile. At field distance these are deliberately small, especially around the foreground roof in Sol's court. The close camera is for inspection.

| Renderer | Base → display draw calls in table order | Median frame time (ms) | Worst p95 (ms) |
| --- | --- | ---: | ---: |
| Metal Forward+ | 568→570, 453→455, 380→382, 471→473, 298→300 | 16.662→16.669 | 17.039→17.114 |
| Chrome WebGL | 270→272, 218→220, 218→220, 315→317, 226→228 | 16.7→16.6 | 18.6→18.3 |

Each close window lasted 622 ms. The median summarizes five window medians. Both views had the geometry resident. The short samples establish the two extra draws per visible animal and cannot isolate GPU time or predict tablet performance. Metal logged RGB8 to RGBA8 conversions. Neither path logged rendering errors.

## Repeatable checks

Run from the worktree after Godot imports the game assets.

```sh
godot --headless --path godot --script "$PWD/scripts/field_markings_test.gd" -- "$PWD/shared/field_almanac.json"
gdlint godot/hedgerow.gd godot/field_markings.gd scripts/field_markings_test.gd
gdformat --check godot/hedgerow.gd godot/field_markings.gd scripts/field_markings_test.gd
```

All passed. The test loads ten place entries including five controls. It checks mesh reuse, visibility, watch and alert response, bounds and local clearance in 48 poses per variant, finite transforms, normals, triangle budgets and unload. The client terrain and visibility suites passed 16 tests and the Vite build passed with the chunk-size advisory.
