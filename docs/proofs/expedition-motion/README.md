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
