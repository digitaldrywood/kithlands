# Equipment ratings

**Level** describes the item roll. **Wear Lv** is the minimum level for the individual hero. For instance, Alden at level 15 can wear a Weirguard helm requiring level 14. If Brin joined at level 10, he must train to 14 before he can take it. The hero must also qualify for the role and material.

## New gear

During a recruit's solo opening, the recruit's own level determines new gear. In company play the company level determines the roll. The wear check always uses the individual hero, including a reserve. A kit with one ineligible item leaves all worn gear and packed items in place.

| Rolled level | Wear Lv | Primary bonus | Secondary bonus |
| --- | --- | --- | --- |
| 1–2 | 1 | 0 | None |
| 3–5 | 3 | 1 | None |
| 6–8 | 6 | 2 | 1% Haste or Ward |
| 9–11 | 9 | 3 | 1% Haste or Ward |
| 12–14 | 12 | 4 | 1% Haste or Ward |
| 15 | 14 | 5 | 1% Haste or Ward |

The source table is `wear_tiers` in [field_economy.json](../shared/field_economy.json).

- **Might** adds Power on templates with positive base Power. **Fortitude** adds Armor on other templates. The roll allocates the existing level bonus to one of these attributes. A suffix that happens to give Power to a defensive template leaves its Fortitude intact.
- Inspection totals already include the primary attribute. Net comparisons also account for diminishing returns and changes to set bonuses.
- **Haste** speeds the basic attack or automatic heal timer. Four pieces give four extra percentage points of the normal timer rate, even while a speed buff is active. Haste leaves ability cooldowns and mana regeneration alone.
- **Ward** reduces heavy hits after armor and cover, before guard. Percentages stack across pieces, then round to the nearest point of prevented damage. At 4% Ward, a 75-point heavy hit becomes 72. Ordinary attacks still do full damage.

The secondary roll comes after the seeded suffix. The comparison reports gains and losses separately. Changing from Haste to Ward counts as a tradeoff even if the item improves Armor. Bulk sale preserves that choice and keeps low-level alternatives usable by trainees.

## Save behavior

The server stores the base ratings and the five optional numbers separately. Existing items without any of these numbers keep their exact ratings and previous eligibility. Loading, treating or transferring a legacy piece adds no new requirement. For modern pieces the loader checks the values against the rolled level and original template. A malformed partial attribute record fails validation.

## Focused checks

Run from `server/cmd/mill_preview` with `go test . -run '^Test(WearLevel|Attribute)' -count=1 -v`.

- `TestWearLevelAcrossKits` checks active and reserve eligibility, atomic loadouts, the exact training threshold and a mixed legacy and modern save round trip.
- `TestWearLevelDuringOrigin` checks a level-one recruit in a veteran company.
- `TestAttributeRolls` rolls both template families across all 15 levels and checks the tier rules.
- `TestAttributeEffects` compares inspection totals with equipped bonuses, exercises the live timer and incoming damage, and checks bulk sale protection.

## Inspection check · December 12, 2026

A synthetic veteran save used a level 15 Alden and a level 10 Brin with two level 15 Weirguard helms available. The Kingfisher helm showed Fortitude +5 and Ward 1%. Its 11 Armor produced **+12** in the comparison because Alden was already wearing one piece of the set. Brin saw the same helm with an inactive Equip button and “Brin is level 10. Requires level 14.” This check also caught a mismatch in the field overlay. While a hero catches up to the company, the field now displays that hero’s training level and XP. Equipment shows the selected hero’s level next to Power and Armor.

For the wider gear regression run, 40 top-level tests passed in 45.812 seconds. Data validation, the balance simulator and Go vet for the preview package passed. The balance simulator covers the original campaign. The live combat timing and damage assertions for Haste and Ward run in the field package.

```sh
cd server/cmd/mill_preview
GOMAXPROCS=2 go test . -run '^Test(WearLevel|Attribute|FieldSurplus|Gear|Equipment|Artifice|SetThresholds|Reserve|Pack|Legacy|EveryCareer|ProjectFit|Workbench|Trinket|FieldLoot|FieldTrade|FieldClass|TalentClass|GuildProject|GearBills|CareerRewards)' -count=1 -timeout 10m -v
```
