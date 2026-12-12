# Movement review for sections 4 and 5

## Playing the warning

When an enemy paints a circle under a hero, move away from its center.
The hero lowers their weight, drives a shoulder toward the exit and
counterbalances with the opposite arm. The motion lasts 0.52 seconds.
It follows an outward step confirmed by the server and can begin even
when the hero is still inside the ring. Keep moving until clear. There is
no invulnerability window, extra distance or change to damage rules.

The top row shows Fenn banking out of the Tideglass Nymph's warning.
The bottom row shows Rook moving left during the Cinderling's cast.
These are Mac gameplay captures of **attempts**. Rook is still in the
circle at the last frame. The warning graphics and the ground position
remain visible throughout.

![Native encounters at the onset, drive and recovery of a dodge](escape.webp)

## Rig comparison

Each row uses one actual starter outfit. Top to bottom, the founders are
Alden, Rook, Mira, Brin, Kest, Fenn, Vara, Oren and Sol. The ten columns
show idle, walk, run, braking, turn, ready, dodge, fallen, rising and ready
again. The study moves the camera for the combat half. It feeds scripted
snapshots through the same actor, attire and skeleton as the game.

![Nine founders from rest through locomotion, evasion and revival](poses.webp)

The expanded study renders sixteen frames per hero, including initial push,
full stop and weight transfer. Narrow gowns reduce the range of the knee
drop. Fenn banks through the tail clearance solver. The grounded rigs
brace with an arm and roll their shoulders on rising. The contact shadow
follows the sideward fall while the interaction point remains at the feet.
A shorter maximum running stride keeps deliberate combat timing from
overextending a foot on a bend.

### Results on Apple silicon and Godot 4.7.2

- Both dodge directions, readiness, the settled endpoint, collapse, revival,
  a subsequent cheer and negative cases passed on all nine founders.
- On the curved, equipped route the Mira and Kest Pine Hunters went from
  46 to 53 planted-foot samples each. Across the 27 race and class pairs,
  peak support drift measured 11.42 mm and sole error measured 2.42 mm.
- Fenn's four builds on three grades stayed within the fluke test bounds.
  Minimum clearance was −4 mm, so small intersections are still possible.
  A deeper shoulder roll initially drove a fin 56 mm into the bank.
  Fenn now uses the arm recovery while the tail retains control of posture.
- The guardian and ordinary creature checks exercised attacks, recoil,
  falls and respawn. The humanlike actors and swimming actors were
  reviewed in the studio. The live dodge check used Fenn and Rook.
  This movement pass has no separate browser or Android visual sign-off.

### Remaining work

**Character production.** Eight walking ancestries share a humanoid
movement system. Scale, equipment and class posture differentiate them,
but those eight do not each have an independently authored gait. More
work remains on deformations at elbows and shoulders, finger articulation,
facial expressions and the fit of extreme combinations of hair, headwear,
body shape and late-game armor. This pass does not establish equal close-up
quality across all enemy families, bosses, clothing styles or settlements.

**Animation.** The fall and assisted rise share a common side and timing.
They still need more directional variants and contact checks against uneven
stone, especially around broad shoulders and long robes. The six work
animations do not cover every object interaction. Dedicated item inspection
gestures, hand contact across all props and comprehensive testing of
simultaneous reactions, combat and transitions remain open.

## Reproduction

From the repository root with Godot and an imported project, run the suite
and then use the native renderer for the stills.

```sh
for name in evasion stride limb motion support swim volley finish outfit_motion reactions drape contacts bank
do
  godot --headless --path godot --script "$PWD/scripts/field_${name}_test.gd" || exit 1
done
mkdir -p client/tmp
out=$(mktemp -d "$PWD/client/tmp/hero-motion.XXXXXXXX")
STUDIO_OUT="$out" godot --path godot --script "$PWD/scripts/field_evasion_test.gd" \
  --rendering-method forward_plus --rendering-driver metal --audio-driver Dummy --resolution 96x96
```

