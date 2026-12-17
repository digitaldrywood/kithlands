# Crossing the crest

![Bay on the previous and updated incline](crest.webp)

Headless Chrome rendered the previous bay on the left and the revised bay on the right at the top of Kest’s incline. The front feet stand on the level shelf while the back feet follow the slope. The projected shadow now bends with the grade.

[Measurements](grades.csv) cover 7,706 planted samples at the two ends of each mount’s home incline, facing four directions at 60 Hz. The center columns compare the original and final marker heights. The rim columns compare the center correction alone with the additional angle correction, using markers 75 mm ahead of and behind the center. These probes check the rig, not every vertex of a hoof or paw. The dock check also uses the sole position.

Run godot --headless --path godot --script "$PWD/scripts/field_jump_test.gd" from the repository root. The tests use the authored grades and an isolated dock surface. Sideways landings, uneven rocks and native visual review remain open.
