# Fenn’s turns

[Matched frames in headless Chrome](turn.webp) show a trader facing a visitor who moves to the right. The upper row uses 45111a48 and the lower row adds a gradual turn and a delayed sweep from the tail to the fluke. Frames 0, 12, 24, 36, 48 and 84 at 60 Hz show the head leading and the body coming around. In the second column the earlier tail is already extended sideways while the revised tail still points back.

Run godot --headless --path godot --script "$PWD/scripts/field_civic_test.gd" to reproduce the [six visitor trials](turns.txt). A visitor moves nearly behind the trader and returns to the front. The test checks both directions at 30, 60 and 120 Hz. Speed is in radians per second, acceleration in radians per second squared. Tail and fluke angles in radians exclude the idle beat. The trader must settle facing the visitor and release the turn in both directions. The courier test samples the sweep at both route endpoints.

This covers swimming residents and couriers. Player swimming uses its own animation system.
