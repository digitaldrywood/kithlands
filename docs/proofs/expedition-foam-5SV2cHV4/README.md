# Current at the Old Mill

[Watch the wheel](wake.mp4) in a 3.2 second fixed-step Metal capture. The bottom travels downstream. The water rises about ten centimetres just ahead of the axle, so the paddles enter the water even in a trough. The wheel drives both its reflection and a broken foam crest every 1/24 turn. The rising blades shed soft droplets. The spray is a continuous emitter. There is no fluid simulation.

[Metal](metal.webp) and [Chrome](web.webp) show 9ad4ce80 on top and the new water below. [Play distance](play.webp) shows the previous view on the left, revised on the right, Metal above Chrome. Lighting, spray and water keep moving during these comparisons. [Chrome with the party and HUD](hud.webp) shows the Mill Bat drop, loot window and collection after reload on the regular export.

## Measurements

[Frame intervals and draw counts](frames.csv) cover one 1.25 s window per view after 22 settling frames on the M1 Max at 1280 × 720. The native Metal cap was 60 FPS. Chrome used WebGL 2. These short stationary views exclude the party and HUD. They do not establish campaign or Android performance. The river uses its existing geometry and texture samples. Droplets use one generated 16 × 16 radial texture.

For a matched capture in a private stage, pause field polling after loading camp, hide actors, markers, HUD and sky overlay and keep advancing the wheel. Camera targets and offsets in world units follow.

| View | Target | Offset |
| --- | --- | --- |
| Low | 0.18, 0.14, −4 | −3, 1.48, 0.8 |
| Wheel | 0.22, −0.22, −2.9 | −1.85, 2.75, 2.1 |
| Play | 0, 0, −2.5 | −4.4, 8.25, 11.65 |

Use a fresh server and browser profile per export. Reusing both showed the previous spray and that sample was discarded. Use game.shutdown for native captures. Calling quit directly in the capture script left synchronized audio resources alive at exit. The repeated native profile with normal shutdown exited cleanly.

## Regression checks

Use a disposable save and an init frame from its local field server.

~~~sh
FIELD_PORT=20183 scripts/expedition.command build
stage=client/tmp/expedition-20183
out=$(mktemp -d "$PWD/client/tmp/water-XXXXXXXX")
"$stage/field" -field -shared "$PWD/shared" -save "$out/test.json" -port 20181 &
pid=$!
curl --retry 5 --retry-connrefused -fsS -d '{"init":true}' http://127.0.0.1:20181/step >"$out/frame.json"
kill "$pid"
godot --headless --path "$stage/game" --script "$PWD/scripts/field_water_test.gd" -- "$out/frame.json"
node client/e2e/expedition-loot.mjs 20183 --battle --return --prompt
(cd client && npm test -- --maxWorkers=2 && npm run build)
~~~

The water test checks the imported hub position, downstream motion, reflection axis, 24-blade phase and pause at 30, 60 and 120 Hz for 14 seconds each. It also checks regional water and return to camp. The client passed 880 tests and built with the existing chunk size warning.