For a live check, approach the nearest starter enemy in Glasshouse Hollow
or Ashfall Orchard with a new company. Stay still for the warning, then
move across its edge while facing the attacker. Repeat with no warning
to see the ordinary strafe. This test exercises movement presentation
only. The server resolves impact when the cast expires.

## Planting the feet during stops and turns

![Sol in matching turn studies. Original on the left, revised on the right.](pivot.webp)

Sol runs to a stop, turns through 90 degrees, then reverses through 180. The original is on the left. The revised pose on the right loads the supporting hip and lets the other foot finish its arc before switching support. The shoulders counterbalance the turn. Broader rigs brace wider and lower the hips more as they brake. This affects presentation only. No destination, facing command, damage or timing rule changed.

The clip plays at half speed. It compares 103 matching frames at two-tick intervals from the same simulated 60 Hz route. A fixed camera follows the root. The old side uses the rig from before the pivot change with the same new test driver. These are staged Godot renders, not a live battle.

| Flat-ground route, eight grounded founders | Original | Revised |
| --- | ---: | ---: |
| Largest ankle movement between consecutive grounded frames at 30 Hz | 69.7 mm | 4.3 mm |
| Same measurement at 60 Hz | 36.9 mm | 4.4 mm |
| Longest total time on this route with neither foot down after braking began, 30 Hz | 300 ms | 0 ms |
| Same measurement at 60 Hz | 200 ms | 0 ms |

The test calls a foot grounded when its target ankle is within 6 mm of standing height and measures the actual ankle bone in world coordinates. It starts measuring ground support 100 ms after the last forward segment to allow for the running flight phase. The ankle movement comparison covers the two stationary turns, including their exit to rest. Fenn is tested for heading and endpoint only. The swim solver remains separate. These results cover these specific routes and frame rates. The earlier curved, sloped and equipped route still measures 11.42 mm peak support drift. The separate 27 reversal cases measured a worst plant of 0.02 mm.

![Live native stopping sequences in Sol’s starting court](stopping.webp)

The live Mac check used Sol in a fresh slot, HUD hidden, on Godot 4.7.2 Metal. Each row shows the first settling frame, weight transfer at about 0.17 seconds and the final stance at about 0.60 seconds after releasing directional input. All five sampled positions in each of three stops stayed at the same endpoint. Two unobstructed examples are shown. The middle route passed behind a resident. These checks do not establish equivalent timing under browser or tablet load.

Run the numerical checks and capture the current half of the comparison from an imported project with the following commands.

```sh
for name in pivot stride evasion reversal outfit_motion inspection
do
  godot --headless --path godot --script "$PWD/scripts/field_${name}_test.gd" || exit 1
done
mkdir -p client/tmp
out=$(mktemp -d "$PWD/client/tmp/turn-XXXXXXXX")
STUDIO_OUT="$out" STUDIO_TAKE=sol godot --path godot \
  --script "$PWD/scripts/field_pivot_test.gd" --resolution 96x96 \
  --rendering-method forward_plus --rendering-driver metal --audio-driver Dummy
```

Omit STUDIO_TAKE to capture a smaller set of stills for Alden, Brin, Kest and Sol.

## Falling and standing on a bank

![Brin, Sol, Oren and Fenn before and after a fall across a slope](bank.webp)

Each founder has two rows, old above revised. The columns are ticks 46,
56, 84, 99, 106 and 138 at 60 Hz. The actor receives zero health at
tick 30 and positive health at tick 92. These are staged Metal captures
from the live actor and skeleton against a plane rising 17% to the right
and falling 5% forward. The exaggerated side view reveals the old
clipping during the first moments of revival.

The old roll lifted every hero 31 cm. The new pose uses the terrain
normal and estimates support from the outer boot, shoulder, coat hem
and hand. On the way up, the shoulder rolls away from the supporting
arm. Fenn folds the finned arm inward and the tail samples the bank
after the body tilts. The server position and selection point stay fixed.
Creatures already had separate landing and dissolve behavior. Their
scripts were left unchanged.

