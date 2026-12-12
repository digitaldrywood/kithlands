# Reading a party member’s powers

Open **Party → Powers**. The list follows the current action keys, including remapped keys. An unlearned skill has no shortcut. Select a power to see its caster and cost, how long the cast and cooldown take, and why it may be unavailable. The second half explains follow-through effects and party combinations.

In the practice company, Crescent reaches 2.55 m and needs an enemy target. Springwell costs Mira 23 mana, has a 1.2 s cast and takes 8 s to recharge. Try following Bulwark with Springwell within five seconds for Haven.

![Crescent on Mac with Metal](metal.webp)

## Rotation check

In Chromium, select Springwell, rotate to 790 × 1120 and resize to 840 × 1020. Both views keep the highlighted row above the spell description. These captures use touch emulation on Mac.

[Portrait](portrait.webp) · [Near square](tablet.webp)

December 12 run on codex/old-mill-3d with disposable practice saves. Inspected client/tmp/party-orders-3y6I0x, client/tmp/party-orders-44uUP4 and client/tmp/paving-1797106647529/final. The native view uses the staged game from the 19745 build.

```sh
godot --headless --path godot --script "$PWD/scripts/field_powers_test.gd" --quit-after 4
node client/e2e/expedition-party.mjs 19744 --powers
node client/e2e/expedition-party.mjs 19743 --actions
```
