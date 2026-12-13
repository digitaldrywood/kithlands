# Fighting at range and entering the world

User request on `codex/old-mill-3d` following c2dd5c6b. No issue number.

## Try two fights

In **Range drill.command**, leave Alden where he starts. The Copper Thief
and the hunter trade shots across 5.4 metres. Move behind cover or run out
of range. Press **F8** or tap **Drill**, then **Retry fight** to reset.
The server uses the practice save in memory. [See both shots](range.webp) and [check each side’s reach](drill.webp).

In **Class drill.command**, switch from the tank to either companion using
F1–F3 or portraits. The former leader returns to automatic control.
[Portrait handoffs](party.webp) show the hybrid trio. The Go regression
uses a separate open arena to place a second wolf on the exact spot of
a healer and then a ranged striker. Both move out of reach while keeping
the selected foe and a healing line to the tank. When the wolf returns home,
they can reuse the old position. The preferred buffer is 0.55 m beyond melee
reach. In a confined space with no safe firing spot, they keep a clear shot
and a line to the front. Two more regression tests cover the limits of
this behavior. A second patrol, defeated wolf or ranged opponent leaves
the original formation intact. A synthetic grid of 64 engaged wolves
covers all possible slots and verifies that the party holds formation
instead of shuffling between equally exposed spots. The controlled hero
is yours to move.

## When the field opens

[Chrome on a throttled connection](recovery.webp) shows one bar across
concurrent transfers, a rejected field, the opening story and a restored
save. The test serves a corrupt but correctly sized immutable HTTP 200.
After a second, fresh response the browser creates exactly one hero and
reuses the verified field on reload. A separate interrupted homeland test
restored Fenn in Glasshouse Hollow. [Matched combat frames](benchmarks.webp)
show Mac on the left and Chrome on the right, Glasshouse Hollow above
Ashfall Orchard. These are HUD-on checks. The matched captures and party shots use
web slot 20334. Slot 20337 adds the practice menu readout and supplies
the final range, retry and byte checks. The native app uses slot 20336.
The two practice launchers are browser-only.

| Bytes on disk | Earlier export | This export |
| --- | ---: | ---: |
| Browser JS, Brotli | 64,824 | 64,438 |
| Browser WASM, Brotli | 8,066,602 | 6,902,599 |
| Browser core PCK, Brotli | 14,454,208 | 10,358,575 |
| Combined before field | 22,585,634 | 17,325,612 |
| Shared field ZIP | 8,194,279 | 12,423,543 |
| Combined including field | 30,779,913 | 29,749,155 |
| Mac PCK | 60,182,124 | 57,919,996 |

These totals exclude HTML, optional music, hero rigs and individual maps.
The shared field now carries mill, camp, herbs, five terrain textures and
eight ambient recordings. This shifts some waiting to the first journey.
Changing the compression of the engine saves bytes even after entering
the world. Check the digest-keyed engine cache by decoding it before reuse.
An isolated cold, warm and deliberately damaged cache round-tripped.
The Mac export verifies lossless scene recompression before packaging.
The app is signed locally for this Mac. Android hardware timings remain open.

## Reproduce

Use unused build slots. The drills use disposable saves. The tests print
their own unique screenshot directories under client/tmp.

```sh
(cd server/cmd/mill_preview && go test . -run 'Test(EnemyBasicReach|EnemyShotRequiresSight|Ranged|Frontline|CombatPosition|MobileFiringLane|Backline)' -count=1)
make test
make balance-sim
python3 scripts/expedition_assets.py
godot --headless --path godot --script "$PWD/scripts/field_pack_barrier_test.gd"
godot --headless --path godot --script "$PWD/scripts/field_road_rigs_test.gd"
FIELD_PORT=20337 scripts/expedition.command build
bash scripts/expedition_browser.sh 20337
FIELD_PORT=20336 scripts/expedition.command app
app="$PWD/client/tmp/expedition-20336/Kithlands.app"
codesign --verify --deep --strict "$app"
web="$PWD/client/tmp/expedition-20337/web"
for target in "$web/index.pck" "$app/Contents/Resources/KithlandsRenderer.pck"; do
  for suite in entry scene; do
    godot --headless --main-pack "$target" --script "$PWD/scripts/field_${suite}_test.gd" -- "$web/packs"
  done
done
proof=$(mktemp -d "$PWD/client/tmp/pairs-XXXXXXXX")
for hero in fenn rook; do
  FIELD_FOUNDER=1 FIELD_RUPTURE="$hero" FIELD_PROOF="$proof/$hero" "$app/Contents/MacOS/Kithlands"
done
node client/e2e/expedition-landmarks.mjs 20337 --battle
node client/e2e/expedition-party-battle.mjs 20337 --lane --headless
node client/e2e/expedition-party-battle.mjs 20337 --lane --headless --touch
node client/e2e/expedition-party-battle.mjs 20337 --hybrids --headless --touch
node client/e2e/expedition-arrival.mjs 20337
node client/e2e/expedition-pack-retry.mjs 20337
node client/e2e/expedition-return.mjs 20337 fenn --retry
node client/e2e/expedition-headwear.mjs 20337 --draft --retry-field
(cd client && npm test -- --maxWorkers=2 && npm run build)
```
