# Wolf recovery steps and braking

[The lunge](lunge.webp) begins between the first two frames. Watch the rear foot closest to the camera. In the upper row from 3d62e8e0 it snaps forward when the attack starts. In the lower row the paw continues its swing. [The stop](stop.webp) shows how the wolf now settles its feet in diagonal pairs.

The isolated headless Chrome study uses the larger wolf at 120 Hz. The camera follows the body. The movement target advances 0.14 m every 12 ticks until tick 240. At that point the wolf attacks, the target starts advancing 0.35 m per update and the turn continues through tick 360. The last movement update arrives at tick 468. The lunge frames are ticks 239, 240 and 246. The stop frames are ticks 487, 503 and 515.

The headless scripts/field_creature_contact_test.gd run covers two scales at 30, 60 and 120 Hz with and without an attack. At 120 Hz the larger wolf’s peak paw speed dropped from 32.317 to 16.157 m/s on the attack route and from 18.352 to 16.157 m/s on the ordinary route. On the smaller wolf the corresponding peaks fell from 17.367 to 10.680 m/s and from 13.478 to 10.391 m/s. The test also checks forward reach during the attack, paw contact during the bend, movement close to ground level while braking and residual movement at rest. The contacts, motion and stride suites passed.

These are speeds of a sampled point under the paw. The test uses one turn and one attack timing. Tight reversals, interrupted stops and repeated attacks from different points in the stride need further review.
