# Enemy landings and release

The reef mantis lifted away from the slope during the buckle, then buried
one striking limb. The newt rose with its tail in the air. On the wolf and
goblin the contact shadow stayed behind when the creature rolled over. The
old dissolve also covered the whole body with sparkling holes at once.

The rig now follows the lowest of a small set of local support points across
the sampled grade. These points travel with the existing bones. A flying
body or a hopping gel keeps its arc. The contact shadow follows the chest
and restores its original transform at revival. A diagonal edge of glowing
ash crosses the resting body from the high side. The original meshes,
joint poses, 0.86 / 1.12 second durations and gameplay events are unchanged.

## Visual inspection

Rows on every sheet show wolf, goblin, gel, bat, winged boss, archivist,
Lockjaw, Tollkeeper, reef mantis and kiln newt. Percentages are elapsed
fall time. The samples use the actual actor in a controlled lighting studio
on an 18.778% grade, not a live encounter.

![Metal before and after during the fall and release](compare.webp)

The mantis and newt settle lower in the 30% column. At 84% the front
claw, wing and open book survive the early burn. Low creatures such
as Lockjaw still have a subtle slump when viewed from this angle.
The gel becomes very thin and the resting bat occupies a small silhouette.

![Metal fall sequence](metal.webp)
![Chrome WebGL 2 fall, contact and release](chrome.webp)

## Contact test

On a copy of 7a7034c1 the expanded test found 57 out of 120 trajectories
outside the clearance limits. The largest sampled absolute gap fell from
178.25 mm to 22.16 mm during collapse and from 131.64 mm to 3.46 mm at
rest. All 120 now pass. The test separately checks projection of the
shadow at rest, release time and restoration of materials and shadow.

The ten bodies each ran on flat and two diagonal slopes, from idle and
recoil at normal size and from a moving strike with and without recoil
at enlarged scale. For the two homeland creatures the large trial
uses the guardian variant. Samples cover 15–70% of the fall at 5% intervals
and the held pose at 85%. Flight and interrupted hops are checked from
55% onward. The test projects all visible base-mesh vertices against the
slope. It cannot measure shader deformation, every livery or changing
curvature between the feet. The runtime correction uses local support
points without vertex readback, extra draw passes or additional textures.
No Android performance measurement was made here.

## Repeat

Use an imported copy of the Godot project. Run from the repository root.

```sh
for name in landing reactions motion bank highlight; do
  godot --headless --path "$out/game" --script "$PWD/scripts/field_${name}_test.gd" || exit 1
done
```

All five passed on Godot 4.7.2 on an M1 Max. For the visual study the
private copy of `art/creature_studies.gd` under
`client/tmp/expedition-19758/falls.CDfduL2D/capture.gd` used the stock
512 px stage and disabled the ring and badge. For each actor set phase to
1.03, advance 12 steps of 16 ms with no displacement or attack and flinch
i/18 for i from 0 to 11. Use a fixed orthographic size 1.23 times the
studio size, a target at 0.64 times the studio height, and camera offset
(4.3, 1.04, 4.6). Step by 2% of the fall duration. The exported WebGL
fixture used the same setup with the viewport texture displayed in a
512 px window. Headless Chrome with ANGLE Metal on localhost port 19758
captured 30 frames without script, shader or page errors. A native
Compatibility pass also exercised all ten bodies on level ground.
