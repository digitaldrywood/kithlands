# From the regional farm to your own plot

Gather the resource beside a [regional farm](../expedition-farms/README.md). Your first completed harvest there includes one seed packet. Each homeland has its own supply, even if you already bought that type of seed. You can collect it during the opening chapter or return later. Existing companies can claim it on their next harvest. Regular produce regrows as before.

| Seed | Farming level to plant | First harvest at any of these farms |
| --- | --- | --- |
| Golden squash | 1 | Alden’s Hearthbank, Rook’s Caldera Orchard, Brin’s Fathom Quarry |
| Moonblossom | 2 | Mira’s Moonwell Walk, Kest’s Falcon Perch, Oren’s Fallen Bough |
| Sunroot | 3 | Fenn’s Pearling Shelf, Vara’s Blue Chasm, Sol’s Broken Tideway |

Garden → Seeds suggests an unclaimed farm, preferring the current homeland and then places open for a return visit. The market still sells all three seeds. Unlimited starts remain available for flax, sage and apple.

## How to choose a crop

Select **Walk to plot** in Garden → Seeds. The party walks to an empty plot on its own connected map. The server checks the distance along each available route and skips paths within current patrol reach. A moving patrol can still intercept the party. The walk never queues a harvest, watering or planting action. Reopen Garden, choose a seed and select **Plant**. The ordinary world interaction still plants a bed’s default crop.

![Seed source and walk command](garden.webp)
![Walking to the flax bed](route.webp)
![One packet still in the bag on arrival](plant.webp)
![Golden squash planted in place of the default flax](crop.webp)

## Evidence

These four captures show one Chrome run at 1280 × 720 with a local Godot 4.7.2 Web export on port 19621. Playwright used an isolated test party six metres west of the flax bed with one squash packet supplied. After the walk the packet count remained one. After Plant it fell to zero and the server reported one growing crop, a 50-second timer and a forecast of three squash. The regional harvest and reload checks below ran separately on the server.

Run from the repository root.

```sh
(cd server/cmd/mill_preview && GOMAXPROCS=2 go test -run '^Test(GardenWalk.*|RegionalSeedPackets|CroftInterrupted|ReturningFarmSeed|FieldGarden|HomelandHollows|Hollow.*|ServiceRoutes.*|CompanionPlanting|CuttingsAndForecast|FieldCompost)$' -count=1 -v)
GOMAXPROCS=2 make validate-data
GOMAXPROCS=2 make balance-sim
```

The focused tests passed. They covered nine real starter routes, one packet plus the usual harvest on each, persistence through reload and no second packet after regrowth. A returning company with prior harvest history kept two purchased packets, earned a third and planted it back at camp. Separate cases covered interruption, all four beds, a plot filled during travel, a defended destination, combat, a disconnected island and a party still in its homeland. The four-bed traversal used an empty patrol list to isolate movement. Data validation and the standard balance simulation passed.
