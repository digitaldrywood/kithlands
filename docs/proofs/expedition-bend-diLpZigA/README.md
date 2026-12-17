# Hoof placement through a turn

![The bay’s forefoot and the original contact point](turn.webp)

The upper row uses the previous gait. The lower row uses the updated gait. The gold ring marks where the front hoof landed. Each row shows the same turn at contact, three frames later and seven frames later at 60 Hz in headless Chrome. The ring is a test marker.

[Measurements](contacts.csv) cover all nine mounts turning both ways at 2.4 radians per second and 6.67 m/s on level ground. Each row records the worst result at one frame rate. The previous test measured the sole center. The revised check measures both the center and a point 75 mm toward the toe. Minimum spacing is the distance between the closest pair of left and right sole markers. The rig tests do not measure the full mesh.

The Godot jump suite also checked the nine home inclines. The approach phase changes which samples are planted. The largest toe or heel error on this run was 6.89 mm. Tight reversals, braking on a slope and mounted sideways landings still need review.

![Riding through Hearthvale using W with A and D](field.webp)

The clean build passed client/e2e/expedition-mount.mjs 21081 --strafe --turn in headless Chrome. This run exercised normal keyboard input, the stable preview, purchase, riding, jumping, dismount and remount after restart. The isolated comparison above shows the hoof contact more clearly.
