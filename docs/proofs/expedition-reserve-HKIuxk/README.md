# Sending spare armor to a reserve

On `codex/old-mill-3d`, a disposable level-six company starts with a
single helmet. Alden travels with the party and takes any compatible gear.
Brin is in reserve with Armor selected. The QA level lets the test cover
recruitment and a reserve without changing the level-one start.

![Helmet from company bag to Brin and back via the vault](route.jpg)

Read across each row. **Auto-pack** names Brin as the recipient. After
F8 and reload, the hero menu opens Brin’s pack with one helmet. **Store**
moves it to the vault. **To bag** returns it to the company. These
screens are from party-orders-HKIuxk. An earlier keyboard simulation
timed out selecting Brin. The test now clicks his row in the menu.

## Walk outside camp

![Brin at camp, walking over the boundary, and Alden receiving the helmet outside camp](travel.jpg)

A second disposable company repeated the route with a different affix.
After returning the helmet to the company bag, the player walked east
until the vault became inaccessible. Auto-pack sent the helmet to the
active tank, Alden. Brin kept an empty pack. See party-orders-5jOmY3.

## Stacking and saved preferences

![Auto sorting, Manual, Armor, Newest after reload](bags.jpg)

The separate workshop run checked one stack each for seven flax, five mint
and nine iron. It cycled through every sort mode and saved Newest. Manual
held both helmets back. Choosing Armor and pressing Auto-pack took just
one, even after a second press. Source images are in party-orders-NCxFyJ.

The [Mac tour](mac-tour.jpg) exercised the packaged game with an isolated
profile. The browser runs used Chrome on Mac with touch emulation. The
Mac package is ad hoc signed for local use.

## Checks

Run from the repository root. The browser tests generate private fixtures
and locally bound servers. Reuse the build between tests.

```sh
FIELD_PORT=19977 scripts/expedition.command build
node client/e2e/expedition-party.mjs 19977 --workshop --headless
node client/e2e/expedition-party.mjs 19977 --reserve --headless
bash scripts/expedition_browser.sh 19977
FIELD_PORT=19978 scripts/expedition.command app
codesign --verify --deep --strict client/tmp/expedition-19978/Kithlands.app
FIELD_FOUNDER=1 FIELD_PROOF="$(mktemp -d)/mac-final" client/tmp/expedition-19978/Kithlands.app/Contents/MacOS/Kithlands
(cd server && go test ./cmd/mill_preview -run 'Test(Storage|PersonalPacks|PackedKit|FieldVaultPacks|FieldGathering|FieldRareHarvest)' -count=3)
(cd server && go vet ./... && go build ./... && go test -race ./cmd/mill_preview -run '^TestStorage' -count=1)
(cd client && npm test && npm run build && ./node_modules/.bin/prettier --check e2e/expedition-{headwear,party}.mjs)
GOFLAGS=-timeout=25m make test
```

The storage tests use real roster rules. Two tanks cannot travel together.
Tests cover duplicate slots, ties, default and Manual reserve packs,
unmatched filters, field drops, remote sorting and return to camp.
The change affects storage only. No save conversion or balance changes.

The final full Go suite passed, including mill_preview in 541.331s. The client passed 880 tests.
