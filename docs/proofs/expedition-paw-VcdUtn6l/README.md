# Wolf paw contact through a turn

[Follow the front paw over the pale disc](paw.webp). The disc marks the first contact in world space. In the upper row from bc9362dc the front paw slides off the disc as the shoulders turn. In the lower row the paw holds its position and heading while the leg changes angle. The headless Chrome study uses the larger wolf at ticks 77, 92 and 107 at 60 Hz. The selection ring and shadow are hidden so the contact point stays visible.

The headless scripts/field_creature_contact_test.gd route walks at 1.4 m/s, turns through 1.7 radians and accelerates to 3.5 m/s, then stops. The test tracks a point under each paw from the start of a supporting step until the paw lifts. It measures slip from 0.4 to 4 seconds and checks for residual movement after 5 seconds.

| Wolf scale | Earlier maximum slip | Revised maximum slip |
| --- | ---: | ---: |
| 1.00 | 153.34 mm | Under 0.01 mm |
| 1.52 | 375.21 mm | Under 0.01 mm |

Both sizes passed at 30, 60 and 120 Hz. The largest penetration at the sampled point was 0.04 mm. The fastest swing on the larger wolf increased from 16.745 to 18.352 m/s. Swing speed, braking, attack transitions and tight reversals need further review. These measurements cover a single point on each paw on a level bend. Separate contacts, stride and motion suites passed.
