# Finding the next step

Press **J** or select the objective below the party. The journal initially selects the same mission as the HUD. You can then read other entries without the page jumping back. The list keeps the original quest art, even when pinned. The right edge marks Tracking, Pinned, Ready or an ordinary numeric count. Pin paused means another mission takes precedence or tracking is hidden. Distance is straight-line range to a known destination. A resource node has no range readout.

![Before and after reaching Warden Elin](claim.webp)

The two 1280 × 720 Metal founder runs reached the same objective with a new company. Inspect the list and claim area. Camera position and loot rolls varied slightly. Sources under client/tmp are polish-1797104332052-journal.png and journal-1797104892735-journal.png for the first revisions, followed by ledger-1797105035416-journal.png for the lower panel.

![Tracking Elin from camp](route.webp)

![After saving a pin and reopening in portrait](pinned.webp)

Chrome at 1280 × 720 and 790 × 1120 used the disposable party-orders-PAaMXB company. The script pressed J, chose a second entry, tapped Pin, hid tracking, restored it, closed the menu and reloaded. It checked the saved pin against the server before reopening, resizing, unpinning and opening Done and Trails. Inspected the rendered journal, portrait pin and trails. No hardware tablet was used.

```sh
godot --headless --path godot --quit-after 4 --script "$PWD/scripts/field_journal_test.gd"
FIELD_PORT=19725 bash scripts/expedition.command build
node client/e2e/expedition-party.mjs 19725 --journal
FIELD_PORT=19726 FIELD_FOUNDER=1 FIELD_PROOF="$PWD/client/tmp/ledger-$(date +%s)" bash scripts/expedition.command mac
```

Choose unused stage ports. The native script tests local and pinned priorities, campaigns, detours, workshop routes, hidden tracking and destination range. Check its output for script errors even on exit code zero.
