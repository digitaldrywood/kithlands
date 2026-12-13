# Mill Warden starter shoulders

The blue cloth covering the mail sleeve was the separate career fitting.
The revised cap uses forged steel, silver ribs, a blue center and brass trim.
It keeps the same mesh profile and the GLB remains 1,300,612 bytes.
The change applies to the Mill Warden starter fitting. Equipping shoulder
gear still replaces it. The headless test cycled all 27 outfits.

![Alden in mail, leather and cloth at level one](classes.webp)

Each pair shows the previous build above the new one, first in Glasshouse
Hollow and then Ashfall Orchard. Look at the shoulder facing the sky.
The shaded side still loses some detail in the reef view, especially in Chrome.

![Mac before and after](mac.webp)
![Chrome before and after](chrome.webp)

## Loot in the updated build

In Chrome, the bat left a glowing pouch with six gold and a Stonecut edge
of the Heron. XP advanced on defeat. Gold stayed at zero until pickup.
The last frame shows the six gold and equipment prompt after Loot all.

![Fight, drop, inspection and pickup](fight.webp)

The native tour previewed the Warden, then played a hunter. The Pinewatch
longbow shown in the pouch matches the equipment prompt after pickup.

![Mac creation, combat, pouch and collection](native.webp)

## Reproduction

Use the setup in the root README and fresh local ports. The benchmark
baseline is 1e724d00. Run the Chrome benchmark while the profile server
is listening in a separate terminal. The browser tests use disposable saves.

```sh
python3 scripts/rebuild_field_art.py --only career_mantles
FIELD_ORBIT=1 FIELD_PROFILE=1 FIELD_BENCHMARK=1 FIELD_PORT=20065 PROFILE_OUT="$PWD/client/tmp/test-warden" scripts/expedition.command mac --resolution 1280x720 --max-fps 60
godot --headless --path client/tmp/expedition-20065/game --script "$PWD/scripts/field_mantle_test.gd"
FIELD_ORBIT=1 FIELD_PROFILE=1 FIELD_BENCHMARK=1 FIELD_PORT=20066 scripts/expedition.command web
FIELD_ORBIT=1 node client/e2e/expedition-benchmark.mjs 20066
FIELD_PORT=20063 scripts/expedition.command build
(cd server && go build -o ../client/tmp/expedition-20063/field ./cmd/mill_preview)
node client/e2e/expedition-headwear.mjs 20063 --homelands
node client/e2e/expedition-loot.mjs 20063 --battle
node client/e2e/expedition-loot.mjs 20063 --return
(cd server && go test ./cmd/mill_preview -run Loot -count=1)
(cd client && npm test && npm run build)
FIELD_PORT=20064 scripts/expedition.command app
app=client/tmp/expedition-20064/Kithlands.app
codesign --verify --deep --strict "$app"
FIELD_FOUNDER=1 FIELD_PROOF="$(mktemp -d)/mac" "$app/Contents/MacOS/Kithlands"
```
