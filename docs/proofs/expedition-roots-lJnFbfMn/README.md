# Hollow chests and gatherable shadows

The diver's chest uses blue-green boards, a folded shell and a pearl.
The orchard chest uses reddish wood, copper and a cut ember surrounded
by dark spires. The seven other hollows share a brass medallion design.
All use a single surface with an arched lid, beveled slats, riveted
bands, side handles and a recessed keyhole. After the first review the
blue-green boards got an explicit timber finish. Otherwise the regional
shader interpreted their color as cracked ceramic.

The hero is hidden for these close views. The two local gathering models
are grouped around the actual cache in the detached renderer to compare
their shadows under identical lighting. The HUD still belongs to the
hero. Collection sites, available actions, loot and saves are unchanged.
Particles and light patterns continue moving between captures.

| 1280 × 720 | Before | After |
| --- | --- | --- |
| mac fenn | ![Before](mac-base-fenn.webp) | ![After](mac-final-fenn.webp) |
| mac rook | ![Before](mac-base-rook.webp) | ![After](mac-final-rook.webp) |
| mac fenn-clean | ![Before](mac-base-fenn-clean.webp) | ![After](mac-final-fenn-clean.webp) |
| mac rook-clean | ![Before](mac-base-rook-clean.webp) | ![After](mac-final-rook-clean.webp) |
| web fenn | ![Before](web-base-fenn.webp) | ![After](web-final-fenn.webp) |
| web rook | ![Before](web-base-rook.webp) | ![After](web-final-rook.webp) |
| web fenn-clean | ![Before](web-base-fenn-clean.webp) | ![After](web-final-fenn-clean.webp) |
| web rook-clean | ![Before](web-base-rook-clean.webp) | ![After](web-final-rook-clean.webp) |

## Cost and coverage

- Each visible item adds one draw. Three props took the native HUD-on
  counts from 215 to 218 in Glasshouse and 199 to 202 in Ashfall. The
  p95 frame intervals changed from 17.05 to 17.13 ms and 17.11 to 17.03 ms
  respectively. Chrome p95 callbacks changed from 9.8 to 9.9 ms and 9.9 to
  10.1 ms. These are short held views, not estimates of combat performance.
- The Brotli-compressed browser pack went from 24,963,098 to 24,973,084
  bytes. A mask is 40 × 40 one-channel pixels plus mipmaps generated on
  demand. Three native runs generating all 12 specimen masks took 21.7,
  25.5 and 22.3 ms. An intermediate 14 ms version skipped edge samples
  needed for the slats. Repeated instances reuse the texture.
- The terrain test covered all 27 hollow props including shelf heights,
  visual range, hide and reappear, release on unload and chest dimensions.
  It also sampled 291,741 floor and slope positions. These are renderer
  checks. Separate Go tests exercise hollow rewards, branches and farming.
- Raised planting beds and abrupt ledges still need individual treatment.
  The mask responds to the authored slope, not arbitrary raised decor.
  Android hardware was not tested.

## Reproduction

For the baseline use the same capture scripts on 67858dde. Use a fresh
directory for each pair of captures and stop the profile server between
exports. Run the init request only on a disposable QA server.

```sh
d=$(mktemp -d "$PWD/client/tmp/roots-XXXXXXXX")
FIELD_HOLLOW=1 FIELD_PROFILE=1 FIELD_BENCHMARK=1 FIELD_PORT=19941 PROFILE_OUT="$d/final" scripts/expedition.command mac --resolution 1280x720 --max-fps 60
FIELD_HOLLOW=1 FIELD_PROFILE=1 FIELD_BENCHMARK=1 FIELD_PORT=19942 scripts/expedition.command web
# In a separate terminal
FIELD_HOLLOW=1 node client/e2e/expedition-benchmark.mjs 19942
client/tmp/expedition-19941/field -field -shared "$PWD/shared" -port 19943 -save "$d/qa.json"
# In another terminal with the same $d
curl -fsS -d '{"init":true}' http://127.0.0.1:19943/step >"$d/frame"
godot --headless --path client/tmp/expedition-19941/game --script "$PWD/scripts/field_terrain_test.gd" -- "$d/frame"
(cd server/cmd/mill_preview && go test . -run 'Hollow|Croft|Cache|Byway|Branch' -count=1)
(cd client && npm test && npm run build && ./node_modules/.bin/prettier --check e2e/expedition-benchmark.mjs)
# After stopping the init server
FIELD_PORT=19943 scripts/expedition.command build
bash scripts/expedition_browser.sh 19943
FIELD_PORT=19944 scripts/expedition.command app
codesign --verify --strict --deep client/tmp/expedition-19944/Kithlands.app
node client/e2e/expedition-landmarks.mjs 19943 --battle
FIELD_FOUNDER=1 FIELD_PROOF="$d/mac" client/tmp/expedition-19944/Kithlands.app/Contents/MacOS/Kithlands
```

The first Chrome run after the change overlapped release builds. Its first
frame took 10.92 seconds, compared with 7.23 seconds in the baseline.
A second isolated run without concurrent builds took 7.23 seconds.
Glasshouse loaded in 2.23 seconds in the repeat versus 2.19 before.
See [the repeat log](web-repeat.txt). These timings include initialization
and vary with load.

The packaged Mac build passed local signature verification and the
14-screen founder tour. The two live Chrome encounters reached warning,
impact and recovery with the native Fenn and Rook wildlife. The client
suite passed 880 tests. The server tests above passed against disposable
state. The regional chest close-ups are staged, not a recording of
looting in those encounters.