| Sampled vertical gap on the pictured grade | Before | After |
| --- | ---: | ---: |
| Sol at rest, tick 84 | −437.9 mm | −6.1 mm |
| Sol pushing up, tick 99 | −647.2 mm | 16.5 mm |
| Brin pushing up, tick 99 | −467.4 mm | 18.4 mm |
| Oren pushing up, tick 99 | −411.6 mm | 14.3 mm |

Across flat ground and two diagonal grades the largest absolute resting
error measured 21.2 mm. Contact samples ranged from −40.0 to 24.5 mm.
The separate swimming route covers four body builds on three grades.
All eight tests below passed on Godot 4.7.2, including interrupted
revival resets, enemy landing, dissolution and respawn. The visual study
covers each founder's default starter kit. The test measures rigid mesh
vertices and the skin-weighted sole pads, omits secondary mantle meshes,
and does not evaluate shader displacement. Fenn hovers outside the
landing phase, so those samples have separate limits. Small gaps or
intersections can still occur. This was a native check.

```sh
for test in knockdown evasion swim motion landing reactions bank stride
do
  godot --headless --path godot --script "$PWD/scripts/field_${test}_test.gd" || exit 1
done
out=$(mktemp -d "$PWD/client/tmp/ko-review-XXXXXXXX")
STUDIO_OUT="$out" godot --path godot --script "$PWD/scripts/field_knockdown_test.gd" \
  --resolution 96x96 --rendering-method forward_plus --rendering-driver metal --audio-driver Dummy
```

## First contact after standing

![Alden on paving above Kest on wet grass, turning into a run and settling](departures.webp)

These are crops from two fresh, in-memory Old Mill runs on the native Metal
renderer. I entered each start through creation and used directional input
to turn, run and release. Frames 12–15, 17, 19, 20 and 23 show the second
direction from each run. The live camera follows the actor. The timings
include variable host latency, so use the fixed-step rig tests below to
compare displacement. Rook's full-length garment obscures much of the step
in the orchard, so the strip uses two actors with visible feet.

The leading foot now holds its last world position during acceleration.
The other heel lifts earlier and the end of swing allows for remaining
root travel. A low heel that landed just before the stance phase retains
its contact point. Rapid reversals begin redirecting the swing before the
smoothed speed crosses zero.

Worst displacement between consecutive low-ankle samples, in millimetres,
across eight walking ancestries on flat ground. Each trial walks from rest,
stops, runs from rest and stops. Samples include the first frames before the
animation reports a planted leg. The threshold is 7 mm above nominal ankle
height in rig units. Values are per tick, not cumulative drift.

| Rate | Starts before → after | Travel before → after | Stops before → after |
| --- | ---: | ---: | ---: |
| 30 Hz | 223.9 → 5.8 | 113.6 → 6.3 | 3.7 → 4.2 |
| 60 Hz | 144.1 → 8.4 | 85.0 → 6.7 | 5.7 → 5.9 |

The separate turning trial peaked at 4.4 mm. Across 27 outfits on a
curved run, the steep test plane follows the root vertically. Total
movement between planted samples increased from 11.4 to 14.2 mm, within
the existing 16 mm budget. The new horizontal check measured under
0.01 mm across that plane, with 2.42 mm maximum sole clearance error.
Fenn has no ankles. The endpoint test includes Fenn and the swim test
checks four builds across three slopes.

```sh
for test in pivot stride evasion reversal outfit_motion limb knockdown inspection swim support
do
  godot --headless --path godot --script "$PWD/scripts/field_${test}_test.gd" || exit 1
done
```

## WebGL 2 movement and recovery

