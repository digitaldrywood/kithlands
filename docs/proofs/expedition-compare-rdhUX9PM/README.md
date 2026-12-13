# Compare equipment before pickup · December 13

The [Mill Bat fight on Mac](bat.webp) produced an uncommon Stonecut edge. [The inspection card](live.webp) showed the effect on Alden before taking any gold or equipment. Escape returned to the same list. The native tour collected the loot and continued to camp and the village.

On Chrome the [gear row](desktop.webp) keeps the direct pickup target and adds a separate 44 × 44 information button. [Hover](tip.webp) shows the same comparison. [Portrait inspection](touch.webp) uses the existing loot panel. [Open, return, reopen](portrait.webp) and [approach, collect, verify in the satchel](after.webp) cover the touch flow and another server restart. The browser test uses two staged drops and deliberately lengthens one item name. Portrait is Chrome touch emulation. Physical tablets remain untested.

[Metal layout stress test](revised.webp) uses synthetic names, stats and restrictions to exercise two simultaneous set thresholds, scrolling and an eligibility change. The first version truncated the slot name. Compact spacing now keeps Main Hand visible. The separate Go tests use real loadouts and confirm that swapping a Weirguard piece both loses Weirguard 2pc and gains Crag 2pc. They also cover a change of leader, an armor restriction, out-of-range drops and unchanged saved items.

The server shares the satchel's role loadouts and comparison function. Only in-range gear gets these additional details. Reloading out of range reproduces the saved ID, then approaching restores the same full comparison. The browser test waits for a playable step after startup because a server snapshot can arrive while Godot prepares terrain. Unchanged inventory sections are omitted on later steps.

## Reproduce

Use fresh ports and a unique proof prefix. The scripts use isolated parties.

```sh
FIELD_PORT=20174 scripts/expedition.command build
node client/e2e/expedition-loot.mjs 20174 --inspect --cycle --return --long-name
FIELD_PORT=20175 FIELD_PROOF="$PWD/client/tmp/bat-$$" scripts/expedition.command mac --resolution 1280x720 --max-fps 60
LOOT_OUT="$PWD/client/tmp/study-$$" godot --path client/tmp/expedition-20175/game --rendering-method forward_plus --rendering-driver metal --resolution 1280x720 --script "$PWD/scripts/field_loot_window_test.gd"
(cd server/cmd/mill_preview && go test . -run 'Test(Loot|GearChange|FieldLoot|FieldEconomy|PersonalLocker|ItemAttribute)' -count=1)
(cd client && npx prettier --check e2e/expedition-loot.mjs && npm test -- --maxWorkers=2 && npm run build)
```

The focused Go tests, 880 client tests, client build, browser inspection and native tour passed. The Vite bundle size warning remains. This pass covers enemy loot. Other tooltips still need review.

Full regression for 5b945548 passed with `cd server && go test -timeout=30m ./...`. The first `make test` reached the default ten-minute package timeout during veteran contracts. The successful run took 951.656 seconds for mill_preview. No assertions, routes or cases were skipped to shorten it.
