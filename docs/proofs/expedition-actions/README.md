# Inspect a party skill

Hover on desktop or hold an action for 0.45 seconds on touch. The portrait, role color and mana meter belong to the caster, even when someone else leads. A tap uses the action. A blocked tap gives a short reason. The last ten seconds on the dial and card use the same remaining time, rounded up to tenths.

![Top row shows a Bulwark tap before and after the change. Bottom row shows Mira’s heal and Alden’s cooldown.](skills.webp)

Chrome screenshots at 1280 × 720. The first two frames come from separate runs at the same displayed cooldown of 8.5 seconds. Top left used a disposable rehearsal in client/tmp/party-orders-XPfp91. Top right and bottom left used party-orders-xJJoRL. Bottom right used party-orders-ErsvK4. Portrait size was also checked at 840 × 1020. The touchscreen tap used Chrome emulation. The held press used mouse down and release in that touch layout. No physical tablet claim.

## Reproduction

Use a fresh staging port in place of 19718 if the stage is still in use.

```sh
godot --headless --path godot --quit-after 8 --script "$PWD/scripts/field_action_tip_test.gd"
FIELD_PORT=19718 bash scripts/expedition.command build
node client/e2e/expedition-party.mjs 19718 --actions
node client/e2e/expedition-party.mjs 19718 --actions --mouse
node client/e2e/expedition-party.mjs 19718
```

Check the console for script errors. The two inspection runs check that Bulwark remains ready after inspection, starts cooling down after a tap or click, and that the renderer reports no errors. Inspect the captured images for the actual text, overlay dismissal and dial timing. The Godot test covers the tap and hover signals, locked-skill feedback and rounding. It simulates the completed hold delay.
