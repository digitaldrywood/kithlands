# Tor’s watch seal

The Reliquary at Lantern Ruins now has a brass lock, curved wooden lid and an eight-pointed stamp on the inner face. The renderer shares the two meshes across the Vale and Sunken Vault. The server tells the client which empty chests are due for inspection. It continues to decide credit, range, loot and availability.

[Sealed](before.webp) · [Hinged opening](during.webp) · [Gold and equipment](after.webp)

[Earlier save with empty chest](inspect.webp) · [Inspect and advance](credit.webp)

Inspected four runs in headless Chrome at 1280 × 720 using two camera distances. An isolated December 15 save had accepted Tor’s order after opening the six chests. A second copy omitted only the Reliquary’s refill and inspection entries. Each run used F at the chest, sent one use:abbey action and advanced to Smuggler’s silver. The closed chest awarded 18 gold and one equipment item. The open chest advanced the objective without paying again. Both disappeared after the brief interaction. The keyboard test and screenshots used the Vale site. Native rendering remains unverified for this change.

TestWatchChestInspections covers mixed and fully opened chests, earlier orders, repeat attempts and reloads. TestRemoteQuestChests covers all six locations. TestRevisitSolvedSites, the 46-scene export check, field_terrain_test.gd across nine homelands, go vet for mill_preview and make balance-sim and the full server suite also passed.

[All six locations](crossings.webp) show the moment before pressing F and the outcome. In order these are Lantern Ruins, Tollhouse, Choir Loft, Watchman’s hoard, Silver Reed and Smuggler’s silver. The Tollhouse and Watchman’s hoard gave 18 gold and gear each. The other four credited only the inspection.

[Close camera comparison](framing.webp) shows the original zoom-out, the corrected side view and an obstructed angle where automatic framing still helps. The decision is made once when inspection starts. The nine-hero headless inspection test verifies that a previous camera choice clears on the next activity.
