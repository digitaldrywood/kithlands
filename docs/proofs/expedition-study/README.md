# Starter interactions and equipment inspection

These captures are from Godot 4.7.2 on Apple M1 Max, Metal Forward+. The contact sheets downsample original game renders. They are native evidence only.

## Story sites

![Five interaction sequences](interactions.webp)

Each row used a separate fresh local preview server slot. The running game sent the first story action and walked to its target. The camera follows the hero at close range with the HUD hidden. Frames show approximately 0.07, 0.58 and 1.10 seconds after starting the gesture. Each server reported 1 of 10 steps complete.

From top to bottom, Kest traces the ground, Brin taps the rock, Oren raises both hands, Rook examines the find, and Alden greets a villager. These are short gestures aimed towards the site. Hand reach is bounded by each arm. There is no simulated transfer or collision with individual prop surfaces. Movement and combat can interrupt the animation without reversing the completed action.

![Four more first objectives](additional.webp)

Fenn examines the collection of flasks, Mira bends to study the flowers, Vara greets a villager and Sol examines the book. This second group also reached 1 of 10 on fresh saves. During the Fenn equipment check, the shoulder flasks obscured the second ring at the top of the lift. The revised pose carries the fingers farther forward.

## Equipment

![Four rigs in the inspection camera](fittings.webp)

Rows show Alden, Kest, Fenn and Oren. Columns show head, first ring, hands, main hand and feet. The test equips upgraded sample rings, gloves, cuffs and an off-hand item only in the preview. The hands are free during ring and glove inspection. Ring closeups turn to show the bezel on the selected hand. Fenn shows a tail in place of boots. A player can turn the model at any time.

## Reproduce

Run from the root with the Godot project already imported.

```sh
(cd server && go test ./cmd/mill_preview -run '^TestStarterInspection$' -count=1)
godot --headless --path godot --script "$PWD/scripts/field_gear_test.gd"
godot --headless --path godot --script "$PWD/scripts/field_inspection_test.gd"
mkdir -p client/tmp
STUDIO_OUT="$(mktemp -d "$PWD/client/tmp/inspection-XXXXXXXX")" \
  godot --path godot --script "$PWD/scripts/field_inspection_test.gd" --audio-driver Dummy
```

The server test checks the first successful inspection and rejects duplicate, combat and out-of-order cues. The rig test checks five gestures on each of nine bodies, verifies empty and fitted ring targets and wrist rotation, and checks held-item visibility. With STUDIO_OUT it writes 63 preview renders. To reproduce the site sequences in the game, create each listed hero in an unused slot, then activate the first tracked story objective and wait at the destination.
