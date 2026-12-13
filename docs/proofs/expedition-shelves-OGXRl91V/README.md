# One stack, many recipes

![River mint on Auto, picker, beside flax and back to Automatic](shelves.jpg)

In the workshop fixture, Alden learns Alchemy. The satchel automatically
groups his five river mint with Alchemy. Select mint, choose Weaving and
watch the stack move beside flax. The hero keeps Alchemy. The shelf
affects list order only. The server checks the ingredient against actual
recipes and stores one preference per material in this adventure.

[Full-size Weaving view](shelf-weaving.png) · [Portrait after reload](sort-reloaded.png)
· [Native app tour](mac-tour.jpg)

Chrome on Mac, 1280 × 720 and 840 × 1020. The first keyboard simulation
using End and Enter failed to select a row. The final browser run clicked
Weaving and later Automatic. A separate Go test consumed the stack, saved
and restored the adventure, replenished the material and verified the
preference and quantity. Invalid trade and item combinations were rejected.
The portrait window exercises layout only. No physical Android verification.

Reproduce from the checkout root with Godot and Chrome. Local captures
use client/tmp/party-orders-Ma4BUg and client/tmp/shelves-OGXRl91V.
The Mac tour verifies packaged startup and navigation. The interactive
shelf checks run on the web export.

```sh
FIELD_PORT=20000 scripts/expedition.command build
node client/e2e/expedition-party.mjs 20000 --workshop --headless
bash scripts/expedition_browser.sh 20000
FIELD_PORT=20001 scripts/expedition.command app
codesign --verify --deep --strict client/tmp/expedition-20001/Kithlands.app
FIELD_FOUNDER=1 FIELD_PROOF="$(mktemp -d)/final" client/tmp/expedition-20001/Kithlands.app/Contents/MacOS/Kithlands
(cd server && go vet ./cmd/mill_preview && go test -race ./cmd/mill_preview -run '^TestStorage' -count=1)
(cd client && ./node_modules/.bin/prettier --check e2e/expedition-party.mjs && npm test && npm run build)
GOFLAGS=-timeout=25m make test
```
