# Loot and first field delivery

The upper row shows a real fight in Chrome, the named shortcut after the
kill, inspection and pickup. The lower row shows a two-drop fixture, one
remaining item after taking gold, and disabling auto-loot after restart.
The server granted XP on death and held the six gold until pickup.
The shortcut uses the same near-first selection as Y, stays hidden in
combat and disappears beyond 12 world units. The server still checks
reach and line of sight. Auto-loot remains opt-in and includes ranged kills.

![Browser loot](loot.webp)

The top row shows rejection of a correct-length archive with an incorrect
hash, successful retry and reload using the cached file. The bottom row
shows a partial pickup, a saved pouch and the original item after restart.

![Archive and loot recovery](recovery.webp)

## Export measurements

Local Chrome and Godot 4.7.2. Baseline 5e33e704 above, revised export below.
These byte counts exclude the separate engine, scripts, sound archives,
homelands and other optional downloads. The shared field is a one-time
download per archive version when the browser retains the cache.

| Component | Before, bytes | Revised, bytes |
| --- | ---: | ---: |
| Browser PCK, Brotli | 25,040,310 | 16,400,346 |
| Shared field ZIP | included | 5,487,919 |
| Combined | 25,040,310 | 21,888,265 |
| Eight optional hero archives | 10,984,274 | 8,775,124 |
| Mac PCK | 75,508,116 | 58,804,612 |

![Chrome creator, class, start and resume](creation.webp)

One fresh Chrome profile per run. Creator / field / resume in milliseconds
went from 5517 / 5118 / 6856 to 5382 / 4740 / 7662. The intermediate
double-compressed field took 5843 ms. Resume was slower in the final run,
which overlapped other QA. These single samples do not establish a speedup.
Mobile cold transfer and sustained memory use remain open.

![Native creator, combat, loot, bag and village](mac.webp)

Both release scene checks passed. Web loaded 37 scenes with 1,218 surfaces
and Mac loaded 42 with 1,640. Two old prototype characters were excluded.
The terrain retained 64 tiles and 201,600 triangles. Archive validation
compared 28 field entries and eight rigs byte for byte, then checked
11 landscape archives. Native settlement checks covered 18 scenes.

## Reproduce in disposable staging directories

```sh
python3 scripts/expedition_scenes_test.py
(cd server && go test ./cmd/mill_preview -run Loot -count=1)
(cd client && npm test && npm run build)
FIELD_PORT=20116 scripts/expedition.command build
bash scripts/expedition_browser.sh 20116
FIELD_PORT=20117 scripts/expedition.command app
mac="$PWD/client/tmp/expedition-20117/Kithlands.app"
codesign --verify --deep --strict "$mac"
FIELD_FOUNDER=1 FIELD_PROOF="$(mktemp -d)/native" "$mac/Contents/MacOS/Kithlands"
stage="$PWD/client/tmp/expedition-20116"
for test in scripts/field_loot*gd; do
  godot --headless --path "$stage/game" --script "$PWD/$test"
done
godot --headless --path "$stage/game" --script "$PWD/scripts/world_pack_test.gd" -- "$stage/web/packs"
godot --headless --main-pack "$stage/web/index.pck" --script "$PWD/scripts/field_scene_test.gd" -- "$stage/web/packs"
godot --headless --main-pack "$mac/Contents/Resources/KithlandsRenderer.pck" --script "$PWD/scripts/field_scene_test.gd"
node client/e2e/expedition-headwear.mjs 20116 --draft
node client/e2e/expedition-headwear.mjs 20116 --draft --retry-field
node client/e2e/expedition-loot.mjs 20116
node client/e2e/expedition-loot.mjs 20116 --battle --prompt
node client/e2e/expedition-loot.mjs 20116 --battle --return
```