Godot 4.7.2 release export, Chromium with ANGLE Metal on M1 Max, isolated
source snapshot at `4bd0aa92`. Repeated after the Fenn contact change. No
production save or game server was used. In the temporary export the normal
entry loaded Expedition and a separate study entry loaded the two motion
tests as nodes. It supplied the same roster as embedded JSON, read the
rendered SubViewport through JavaScriptBridge and sent PNGs to Playwright.
The study used `FIELD_PACKS=0` so every ancestry was available without a
world transition. No study entry or recording hooks ship with the game.

[Walk, acceleration, stop and turn](web/gait.webp) ·
[Collapse, rest and recovery](web/revival.webp)

Alden, Kest, Sol and Fenn from top to bottom. The study captured 100 gait
frames and 48 fall/revival frames per build. All nine numerical routes
passed. WebGL repeated the 30 and 60 Hz peak low-ankle displacement results
above, including 8.4 mm on departure, 6.7 mm in travel and 5.9 mm braking.
Fenn's route checks the endpoint without treating the tail as a foot.

Before the contact changes below, the bank at (0.17, −0.05) showed up
to 40 mm of transient rigid-part penetration for Kest at frame 40. The
largest settled gap was 20.1 mm under Rook. Those figures exclude secondary
cloth and shader offsets. They are pose measurements, not a guarantee of
contact everywhere on uneven terrain.

![Fenn during collapse and revival. Original above, chest-following shadow below](web/shadow.webp)

The old contact patch drifted to the side during the tail curl. It now
follows a point between the tail root and neck projected onto the sampled
bank. On native flat and opposing bank trials, maximum horizontal distance
from their midpoint fell from 561 to 62.1 mm at frames 56, 65, 84 and 99.
The regression test caps this distance at 110 mm, checks the shadow plane
within 1 mm and still requires full reset on revival.

### Live browser checks

[Directional input in two towns](web/travel.webp) ·
[Glasshouse Hollow with HUD and in photo mode](web/sight.webp)

Fresh in-memory Alden and Fenn runs through the normal Expedition entry
at 1280×720. I held Down, released, then repeated with Left. The strip
shows the first direction, including the settle after release. Server
coordinates continued to change for part of the release as pending commands
arrived. The fixed-step values above do not measure input latency.

I approached the shell gate from behind at (−828.52, 0.79), zoomed in
and back out, then moved against the wall at (−830.94, 2.28) and turned
the camera 0.70 radians. The sight cone kept Fenn visible through the
foreground shell and masonry with the HUD on and off. A close crop during
lateral movement can lose the hero as the camera catches up. Full-width
captures showed no complete obstruction on these paths.

Native regression commands in the isolated checkout:

```sh
godot --headless --path godot --script "$PWD/scripts/field_pivot_test.gd"
godot --headless --path godot --script "$PWD/scripts/field_knockdown_test.gd"
```

## Kest and Rook ground contact

![Kest before and after, followed by Rook before and after, rendered on Metal](brace.webp)

Each pair uses a fixed camera and the same bank. Kest frames 37, 38, 40,
41 and 46 show when the longbow is stowed. Rook frames 56, 61, 65, 84 and
96 show the shift from gown to cuff and the beginning of the rise.

Checking every tick found the bow tip dipped 58.6 mm into the slope at
frame 41. The previous check caught 40 mm one frame earlier. The bow now
stows earlier in the fall. Kest's spread toes and Rook's curved boots use
measured ankle-space points. The outer seams of the two starter garments,
the cuff and Rook's hand supply the other contact points. These landmarks
depend on the current mesh shapes and should be checked again after rig
or garment changes.

| Starter contact | Before | After |
| --- | ---: | ---: |
| Kest, largest penetration | 58.6 mm | under 6 mm |
| Kest, largest gap at rest | 14.2 mm | 0.3 mm |
| Rook, largest penetration | 27.7 mm | under 6 mm |
| Rook, largest gap at rest | 21.2 mm | under 0.1 mm |

