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

## Guardian follow-through

![Metal, original above and revised below](guardians.webp)

The upper pair is the original fall. The lower pair shows Lockjaw
rocking back before its snout rolls to the ground and the Tollkeeper
folding its stilts in sequence before the pincers hit. These 23 frames
run at 0.43× speed, sampled every 4% of the unchanged 860 ms duration.
Same lighting and recoil setup as above on level ground, with a camera
offset of (4.3, 2, 4.6) and 1.05 times studio size.

![WebGL on a rising grade](guardians-web.webp)

The WebGL stage uses a grade of 0.18778. Each pair of rows shows one
guardian at 0, 30, 42, 54, 66 and 84% of the fall. All 12 Chrome ANGLE
Metal captures were inspected on localhost port 19776. These are isolated
rig studies with the actual field actors and dissolve shader. They do
not measure live encounter frame rates.

With the original pose on level ground at standard size, the lowest
torso vertices rested 70 mm and 94 mm above the ground respectively.
Checking the lowest vertex of the entire creature missed the issue
because a single limb touched down. The revised poses put both torsos
within 4 mm of the local plane across 24 cases. The landing test now
requires each torso to stay within 6 mm at rest and checks individual
feet, jaw, tail supports and pincers within 22 mm. The original whole
mesh sweep across all ten families still measures a maximum of 22.16 mm
in motion and 3.46 mm at rest. The landing, patrol, reactions, motion and
contacts headless checks passed on Godot 4.7.2.

## Live encounters at Wheelhouse Landing and Willowbank

The Mill Bat used to balance on one wing. On level ground at normal size,
the snout and right wrist hovered about 30 and 32 mm up. The new fall
banks out of the last flap, catches on the left wrist and folds the
second wing down. Three local contacts now support the body. The Moss
Jelly used to flatten while still airborne after a hop. The rim now
lands, spreads, recoils once with the trailing fronds and settles before
the existing dissolve. These are pose and support changes only. Neither
effect adds a render pass or changes rewards, targeting or release time.

[Live lethal frames](lethal-kTAUJ5bO.webp) · [Metal bat](metal-bat-kTAUJ5bO.webp) ·
[Metal jelly](metal-slime-kTAUJ5bO.webp) · [Chrome bat](chrome-bat-kTAUJ5bO.webp) ·
[Chrome jelly](chrome-slime-kTAUJ5bO.webp)

The study used fresh disposable games, Godot 4.7.2 on M1 Max Metal and
Chrome WebGL via ANGLE Metal at 1280×720. The baseline was 02049064.
Each run issued real engage orders for `mill_bat` and `reedling`. The
server handled travel, combat and defeat. The first image is the normal
camera at the lethal snapshot before the next frame, so the old targeting
chevron can still appear. The fixture paused the world and stepped the
same actor through 0, 22, 39, 51, 62, 72, 84 and 100% of the 860 ms fall.
Crops show the same camera offsets and elapsed times in separate fights.
The patrol locations, initial wing phase and ambient effects vary. These
are pose checks, not a real-time frame rate test. No Android device was
tested.

Both renderers show the jelly contracting inward and lifting its leafy crown
between 39 and 51%. The bat folds its wings closer to its flanks between
51 and 72%. Chrome makes that final silhouette harder to read over the
shadow on the road. The amber release is distinct in both paths.

The revised landing test reported 62 failed checks against the original
implementation and zero across the same 120 trajectories after the edit.
This counts assertions, not affected enemies. It checks the bat's first
contact and the lift of its other wrist at 60%, then the snout and both
wrists within 6 mm at rest. Gel clearance now starts at 40% even for a
moving attack. It also checks distinct compression, rebound and final
spread. Worst absolute sampled clearance across the ten families was
22.16 mm during the fall and 3.70 mm at rest.

For a repeat, in a disposable archive of the project only, copy
`scripts/field_death_study.gd` to `scripts/field_profile.gd`. Set
`FIELD_BENCHMARK=1 FIELD_PROFILE=1 PROFILE_OUT="$out/demo"` for
`scripts/expedition.command mac --resolution 1280x720 --audio-driver Dummy`
with an absolute output directory. For WebGL use a separate FIELD_PORT
and `FIELD_PROFILE=1 scripts/expedition.command build`. Serve that build
with a new temporary save and the generated server on an OS-assigned
local port. In a temporary copy of `client/e2e/expedition-benchmark.mjs`
match `(bat|slime)(field|[0-9]+)` instead of the place names and clean
suffix, require 18 screenshots and allow 210 seconds. Preserve the timing
build check. Native shutdown uses the same mixer cleanup as the profile
tour. Both native comparison runs exited without leaked resources after
the initial capture harness was corrected to await that cleanup.

The landing, reactions, motion, bank, highlight, contacts and patrol tests
passed with the headless command above. The two client suites
`battle_contact_fx` and `battle_action_playback` passed 12 tests in total.
The Vite build passed with the chunk size advisory.
