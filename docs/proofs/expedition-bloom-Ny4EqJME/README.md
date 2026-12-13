# Should Oren hold Bloom?

At 647c225c, reserving the cooldown prevented two wipes in 18 Undertow Archivist fights. All 18 still suffered a knockdown. Even giving a critically injured ally 21 additional points per qualifying cast left 14 wipes. The same [teams with active counters](../expedition-wounds-xnB84o82/README.md) cleared both seeds without a knockdown. Keep the player's damage setting and current healing amounts. These replays measure what happens when the player skips every special. They do not measure typical player reaction times.

## Method

[324 replay rows](replays.csv) cover nine tank and striker pairs with Oren on each of two seeds. A temporary Go test overlay saved the party immediately after the Archivist checkpoint in TestPilgrimage, before the fight. Each variant loaded its own copy and ran campaign.fight with companionsOnly until victory, wipe or 400 steps. No player saves were used. Baseline commands from server/cmd/mill_preview follow.

```sh
for seed in 2048 9107; do
  KITHLANDS_PILGRIMAGE=$seed/profiles-trios go test . -run '^TestPilgrimage$/profiles-trios/.*-oren$' -count=1 -v
done
```

The experiments used temporary overlays. The commands above reproduce only the ordinary game. In each column the first number counts wipes with current offensive casting, the second with anticipatory Bloom suppressed while a boss is engaged. Injury casts still deal damage when safe.

| Experiment | Amount | Wipes out of 18 |
| --- | --- | --- |
| Group healing | 0 / 4 / 8 HP extra | 18,16 / 15,18 / 14,14 |
| One ally | 7 / 14 / 21 HP extra | 15,16 / 14,14 / 14,14 |
| Instant first | 20 / 60 / 100 percent HP | 18,16 / 18,16 / 18,16 |

Group adds to each living ally's base heal. Triage adds to the selected ally only below half health at impact. Instant defers custom injury casts when Oren has at least seven mana, his basic timer is within one step and the triage target is at or below the listed percentage. It allows the ordinary basic heal logic to run first.

Low records the lowest party health percentage. Channels counts observed healer cast starts, proactive counts anticipatory aid, damage sums Oren's Bloom hits, min_mana is the lowest sampled healer mana truncated to an integer, and tank_heals measures effective tank healing. Holding a spell also changes damage and encounter duration. A higher healing total alone does not establish a better profile.
