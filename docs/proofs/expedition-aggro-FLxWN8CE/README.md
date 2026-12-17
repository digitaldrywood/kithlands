# Enemy targeting during a handoff

[Wolf turn](facing.webp) compares the prior leader-facing pose above with the committed melee target below. Teal marks the healer and gold marks the tank. Columns sample frames 1, 4 and 7 at 60 Hz in an isolated WebGL scene. This deliberately starts the wolf facing backwards. That version turned too quickly and slid across the ground.

[Planted pivot comparison](pivot.webp) shows that fast turn above and the revised turn below at frames 4, 13 and 27 at 60 Hz. At frame 13 the new wolf is halfway around, and at frame 27 it extends into the bite. The turn cap is 7.2 radians per second. Only the time needed to turn beyond the normal windup extends the visual attack. An already aligned wolf keeps its original timing.

The stationary reversal test samples the world position of each pad across consecutive planted frames before the lunge. It checks both turn directions and the aligned case at 30, 60 and 120 Hz. The largest measured change across these turns was under 0.001 mm. That figure excludes swing, the lunge itself and interruptions. The separate field_creature_contact_test.gd also checks moving reversals at two scales.

[Recovery comparison](recovery.webp) samples frames 8, 14 and 25 at 60 Hz. The old wolf above already pivots away from the gold target with the bite still extended. The new wolf below draws back before following the teal target. The retarget test measures toe speed during the entire sequence and verifies one contact on the original target and the final direction on the next. Run godot --headless --path godot --script "$PWD/scripts/field_creature_contact_test.gd".

[Interrupt](counter.jpg) and [victory](result.jpg) show the large wolf rig in the Heartwood Den. Run node client/e2e/expedition-party-battle.mjs 21089 --court --counter against the exported build. This exercises combat and quest handoff. The isolated study controls the exact retarget timing.

[Before](healer.jpg) and [after the server hit](impact.jpg) show the Ninth Lock encounter. Switch from Alden to Mira with F3, let Scrip attack, then switch back with F1. The browser test checks the victim, event kind, target and leadership separately. The stills show the health change and party positions. Contact timing comes from the stepped actor test.

Run node client/e2e/expedition-party-battle.mjs 21086 --enemy-aim after building the expedition on port 21086. Run godot --headless --path godot --script "$PWD/scripts/field_contacts_test.gd" for wolf and goblin facing, contact count, hidden actors, pursuit and ground aim. Native visual review remains open.
