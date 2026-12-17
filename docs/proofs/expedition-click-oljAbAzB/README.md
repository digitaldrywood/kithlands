# Auto-loot waits for selection

On a clean save, Auto-loot starts off. Toggle it in Bags or the loot window. Click or tap the body or pouch, or use Y for the indicated target. Selection from farther away approaches that target first. Merely approaching a drop does nothing. With the setting off, selection opens the item list and Shift-click or Shift+Y collects a nearby pile directly.

On build 21093, one right-click on the wolf showed [11 gold and the Stonecut edge of the Minnow](tVKasz-receipt.webp). The [same party after saving and restarting the server](tVKasz-reconnected.webp) still has 11 gold. The bat’s 7 gold is still available and neither the receipt nor a duplicate text notification appears. Run `node client/e2e/expedition-loot.mjs 21093 --click-loot` with a build-only export.

Headless Chrome ran client/e2e/expedition-loot.mjs against build 21056 with isolated saves.

- With --click-loot --battle the [Mill Bat kept its drop](live-drop.webp) until a tap on its wing. The [receipt](live-cleared.webp) shows 6 gold and the Stonecut edge.
- With --click-loot the [wolf and bat](waiting.webp) were both in reach. Right-clicking the wolf [took 11 gold and the Stonecut edge of the Heron](receipt.webp). [After the receipt cleared](cleared.webp) the bat still held its 7 gold.
- With --inspect, [enabling the setting](portrait-waiting.webp) left the bat’s gold in place. [Pressing Y](portrait-auto.webp) took the coins. Loot state and the preference survived a server restart.

The server tests cover kill distance, single and partial pickup, stack counts, full bags, save reload and stale requests. The receipt is part of the pickup response and is never saved.
