# Insects of the starter courts · December 12, 2026

Five homelands originally used the butterfly body with a different wing pattern. Briarwell and the Veiled Court keep their butterflies. Three other settlements now use local insects alongside the existing ground animals.

| Court | Animal and movement | Triangles per animal |
| --- | --- | ---: |
| Splitstone Pass | Copper beetles take a low, deliberate circuit. Their striated shells hinge apart to expose the beating rear wings. | 892 |
| Moonfen Crossing | Pond darters have long banded abdomens, large eyes and two pairs of offset wings. They alternate short dashes and hovering. | 1,034 |
| Ashfall Orchard | Bees carry pollen along their hind legs and dip through the warm air in short bursts. | 1,092 |

![Five native poses per insect, including the folded wings](insects.webp)

Each group shares a body mesh and two wing meshes across three animals. That gives 15 small, shadowless mesh instances in a visible group, up from 12 for the previous four butterflies. The client builds each set of meshes once per species. No new textures or GLBs are needed. Distance culling stops the flight updates beyond about 17.6 m. Darkness or rain brings them to ground and a nearby visitor can startle them back into flight. The field guide's observable species, quest data, combat and saves are unchanged.

## Native field review

![Close camera, settlement and player view for each court](courts.webp)

The top row uses a temporary camera beside a live insect in the paused scene. The middle row uses the lower architectural camera. The bottom row shows the ordinary arrival with the HUD. Early flights crowded the traders at the edges. The final route runs between them with the insects separated around the loop. The objective labels, trainers and party remain visible in the sampled arrivals. Motion and color remain more apparent than leg or wing detail at that distance, especially for the bees on ember-lit stone.

Godot 4.7.2 Forward+ on Apple M1 Max. The final local captures are in `client/tmp/flight.uHqcLknG/court-*.png`. Earlier `flight-*.png` files are the placement comparison. The field tour used a disposable company and an OS-assigned loopback port. No browser, mobile performance or full-day claims follow from these captures.

## Reproduction

Run from the checkout on a Metal Mac. Choose a free staging number for your worktree. The standard tour produces the arrival and vista views. The detail camera was an additional local inspection only. It used the first visible insect’s global position plus its basis times `Vector3(.88, .61, 1.51)`, looking back at that insect while the vista was paused.

```sh
mkdir -p client/tmp
out=$(mktemp -d "$PWD/client/tmp/flight.XXXXXXXX")
export FIELD_PORT=19724
FIELD_PROOF="$out/court" FIELD_SHORT=1 FIELD_VISTA=1 FIELD_ORIGINS=brin,oren,rook \
  scripts/expedition.command mac --resolution 1280x720 --audio-driver Dummy
game="$PWD/client/tmp/expedition-$FIELD_PORT/game"
godot --headless --path "$game" --script "$PWD/scripts/field_civic_test.gd"
STUDIO_OUT="$out" STUDIO_FLIGHT=1 godot --path "$game" \
  --script "$PWD/art/civic_studies.gd" --resolution 96x96 --audio-driver Dummy \
  --rendering-method forward_plus --rendering-driver metal
```

The civic test covers ten groups, including the three new rigs. New checks exercise shared rear geometry, wing phase, at least 0.68 m between body origins over 240 samples per species, rain roost, startled lift and distance culling. The existing test checks lowest vertex height at rest and unloading after departure.
