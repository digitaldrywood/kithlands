# Stopping mid-stride

![A bay at release, 100 ms later and 233 ms later](stop.webp)

The ring marks the original contact point of the front hoof. On the top row the previous gait drags that hoof backward along the ground. On the bottom row it stays planted while the opposite foot comes down, then lifts to take a shorter step. Both rows show headless Chrome captures at the same points in the stop.

[Measurements](stops.csv) cover four starting phases in each of four directions for all nine mounts at 30, 60 and 120 Hz. Slide measures motion of a sole marker between consecutive grounded frames. Peak includes airborne movement. These are level ground checks. Restart trials cover forward, backward and lateral input immediately or after 35, 115 and 215 ms. The tests check peak speed and rotation on restart. They do not establish that every transition is free of drift.

The full Godot run used scripts/field_jump_test.gd. Sideways landings and stops on uneven ground remain open.

![Stopping, backing up and halting in Hearthvale](field.webp)

Headless Chrome ran client/e2e/expedition-mount.mjs 21083 --strafe --turn --brake. The field test checked actual movement with W and S, a complete stop, stable server coordinates after release, ownership after a server restart and remounting.
