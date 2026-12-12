# Nine return-visit hunts

Finish a hero’s starter story and recruit them. At camp, open **Roster → Homelands → Visit**. Bring one Bell ash from a boss or contract champion and one local product from the [regional workshop](../expedition-techniques/README.md). At the homeland bench open **Crafting → Here**, select the named call and choose **Call quarry**. Purchased or gifted ingredients also work. The level beside the recipe is the trade requirement. The description shows the enemy’s level, trail and trophy.

**Follow** leads to a fixed landmark. The creature patrols nearby. The marker does not report enemy movement. Watch for a change in its attack at low health. Guard or avoid the marked area to prevent the secondary effect. Tap the linked charm recipe on the call card to see how to use the trophy.

A call lasts until victory. Leaving or recalling the party resets the encounter but keeps its paid level for your next visit. Saving mid-fight preserves the current fight. After a win, make another call to repeat the hunt. These are deliberate summons, with no random timer. Solo stories and contracts keep their own patrols. The five existing apothecary calls remain available.

| Home | Quarry | Bring with ash | Effect of an unguarded cast | Trophy |
| --- | --- | --- | --- | --- |
| Alden | Miller’s Ghost | River hide | Delays attacks at the back | Hush membrane |
| Rook | Glassjaw | Nightsteel | Drains mana | Molten heart |
| Mira | Graftblight | Blue oil | Heals for twice the damage dealt | Salt fang |
| Brin | Chainbreaker | Iron ink | Delays attacks | Mintless coin |
| Kest | The Egg Taker | Pine pitch | Drains mana at the back | Salt fang |
| Fenn | Pearlbreaker | Rift glass | Steals life at the back | Ice crown |
| Vara | The Sealed Witness | Moon cord | Delays attacks and drains mana | Ice crown |
| Oren | Bog Lantern | Reed oil | Steals life and drains mana | Hush membrane |
| Sol | The False Oath | Root gold | Delays attacks and drains mana at the back | Mintless coin |

## Verification

Chrome on Mac at 1280×720, port 19621, synthetic pre-hunt Rook visit save with both ingredients. The existing Godot recipe, journal and targeting screens showed the [call card](ULrizL-card.webp), [paid state](ULrizL-paid.webp), [77 m landmark route](ULrizL-trail.webp) and [level six Glassjaw fight](ULrizL-battle.webp). The earlier merchant destination incorrectly reported 5 m. Glassjaw and Pearlbreaker use the local guardian models. Other hunts use existing creature models with named liveries.

The Go route test starts a recruited level-six company at camp with the ingredients supplied. It uses visit, bench, call, Follow and combat commands through the trophy. The nine routes took 25.4–35.3 simulated seconds, one or two encounters each. Lowest party member health across runs was 73%, with no downs. These optional runs were accessible to that prepared group. They do not measure the time to earn supplies or a beginner’s difficulty.

The separate state test covers remote, missing-supply and duplicate requests, no initial spawn or static patrol marker, departure and reload, level retention, second-phase save and reload, a single trophy and no automatic respawn. The direct-damage steps in that test are separate from the command playthrough.

```sh
cd server
GOMAXPROCS=2 go test -count=1 -run '^Test(TravelForRareHunts|Homeland|Hunt|OldHunt|Habitat|RegionalTechnique)' -v ./cmd/mill_preview
cd ..
GOMAXPROCS=2 make validate-data
GOMAXPROCS=2 make balance-sim
```

The focused suite passed in 40.334 seconds after the Follow correction. The earlier run also included FieldContract and LegacyPartyResumes cases. Data validation and the balance simulator passed. The simulator is a general check. The command routes exercise these specific hunts.
