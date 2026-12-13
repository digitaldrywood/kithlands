# Keep the work in view

Choose Rook and follow the ember jar and Cinderling objectives. Walk east onto the bronze wheel. Press **Z** while the Last Bloom is still a few paces away. Approach it, press **E** and solve the lamps. Watch the reaching hand and the return to the chosen zoom. Press **H** away from a menu to keep the close portrait without automatic subject framing.

[Mac Metal](mac.webp) and [Chrome WebGL](browser.webp) show the approach, arrival and reach from top to bottom. On the left is d260edad. On the right is the revised camera. The same saved approach, close zoom and heading were used. These are timed samples, so the gestures are at slightly different moments. [HUD off](clean.webp) shows the Mac and browser pairs in order. The clean portrait intentionally crops the flower.

The old pose moved an explicitly placed planting point another 66 cm toward the back of the square. The new pose uses that exact point. Ordinary props still use the standard offset. In a close view, the camera eases toward a shared view of the hero and a tracked, visible flower, ore, treasure or altar objective. During an action the hands' actual target takes priority. An unmarked resource does not attract the camera on approach. The added bias is disabled during combat, in reduced motion and with the HUD hidden. It never moves the navigation centre or changes compass heading.

## Check the edges

The first version lost the foreground behind the skill bar at a quarter turn and cropped the subject horizontally in portrait. The revised view accounts for separation across the screen and along the viewing direction. [Eight landscape views](landscape.webp) and [eight portrait views](vertical.webp) are Metal captures. At the normal pitch the projected feet, head, bed and flower top were within 6–94% of the viewport width and 15–78% of its height in all sixteen samples. The test also checks that automatic bias clears when hiding the HUD, selecting reduced motion and finishing the action.

[Chrome at 540 × 960](portrait.webp) shows the approach, arrival, reaching pose and release. These checks use keyboard input at portrait dimensions. They do not certify touch controls on a physical tablet. The checks cover the two subjects, not every nearby detail. The moths can cross a caption or leave the frame and a temporary notice can overlap the planter in portrait.

## Replay on a Mac

From the branch root, export once. The driver creates a separate save in client/tmp, earns the visit with game commands, opens the actual puzzle and uses its guide. The native run takes the orbit samples. Use a fresh directory for each export port. The first comparisons used ports 20276 and 20277 with a copy of the same earned starter save.

~~~sh
FIELD_PORT=20278 scripts/expedition.command build
node client/e2e/expedition-work-camera.mjs 20278 --native
node client/e2e/expedition-work-camera.mjs 20278 --native --tall
node client/e2e/expedition-work-camera.mjs 20278
node client/e2e/expedition-work-camera.mjs 20278 --tall
game=client/tmp/expedition-20278/game
godot --headless --path "$game" --script "$PWD/scripts/field_inspection_test.gd"
godot --headless --path "$game" --script "$PWD/scripts/field_labor_test.gd"
(cd client && npx prettier --check e2e/expedition-work-camera.mjs && npm test -- --maxWorkers=2 && npm run build)
~~~

Inspection and gesture checks covered all nine heroes. The labor test originally searched the staging directory for shared/field_roster.json. It now resolves that file from its own script location and passed 3,569 checks. The separate client suite passed 880 tests. Its production build still warns about bundle size.

## The camp garden

[Default and close views](garden.webp) show another party planting, watering and harvesting a Russet apple. Both runs saved and reloaded before harvest. Companions and the leader's cloak still overlap the garden from this angle. Keep party occlusion open.

~~~sh
node client/e2e/expedition-party.mjs 20278 --garden --headless
node client/e2e/expedition-party.mjs 20278 --garden --close --headless
~~~
