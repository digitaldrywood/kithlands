# Turning toward a visitor

[Six matched frames in headless Chrome](turn.webp) show a trader with a visitor moving a quarter turn to the right. The earlier build ab6d861a is above. The new movement below has a leading step, a moment with the boots facing different directions and a step to bring the trailing foot around. The samples are frames 0, 11, 17, 22, 33 and 44 at 60 Hz.

Run godot --headless --path godot --script "$PWD/scripts/field_civic_test.gd" from the repository root. The [24 trials](steps.txt) move a visitor almost directly behind a trader and then back in front. Each of the eight walking rigs runs at 30, 60 and 120 Hz. The test checks facing, lift of both boots, peak turning rate in radians per second and supporting foot drift in metres per second. It then switches the resident to guide movement and checks for residual ankle and hip rotation.

Drift uses the faster of the heel and toe markers on the steadier grounded boot. On level ground the largest observed drift fell from 3.135 m/s to 0.088 m/s. These samples do not measure interrupted turns on broken terrain. The swimming rig still uses continuous turning.
