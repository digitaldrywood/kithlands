# Running jump contact

[Compare the same jump in headless Chrome](landing.webp). The upper row shows 83f33975. Both feet are still in the air in the middle frame, when the game signals touchdown. In the lower row the leading foot reaches the ground on that frame and the knee bends under the landing. The stride adjusts during flight. The game keeps the same jump duration, height, displacement and contact events.

The isolated Godot Web scene rendered Alden at 60 Hz with a movement target 0.46 m farther along the route every six frames. The first jump began on tick 60. Each subsequent jump began 53 ticks later, alternating normal and reduced motion. The three columns show ticks 304, 308 and 312 of that run, centered on the fifth landing.

The headless scripts/field_jump_test.gd comparison used the lowest transformed sole vertex at each landing event. Each of eight walking races made six jumps at 30, 60 and 120 Hz and another six with alternating 8.33 and 25 ms frames. Before the change all 32 runs had at least one gap above 9 mm. The worst gap was 105.76 mm. Afterward the largest absolute gap in 192 landings was 7.26 mm. This checks the animation event, not audio device latency.

The running test covers straight travel over level ground. Fenn swims and has no boots. Turns, slopes, midair stops and takeoff timing still need separate review.
