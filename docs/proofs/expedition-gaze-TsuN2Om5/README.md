# Hero proportions and gaze

The Blender sculpts already have distinct skulls. Giving Brin a compact,
broad body stretched the head 43% wider relative to height, and Sol's
body stretched it 22%. The Cowl bone now offsets most of that stretch
before player customization. The remaining width bias is about 9% for
Brin and 5% for Sol. Hair, lids, beard, tusks and headwear move together.

The left column shows the previous rigs. The right column shows the new
ones under the same studio lights. The eye poses also differ.

![Brin and Sol in the expression studio](proportions.webp)

## Try it

Choose **Customize appearance**. The eyes settle toward the camera.
Drag to turn the model or press the right arrow. As the face turns toward
profile it releases eye contact. In the field, the eyes lead the head to
a point of interest and back. Idle glances fade during charge, work and
combat. Each rig uses its own clock for timing.

[Chrome front views](front.webp) · [Chrome turns](profile.webp) ·
[Touch front views](touch-front.webp) · [Touch turns](touch-profile.webp)

Those are crops from the game at 1280×720 and 840×1020. Chrome emulated
touch on the Mac. The labels follow the actual default class for each hero.
A turn advances 45 degrees from the initial pose. Floating and idle motion
continue during the test.

## Repeat the checks

Use a staged Godot project with the matching shared directory beside it.
The expression test covers 36 appearances. It measures the relative timing
of the pupils and head, rejects charge glances, and checks 16 blink start
phases at each of 15, 20, 30, 60 and 120 Hz on nine rigs. These are
simulated animation steps, not device performance measurements.

```sh
godot --headless --path "$stage/game" --script "$PWD/art/check_expressions.gd"
for test in head stride knockdown support swim; do
  godot --headless --path "$stage/game" --script "$PWD/scripts/field_${test}_test.gd"
done
STUDIO_OUT="$stage/studio" godot --path "$stage/game" --script "$PWD/art/expression_studies.gd"
FIELD_PORT=19878 scripts/expedition.command build
node client/e2e/expedition-headwear.mjs 19878 --faces
node client/e2e/expedition-headwear.mjs 19878 --faces --touch
```

The first two short desktop runs restored the selected headwear but failed
the console check. A diagnostic run recorded Chrome aborting an in-flight
`/step` request on page reload, followed by Godot reporting a fetch error.
Use `--abrupt` to exercise this path. The ordinary test now dismisses the
origin story and waits for the save menu to drain pending updates before
reloading. It still fails on any console error. A direct refresh during a
request can still produce that diagnostic.
