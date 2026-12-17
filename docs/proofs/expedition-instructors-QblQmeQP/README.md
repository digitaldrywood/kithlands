# Traveling instructors

[Matched Chrome frames](steps.webp) show the old walk above and the revised walk below. Each column centers the same Alden instructor at the same time on a slope. The first four columns show the weight transfer at frames 61, 65, 69 and 73. In the last column, frame 180, a visitor has moved to the side and the instructor is turning toward them. The browser study used the game models in an isolated scene at 1280 × 720 and a fixed 60 Hz simulation.

The server still decides where an instructor travels and when lessons become available. The client smooths incoming positions, moves the legs according to distance traveled and uses the same planted turn as stationary residents. Swimming instructors trail their tail and fluke through a turn.

## Measurements

Run `nice -n 15 godot --headless --path godot --script "$PWD/scripts/field_civic_test.gd"` from the repository root. The instructor test supplies positions every 100 ms, moving 4.5 metres in two seconds before a stop and a quarter turn. Ground height is 0.10x − 0.06z. For the prior implementation the test passed the simulated frame time in place of the process clock and reconstructed its original turn blend.

[All 27 trials before and after](readings.txt) cover nine lineages at 30, 60 and 120 Hz. The maximum heel speed of the slower foot during steady travel fell from 3.960 to 0.087 m/s. The largest error at the better grounded sole fell from 0.0651 to 0.0043 local units. The test uses heel and toe contact markers. Fenn has no boots, so the two foot readings are placeholders for that lineage. Movement speed, lag and facing apply to all nine.

The smoother walk increases maximum separation from the latest reported position from 0.247 to 0.364 m in these samples. Peak forward speed fell from 4.22 to 2.52 m/s. Sharp route reversals, dropped updates and native visual review remain open.
