# Directional mount travel

![Bay moving sideways before and after the change](sidestep.webp)

Chrome rendered the bay from the front at five matching stride phases. The upper row shows the previous animation. The lower row shows the hooves reaching sideways and passing under the body as the mount travels to the left. Each view holds the mount in the center.

[Contact measurements](contacts.csv) cover the nine mounts at 30, 60 and 120 Hz in scripts/field_jump_test.gd. Each row combines reverse, left, right and two diagonals. The test measures sole displacement relative to the ground on consecutive stance frames after one second of steady movement. Minimum spacing is the closest distance between left and right sole markers on either leg pair. It does not measure mesh clearance.

Peak drift across the samples fell from 9.4328 to 0.0052 m/s. The closest sole markers were 0.236 m apart. Abrupt changes in direction, slope transitions, sideways jumps and native visual review remain open.

![Mounted strafing with Q and E](ride.webp)

Headless Chrome ran client/e2e/expedition-mount.mjs 21078 --strafe with an isolated save. The Riverfolk Bay preview, purchase, reverse travel, both strafe keys, jump, dismount and remount after restart passed. The roof partially obscures the first rear view.
