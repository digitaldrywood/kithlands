# Compare a drop and switch back

Tap **View** on a pickup, then **View worn** in the satchel to see what the hero has equipped. **View other** moves back to the candidate. Neither action equips anything. The button that changes gear names the recipient, even when another party member is leading.

**Inspect gear** still opens the 3D equipment screen. Select **Satchel** to return to the same item and filter. When a requested item falls outside the filter, the satchel switches to All and brings that piece into view. This also keeps the selected item in focus after a confirmed equip removes it from Better. The comparison uses the server's current ratings and requirements. If there is no matching worn piece or an item is unavailable, the extra button stays hidden.

## A real swap at Lantern Ruins

In an isolated level-six save Alden wore Bracken mail of the Heron. Opening the Reliquary awarded 18 gold and Bracken mail of the Oak. Previously the satchel listed the role, offered a generic Equip button and required finding the other piece by name in the list. The new shortcut showed the choice from either side. Equipping the Oak gained three armor and cost one mana per second. The worn view then showed the reverse trade if the player went back to the Heron.

| Chrome | Before | After |
| --- | --- | --- |
| 1280 × 720 | [Desktop](pickgear-VDgRW7-bag.webp) | [Desktop](pickgear-HJZnPB-bag.webp) |
| 740 × 1120 | [Portrait](pickgear-AwgeyR-bag.webp) | [Portrait](pickgear-OYN5PJ-bag.webp) |

![Worn mail before the swap, after the swap and the former piece in the satchel](comparison-HJZnPB.webp)

In both Chrome runs Playwright used E to open the chest, then mouse or emulated touch for View, View worn, View other, Inspect gear, Satchel, Equip Alden, View other and Equip Alden again. Both runs ended with the [original mail restored](pickgear-OYN5PJ-restored.webp). The [Metal run](pick-native-uTImEP-swap.webp) used the same chest interaction and button signals through the first swap, then returned from inspecting the equipped item. Portrait touch was emulated. The local capture scripts and save copies stayed under client/tmp.

## Checks

The isolated Godot tests exercise live selection, a nonleader wearer, a blocked item, a removed item, returning from inspection, the Better and Worn filters, button separation and the number of equip commands.

```sh
for test in field_satchel_compare_test field_finds_test
do
  godot --headless --path client/tmp/expedition-19816/game --script "$PWD/scripts/$test.gd"
done
cd client
npm test -- --maxWorkers=2
npm run build
```

Both Godot tests and all 880 client tests passed. The Godot Web release export used stage 19815. Vite built with the existing chunk size advisory.
