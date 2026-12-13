# Shoreline occlusion · December 13

The land and liquid meshes cover the same grid. A triangle entirely beneath an opaque layer can be left out when the district loads. Its three corners must all be hidden by more than 6.5 cm. Mixed and shallow triangles keep both surfaces. Pool waves move up to 2.1 cm and the two lava waves sum to at most 5.3 cm. The bounds also include the 58 cm heat shimmer pass on lava. The shimmer mask vanishes over dry land.

This assumes the current above-ground camera, opaque surfaces and matching triangle splits. Revisit before adding underwater views to these districts, transparent water, greater displacement or destructible terrain. Glasshouse Hollow uses a separate seabed. The [camera cutaway study](../expedition-motion/OCCLUSION.md) explains why solid proxies for buildings remain disabled.

## Matched views

Each row has the previous version on the left and the new one on the right. From top to bottom the founders are Alden, Rook, Oren and Sol. The first view shows the field with normal controls. The second looks down at the shoreline with the HUD hidden. The world keeps animating between runs.

| Renderer | Play | Shore |
| --- | --- | --- |
| Mac Metal | [Plazas](proof-0.webp) | [Banks](proof-1.webp) |
| Chrome WebGL 2 | [Plazas](proof-web-0.webp) | [Banks](proof-web-1.webp) |

| Founder | Paired terrain triangles before | After | Whole scene primitives saved in Chrome, play / shore |
| --- | ---: | ---: | ---: |
| Alden | 56,672 | 32,110 | 8.0% / 7.9% |
| Rook | 56,672 | 32,147 | 14.4% / 16.8% |
| Oren | 56,672 | 32,305 | 9.4% / 17.6% |
| Sol | 56,672 | 32,434 | 15.6% / 24.3% |

[Measured windows](results.csv) compare f55f19c0 against the revised layouts on an M1 Max at 1280 × 720. Each 800 ms sample follows a 700 ms plaza settle or 350 ms camera settle. The diagnostic tour uses local rendering snapshots of the same camp party moved between homelands. Suffix 0 denotes play and 1 denotes shore. Rook draws molten rock again for refraction, so the total reduction exceeds the missing terrain triangles. Metal submitted 5.8% to 19.6% fewer primitives across these cameras. Both drivers remained close to their presentation limits. These brief samples do not establish faster loading, higher sustained FPS or tablet performance.

## Validation

The terrain test checks both layers against the complete grid and independently checks the tiled layout. It verifies 256 corner combinations within one millimetre of the thresholds. It still checks all 291,741 floor and slope positions across nine origins, including positions under water. The water test verifies the replacement molten shader after caldera setup and the heat shimmer bounds. The graphics tier test and 880 client tests passed. Vite built with the existing chunk warning.

For a fresh frame, use a temporary save and the local field server. The profile switch reproduces the same camera route that was used in the private comparison stage.

~~~sh
out=$(mktemp -d "$PWD/client/tmp/banks-XXXXXXXX")
FIELD_PORT=20190 scripts/expedition.command build
stage=client/tmp/expedition-20190
"$stage/field" -field -shared "$PWD/shared" -save "$out/temp.json" -port 20189 &
pid=$!
curl --retry 5 --retry-connrefused -fsS -d '{"init":true}' http://127.0.0.1:20189/step >"$out/frame.json"
kill "$pid"
for test in terrain water graphics; do
  godot --headless --path "$stage/game" --script "$PWD/scripts/field_${test}_test.gd" -- "$out/frame.json"
done
(cd client && npm test -- --maxWorkers=2 && npm run build)
node client/e2e/expedition-turn.mjs 20190 --analog
FIELD_PROFILE=1 FIELD_BANKS=1 PROFILE_OUT="$out/metal" FIELD_PORT=20189 scripts/expedition.command mac --resolution 1280x720 --max-fps 60
FIELD_PROFILE=1 FIELD_PORT=20188 scripts/expedition.command web
~~~

For the web profile, visit http://127.0.0.1:20188/?banks=1 in a fresh profile. Use an isolated browser and a separate server for each export.

[Emulated touch on the regular browser build](touch.webp) shows Alden and Rook at rest, in motion and stopped in their own starter areas. Both released movement with zero input and stopped within the test tolerance.
