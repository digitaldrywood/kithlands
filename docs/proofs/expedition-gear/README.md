# Comparing gear in Expedition

Chrome on macOS, Godot 4.7.2 Web, isolated preview on port 19621. The test used a disposable copy of the level 15 Alden fixture from [the ratings check](../../EQUIPMENT_RATINGS.md) with the Kingfisher helm equipped. No player save was loaded.

[Before, 960×540](03m7aj-before.jpg) shows the duplicate tooltip covering the selected comparison, with zero deltas mixed into the gains and losses.

1. Press **I**, select **Head**, then advance to the Oak helm. [Equipment, 1280×720](iuBIJu-head.jpg) shows +1% Haste against −1 Power and −1% Ward. Both helms supply 11 Armor. An unchanged stat belongs in the item's own ratings and drops out of the comparison.
2. Press **B**, select Oak and leave the pointer on its row. [Satchel, 1280×720](iuBIJu-hover.jpg) names the Kingfisher helm and labels Oak a trade-off. The selected row no longer opens a duplicate tooltip. [Compact satchel](iuBIJu-compact.jpg) keeps both comparison lines visible.
3. Hover the Heron weapon without selecting it. [Compact, 960×540](iuBIJu-small-hint.jpg) compares it against the equipped Oak weapon. +1 Power and +1 Mana/s come at the cost of 1 Armor. These are the server's net values.
4. Move the cursor away. [Portrait, 840×1020](iuBIJu-portrait.jpg) shows the persistent comparison without hover. The subtitle and footer had rendered as blocks after resizing. Both now use the 17 px font size shared with the detail view. This is a resized Chrome viewport, not a physical tablet.

The isolated Godot test also checks a broken set bonus with positive numeric changes, activation of a set bonus, neutral swaps, plain tooltip text, and the Better filter. Run it from the repository root after staging the Godot game via the Expedition build.

```sh
godot --headless --path "$PWD/client/tmp/expedition-19621/game" --quit-after 10 --script "$PWD/scripts/gear_tooltip_test.gd"
```
