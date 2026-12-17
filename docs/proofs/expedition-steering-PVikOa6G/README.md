# Steering during descent

[Compare the leading boot in the first two columns](turn.webp). These are consecutive frames, one before the turn and one when it begins. In the upper row from f55f2357, the leading foot snaps back under Sol’s knee. In the lower row, Sol prepares a wider stance on descent and moves the foot toward the new heading over several frames. The third column shows touchdown.

Headless Chrome rendered the expedition actor on Sol’s uphill grade at 120 Hz. Each panel centers Sol over the surface. The jump begins at tick 120. Movement turns 81 degrees at tick 192. The columns show ticks 191, 192 and 197.

The headless scripts/field_jump_test.gd suite measures the world displacement of each ankle from the frame before a steering change through the first tenth of a second after landing. The table gives the highest speed over one frame among the late input cases. The 16 m/s test limit is a regression threshold for this scene.

| Frame rate | Earlier peak (m/s) | Revised peak (m/s) |
| --- | ---: | ---: |
| 30 Hz | 20.644 | 14.563 |
| 60 Hz | 34.512 | 15.255 |
| 120 Hz | 60.505 | 14.839 |

All 288 slope jumps passed. Maximum touchdown gap remained 7.33 mm and maximum planted ankle drift remained 0.17 mm. The 384 straight jumps and the separate stride suite also passed. Camera views during normal gameplay, native rendering and uneven frame timing during turns remain open.
