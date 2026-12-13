# The thorn collar

[Mac Metal above, Chrome below](party.webp). From left to right, Briar Circle weaves two green vines, Wildfire twists the branches around a burning seam and Snap of Winter bends the thorns over a row of ice facets. Both runs started with the same Amber Court fixture. Rowan stayed under player control with Kest and Oren on Auto. The browser run used Bulwark. The Mac run let the party fight after engagement. Their health and exact timing differ.

[Watch the warning, release and clear frames](court.webp). Each row follows a different spell in the same browser fight. The red circle is the time to move. The thorns appear **after** the hit resolves and fade in 0.62 seconds. They deal no extra damage. [Daze stops the release](counter.webp), including [on a portrait touchscreen in Chrome](touch.webp). No physical tablet was used.

[Wildfire before and after the wall fix](wall.webp). The original version projected a ring onto empty space beyond the den wall. The server supplies the size of the isolated room. Both the warning and the release clip to that floor. This keeps the available space honest without changing the server's calculations.

[Movement and reduced motion on a slope](motion.webp). The red disc belongs to another cast. The lower row holds the thorns at a low, stationary pose while their opacity falls. All three phases use one shared 3,280-triangle mesh with independent shader state per cast. No new image or audio files ship in the game. The existing briar, fracture and rime samples play at the impact point.

## How it works

1. In `shared/field_combat.json`, the hound has a default release and two phase overrides. Go resolves the name of the cast the player saw. If Vesper crosses a health threshold during the warning, the old spell finishes as announced.
2. A successful interrupt ends the cast before release. If everyone moves out, the cast still lands at the marked location. The ordinary level-seven encounter has no aftershock. A separate Go fixture raises the encounter level to exercise the follow-up at a different center.
3. In `godot/briar.gd`, fourteen curved stems each carry three spurs. The radius comes from the expired warning. Heights stay in metres. A band of triangles under the stems carries the ground pattern. `godot/briar.gdshader` changes its pattern and the way the spurs move. Godot warms this program in the existing combat viewport.

## Reproduction

```sh
make validate-data
make balance-sim
make test
(cd server && go vet ./cmd/mill_preview && go test ./cmd/mill_preview -run '^(TestVesperRelease|TestReckoningRelease|TestCourtFight)$' -count=2)
(cd client && npx prettier --check e2e/expedition-party-battle.mjs && npm test -- --maxWorkers=2 && npm run build)
FIELD_PORT=20301 scripts/expedition.command build
node client/e2e/expedition-party-battle.mjs 20301 --court --headless --briar
node client/e2e/expedition-party-battle.mjs 20301 --court --headless --briar --counter
node client/e2e/expedition-party-battle.mjs 20301 --court --headless --briar --tall --counter
out="$PWD/client/tmp/expedition-20301"
for test in rupture bank heartwood cast_impact; do
  godot --headless --path "$out/game" --script "$PWD/scripts/field_${test}_test.gd"
done
proof=$(mktemp -d "$PWD/client/tmp/court-XXXXXXXX")
STUDIO_OUT="$proof" godot --path "$out/game" --resolution 960x540 --rendering-method forward_plus --rendering-driver metal --script "$PWD/scripts/field_rupture_test.gd"
(cd server/cmd/mill_preview && KITHLANDS_COURT_FIXTURE="$proof/court.json" go test . -run '^TestCourtFixture$' -count=1)
(
  "$out/field" -port 0 -report-port -field -create -shared "$PWD/shared" -save "$proof/court.json" >"$proof/port" &
  worker=$!
  trap 'kill "$worker" 2>/dev/null || true' EXIT
  until test -s "$proof/port"; do kill -0 "$worker" || exit 1; sleep .1; done
  FIELD_PORT=$(head -1 "$proof/port") STUDIO_OUT="$proof" godot --path "$out/game" --resolution 1280x720 --max-fps 60 --rendering-method forward_plus --rendering-driver metal --script "$PWD/scripts/field_briar_capture.gd"
)
```

The native battle and bank, heartwood and cast impact tests used the disposable 20299 stage with the final render scripts copied in. The final Chrome export and reduced-motion studio used 20301. The general balance simulator exercises the campaign rules. The targeted Vesper tests and browser fights verify this encounter.

The full Go suite, data validator, balance simulation, Go vet for the preview, 880 client tests, Prettier, Vite build and the listed playtests passed. Vite retained the existing chunk size advisory. The new server tests also passed with the race detector using `cd server && go test -race ./cmd/mill_preview -run '^(TestVesperRelease|TestReckoningRelease|TestCourtFight)$' -count=1`.
