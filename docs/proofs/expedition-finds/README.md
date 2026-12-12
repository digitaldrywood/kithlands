# From the Reliquary to a gear comparison

Open a chest, gather or finish a fight. The party collects the reward immediately. Tap **View** on the pickup icon to open the matching item in the satchel. For equipment, **Inspect gear** shows the wearer and slot before any decision to equip, lock or store the piece.

The default **Newest first** view puts this session’s gains ahead of older stacks, including materials added to an existing stack. In a mixed pickup, gear comes first and the card counts the other item types. The card stays for five seconds for equipment. A new power or a leadership notice can replace it. The satchel retains the arrival order even if you miss the card. A manually selected name, value or rarity sort stays in effect.

Only the icon handles presses. Combat, an active joystick, an overlapping control or an item that changes mid-press prevents the shortcut from opening. The view follows inventory IDs through a party handoff. Selling the last item drops its ID from the list. Loading a company starts fresh, with older items kept in the server’s inventory order. No acquisition timestamps are added to save files.

## Chrome verification

Each run used an isolated temporary copy of the synthetic level-six party at the Reliquary in Lantern Ruins. The fixture set the nearby Moss Jelly to respawn in 60 seconds. The normal chest interaction awarded 18 gold and Stonecut edge of the Heron. Before this change, the default satchel selected a potion and placed the rare drop below two existing stacks on both screens.

Playwright opened the chest with E, clicked or tapped **View**, then selected **Inspect gear**. On both displays the satchel selected the actual new item first and showed the empty-slot comparison. Inspect opened Alden’s main hand with the rare level-six item still in the bag. The portrait run emulated touch in Chrome. Neither run equipped the item.

| 1280 × 720 desktop | 740 × 1120 portrait |
| --- | --- |
| [Pickup](desktop-gain.webp) | [Pickup](portrait-gain.webp) |
| [Comparison](desktop-bag.webp) | [Comparison](portrait-bag.webp) |
| [Inspect](desktop-inspect.webp) | [Inspect](portrait-inspect.webp) |

## Checks

Run from the repository root.

```sh
GOMAXPROCS=2 FIELD_PORT=19759 bash scripts/expedition.command build
godot --headless --path client/tmp/expedition-19759/game --script "$PWD/scripts/field_finds_test.gd"
(cd client && npm test -- --maxWorkers=2 && npm run build)
```

Godot 4.7.2 passed the pickup and satchel checks. These covered a mixed gear and stack gain, removal, handoff, equip, fresh company snapshots, stale presses, combat, movement, overlapping party controls, repeated activation, selection and explicit sorting. The Web export and client build passed, with the existing Vite chunk-size warning. All 880 client tests passed.
