# Cinder Road assist trial

The first 12-lesson run at 15827e255 had 147 trio encounters. Enemies were three or more levels below the party in 124 fights, and the party took no damage in 93. The median fight lasted 1.8 simulated seconds. This trial tests a single optional level-four camp where an incautious pull can call in a second foe. It leaves levels, combat stats, first strike timing, chase limits, and party-size rules alone.

## Comparison

TestCinderRoadFlank stages a rested level-four founder in starter gear, alone or accompanied by Rook and Mira. It runs the same controller in both cases. Each pair uses identical positioning and initial patrol locations. Only the wolf's assist radius changes from the default eight metres to eleven. The thief still responds within eight metres. The assist applies only while a camp partner is in pursuit. Normal detection distances stay the same.

| Approach | Party | Default | Wolf at 11 m |
| --- | --- | --- | --- |
| Wolf first from (35, −5) | Solo | 1 kill, 8.1 s, 66% | 1 kill, 8.1 s, 66% |
| Wolf first from (35, −5) | Trio | 1 kill, 3.3 s, 100% | 1 kill, 3.3 s, 100% |
| Thief first from (38, −18.5) | Solo | 2 kills, 17.1 s, 45% | 2 kills, 16.6 s, 45% |
| Thief first from (38, −18.5) | Trio | 1 kill, 3.5 s, 100% | 2 kills, 8.2 s, 83% |

Percentages show the lowest health across all party members. Times include simulated combat only. The thief-first pull now warns of a second enemy at target selection. Patrols move, so current targeting hints cannot promise a safe lane throughout a fight.

## Rejected variants

Widening both sides at Cinder Road removed the southern solo approach at (36, −12). At Lantern Ruins, a paired pull from (−45, 39) left one trio member at 2% HP with active play. At Silver Reed, allowing the jelly to assist the thief at eleven metres wiped the solo character from both tested positions. Each trial used staged starts. These variants are excluded.

## Route checks

The solo Drover test now buys a dozen trail rations and eats between pulls below 60% health. Both seeds survived with zero downs at both radii. Seed 2049 was unchanged at 543.0 seconds, 26 fights, five meals and 13% minimum HP. Seed 2048 was unchanged through the mine, then crossed the camp during the levy. The wider assist increased the route from 529.4 to 573.4 seconds, 26 to 27 encounters and five to six meals. Minimum HP changed from 28% to 24%. Ten metres produced the same route results as eleven on these seeds.

The full class journey with the eleven-metre assist took 3445.6 simulated seconds against the baseline 3468.4, with zero downs in both. The median trio fight lasted 1.9 seconds against 1.8, and 118 of 140 trio encounters were still against enemies at least three levels lower. This change addresses a single camp. Fixed-level encounters for later chapters remain necessary.

Reproduce the staged comparison and the two solo routes from server with `go test ./cmd/mill_preview -count=1 -v -run '^Test(CinderRoadFlank|SoloDroverRoad)$'`. The staged comparison runs both radii internally. For the route baseline use the parent revision and run TestSoloDroverRoad separately. These are headless simulations. The results do not measure human play hours.
