# Packing from the satchel

![Sort, Manual filter, before and after packing](controls.jpg)

Chrome on Mac, 1280 × 720. The workshop fixture starts with two helmets,
seven flax, five river mint and nine iron ore. Toggle the destination twice
from B. Neither toggle moves the helmets. Cycle all five list orders.
Manual keeps both pieces in the company bag. Switch to Armor and press
Auto-pack in B. Only one helmet moves. Press again, save and reload.

![One helmet packed](packed.png)
![Portrait after reload](sort-reloaded.png)

Checked quantities on the inventory update and after reload. The server
omits unchanged inventory from some updates. The first test incorrectly
assumed every routing update would include it. Both pack views use the same
server commands. No new save fields. Portrait is a resized Chrome window,
not physical tablet coverage.

[Mac tour](mac-tour.jpg) · [Chrome battles](battle.jpg)

Local captures in client/tmp/party-orders-1vyHHC, pennant-XYZcws7V,
landmark-rook-3PIQaO and landmark-fenn-poD6a1. From the repository root run

```sh
FIELD_PORT=19995 scripts/expedition.command build
node client/e2e/expedition-party.mjs 19995 --workshop --headless
node client/e2e/expedition-landmarks.mjs 19995 --battle
bash scripts/expedition_browser.sh 19995
FIELD_PORT=19996 scripts/expedition.command app
codesign --verify --deep --strict client/tmp/expedition-19996/Kithlands.app
FIELD_FOUNDER=1 FIELD_PROOF="$(mktemp -d)/release" client/tmp/expedition-19996/Kithlands.app/Contents/MacOS/Kithlands
(cd server && go test ./cmd/mill_preview -run 'Test(Storage|PersonalPacks|PackedKit|FieldVaultPacks|FieldGathering|FieldRareHarvest)' -count=1)
(cd client && ./node_modules/.bin/prettier --check e2e/expedition-party.mjs && npm test && npm run build)
```
