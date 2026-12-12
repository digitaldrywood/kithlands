# Browser shader trials, 12 December 2026

Keep the existing web camera startup and directional shadows. Neither trial
demonstrated a repeatable improvement across the whole route at the same
quality. The first-run stall remains open.

## Method

Chrome on macOS, ANGLE Metal, 1280 × 720, Godot 4.7.2 Compatibility.
Each launch used an isolated browser profile and local QA server. Baseline
port 19654 served the existing 19643 profile build. Experiment ports served
copies of the same staged project, field executable and streamed packs.
We compared the JS and WASM binaries byte for byte. Only the following
script changes were made in the test copies before exporting their PCKs.

* 19656 extended the Android first-frame gate in expedition.gd to Web.
  It held world rendering and the next request until the party camera was in
  position and the first frame had drawn. The Android overlay remained off.
* 19657 disabled directional shadows in both atmosphere.gd and
  graphics_profile.gd, leaving local lights, materials and postprocessing intact.

The route starts in the valley, then loads Glasshouse Hollow and Ashfall
Orchard. The three phase columns are engine milliseconds to first frame and
each transition. The total adds those phases. Page time starts at navigation
and includes fixed observation windows, screenshots and any work between
phases. Wait measures time inside WebGL compile and link status queries,
rounded per query in the experimental probe. It overlaps the other columns.
Links counts link status queries, a proxy for programs, not unique materials.

| Capture | Variant | First | Fenn | Rook | Total | Page | Wait | Links |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| GqOZ8B | Baseline, initial diagnostic | 12194 | 12394 | 4890 | 29478 | — | 23521 | 261 |
| DP1IGH | Baseline | 6278 | 2028 | 1309 | 9615 | 25826 | 3923 | 260 |
| 0OZWAy | Camera gate | 6080 | 2001 | 1438 | 9519 | 25671 | 3862 | 261 |
| qtqkwx | Shadows off | 12807 | 8825 | 2155 | 23787 | 39902 | 18199 | 246 |
| VZCBMY | Shadows off, repeat | 6728 | 1999 | 1475 | 10202 | 26639 | 4288 | 245 |
| GeTNyC | Baseline, repeat | 6618 | 2405 | 1421 | 10444 | 26720 | 4407 | 261 |

The initial diagnostic used normal Chrome settings. Subsequent trials added
`--disable-gpu-shader-disk-cache` to the isolated test browser. A fresh
browser profile and this flag do not guarantee cold Metal driver caches.
Wall times also varied with concurrent host builds, particularly on the
last two runs. Do not combine the slow and fast runs into an average or
attribute the difference between the two slowest samples to shadow cost.

The camera gate saved 96 ms on the sum while Rook took 129 ms longer.
Its link count did not fall. Removing shadows saved 15–16 link checks,
about 6%, with just 81 ms between the last two page times. Inspecting
DP1IGH, 0OZWAy and qtqkwx showed matching framing with the HUD on and off.
Shadows off lost the hero's cast shadow on the plaza. Moving creatures and
environmental lighting also vary between runs.

The initial probe identified region shader sources using the
`foreground_growth` function. These accounted for 16 program checks and
3826 ms of the 23521 ms wait. Optimizing this shader alone leaves most of
the stall. Next investigate redundant material permutations across the
scene, and require multiple genuinely cold runs on an idle machine before
claiming a timing gain.

## Repeatable diagnostics

With a disposable profile build as in [streaming measurements](EXPEDITION_STREAMING.md),
run the following against its port.

```sh
FIELD_SHADER_TIMING=1 FIELD_RETURNING=1 node client/e2e/expedition-benchmark.mjs 19654
```

Each report includes `timing.elapsed_ms` and, when instrumented,
`timing.shader_totals` with counts and cumulative unrounded wait per query
type. Detailed `shader_waits_ms` still omits calls shorter than 1 ms.
The committed probe does not record shader source, alter browser caches
or change any renderer setting. Timing probes have overhead. Confirm any
candidate change again with instrumentation off.

Local screenshots and reports are in
`client/tmp/expedition-benchmark-<Capture>/{fenn,rook,fenn-clean,rook-clean}.png`
and `report.json` in the same directories.
