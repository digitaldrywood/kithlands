# Reversing during pursuit

[Compare the first fifth of a second](chase.webp). Each column follows the larger wolf from above at ticks 120, 128 and 144 of a 120 Hz chase. In the upper row from 7fa3b262 the body spins around while the legs cross. In the lower row the wolf steps into the turn. The isolated headless Chrome study centers each pose over the same reference surface.

The headless field_creature_contact_test.gd route reverses direction twice, with a brief stop before the second reversal and four attack gestures. Both wolf sizes completed both turns and all four lunges at 30, 60 and 120 Hz. The fastest measured body rotation dropped from 49.797 to 9 radians per second. The minimum lateral distance from the body centerline stayed positive on each paw’s intended side. The separate contacts, motion and stride suites passed.

These checks establish continuity and spacing. A bite triggered at the instant of reversal can still start before the wolf faces the new target. Combat timing remains server controlled.
