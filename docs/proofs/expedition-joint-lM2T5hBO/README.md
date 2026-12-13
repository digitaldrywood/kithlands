# Finding the last item

At field zoom the amber rim covers a wider band of the fallen creature. Six stars drift farther apart and grow with camera distance. Both effects use existing materials and meshes. The server still determines what remains. At close range the original rim and star sizes apply.

## Chrome on Mac

Tap the [glowing body](drop.webp) to [inspect it](panel.webp). Taking only the six gold and closing the panel [leaves a glow](partial.webp). After a server restart the [pouch](pouch.webp) holds the [same item](returned.webp). [Loot all](cleared.webp) clears it. A separate two-drop test enabled auto-loot in portrait mode, restarted the server and disabled it in the satchel. Both used disposable saves.

## Local Mac app

The new founder's first fight produced [a glow at the bridge](mac-reward.webp), [a two-row inventory](mac-inspect-loot.webp) and [a clear path after pickup](mac-collected.webp). The Mac run used Y and Loot all. Partial pickup and restart were tested in Chrome.

## Hero close-ups

[Before above, after below](palms.webp) shows Fenn, Alden and Oren. A continuous hollow palm replaces the intersecting pads. Fenn's three webs follow adjacent fingers through grip, rest and release. [All nine founders](nine.webp) show relaxed hands above casting hands. These are native studio views with fixed lighting. At normal gameplay distance this detail is small. The checks cover the existing grips and poses. Wrist articulation and feet remain separate work.

## Reproduction

Run from the expedition checkout with Godot, Blender and the client dependencies installed. Keep the shared roster next to the test project for the headless scripts.

```sh
python3 scripts/rebuild_field_art.py --only forge_heroes --only forge_kin
STUDIO_OUT="$(mktemp -d)" godot --path godot --resolution 640x640 --script "$PWD/art/expression_studies.gd"
(cd server && go test ./cmd/mill_preview -run 'Loot|Drop' -count=1)
(cd client && npm test -- --maxWorkers=2 && npm run build)
FIELD_PORT=20151 scripts/expedition.command build
ln -s "$PWD/shared" client/tmp/expedition-20151/shared
for test in loot_pose loot_order loot_select loot_window limb inspection volley support outfit_motion motion_storage stride swim; do
  godot --headless --path client/tmp/expedition-20151/game --script "$PWD/scripts/field_${test}_test.gd"
done
godot --headless --path client/tmp/expedition-20151/game --script "$PWD/art/check_expressions.gd"
node client/e2e/expedition-loot.mjs 20151 --battle --return
node client/e2e/expedition-loot.mjs 20151
FIELD_PORT=20153 scripts/expedition.command app
codesign --verify --deep --strict client/tmp/expedition-20153/Kithlands.app
FIELD_FOUNDER=1 FIELD_PROOF="$(mktemp -d)/release" client/tmp/expedition-20153/Kithlands.app/Contents/MacOS/Kithlands
bash scripts/expedition_browser.sh 20151
```

Nine identical GLBs on repeat. The 36 head variants passed the rig check. All ten enemy families retained their marker with either gold or gear left. The first support test lacked its shared roster in the temporary export. It passed with the shared directory linked. The client suite passed 880 tests. Vite still warns about large chunks.
