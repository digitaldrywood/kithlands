# Uneven movement updates and field pickups

[Watch the Metal replay](compare.mp4) at half speed. The previous run is on the left and the revised run is on the right. The camera travels at 4.6 m/s for two seconds and then stops. Alden gets a new position every four then eight frames at 60 Hz. [Matched frames](steps.webp) show the old run above the new one. [Dodge frames](dodge.webp) show the weight transfer and recovery. Sideways foot targets now land just inside the limits used to keep a foot planted.

[Replay results](timing.csv) compare d8519ba3 and this change. In 72 of 120 cases the previous interpolation failed the motion checks. All 120 passed after smoothing speed over up to six straight segments. For the run above, 70 of 420 measured frames fell below 5% of intended speed before the change and zero did afterward. Relative RMS speed error fell from 50.43% to 3.45%. These are scripted motion measurements over seconds 2–9, independent of hardware frame rate. Gaps use units of 1/30 second. The arrival model keeps distance per packet constant. The server model varies distance with the preceding interval.

The renderer only moves toward a confirmed point. The extra margin for uneven arrivals can delay a visible stop. The replay checks settling within 210 ms of the last changed target on uneven routes and 320 ms on fixed routes including the 300 ms case. Long network outages and physical Android devices remain untested.

[Chrome movement](web.webp) shows Alden and Fenn walking or swimming, turning diagonally, accelerating and stopping. [Chrome loot](loot.webp) shows the Mill Bat, inspection, taking just the gold, returning after server restart, inspecting the remaining item and collecting it. [Emulated touch](auto.webp) shows cycling between drops and automatic pickup. The saved setting was disabled again from the satchel after restart. The full-bag check runs separately in Go.

## Reproduce

~~~sh
FIELD_PORT=20179 scripts/expedition.command build
game=client/tmp/expedition-20179/game
for test in cadence pivot stride motion outfit_motion evasion support swim knockdown loot_select loot_order loot_window loot_pose; do
  godot --headless --path "$game" --script "$PWD/scripts/field_${test}_test.gd"
done
out=$(mktemp -d "$PWD/client/tmp/tempo-XXXXXXXX")
STUDIO_TIMING=1 STUDIO_TAKE=alden STUDIO_OUT="$out/run" godot --path "$game" --script "$PWD/scripts/field_pivot_test.gd" --rendering-method forward_plus --rendering-driver metal
STUDIO_OUT="$out/dodge" godot --path "$game" --script "$PWD/scripts/field_evasion_test.gd" --rendering-method forward_plus --rendering-driver metal
node client/e2e/expedition-turn.mjs 20179 --walk
node client/e2e/expedition-loot.mjs 20179 --battle --return --prompt
node client/e2e/expedition-loot.mjs 20179 --cycle --click
(cd server && go test ./cmd/mill_preview -run 'Test(Loot|Hunt|Tempest)' -count=1)
(cd client && npm test -- --maxWorkers=2 && npm run build)
~~~

For the previous run, copy the staged game to a separate scratch directory and replace only field_stride.gd and field_skeleton.gd there with their d8519ba3 versions. Use the same current test scripts for both runs.
