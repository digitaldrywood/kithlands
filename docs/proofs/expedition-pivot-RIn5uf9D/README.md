# Turning to the shop and back

[Four frames from Brin’s turn](turn.webp) in headless Chrome compare 9346ecdd above with the new motion below. The samples are 0, 0.25, 0.50 and 0.75 seconds after reaching the shop at 60 Hz. Look at the boots in the third column. In the lower row one boot still points down the road while the other has stepped toward the shop. The head leads the shoulders and the second foot follows.

Run godot --headless --path godot --script "$PWD/scripts/field_civic_test.gd" from the repository root. The [turn measurements](turns.txt) cover both ends of each route for eight walking rigs, three grades, three frame rates and two paces. Each foot has to lift on both the arrival and departure turns. The courier has to settle facing the shop between them.

Drift measures the faster of the heel and toe markers on the steadier grounded boot each frame. On flat ground at normal pace, peak drift fell from 1.801 m/s to 0.054 m/s. The fastest rainy morning crossing reached 0.080 m/s during its turns. Gap measures penetration or loss of ground contact in rig coordinates. The test uses planar roads and sole markers. It does not cover uneven steps or other NPC activities.
