# Android combat profiling · Vesper in Heartwood Den

In this emulator, reusing beveled HUD panels lifted combat throughput
from **17.85 to 28.53 fps**. Time in frames longer than 100 ms fell
from 39.4% to 1.6%. Each of the two panel trials exceeded both stock
runs. The first three seconds around Briar circle went from 11.36 to
24.87 fps. Launch to engagement was slightly longer at 11.50–11.51
seconds versus 11.18–11.31 for stock.

Reusing circular markers as well lifted throughput to **44.07 fps**.
The two runs reached 42.78 and 45.29 fps, with no intervals above 100 ms
in 22.15 seconds. The opening averaged 41.03 fps with p95 35.48 ms.
The warm launches took 11.42 and 11.94 seconds. These changes helped
combat pacing and left startup as a separate issue.

| Build | Intervals | Mean fps | Median ms | p95 ms | Worst ms | Time in >100 ms frames |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| before · stock | 400 | 17.85 | 35.12 | 132.90 | 200.31 | 39.4% |
| diagnostic · broad timing | 404 | 17.73 | 35.75 | 130.10 | 231.22 | 39.6% |
| detail · HUD timing, single pass | 209 | 18.36 | 34.82 | 130.51 | 164.06 | 40.9% |
| candidate · reusable panels | 633 | 28.53 | 32.85 | 68.29 | 132.70 | 1.6% |
| round · panels and round markers | 976 | 44.07 | 17.32 | 35.46 | 99.45 | 0.0% |

[Stock and panel inspection](hud-I2CVA77S.webp) includes native-scale
crops. Both show a readable gold outline, corner cuts, countdown numbers
and a red danger zone. The different countdown values and party health
reflect separate casts. The candidate inspection was excluded from
measured gameplay.

[Round marker inspection](markers-I2CVA77S.webp) compares separate
warm-up captures with Vesper at 1,313 HP. The joystick and warning rims
appear slightly thinner. All three portrait pins, the boss medallion,
the skill ownership badges and the red cast warnings remain distinct.
The compiled scripts that changed from panel to round were the action
bar, HUD, panels, reticle and quarry portrait.

These are build comparisons. The stock and panel packages also differed
in compiled combat text, field signs and expedition code. A small trial
count and fixed install order limit the precision of the estimate.

## Where the time went

We repeated the [Vesper protocol](../expedition-vesper-ryTtZtkb/README.md)
on a fresh API 36 ARM64 emulator. All builds ran on that one guest at
1280 × 800, GLES 3.1, Performance, 85% detail and sun shadows enabled.
Each trial launched a fresh process. We discarded one warm-up for each
package except the single detailed diagnostic pass. We reused the exact
level-six fixture and seed, changing only the initial party position.
Across the timed windows, persisted Vesper HP went from 1,346 to 1,122,
its hit count from one to five. The server and data stayed fixed.
A private ADB daemon reversed the guest
port to a fresh Go process whose loopback listener and PID were verified.
Each installed base APK matched the SHA-256 of the corresponding signed
file. No APK, account, personal save or emulator state is included here.

The broad diagnostic APK was close to stock in this run (17.73 vs
17.85 fps). Its 404 timestamped engine frames are split by whether a
server snapshot was processed. The table gives **means in milliseconds**.
The HUD is drawn when invalidated. Nested spans overlap.

| Frame group | Count | Total | Scene | HUD | Draw |
| --- | ---: | ---: | ---: | ---: | ---: |
| All | 404 | 56.38 | 35.50 | 26.02 | 11.22 |
| With update | 199 | 91.45 | 62.76 | 52.82 | 10.96 |
| Without update | 205 | 22.33 | 9.04 | 0.00 | 11.47 |

Draw measures the interval between Godot's pre-draw and post-draw
callbacks. It does not isolate GPU execution. An additional diagnostic
pass broke down HUD work. Across 98 update frames out of 209, **box
drawing averaged 37.25 ms** of the HUD's 53.03 ms. Text, outline and
measurement averaged 0.25, 0.37 and 0.28 ms respectively. Party frames
and the skill bar each took about 18 ms including their boxes. This
motivated reusing beveled panel textures.

## Reproduce the summaries

Run `python3 report.py` and `python3 components.py` here.
[Presentation intervals and fight samples](timings.json) use the linked
protocol. The diagnostic runs also collected process-specific logcat
after combat using monotonic time with microsecond precision. We kept
`VESPER` records between the first and last guest presentation timestamps.
[Engine records](instrument.json) store rows in the order of each keys
array with omitted counters zero-filled. Offset is microseconds from the
first frame. All durations are microseconds. Draws and tris are counts.
`wire` marks a snapshot, not a network latency measurement. The detailed
pass was a single diagnostic run, excluded from throughput comparisons.
CPU readings are guest approximations. These short observations do not
measure physical tablet performance or isolate host scheduling effects.

## Package identifiers

Each local file was `client/tmp/expedition-android-<id>/field.apk`.
These QA artifacts can be removed after inspection.

| Run labels | ID | SHA-256 |
| --- | --- | --- |
| before | mr2HtKXM | `40ba2e482c2707a72b972a9e190683d08997d51338f0352adc0a30ac39eee05a` |
| diagnostic | dL27mtVS | `16c2acc5ea682e6f51ee6793ed7d21ac560c6d433bac5dca9197f7d1a740317c` |
| detail | lcEBHiJZ | `4c7afdb679e7bfc9f511bd852bdebc27d1ed17c85567376788b0a2c885d7a10d` |
| candidate | xpTZeey4 | `289534bd7961571d0aa7799488073565d498116fa50af387a1c85c1ea75a6fed` |
| round | 3sSnugjJ | `dc127ac043241bf8dba61f774db542b28ce935b01809503a98a2785e9955fee9` |