The native test measures both starters on flat ground and opposing slopes,
every tick from 29 to 141 at 60 Hz. The test now rejects errors above 11 mm
in motion or 4 mm at frame 84. Neither starter exceeded 6 mm on native or
in the single-bank WebGL 2 replay. Across all nine starters the native
sampled range was −21.8 to +24.5 mm with 10.4 mm maximum settled error.
The other seven use the existing sparse frame checks.

A separate 22-frame sample of the three starting class choices for each of
Alden, Mira, Kest and Rook on all three grades found no larger peak gap
or penetration for any choice. Alternate gear can exceed the two fitted
starter tolerances. Alden's Springkeeper outfit initially reached 36.8 mm of
transient penetration on the opposite slope. This pass does not cover
every later loot combination.

```sh
for test in knockdown volley reactions stride swim pivot outfit_motion
do
  godot --headless --path godot --script "$PWD/scripts/field_${test}_test.gd" || exit 1
done
```

## All 27 starter outfits on the bank

![Alden Springkeeper, Fenn Springkeeper and Fenn Field Alchemist, earlier version above each correction](spring.webp)

The earlier 22 samples missed the most pronounced clipping. With
`STUDIO_OUTFITS=1`, the native test now measures every tick from frame 29
through frame 141 on both inclines and the flat. That covers 9,153 poses
at 60 Hz across all 27 legal ancestry and class pairings. It checks contact
within 31 mm, with Fenn allowed to float during the approach and exit.
The stricter 11 mm moving and 4 mm resting limits apply to Alden's
Springkeeper, Kest's Pine Hunter and Rook's Ember Mage.

The Metal comparison shows frames 55, 57, 58, 60 and 64 in the first
pair, 93, 95, 97, 101 and 103 in the second and 99, 101, 102, 103 and 109
in the last. The grade is (−0.16, 0.19). Alden's flared hem now lands on
its outer fold and then the side seam as weight moves to the cuff.
Equipped leg pieces disable this long hem contact. During Fenn's rise the
wrist fin can briefly support the body before the tail clears the ground.

| Peak penetration | Earlier | Corrected |
| --- | ---: | ---: |
| Alden Springkeeper | 39.3 mm | 4.4 mm |
| Fenn Springkeeper | 54.9 mm | 8.6 mm |
| Fenn Field Alchemist | 57.0 mm | 1.4 mm |

At this stage the other 24 pairings retained their previous extrema to 0.1 mm. The
largest remaining penetration was 28.3 mm on Sol's Dusk Knight. Brin's
Ember Mage showed the largest resting gap at 24.8 mm. The full fall test
covers starting clothing. The separate equipped motion test checked
27 upgraded kits on a bend, stop and pivot. These latest comparisons are
native only.

```sh
STUDIO_OUTFITS=1 godot --headless --path godot --script "$PWD/scripts/field_knockdown_test.gd"
for test in knockdown swim outfit_motion support
do
  godot --headless --path godot --script "$PWD/scripts/field_${test}_test.gd" || exit 1
done
```

## Final bank comparison with starter and upgraded equipment

[Sol and Brin before and after on Metal](bank-metal.webp) ·
[Starter sequence on WebGL 2](web/bank-starter.webp) ·
[Upgraded sequence on WebGL 2](web/bank-equipped.webp)

Sol's Dusk Knight had the deepest remaining starter penetration. At the
end of the rise, the old estimate lost the toe as the ankle rolled. At
the start of the fall it treated the palm like a sphere, which left an
air gap. The two worst errors were 28.3 mm down and 28.8 mm up. On the
same three grades the new maximum absolute error for Sol was **8.4 mm**.
The Metal comparison shows Sol in the first two rows and Brin in the
last two, with the earlier version above the correction for each.

The landing code now uses shared boot shapes, the visible sleeve, individual
palms and skirt seams. Fitted boots replace stock contact points. Procedural
pauldrons and gloves keep a compact sample of their outer surface on the
shared mesh. The cloak folds inward while the wearer rolls onto one shoulder.
The rig resets on revival without changing the character's map position.

### Latest measurements

