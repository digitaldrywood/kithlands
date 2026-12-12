# Weather on homeland terrain

Vara's ice and Rook's cracked crust previously had permanent patches of
snow or soot. Rain switched the surface wetness immediately. The new
layer gathers over time in hollows, leaves a thinner cover on traveled
paths and clears unevenly. Snow softens the fine normals, then leaves
dark wet areas as the exposed ground dries. Loose ash dulls cool rock and
spares the bright seams. The deliberately restrained storm effect in
Alden is easiest to see on the soil beside the bridge. Only terrain
receives this layer. Separate planks, roofs, props, water, molten flows
and Fenn’s submerged floor retain their original materials.

![Vara, from snow onset to thaw and drying](clock.webp)

These times are expedition minutes. Full cover takes 72 minutes of snow.
Fair weather melts a full layer in 88 minutes. Dampness then fades within
56 more. Storm rain saturates soil in 18 minutes and ordinary rain in 36.
Ash gathers in 64 and disperses in a breeze in 42.

![Forward+ on Metal](metal.webp)
![Chrome WebGL 2 with a touch viewport](web.webp)

## Timing

On an Apple M1 Max with Godot 4.7.2, compare the same view with the
deposit uniform zeroed and restored, weather still running. Each pair
shares the compiled shader. Numbers are frame intervals in milliseconds.
A second Metal pass reversed the order. Tables always show off → on.

| Site and X,Z | Metal median | Metal reverse median | Chrome median | Chrome calls |
| --- | --- | --- | --- | --- |
| Vara −898, −20 | 16.67 → 16.70 | 16.66 → 16.68 | 16.7 → 16.7 | 196 → 196 |
| Rook −382, 0 | 16.64 → 16.69 | 16.66 → 16.66 | 16.7 → 16.7 | 251 → 251 |
| Mira −498, −3 | 16.66 → 16.66 | 16.66 → 16.66 | 16.6 → 16.7 | 246 → 246 |
| Alden −302, −17 | 16.67 → 16.65 | 16.66 → 16.66 | 16.6 → 16.6 | 195 → 195 |

Rook's first Metal pass had a slow frame at 44.4 ms and a 22.44 ms p95.
The repeat with the effect active had a 17.22 ms maximum and 16.87 ms
p95. The repeat in Vara had one 36.07 ms frame. Living scenery continued
to move, with zero or one call of variation between Metal samples.
All eight paired Chrome windows had the same primitive and draw counts
within a pair. Chrome p95 ranged from 17.0 to 17.5 ms. No shader, page or
script error was reported in the 13-window Chrome run. The code adds no
draw pass, texture sample or sampler. These short measurements do not
establish GPU cost, shader startup time or physical tablet performance.

## Scope and reproduction

Use an imported private copy of the field project.
`godot --headless --path "$proj/game" --script "$PWD/scripts/field_ground_weather_test.gd"`
checks onset, interpolation, duplicate packets, separate districts,
overrides, changing fronts while resting, meltwater, evaporation, ash,
rewind and midnight. The cached depth follows reported time, with
interpolation only during changes. Explicit lighting previews show the
original look without writing precipitation into the cache. The existing
regional renewal stage and gameplay data are untouched. History is
session-local. Entry and long absences estimate only the current front
from the reported next change. No attempt is made to recreate previous
storms after a reload.

Original build 2a91066a, isolated stage under
`client/tmp/deposition.4ZI8grCK`. The first survey checked nine fixed
views with the old and updated shaders. For the paired proof the temporary
field profile used the actual streamed terrain and staged sky packets,
default camera and fixed party positions. Vara used minute 660, 696 and
732 with snow, then 776, 820 and 876 with fair weather. The other three
used minute 720 with the next change at 840. Allow 1.08 s for each view
to settle. Capture 1007 ms windows, first with deposits disabled then
enabled. Repeat in reverse on Metal with 1202 ms windows.

Native used `FIELD_PORT=19765 FIELD_BENCHMARK=1 FIELD_PROFILE=1 scripts/expedition.command mac --resolution 1280x720 --audio-driver Dummy`.
The disposable browser build used `FIELD_PROFILE=1 FIELD_PORT=19765 scripts/expedition.command build`
and the local Playwright benchmark with its window names adapted to the
13 samples and headless Chrome on ANGLE Metal. `FIELD_TABLET=1` selected
1024 × 640 with one touch point. These are controlled render observations
and do not exercise natural server forecast selection.
