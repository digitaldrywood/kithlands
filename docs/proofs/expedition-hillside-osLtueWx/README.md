# Turning before touchdown

[Watch Mira’s leading boot](turn.webp). The top row shows 7b146506. The boot misses the slope in the center and is still above it four frames later. In the lower row it plants on the new heading while the knee bends. Both captures used a headless Chrome WebGL scene with the expedition actor and Mira’s homeland grade. A narrow strip marks the plane through the character, and each view centers the moving actor.

The frames show ticks 197, 201 and 205 at 120 Hz. The jump started at tick 120. At tick 192 the movement target turned 81 degrees. The simulation received 0.46 m advances ten times a second. The numeric test samples all the lower boot vertices against the grade at their world positions.

On the earlier build 30 of the first 192 slope cases exceeded 10 mm at touchdown. The largest gap was 37.73 mm. The final scripts/field_jump_test.gd suite adds the opposite turn as well. Eight walking races, three frame rates, two slope directions, two input timings and three actions give 288 tests. The actions are stop, turn left and turn right. The largest absolute gap was 7.32 mm before takeoff and 7.33 mm at touchdown. The closest boot stayed within 10 mm for the first 50 ms after touchdown. No sampled sole penetrated the grade. The largest measured ankle drift during a continuous fixed stance after landing was 0.17 mm.

The test also covers 384 straight running jumps on level ground. The turn measurements cover the configured planar homeland grades at full motion. They do not measure how fast the boot swings in response to a last-frame input. Native captures and normal play camera review remain open.
