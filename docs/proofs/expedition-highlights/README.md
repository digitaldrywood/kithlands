# Creature selection in crowded views

The selected newt's feet and red ring ran into the warm paving. The updated
rings darken only their interiors and borders. A narrow amber highlight catches
the visible edges of selected creature hides. Its strength falls between 11.4
and 5.2 units of view depth to preserve close detail. Switching targets swaps
cached materials on the two affected rigs. It adds no geometry, render pass,
animation change or state to the save.

![Native comparison at one pixel per pixel](selection.webp)

The Tollman's crest separates from the leader's dark armor and the bat's folded
wing catches light. The wolf behind the cloak remains almost entirely hidden.
Its ring, chevrons and HUD identify it. The shader respects occlusion.

[Full cave view](cave.webp) · [Compatibility close zoom in combat](near.webp)

## Capture conditions

Godot 4.7.2, Apple M1 Max, 1280 × 720, HUD on, default lens 1.0 and no orbit.
A temporary field profile fixture used a disposable server snapshot with
Alden, the named enemy at full health, its target ID active and combat set.
Cave testing moved a Mill Bat into the shadow of Smugglers’ Pass. These
are staged visibility checks, not encounter balance or live combat tests.
Idle animation and particles continued between takes.

| Target ID | World X,Z | Target minus Alden X,Z | Metal calls before → after |
| --- | --- | --- | --- |
| origin_rook_3 | −375, 0 | 1.24, 0.03 | 682 → 682 |
| origin_rook_7 | −425, 23 | 0.11, 1.04 | 722 → 722 |
| brine_pack3 | 66, 209 | −1.21, 0.23 | 622 → 622 |
| origin_brin_3 | −600, −24 | 0.32, −1.13 | 612 → 612 |

The same four positions and a .315 lens request in combat also ran under
native OpenGL Compatibility with no shader errors. These checks measure
draw counts only and do not establish GPU timing, WebGL or Android results.

Run the material regression from the repo root with an imported expedition
project. It checks real wolf, bat and newt twins, sharing, deselection,
culling and defeat.

```sh
godot --headless --path "$proj/game" --script "$PWD/scripts/field_highlight_test.gd"
```

The temporary profile used this invocation with the fixture's server and output
paths. For Compatibility replace the two renderer arguments with
`--rendering-method gl_compatibility`.

```sh
FIELD_PORT="$(head -1 "$folder/port")" FIELD_BENCHMARK=1 PROFILE_OUT="$folder/demo" nice -n 14 godot --rendering-method forward_plus --rendering-driver metal --path "$proj/game" --resolution 1280x720 --audio-driver Dummy --position -3000,-2000 --quit-after 6000
```