| Test | Walking starter peak error | Walking starter resting error | Upgraded resting error |
| --- | ---: | ---: | ---: |
| Native, three grades | 8.4 mm | 3.4 mm | 20.0 mm |
| WebGL 2, one grade | 8.4 mm | 3.0 mm | 19.7 mm |

Every legal starter pairing and its level-10 epic test outfit ran through
113 ticks on flat ground and two opposing inclines. This gives 18,306
native pose samples. The upgraded fixture exercises 12 slots including
boots, gloves, cloak and shoulders. The widest upgraded gap at rest was
Alden's Pine Hunter. Upgraded contact during the transition ranged from
13.9 mm below to 22.2 mm above the bank, excluding intended airborne
swimmer frames. The three Fenn starter paths had at most 8.6 mm of
penetration and 10.4 mm of error at rest. These are geometric estimates.
They do not include shader-driven ripples or the final pixels of hair.

Two isolated WebGL runs repeated the same 27 pairings on the first bank,
one run per wardrobe. Each captured 100 walk and turn frames plus 72 bank
frames. The two WebGL strips show the same poses for Alden Springkeeper,
Sol Dusk Knight, Fenn Springkeeper, Fenn Field Alchemist, Mira Springkeeper
and Brin Ember Mage in that order. I inspected the strips and checked the
numeric results and browser console. No script or rendering errors appeared
in either final run. An earlier test harness failed while initializing a
browser-only setting. Moving that lookup to the study scene's ready callback
resolved it. The harness was never added to the playable scene.

```sh
for outfit in 1 equipped
do
  STUDIO_OUTFITS=$outfit godot --headless --path godot --script "$PWD/scripts/field_knockdown_test.gd" || exit 1
done
for test in knockdown landing stride drape outfit_motion swim
do
  godot --headless --path godot --script "$PWD/scripts/field_${test}_test.gd" || exit 1
done
```

## Healing reach and grip

The first row shows the previous release and the second shows the revised
pose. From left to right these are Alden Springkeeper, Kest Fen Druid, Fenn
Field Alchemist and Oren Fen Druid. Each pair uses the same camera, upgraded
gear and release event in Godot 4.7.2 Metal. The old poses brought the
book across the eyes, turned the lanterns over or swung them into the flask.
The new poses extend the arm out from the shoulder. The prop rotates around
the hand loop, with a separate orientation for the book and suspended lights.
The book's cover and the lantern's ring each carry a different spark origin.

![Matched healing releases before and after](mend-offer.webp)

I checked all 14 ranged and healing combinations in a native stage, with
and without fitted gear. The three hunter builds already kept the drawing
hand on the string and the bow clear of the head. Their timing is unchanged.

The next three crops are from a fresh Mira Springkeeper fighting the first
bat in Briarwell Garden with no off-hand equipped. They show the Mend signal
and the third and sixth frames after it. The separate receiving flash can
still briefly overlap the caster's head on a self-heal. This is a native
combat check. The staged comparisons above isolate the equipped poses.

![Live healing release and recovery in Briarwell Garden](mend-garden.webp)

Run from the project root with imported assets.

```sh
for t in support volley limb stride knockdown; do
  godot --headless --path godot --script "$PWD/scripts/field_${t}_test.gd" || exit 1
done
```

All five passed. Support checked 18 builds, including 32 releases across
eight healer builds on both 16% grades at 60 Hz. Peak off-hand rotation
was 0.1583 rad per frame. The nearest grip edge was at most 14.4 mm from
the healer palm pivot. The tests check that the spark stays within 20 cm of
the hand, the lantern hangs below it, the book faces up and the prop returns
to its original transform. Native visibility from two camera angles does
not guarantee clear sight from every orbit or during overlapping effects.

## Restarting during a turn

![Oren before on the left and after on the right](redirect.webp)

