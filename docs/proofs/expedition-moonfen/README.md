# Moonfen Crossing · Underleaf

“A gift for the sleepers” sends Oren from Linn’s spring to the alder,
willow and hazel mothers. All three previously used the same small cistern
with leaf shoots. On approach their identities depended on the map label.
The new forked alder carries pale shelf fungi. The willow has low trailing
fronds and the hazel has multiple stems, copper foliage and hanging catkins.

![Metal, alder, willow and hazel in order](metal.webp)
![WebGL 2, same order](web.webp)

[Watered willow at full resolution](willow.webp)

The old cistern and the animated water, eyes and bright new leaf cluster
remain visible through the fork. At the closest spot Oren can still stand
in front of part of the bowl. The new geometry stays behind it. The local
forward extent of all new vertices after scaling was at most 0.96 m, leaving
0.99 m to the interaction point at 1.95 m. The nearest branch and root
vertices below 2.5 m were at least 1.68 m from the point in plan view.
Only the existing server detour flags drive the response.

## Budget

Each Mother is a single opaque surface under the original stand, with its
same placement, grade and visibility range. The shared Thicket material
clears foreground foliage at the camera. There are no new textures, light
sources, per-frame scripts or shadow passes. Only Oren's district generates
the three meshes. The separate sockets allow independent culling.

| Site | Added triangles | Metal calls | Metal median ms | Chrome calls | Chrome median ms |
| --- | ---: | ---: | ---: | ---: | ---: |
| Alder | 1,728 | 277 → 278 | 16.69 → 16.63 | 198 → 199 | 16.7 → 16.7 |
| Willow | 2,076 | 243 → 244 | 16.66 → 16.65 | 176 → 177 | 16.8 → 16.6 |
| Hazel | 2,256 | 285 → 286 | 16.66 → 16.66 | 207 → 208 | 16.6 → 16.6 |

Linn's spring stayed at 376 calls and 592,644 submitted primitives on
Metal in the original and updated scenes. The 821 ms paired windows at the
cups each held at least 51 frames. They show the draw cost in fixed views
on an M1 Max. They do not establish a speedup or a mobile frame budget.

## Reproduction notes

Godot 4.7.2 at 1280 × 720, default lens and rotation, isolated snapshot
fixture on c3a3300b plus the two artwork scripts. The initial survey included
the settlement, both northern bridges, the nest, the spring and the alder.
In a private copy of the field profile, set the district and first member's
hero ID to oren. Use noncombat snapshots, delay network updates, and sample
after 840 ms. The points are (−1033, −53), (−984, −66), (−968, −42).
Sample 3 m south on approach, then at each point with detour.lit set to
0 and 7. These are rendering fixtures, not quest progression tests.

The native images use separate launches before and after the change.
For timing on both platforms, toggle only the Mother child of each
apparatus parent off and on within the same dry view. Web images use
that same switch. Screenshots are native-pixel crops. The debug profile
hides the action HUD but retains the minimap outside the crops.

- Native stage used `FIELD_PROFILE=1 FIELD_BENCHMARK=1 FIELD_PORT=19728 scripts/expedition.command mac --resolution 1280x720 --audio-driver Dummy` with a disposable save.
- Web used `FIELD_PROFILE=1 FIELD_PORT=19728 scripts/expedition.command build` and a private copy of the Playwright benchmark with the 12 window names, isolated headless Chrome and ANGLE Metal. All 12 completed without page, script or shader errors.
- `gdlint godot/{homeland_apparatus,moonfen_mothers}.gd` passed. A separate headless fit probe checked the mesh counts, finite coordinates and bounds above.
- One native capture logged two leaked objects and one remaining resource on exit after the last frame. Two subsequent verbose runs, including the return to Linn’s spring, exited without leaks. Their RGB8 to RGBA8 conversion warnings were unrelated to these untextured meshes. The original exit warning remains unattributed.
