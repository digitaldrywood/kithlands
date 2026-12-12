# Settlement loads on Mac

A transition used to instantiate the council hall and heritage museum
for every homeland, keep the destination's sections and free the rest.
The Mac launch and app stages now write the same 18 standalone scenes
as the browser packer. Both stages select one pair by homeland through
the existing room scripts. The app excludes the two combined GLBs.
There is no new resident cache and the source-project fallback remains
available. Android packaging is unchanged.

## Two circuits

[Travel data](native.csv) from an isolated Godot 4.7.2 Metal profile,
M1 Max, 1152 × 648. The same profile, source assets and three-quarter
camera were used in both runs. The profile injects each destination into
a local state snapshot and waits for its first rendered frame, then
allows eleven further draws before sampling memory. Server travel and
network time are outside this test.

| Measurement | Combined | Split |
|---|---:|---:|
| First circuit median, nine destinations | 1,081 ms | 1,025 ms |
| Second circuit median | 881 ms | 835 ms |
| Worst arrival | 1,225 ms | 1,165 ms |
| Peak sampled engine static bytes | 194,042,184 | 194,009,952 |
| Peak sampled video memory bytes | 412,876,800 | 411,697,152 |
| Peak resource count | 2,489 | 2,489 |
| Orphan nodes | 0 | 0 |

All 18 arrivals were faster in the second run. The combined run went
first, so shader cache and host load can affect comparisons. Initial
field display took 4,910 and 4,888 ms. The difference is too small to
claim a startup improvement. These times exclude the extra scene
assembly step when running the development launcher. For packaged
play the assembly occurs at build time.

A separate alternating Metal test measured just loading and instantiating
the two templates for each of the nine destinations twice. It checked
that neither PackedScene was cached before timing, freed each result and
waited one rendered frame between loads. Median summed setup fell from
46.79 ms for 154 sections to 6.78 ms for 18 sections. Total imported
scene bytes rose from 5,171,352 to 5,220,771 because each set now carries
its own floor and headers. The selected pair ranges from 386,341 to
965,446 bytes.

## Repeat

From the repository root, use a free staging slot. The profile creates
its own save. The exterior check requires an isolated expedition init
frame with all nine origins.

```sh
FIELD_PORT=19796 FIELD_PROFILE=1 FIELD_TRAVEL_LAPS=2 \
  bash scripts/expedition.command mac --resolution 1152x648 --audio-driver Dummy
stage="$PWD/client/tmp/expedition-19796/game"
godot --headless --path "$stage" --script "$PWD/scripts/world_pack_test.gd" -- --native-houses
godot --headless --path "$stage" --script "$PWD/scripts/field_exterior_test.gd" -- "$INIT_FRAME"
```

The native scene check compared section coverage, transforms, bounds,
surface counts and vertex counts against the source libraries and
verified zero external dependencies. All 27 exterior roof checks passed.
A macOS release PCK exported from the staged project loaded all 18 paths
and omitted both source GLBs. This was a pack test, without building or
signing an app. A separate run of the browser pack assembler and verifier
on the imported models passed for 11 archives, 447 distinct models and
two guardian rigs. Browser gameplay was not reprofiled.
