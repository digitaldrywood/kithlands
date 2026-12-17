# Permanent choices on touch screens

In Glasshouse Hollow the [previous touch layout](paths890.webp) cut off the first explanation and hid the second choice at 1280 × 720. The [revised touch layout](paths895.webp) shows both routes, their materials and the warning. In portrait orientation, Fenn [selected the second path](selected.webp) and [received Dewheart](answered.webp) after a separate confirmation.

The browser run used node client/e2e/expedition-council.mjs 21072 fenn in headless Chrome with touch emulation. The headless Godot layout check used a temporary export of all nine server chronicle cards with mouse and touch at 1280 × 720, 1087 × 843, 1024 × 768, 840 × 1080, 768 × 1024 and 1366 × 768. All 108 combinations fit without scrolling. These checks do not establish performance or readability on physical tablets.

Run godot --headless --path godot --script "$PWD/scripts/field_dialogue_test.gd" for the compact page regression and long text checks. The compact test covers mouse and touch in three window sizes and checks the confirmation target is at least 44 pixels high on touch screens.
