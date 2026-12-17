# Who needs to move?

In the Aftershock drill, the Nameless Pilot drops a circle under three heroes. Follow the gold rim around each threatened portrait. A full rim means two seconds or more. Half a rim means one second. A blue shield means the server expects Guard to last through that hero’s hit. Guard reduces damage and still allows an aftershock.

[Before](before.jpg) the warning text covered the three portraits on a tall screen. [After](primary.jpg) all three fit above it. [Bulwark](covered.jpg) protects the party, [Aftershock](guarded.jpg) threatens them again and [Daze](broken.jpg) interrupts the second cast. The [desktop view](desktop.jpg) keeps instructions below the target card.

The browser test used emulated touch at 740 × 1120 and mouse and keyboard at 1280 × 720. The desktop replay checked pausing through the settings menu and stopping the same cast on retry. Physical tablet and native visual review remain open.

Run from the worktree root with an expedition build on port 21091.

```sh
node client/e2e/expedition-party-battle.mjs 21091 --reckoning --guard --break-echo --tall
node client/e2e/expedition-party-battle.mjs 21091 --reckoning --guard --retry --pause-clock
godot --headless --path godot --script "$PWD/scripts/field_reticle_test.gd"
godot --headless --path godot --script "$PWD/scripts/field_notice_test.gd"
```
