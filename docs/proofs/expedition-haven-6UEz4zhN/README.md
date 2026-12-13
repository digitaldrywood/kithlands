# Save, switch and return

Press **F8** to see the current slot, leader and lodging. Select another
card or use its number followed by Enter. **Continue** resumes the current
game. **Cancel** backs out of a copy or new adventure confirmation.

![Two companies on the same server, camp to den and back](return.webp)

For this local preview we copied the package's practice.json to a new save
and vesper.json to its .company-02.json sibling. A separate Chrome run
used the same two inputs in a disposable directory. It loaded Alden, Rook
and Mira at level six, then Rowan, Kest and Oren at level eight, then
the original party at Kingfisher Camp. Reopening the client starts in
slot one. Use F8 to choose a different slot.

## A handoff just before saving

![Previous and new menus above, then Rook leading before and after copying](shelf.webp)

Before this change, pressing F2 then F8 behind a delayed field request
sent **zero** leader updates before the save. Alden remained in charge in
both files and on resume. The old capture is from the December 13 browser
package ending in jczBYUpm. The new test delayed the same request,
observed one slot-one step with leader index 1 before the list, and
checked the saved file, the copy and the resumed frame. All three had
Rook leading. Pressing 2 alone sent no request. Enter resumed the copy.

Polling stops independently of world loading. Queued commands drain
in order with a zero movement vector. A transport failure during that
step prevents saving through this menu attempt. Return to play and
check the result before trying again. A failed command is never replayed.

## Lost acknowledgements

![Copy error, confirmed third slot, then creation in empty slot two](retry.webp)

Chrome simulated a failed save, a failed copy and a completed copy whose
response was lost. The menu hid stale slots after each error, including
through a resize and tap. **Check saves again** made exactly one list
request each time. The third copy appeared without another copy request.
The player could still open slot two at level one.

![Confirm, cancel, creator and return to party](start.webp)

![Native Metal menu, keyboard focus and return to the den](metal.webp)

The tests used desktop Chrome, touch emulation at 840 × 1020 and native
Metal. Physical tablet performance remains open. Long objectives may
shorten on cards. Hover or use the slot number to inspect the objective.

## Reproduce from the expedition checkout

Use a new output port for each new build. The browser scripts create
temporary servers and saves. For the Mac tour, set pkg to the folder
printed by the packaging step. FIELD_FOUNDER enables the nine-slot
service even though the tour starts from a populated checkpoint.

```sh
godot --headless --path godot --script "$PWD/scripts/field_save_queue_test.gd"
godot --headless --path godot --script "$PWD/scripts/field_sections_test.gd"
(cd server && go test ./cmd/mill_preview -run '^Test(IndependentCompanies|CopyAdventure|ShelfMatchesDisplayedHero|Rested.*)$' -count=1)
FIELD_PORT=20147 scripts/expedition.command build
node client/e2e/expedition-quick-save.mjs 20147
node client/e2e/expedition-shelf-failure.mjs 20147
node client/e2e/expedition-party.mjs 20147
pkg=$(bash scripts/expedition_browser.sh 20147 | tail -1)
FIELD_PORT=20148 FIELD_FOUNDER=1 FIELD_SHELF=1 FIELD_SCENARIO="$pkg/vesper.json" FIELD_PROOF="$(mktemp -d)/ma" scripts/expedition.command mac
FIELD_PORT=20149 scripts/expedition.command app
codesign --verify --deep --strict client/tmp/expedition-20149/Kithlands.app
(cd client && npm test -- --maxWorkers=2 && npm run build)
```

All 880 client tests passed. The build produced a chunk size warning.
The Mac app is ad hoc signed for local use.