Both Oren sequences use the same 60 Hz input and native Metal camera. The
loop plays frames 56 through 122 at one third speed. Watch the foot under
the staff as Oren stops and turns. Previously the boot jumped backwards as
the turn pulled it out of reach. Ending stance early changed the next
animation target from one end of a stride to the other. Faster turns also
suppressed the two-step stop.

Now the first stationary frame can start the pivot while the torso still
shows running effort. A leg leaving support early starts its swing at the
previous contact and accelerates toward the moving target. Restarting
before a pivot finishes favors the lower foot. The change affects the
rendered pose only.

The new scripted test runs the actors in all nine starter outfits through
an immediate turn and several interrupted stops. It checks the endpoint
for everyone. Fenn swims, so the ankle measurements use the eight walkers.
Figures below are the worst cases across those eight. The baseline used
the same route on the rig from `7a7034c1`.

| Peak per sample in millimeters | 30 Hz before → after | 60 Hz before → after |
| --- | ---: | ---: |
| Ankle travel while low on both frames | 586.7 → 7.6 | 519.3 → 8.0 |
| Ankle travel including the swing | 586.7 → 359.0 | 519.3 → 212.8 |
| Change between successive ankle displacement vectors | 581.3 → 358.2 | 518.2 → 203.6 |

The low-foot test uses the measured ankle within 7 mm of nominal standing
height in rig coordinates. It includes takeoff and landing and does not
measure sole rotation or total drift. Some swings remain quick. At 30 Hz,
Rook, Mira and Brin moved farther in their fastest airborne frame, up
to 26 mm more for Brin. Vara's peak change increased by 7 mm. At 60 Hz
peak vertical travel across the group rose from 71.3 to 74.9 mm. On the
separate sloped route with 27 outfits, peak support displacement remained
14.2 mm and maximum sole error remained 2.42 mm.

![Alden braking and changing direction with two companions in WebGL](web/redirect.webp)

The browser check used the 19757 export made from an isolated source
snapshot with the revised skeleton. In Chrome on macOS I took a disposable
three-member party from camp, zoomed in, hid the HUD and drove with D, S,
A and W, releasing between directions. The rows show the first two legs.
The server returned the same final position for the last four samples.
Capes and companions occasionally obscured the lead boot. Browser timing
varies, so only the fixed-step test supplied the measurements.

```sh
for test in pivot stride reversal limb evasion outfit_motion knockdown swim inspection support
do
  godot --headless --path godot --script "$PWD/scripts/field_${test}_test.gd" || exit 1
done
out=$(mktemp -d "$PWD/client/tmp/restart-XXXXXXXX")
STUDIO_REDIRECT=oren STUDIO_OUT="$out" godot --path godot \
  --script "$PWD/scripts/field_pivot_test.gd" --resolution 96x96 \
  --rendering-method forward_plus --rendering-driver metal --audio-driver Dummy
```

## Patrols outside the camera

Moving enemies within 23 m used to run their full joint animation even
when entirely behind the camera. Ordinary wolves, goblins, bats, slimes,
reef mantises and kiln newts can now skip mesh poses outside a 3.5 m
margin around the view. Their positions, gait, attack timing and wing
motion clocks keep updating. The next visible frame solves the current
pose directly. Large variants, bosses, selected targets, nearby names,
warnings, attacks and hit reactions retain their normal updates. A
collapse samples the last patrol pose before starting its fall.

![Full updates on the left of each pair, first view after returning on the right](patrol.webp)

A matched pair moved on a grade with the camera looking away. The control
kept updating. The first frame after a camera cut and six other samples
matched across 945 mesh transforms on ten creature families. Samples
included the near-plane margin, selection, attack and collapse. This
compares joint placement. Small differences in animated materials are
still possible. The six paired renders above show the eligible families.

### Camp measurement

![Camp before above and after below at wide, close and reverse views](camp-turn.webp)

