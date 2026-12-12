# Scene startup and travel profiling

## What loads near the player

- The field used to create a Label3D node for every non-resource landmark. `field_sign.gd` now indexes sites in 18 m cells. The current cell and eight neighbors preserve server order so overlapping labels still use the same priority. This covers the 7.4 m interaction radius plus up to 10 m of camera lag. Crossing a boundary reuses overlapping labels and retires others. Resources remain independent of signs.
- `field_footing.gd` indexes bridge placements by transformed bounds in four-metre tiles. The first foot sample in a tile resolves the overlapping placements using the same geometry and 1/8 m grid. Each deck rasterizes once. Moving between homelands clears pending decks and resolved samples for the previous homeland. Town decks persist. This trades a smaller initial workload for some work on first contact with a bridge.
- `region_residents.gd` holds a PackedScene alongside the live residents that share it. Godot otherwise dropped the template after instantiation and parsed the same source again for the next resident. Each person retains a separate rig, pose and appearance. The template is released with its last local reference.
- The native profiling script now stops the score and ambient layers after measurement and gives the mixer time to release playback objects before exit. This fixes the shutdown warnings observed with the Dummy driver. It does not change normal audio playback.

## Measurement protocol

Use a disposable field profile and keep the game foregrounded. For the native replay, run the same command twice on the same project path with a fresh image prefix. The first launch of a newly staged project may still reuse OS and graphics-driver caches.

```sh
FIELD_PROFILE=1 FIELD_BENCHMARK=1 FIELD_PORT=19646 \
  PROFILE_OUT="$PWD/client/tmp/metal-$(date +%s)" \
  scripts/expedition.command mac --resolution 1280x720 --max-fps 60 --audio-driver Dummy --verbose
FIELD_PROFILE=1 FIELD_PORT=19643 scripts/expedition.command web

# In a second terminal, one run at a time
FIELD_RETURNING=1 FIELD_SHADER_TIMING=1 node client/e2e/expedition-benchmark.mjs 19643
FIELD_RETURNING=1 FIELD_TABLET=1 node client/e2e/expedition-benchmark.mjs 19643
```

Every Chrome run starts with a fresh isolated profile under `client/tmp`. Returning mode closes the first browser and relaunches the same disk profile. Its second report and captures are under `returning/`. The two captures exercise the same controlled Fenn and Rook positions. Shader timing wraps compile and link status calls, which can perturb the result. The 1024 × 640 touch run leaves those calls uninstrumented. It tests a smaller screen in desktop Chrome and does not measure physical tablet hardware.

To test indexing, streaming and unloading independently, use a staged project after the launcher completes imports.

```sh
for check in sign envoy motion stream; do
  godot --headless --audio-driver Dummy --path client/tmp/expedition-19646/game \
    --script "$PWD/scripts/field_${check}_test.gd"
done
```

## December 12 observations

Apple M1 Max, Godot 4.7.2, Metal Forward+ at 1280 × 720 with a 60 fps cap, Chrome with Metal ANGLE at device pixel ratio 1. The benchmarks reuse the field snapshot and substitute different party coordinates. They do not measure character creation or network travel to a remote host. Timings below are milliseconds, with baseline followed by revised. Each entry is one observation under concurrent desktop workload.

| Device / pass | First field frame | Glasshouse Hollow | Ashfall Orchard |
|---|---:|---:|---:|
| Native new staging directory | 4468 → 7790 | 1213 → 1184 | 1076 → 1063 |
| Native returning | 4684 → 4644 | 1463 → 1305 | 1232 → 972 |
| Chrome 1280 × 720, fresh, shader diagnostics | 6232 → 6420 | 2139 → 2660 | 1434 → 1303 |
| Chrome 1280 × 720, returning, shader diagnostics | 5642 → 5490 | 1591 → 1504 | 1270 → 1134 |
| Chrome touch, fresh | 6171 → 6203 | 2123 → 2026 | 1427 → 1293 |
| Chrome touch, returning | 5628 → 6047 | 1587 → 1655 | 1258 → 1211 |

Cold startup remains inconsistent. The initial native baseline finished its captures but then reported 18 live audio resources on exit. A verbose replay identified the synchronized Ogg layers. Subsequent runs with the profile shutdown change ended cleanly. The first revised native pass overlapped export work. These timings do not demonstrate improved first launch or a general frame-rate gain. On desktop Chrome, measured compile and link query waits across the entire fresh journey varied from 3,744 to 4,733 ms, compared with 2,702 to 2,719 ms after reopening the browser. Returning ZIP verification took 4–7 ms per destination. Compiler waits remain a larger issue than cached downloads.

The more repeatable reductions are in scene work. Native verbose traces went from eleven loads of the base hero, ten of Fenn and nine of Rook to one each. In desktop Chrome the revised Fenn scene used 5,097 nodes, down from 5,506, with the same 487 draw calls. The Rook scene retained 426 calls. An isolated headless run built eight candidate signs at the valley spawn out of 430 total. An instrumented copy timed the old eager rasterizer and the new tile registration on the same deck placements. For 12,644 valley grid points those setup operations took 43.5 and 1.3 ms, for 8,463 Fenn points 129.4 and 12.8 ms, and for 24,492 Rook points 62.6 and 0.8 ms. These times exclude later first-contact work. A separate fixture checked 40,224 interpolated samples, including negative tile coordinates and overlapping permanent and transient decks. It also checked marker ordering and resident template release.

Local captures are under `client/tmp`. Native baseline prefixes were `ashbase-1797097381677` and `ashwarm-1797097546683`, with `ashfinal-1797097773972` for the revised stages. Chrome desktop baseline and revised folders were `expedition-benchmark-BVff89` and `expedition-benchmark-FFEt8J`. Touch folders were `expedition-benchmark-II83Od` and `expedition-benchmark-QoOytA`. Each contains Fenn and Rook with and without the HUD. The headless operation counts are in `ashdiag19641/finalcost.log`.
