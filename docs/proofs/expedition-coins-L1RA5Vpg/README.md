# Gold at pickup

[Mill Bat drop](live-drop.webp) and [manual inventory](live-panel.webp) show a fresh kill. In a separate two-body test, [taking only gold](desktop-gear.webp) leaves the weapon available. The bag shows the amount just collected above the balance. [Portrait auto-loot](portrait-auto.webp) shows the gold and item together. Chrome touch emulation was used. Physical tablet testing remains open.

The HUD sums positive balance changes over a rolling 2.5 seconds. Purchases and loading clear the indicator. This displays the net change between frames, including income from other sources.

Checked on a Web export staged at 20234 with separate temporary saves.

~~~sh
godot --headless --path client/tmp/expedition-20234/game --script "$PWD/scripts/field_finds_test.gd"
node client/e2e/expedition-loot.mjs 20234 --battle --return --prompt
node client/e2e/expedition-loot.mjs 20234 --cycle --click
(cd server && go test ./cmd/mill_preview -run 'Test(Loot|Hunt|Tempest|.*FullBag)' -count=1 -v)
(cd client && npm test -- --maxWorkers=2 && npm run build)
~~~
