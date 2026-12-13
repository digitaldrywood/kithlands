# From village to cache

The two teal labels at the edges of each homeland map send a movement command to a road tile at least five metres short of the named landing. The labels use the trail geometry, independent of gathering permissions. They never issue an interaction command or select a chest.

## Browser journeys

- [Sol at the Broken Tideway](sol.webp) follows the road to the candles. Continuing east leads to the broken span. The Bell founder’s offerings include a Tide bell ring pattern, Mint broth supplies, 18 gold and gear.
- [Alden at Pilots’ Graveyard](alden.webp) follows the upper trail and heads northeast toward the wreck. The Lockmaster’s log chest contains a Pilot’s storm cape pattern, Herbed trout supplies, 18 gold and gear.

The [browser runs](browser.txt) include separate repeats for Rook and Fenn after concurrent runners stalled during teardown. Each test creates each founder in a separate in-memory game, dismisses the guide and drives the live client from there. The first click follows the trail button. The test checks that both resource nodes and the chest are still available on arrival. A second map click sends the hero to the end of the road. A separate interaction opens the chest. Chrome used portrait touch emulation for Alden and mouse and keyboard for the other eight. In the Kest and Vara runs, the Copper Thief interrupted the trip. Reopening the map and tapping the same name after combat resumed the walk. Physical touch hardware remains unverified.

[Recall tooltip comparison](hover.webp) shows the previous stationary pointer behavior at upper left. The upper right shows the receipt after the same map click. Moving within the Recall button deliberately reveals the tooltip at lower left. Leaving the button restores the receipt at lower right.

## Other starting routes

| Founder | Chrome journey | Cache supplies |
| --- | --- | --- |
| Rook | [Caldera Orchard](rook.webp) | Bracken mail |
| Mira | [Orchard of Glass](mira.webp) | Potions |
| Brin | [Fathom Quarry](brin.webp) | Split wedge |
| Kest | [Sisters’ Eyrie](kest.webp) | River hide |
| Fenn | [The Pearling Shelf](fenn.webp) | Reed oil |
| Vara | [The Blue Chasm](vara.webp) | Flax linen |
| Oren | [Cathedral of Roots](oren.webp) | Leaf compost |

The screenshots follow each route from the map to the road, then the closed chest and reward. Kest and Vara include two extra frames during and after combat. The scripts use known coordinates for the final stretch. Whether players spot the way forward without help still needs playtesting.

## All nine founders

The isolated Mac Metal atlas check loaded the initial server frame for each founder, drew the expanded map and sent a click to the center of each trail button. Both layouts produced 18 destinations, zero site orders and zero arrivals on a resource point. These checks cover the map input and destination, separate from the Go journey tests.

| Layout | Map gallery | Destinations and hit rectangles |
| --- | --- | --- |
| 1280 × 720 | [Landscape](landscape.webp) | [Clicks](landscape.txt) |
| 720 × 1280 | [Portrait](portrait.webp) | [Clicks](portrait.txt) |

[Server journey log](journey.txt) covers one main trail per founder. Each starts at level one and uses movement commands through the actual navigation mesh. Combat can interrupt movement. The test fights, reissues the trip when needed, visits the cache and returns to the local station. It learns a profession when required, crafts with the supplies and verifies the extra trade XP. Each trip finished without a wipe. The server uses site IDs for the last leg, so this establishes reachability and rewards. Visual discoverability still needs player feedback.

## Reproduce

Run from the Expedition checkout. Use a spare build port.

```sh
FIELD_PORT=20232 ./scripts/expedition.command build
godot --headless --path client/tmp/expedition-20232/game --script "$PWD/scripts/atlas_test.gd"
for hero in sol rook mira brin kest fenn vara oren; do
  node client/e2e/expedition-trails.mjs 20232 "$hero" || exit 1
done
node client/e2e/expedition-trails.mjs 20232 --touch
cd server
go test ./cmd/mill_preview -run '^TestFounderHollowJourney$' -count=1 -v
```
