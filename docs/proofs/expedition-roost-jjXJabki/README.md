# High Pines and Splitstone Pass · December 13

Each board shows the old scene on the left and the revision on the right. The top row keeps the HUD and default lens at the chest. The bottom row isolates the landmark. The detail camera follows the relocated nest.

| Cache | Mac Metal | Chrome WebGL 2 |
| --- | --- | --- |
| High courier’s trunk | [Roost](kest-mac.webp) | [Roost](kest-chrome.webp) |
| Survey crew’s strongbox | [Lift](brin-mac.webp) | [Lift](brin-chrome.webp) |

Kest’s clutch has three tilted, tapered shells. Their lower halves darken where they meet the woven branches. The shelf has moss, roots and small leafy shoots. The first revision left the eggs behind the top HUD. Shifting the roost west brought them into view at the chest. On approach from farther south the screen edge still clips the crown.

Brin’s winch has a worn toothed rim, a cable over a pulley and four stays holding a load of blue ore. The first skip overlapped a walkable rectangle. The frame now sits 0.74 units farther back. The route test also caught foliage below the sloped ground at Kest, so the lowest roots no longer sprout leaves.

## Checks

The isolated profile used the exported world, a disconnected snapshot with Alden, and the original cache and resource positions. For each homeland the leader was placed 0.9 units west and 1.38 south of the cache mesh. The default camera used lens 1 with tilt and orbit zero. The detail view hid the leader, HUD and sky layer. Both platforms ran at 1280 × 720. These staged views check rendering and framing. The separate movement run uses actual new Kest and Brin characters at their starts.

The final terrain check cleared 5,371 triangles at the roost and 2,114 at the lift. It also inspected 291,741 floor and slope positions in nine homelands. Each landmark still uses one mesh surface. No saved state or reward tables changed.

Chrome rendered the shaded shelf darker than Metal. These short samples are visual comparisons on an M1 Max. Physical Android testing and a full walk from each village to its cache remain open.

Commands used from the Expedition worktree with disposable exports under client/tmp/cave-jjXJabki and the movement fixture copied from client/e2e/expedition-turn.mjs with Kest/chain and Brin/ward.

```sh
d=$PWD/client/tmp/cave-jjXJabki
godot --headless --path "$d/game" --script "$PWD/scripts/field_terrain_test.gd" -- "$d/frame.json"
(cd "$d" && bash bench before 20198)
(cd "$d" && bash bench west 20202)
(cd client && npm test -- --maxWorkers=2 && npm run build)
FIELD_PORT=20203 scripts/expedition.command build
node client/tmp/cave-jjXJabki.mjs 20203 --analog
```

The local bench wrapper exported Godot Web, launched a private field server, ran Godot with Metal at 60 fps and captured Chrome with Playwright. The wrapper and browser profiles are temporary. The boards above preserve the inspected views.
