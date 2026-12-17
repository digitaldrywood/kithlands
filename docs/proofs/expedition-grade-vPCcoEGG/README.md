# Courier foot placement on a bank

[Brin walking uphill in headless Chrome](courier.webp) shows the previous stride at 87a829c6 above the revised stride. The third column shows the trailing toe cutting through the surface in the earlier build. The lower row follows the incline. Both rows use frames 86, 93, 102 and 110 at 60 Hz in an isolated Godot Web scene with a 14% longitudinal grade and an 8% cross slope.

Run godot --headless --path godot --script "$PWD/scripts/field_civic_test.gd" from the repository root. The [72 measurements](contacts.txt) cover all eight walking rigs at 30, 60 and 120 Hz on level ground and both signs of the combined grade. The test checks penetration throughout the crossing, then checks hovering and horizontal heel motion during stance. The largest absolute vertical error at the sampled sole markers fell from 0.0964 to 0.0052 in rig coordinates. Peak horizontal heel speed during stance was 0.053 m/s.

The road is planar. The measurements do not cover uneven steps, the full width of each boot, turns in place or the swimming rig.
