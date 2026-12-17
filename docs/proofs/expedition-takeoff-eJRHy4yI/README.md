# Push-off during a run

[Compare Kest at the same three points in a jump](takeoff.webp). In the upper row from 1ad50479 the runner has left the ground before the vertical jump begins. The lower row shows the forward foot reaching the ground as the body loads for takeoff. The middle column is the last frame before the takeoff event.

Headless Chrome rendered the expedition actor in an isolated side view at 60 Hz. The runner received a 0.46 m forward target increment every six frames. The jump started at tick 60. The columns show ticks 64, 67 and 70. A repeat capture after the final stride limits produced an identical image.

The headless field_jump_test.gd test runs 12 jumps per walking race at 30, 60 and 120 Hz and at alternating 8.33 and 25 ms intervals. The first jumps repeat at a steady interval. The later jumps start at different points in the stride. Normal and reduced motion alternate. The test samples the lowest transformed boot vertex on the last frame before takeoff and the frame of touchdown.

On 1ad50479 each of 32 runs had at least one push-off gap above 9 mm. The largest gap was 100.46 mm. On the revised build the largest gap was 7.26 mm at both ends across 384 jumps. The stride suite also passed. These measurements cover straight travel on flat ground. They do not establish how long the foot supports the runner, whether it slips during a turn, or how the character handles an interrupted jump on a slope.
