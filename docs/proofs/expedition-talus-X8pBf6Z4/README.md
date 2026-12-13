# Fragments along the tide and the kiln

[Glasshouse Hollow](fenn.webp) and [Ashfall Orchard](rook.webp) use the same camera, first with the HUD and then without it. The first two rows show Mac Metal before and after. The other two show Chrome before and after. The starting point was d5f7bdb1. I inspected all sixteen original 1280 × 720 captures at full resolution. These sheets are smaller. The camera and hero position match, while caustics, smoke, wind and fish keep moving.

![The same two patches before and after in Metal](near.webp)

The upper pair shows a bed of broken shells just below the reef dial. The previous material guessed fragment locations from the roughness of masonry. The new surface has chipped edges, fluted fans and small coils. On the lower row, look between the bridge and the copper rim. Angular chips collect on cooler stone and leave the hot seams clear. This is surface relief. The physical ground and player movement stay unchanged. The large upright rocks and the architectural silhouettes are still quite angular.

[Live Chrome combat](combat.webp) checked the opening warning, impact and following state for the Tideglass Nymph and Cinderling on fresh profiles. The Nymph fell and showed a loot prompt. The Cinderling marked its second circle.

## Size and performance

The new tile shares the grass texture slot. Neither region uses the grass sampler for anything else. One 512 × 512 image packs slopes, ambient visibility and coverage. The first pass distorted the small shells with high-frequency noise. A broad bend now keeps them intact. The two ground materials also project XZ relief into the face tangent plane even on steep banks.

| Profile build | Shared scenery archive, bytes |
|---|---:|
| Original | 5,487,918 |
| First fragment bake | 6,006,588 |
| Final | 5,850,904 |

The final tile rounds shallow slopes and shadow values before compression. All 262,144 alpha samples stayed identical. Normal component RMS error was about 0.0043 on a zero-to-one scale. The shared archive grew by 362,986 bytes compared with the original and saved 155,684 bytes compared with the first pass. Every player entering the world downloads this archive, even in a different homeland. The creator does not fetch the tile.

| HUD view on M1 Max | FPS before and after | 95th percentile frame time before → after | Draw calls before and after |
|---|---:|---:|---:|
| Mac reef | 60 | 18.32 → 18.25 ms | 460 |
| Mac orchard | 60 | 18.45 → 18.36 ms | 372 |
| Chrome reef | 120 | 9.9 → 10.4 ms | 358 |
| Chrome orchard | 120 | 10.0 → 10.1 ms | 294 |

These are short captures with a 60 FPS cap on Mac. Chrome's initial frame took 7.37 seconds before and 10.03 seconds after in isolated runs. These runs do not isolate startup cost. The browser uses the Compatibility renderer and has flatter reflections. Physical tablet performance remains open.

## Reproduce

Run the browser capture from a second terminal while the profile server is active. The new Mac camera is optional. For the earlier close-ups I copied the same camera script to the disposable d5f7bdb1 profile build. The normal first run and intermediate work used ports 20254 through 20257.

~~~sh
uv run art/strandline.py
python3 scripts/expedition_assets.py
out=$(mktemp -d "$PWD/client/tmp/deposits-XXXXXXXX")
FIELD_SEDIMENT=1 FIELD_ORBIT=1 FIELD_PROFILE=1 FIELD_BENCHMARK=1 FIELD_PORT=20258 PROFILE_OUT="$out/view" scripts/expedition.command mac --resolution 1280x720 --max-fps 60
FIELD_PROFILE=1 FIELD_PORT=20259 scripts/expedition.command web
FIELD_ORBIT=1 node client/e2e/expedition-benchmark.mjs 20259
FIELD_PORT=20260 scripts/expedition.command build
web="$PWD/client/tmp/expedition-20260/web"
godot --headless --main-pack "$web/index.pck" --script "$PWD/scripts/field_scene_test.gd" -- "$web/packs"
godot --headless --path client/tmp/expedition-20258/game --script "$PWD/scripts/field_credits_test.gd"
node client/e2e/expedition-landmarks.mjs 20260 --battle
(cd client && npm test -- --maxWorkers=2 && npm run build)
~~~
