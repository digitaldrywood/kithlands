# Try a starting skill · December 13

On **Choose your hero**, select a class, then press the play symbol on the level-one skill. The whole skill row works. Let the animation finish to replay it, or choose a different class right away. Turn the model to inspect the movement from another angle. Previewing a skill does not create a character or spend mana.

![Alden at rest, performing Strike, Quickshot and Mend, then back at rest](compare.webp)

[Chrome desktop](desktop.webp) · [Portrait touch emulation](touch.webp) · [All 27 native Mac previews](native.webp)

## How it works

[The creator](../../../godot/founding.gd) uses a local subclass of [the field actor](../../../godot/field_actor.gd). It slows the display clock on that one model. The actor uses its normal stance, equipment, hand attachments and healing or attack gesture. The animation shows the hero's movement and casting light. It has no target, outgoing projectile, hit or damage calculation.

The default camera makes space for the weapon during an attack. Turning the hero manually takes priority over the automatic turn. Reduced motion removes the automatic turn and moving camera offsets. A close inspection temporarily switches to full body, then restores the previous zoom unless you change it yourself.

## Checks and limitations

The first front view hid the hunter's face behind the bow. The next angle cropped the equipment on Brin twice, Fenn once and Sol once. In a temporary native capture we transformed the main-hand mesh vertices through the orthographic camera each frame. [Recorded bounds](framing.txt) enclose the main hand and the screen center, in normalized viewport coordinates. The visible area ends at height 418/458. Across 27 default views the final measured bounds stayed between 0.320 and 0.971 horizontally and 0.064 and 0.799 vertically. Manual angles, other headwear and every motion preference were outside that measurement.

The Metal tour selected each available class, checked its armor, action and return to idle, and interrupted replays with class changes. The first reduced-motion test set a local flag that a server refresh replaced. The test now changes the isolated in-memory setting and waits for the creator to receive it. It checks reduced motion, zoom restoration and manual rotation.

Both Chrome runs compared Alden's mail, leather and cloth. Each recorded zero creation commands during previews, one on confirmation, then checked Rowan's level, class, equipment and appearance after entering the world. Both saved and resumed. The desktop run also visited all nine homeland profiles. Screenshots were reviewed separately. Touch was emulated on a Mac. A physical tablet remains untested.

~~~sh
FIELD_PORT=20210 scripts/expedition.command build
node client/e2e/expedition-headwear.mjs 20210 --practice --homelands
node client/e2e/expedition-headwear.mjs 20210 --practice --touch
(cd client && npx prettier --check e2e/expedition-headwear.mjs && npm test -- --maxWorkers=2 && npm run build)
~~~

To repeat the native check with a fresh export, run the following from the repo root. Use an available port. The run writes only to a temporary save and a new screenshot directory.

~~~sh
(
  set -e
  b=$PWD/client/tmp/expedition-20210
  d=$(mktemp -d "$PWD/client/tmp/lessons-XXXXXXXX")
  "$b/field" -field -create -shared "$PWD/shared" -save "$d/preview.json" -port 20209 &
  pid=$!
  trap 'kill -TERM "$pid"' EXIT
  FIELD_PRACTICE=1 FIELD_FOUNDER=1 FIELD_PORT=20209 FIELD_PROOF="$d/native" godot --path "$b/game" --resolution 1280x720 --rendering-method forward_plus --rendering-driver metal --max-fps 60 --audio-driver Dummy
)
~~~

The recorded native run used a private staging copy with the updated tour script. The client suite passed 880 tests. Vite retained its chunk size warning.
