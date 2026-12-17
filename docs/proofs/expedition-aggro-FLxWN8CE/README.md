# Enemy targeting during a handoff

[Wolf turn](facing.webp) compares the prior leader-facing pose above with the committed melee target below. Teal marks the healer and gold marks the tank. Columns sample frames 1, 4 and 7 at 60 Hz in an isolated WebGL scene. This deliberately starts the wolf facing backwards. The reversal is still too quick and needs planted pivot steps.

[Before](healer.jpg) and [after the server hit](impact.jpg) show the Ninth Lock encounter. Switch from Alden to Mira with F3, let Scrip attack, then switch back with F1. The browser test checks the victim, event kind, target and leadership separately. The stills show the health change and party positions. Contact timing comes from the stepped actor test.

Run node client/e2e/expedition-party-battle.mjs 21086 --enemy-aim after building the expedition on port 21086. Run godot --headless --path godot --script "$PWD/scripts/field_contacts_test.gd" for wolf and goblin facing, contact count, hidden actors, pursuit and ground aim. Native visual review remains open.