Godot 4.7.2 Metal, M1 Max, 1152×648, disposable three-hero camp save.
The baseline was `2a91066a`. Each run held the first camp snapshot with
a bat, a slime and two wolves. The test timed 21 batches of 80 updates at a
fixed 1/60 s step per angle. Each number is the median CPU time for one
update of all four enemy controllers in microseconds. This excludes the
renderer, heroes, network traffic and other game logic.

| Camera | Poses deferred | Before | After |
| --- | ---: | ---: | ---: |
| Wide | 1 | 61.85 | 56.19 |
| Close | 2 | 54.38 | 50.02 |
| Close +90° | 4 | 52.83 | 14.51 |
| Close +180° | 3 | 52.83 | 17.98 |
| Close +270° | 2 | 54.36 | 36.84 |
| Close +360° | 2 | 54.70 | 49.79 |

Even at +90° the measured saving is only 0.038 ms per frame in this camp.
Hardware load and warmup affect timings. This test cannot establish an
FPS increase or exclude distant shadow changes under every lighting angle.

[Live WebGL orbit and return to the mill bridge](web/patrol.webp) used
export 19766 and a separate copy of the party fixture in Chrome. With the
HUD on, I zoomed close and rotated away from the bat, then turned back,
zoomed out and hid the HUD. The bat continued patrolling above the far side
of the bridge. The transform comparison and timings above are native.

### Repeat the checks

```sh
for name in patrol landing reactions contacts
do
  godot --headless --path godot --script "$PWD/scripts/field_${name}_test.gd" || exit 1
done
out=$(mktemp -d "$PWD/client/tmp/patrol-XXXXXXXX")
STUDIO_OUT="$out" godot --path godot --script "$PWD/scripts/field_patrol_test.gd" \
  --rendering-method forward_plus --rendering-driver metal --resolution 96x96
```

For timing, start the local field server with a fresh `TestPartyFixture`
copy, `-field -save "$out/party.json" -port 0 -report-port`, and the
repository's shared data. Set FIELD_PORT to the reported port, and run
the following command from the project root.

```sh
PATROL_OUT="$out" FIELD_PORT="$FIELD_PORT" godot --path godot \
  --script "$PWD/scripts/field_patrol_profile.gd" --resolution 1152x648 \
  --rendering-method forward_plus --rendering-driver metal --audio-driver Dummy --max-fps 50
```

## Fenn on a diagonal bank

A gathering reach used to suppress the body lift that keeps the tail out
of the sand. On the diagonal bank with slopes −0.16 and +0.19, the near
spur crossed the floor by 72 mm in the broadest tested pose. Fenn now
adjusts pitch at the tail joint during a reach, checking the clearance
again after the bend. The support point at each fluke tip includes its
outer edge when the swimmer is lying down.

![Metal before above and after below at frames 26, 43 and 58 of a reach](reach-tmJPzvO6.jpg)

These Metal frames use appearance 300000 at a 60 Hz simulation step.
The reaching wrist matched the old pose at frames 12, 26 and 43.
On release it shifted vertically by 1.6 mm at frame 58 and 3.1 mm at
frame 72. The browser study uses the same slope and camera, with the
actual Fenn mesh included in an isolated WebGL export. The rows show
gathering, falling and rising. The far fluke bears the weight at rest,
which is difficult to see from this side. These are posed studies.
Live harvesting on arbitrary uneven ground still needs review.

![Chrome frames 26, 43 and 58 for each motion](swim-web-tmJPzvO6.jpg)

The headless test projects every vertex of both tail parts against the
bank on **every simulated frame**. Four builds, five gradients, ten motion
states and two rates (30 and 60 Hz) gave 27,000 poses. The lowest vertex
stayed 1–185 mm above the test plane. Once down and settled, the maximum
gap was 1.34 mm rounded up. These bounds cover tail and fluke geometry
only. The separate 27-outfit test also passed its own tolerances.

```sh
godot --headless --path godot --script "$PWD/scripts/field_swim_test.gd"
STUDIO_OUTFITS=1 godot --headless --path godot --script "$PWD/scripts/field_knockdown_test.gd"
```
