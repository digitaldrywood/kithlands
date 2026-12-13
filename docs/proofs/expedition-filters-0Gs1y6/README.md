# A rule for each hero’s pack

![Desktop choices](filter-before-manual.webp)

In Chrome, the test opens Alden’s pack on a disposable save. Choosing Manual
keeps both helmets in the company bag, even with Packs first enabled.
A message names the filter that prevented an automatic move.

![Gear held](filter-held.webp)

The portrait view is an 840 × 1020 browser viewport on Mac. All five rules
use descriptions from the same shared table that drives placement.

![Portrait choices](filter-portrait.webp)

After switching to [Armor](filter-armor.webp), [one helmet moves](packed.webp).
[Repeating Auto-pack](packed-twice.webp) leaves one duplicate in the bag.
After F8 and reload, the frame still reports Armor, Packs first and one
piece in each bag. The [satchel](sort-reloaded.webp) keeps Newest first.

The Go tests also cover 15 slots, full bags, restricted loot, reserves,
invalid requests, manual vault moves and commissioned items. The Mac app
tour checks launch and general gameplay. The filter interaction used Chrome.

~~~sh
make validate-data
(cd server && go test ./cmd/mill_preview -run '^TestStorage' -count=1)
(cd client && npm test && npm run build && ./node_modules/.bin/prettier --check e2e/expedition-party.mjs)
FIELD_PORT=19961 scripts/expedition.command build
godot --headless --path client/tmp/expedition-19961/game --script "$PWD/scripts/field_storage_test.gd"
(cd server && go build -o ../client/tmp/expedition-19961/field ./cmd/mill_preview)
node client/e2e/expedition-party.mjs 19961 --workshop
bash scripts/expedition_browser.sh 19961
FIELD_PORT=19962 scripts/expedition.command app
codesign --verify --strict --deep client/tmp/expedition-19962/Kithlands.app
FIELD_FOUNDER=1 FIELD_PROOF="$d/mac" client/tmp/expedition-19962/Kithlands.app/Contents/MacOS/Kithlands
~~~
