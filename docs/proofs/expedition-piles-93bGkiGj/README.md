# Choosing among fallen enemies

**Y** opens the closest drop already in reach. Press **Y** again or
tap **Next** to inspect another. Once a panel is open, the cycle follows
the saved drop order. Moving a few steps cannot shuffle the order.
When nothing is in reach, Y asks the leader to approach the nearest drop.
A direct tap selects a particular enemy or pouch.

## Keyboard and touch

The first Y opened the wolf's loot. The next two presses showed the
bat and then the wolf again. The server verified both inventories and
the player's gold were unchanged. Selecting the gold left the rare item.
This Chrome fixture deliberately uses a long suffix.

![Wolf, bat, wolf and partial pickup](cycle.webp)

In a portrait browser viewport, tapping Next twice returned to the
same item. Taking it left just the bat. The last image shows the panel
after opening that final pile. Next disappears, leaving the other buttons
in place. Turning on Auto-loot collected the seven gold. The setting
and exact new balance survived restarting the Go server.

![Touch control with two piles and with one remaining](phone.webp)

## Real encounters

The party defeated a Mill Bat in Chrome and tapped its wing. They took
six gold, saved and restarted. The pouch still held the original item.
Loot all cleared the marker and added the item exactly once. This uses
browser touch emulation. Physical Android testing remains open.

![From defeat through a restart and final collection](live.webp)

The locally signed Mac build ran a new Pine Hunter through the first
fight. The bag contained the longbow and six gold after Loot all.

![Mac founder fight and satchel](mac.webp)

## Check the behavior

Use unused ports. The browser tests use separate, disposable Go saves.

```sh
FIELD_PORT=20085 scripts/expedition.command build
(cd server && go build -o ../client/tmp/expedition-20085/field ./cmd/mill_preview)
node client/e2e/expedition-loot.mjs 20085 --cycle --long-name
node client/e2e/expedition-loot.mjs 20085 --battle --return
for check in order select window pose; do
  godot --headless --path client/tmp/expedition-20085/game --script "$PWD/scripts/field_loot_${check}_test.gd"
done
(cd server && go test ./cmd/mill_preview -run 'TestLoot|TestStorageOverflow|TestStoragePackFilterOverflowAndManualMoves' -count=1)
FIELD_PORT=20086 scripts/expedition.command app
```

The order test replaces a pending loot approach with a new destination
while preserving pickup commands. The selection test covers overlapping
targets, blocked drops, cycling and depletion. The pose check covers ten
enemy families. TestLootAutoFullBagsReload fills every pack, takes only
gold, enables automatic collection, receives a second drop and compares
all equipment, potion totals and currency after a disk reload.

Local captures are under client/tmp/loot-LcZK6Q, loot-9WLlwn and
masonry-93bGkiGj/next-*.png. The browser package is Kithlands-Browser-2ATemr3E.
