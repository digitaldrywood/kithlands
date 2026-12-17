# Landing while moving sideways

![Bay descending to the left and recovering after touchdown](landing.webp)

Chrome rendered the previous gait above the revised gait. The gold ring marks where the first forefoot touched down. The columns show that frame, four frames later and eight frames later at 120 Hz. The horse moves left at 6.67 m/s. The updated foreleg reaches into the landing and stays planted while the body passes over it.

The [moving landing checks](landings.csv) cover eight headings for each of nine mounts at 30, 60 and 120 Hz. Each row summarizes eight jumps. Slide is the highest speed between consecutive planted samples at either the sole center or the toe. Peak speed includes airborne movement. The spacing check measures the closest pair of sole centers. The test requires the front feet to land 55–220 ms ahead of the rear feet.

The [downhill checks](downhill.csv) stop at the top and bottom of each mount’s home incline at the same three frame rates. They measure sole height error and planted slide through the stop. These tests cover fixed headings. Steering in midair, jumps across a crest and native visual inspection are still open.

![Rider jumping sideways toward both sides of the square](field.webp)

Headless Chrome ran client/e2e/expedition-mount.mjs 21084 --strafe --turn --brake --side-jump. The rear camera shows the rider during each jump and near landing. The front comparison isolates the forefoot.
