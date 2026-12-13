# A fallen enemy keeps its loot

After a witnessed defeat the creature stays on the ground with a pulse
of gold along its outline. The sparks follow its chest. Taking only gold
leaves the body visible. Taking the last item releases it. When the
enemy respawns, the player returns from outside visual range, or a save
reopens, a leather pouch marks whatever remains.

## Live fights

The first row is the previous Mac build at 9ed4719b. The second is the
updated Mac build and the last is Chrome. The columns show a Mill Bat
and a Moss Jelly after 860 ms. Both tests collected each drop via the
server and checked that the actor and marker cleared.

![Two encounters before and after](compare.webp)

The columns below show 0%, 39%, 62% and 84% of the old animation duration.
Mac comes first, then Chrome. At 70% the pose holds and the outline lights
up. With Auto-loot the release continues without waiting. Glints appear
on the first defeated snapshot so a player can tap immediately.

![From the lethal hit to the resting pose](land.webp)

These use different patrol phases in real fights and a paused camera
to inspect each motion. Chrome still has darker shadows on the wing.
The angled ground study below includes all ten families. An initial
pass buried some glints in the larger creatures. Their height now comes
from the transformed torso bounds at rest.

![All ten resting poses with loot in the Mac studio](raised.webp)

## Tap, collect a row and resume

The Chrome party took six gold from the Mill Bat and closed the panel.
After F8 and restarting the Go process the pouch held the same rare
Stonecut edge of the Kingfisher. The test compared the entire remaining
item record and checked the original gold total plus six. Y reopened the
pile and Loot all collected the gear. Tall companions can obscure the
body in a tight group. Y also works in that case.

![Touch, partial collection, restart, inspection and final pickup](return.webp)

The packaged Mac hunter used Y. Its gear prompt showed the same longbow.
Long names can be truncated in the narrow panel.

![Native fight and pickup](native.webp)
![Guide in the touch browser](guide.webp)

## How it works

Go gives the defeated enemy the unique ID of that particular drop.
Only unclaimed items and currency keep the association alive. An older
save with an unlinked pile still works. A second kill of the same enemy
gets a new ID. Contract replacements and restored patrols cannot claim
each other's drops. Godot handles presentation and input. The body and
pouch use the same server orders. The glints reuse a single mesh and
the rim uses the existing skin shader. A resting pose skips joint updates.

## Repeat locally

Use fresh ports. Wait for the native study to finish before starting
Chrome so the native window can draw every frame. Run the Web server
and its capture command in separate terminals. The launcher creates
isolated QA saves. The distribution script refuses both types of QA tour.

```sh
d=$(mktemp -d)
FIELD_DEATH=1 FIELD_PORT=20070 PROFILE_OUT="$d/final" scripts/expedition.command mac --resolution 1280x720 --max-fps 60 --audio-driver Dummy
FIELD_DEATH=1 FIELD_PORT=20071 scripts/expedition.command web
FIELD_DEATH=1 node client/e2e/expedition-benchmark.mjs 20071
FIELD_PORT=20072 scripts/expedition.command build
(cd server && go build -o ../client/tmp/expedition-20072/field ./cmd/mill_preview)
pkg=$(bash scripts/expedition_browser.sh 20072)
node client/e2e/expedition-loot.mjs "$(basename "$pkg")" --battle --return
node client/e2e/expedition-loot.mjs 20072 --return
stage=client/tmp/expedition-20072/game
for check in loot_pose landing bank creature_contact reactions journal; do
  godot --headless --path "$stage" --script "$PWD/scripts/field_${check}_test.gd"
done
STUDIO_LOOT=1 STUDIO_GRADE=0.18778 STUDIO_OUT="$d/raised" godot --path client/tmp/expedition-20070/game --rendering-method forward_plus --rendering-driver metal --resolution 640x640 --script "$PWD/art/creature_studies.gd"
FIELD_PORT=20073 scripts/expedition.command app
app=client/tmp/expedition-20073/Kithlands.app
codesign --verify --deep --strict "$app"
FIELD_FOUNDER=1 FIELD_PROOF="$d/mac" "$app/Contents/MacOS/Kithlands"
(cd server && go test ./cmd/mill_preview -run 'TestLoot|TestHuntContractChampion|TestFieldContracts' -count=1)
GOMAXPROCS=3 GOFLAGS="-timeout=30m" make test
make balance-sim
(cd client && npm test && npm run build && npx prettier --check e2e/expedition-{loot,benchmark}.mjs)
```

Godot 4.7.2 on Apple M1 Max, native Metal and Chrome WebGL via ANGLE.
Touch here means emulated touch. Physical Android validation remains open.
