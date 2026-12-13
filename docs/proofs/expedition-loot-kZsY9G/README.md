# Inspect a fallen enemy · December 13

[The Mill Bat](drop.webp) has six gold and one item. The gold stars stay until the last pickup. Select the body, press Y or tap the prompt to [inspect the drop](panel.webp). Taking the gold [leaves one item](partial.webp). The summary counts physical units in stacks, including equipment whose quantity is omitted.

[Browser fight, restart and collection](ready.webp) · [Two piles and portrait Auto-loot](sample.webp)

The first row shows the kill, inspection and partial pickup. The second row shows the saved pouch after a server restart, the same item in the window, and pickup. A test initially tried Y during terrain loading. It now waits for a fresh in-range step after restarting. Both the keyboard and touch prompt opened the remaining inventory.

Auto-loot defaults to off and remembers each adventure's choice. When enabled, the living leader must come within 2.5 world units with a clear path. Press Y or select the glow to approach. Distant kills still award XP on defeat. A nearby contract champion resolves pickup before the party returns to camp. A new server test checks the gold, equipment and body link before and after approach, including an extra step to guard against duplicate awards.

[Mac Metal](metal.webp) shows the solo fight reward, Y inspection and pickup. The sparkles and shortcut disappear when the inventory is empty.

## Reproduce with temporary saves

```sh
FIELD_PORT=20172 FIELD_PROOF="$PWD/client/tmp/loot-$$" scripts/expedition.command mac --resolution 1280x720 --max-fps 60
FIELD_PORT=20170 scripts/expedition.command build
for name in select order window pose; do
  godot --headless --path client/tmp/expedition-20170/game --script "$PWD/scripts/field_loot_${name}_test.gd"
done
node client/e2e/expedition-loot.mjs 20170 --cycle --click
pkg=$(bash scripts/expedition_browser.sh 20170 | tail -1)
node client/e2e/expedition-loot.mjs "$(basename "$pkg")" --battle --return --prompt
node client/e2e/expedition-loot.mjs "$(basename "$pkg")" --battle --return
(cd server && go test ./cmd/mill_preview -run 'Test(Loot|Hunt|Tempest)' -count=1)
(cd client && npm test -- --maxWorkers=2 && npm run build)
```

Chrome used touch emulation on a Mac. Physical tablet testing remains open.
