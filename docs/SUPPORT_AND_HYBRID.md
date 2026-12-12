# Field Alchemist and Fen Druid companions

Both careers fill the healer position. Any eligible hero who chooses that class gets its behavior. The tank and damage slots, existing presets, party shortcuts and save format are unchanged.

## Setup

1. Reach the signature upgrade at company level 4 with a full trio. Solo and apprentice versions still heal one ally.
2. Open Party orders for the healer. Enable Auto for normal and boss profiles, or pin a particular profile. Include the class healing spell in the move list. Its cooldown policy also controls proactive use. A direct order still works while companion cooldowns are on hold.
3. Set the healing threshold. An injured ally at or below it gets priority. The support and hybrid decisions below apply when no ally needs that primary response.
4. Take command with the party shortcut to make decisions directly. A spell already paid for can finish through a handoff or reload. Presets retain their original injury thresholds and behavior.

**Field Alchemist · Support.** Glass veil can guard the whole party before anyone is injured. The companion checks all hostile warnings, including a second patrol outside your selected target. It skips a blast that no longer threatens the group, one already covered by a ward, or one the spell would miss. It accounts for the hero’s cast speed and ward duration. Look for “Veil before impact.” The shield spends the normal spell cost and cooldown. Turning off Deal damage keeps the heal and shield but suppresses automatic Mirror ward reflections.

**Fen Druid · Hybrid.** With Deal damage enabled, Briar bloom can be used against two or more nearby engaged foes or a single elite. The caster needs a full living party, no impending blast, and enough mana left after casting to meet both the selected reserve and the cost of one future heal. The spell still takes its normal cooldown. Look for “Bloom on safe targets.” Assign boss-only cooldowns to reserve that option for elite encounters.

With threat protection enabled, every affected foe must be safe under the selected ceiling. A new arrival can change that during the cast. The druid checks again before dealing damage and preserves the heal even if the attack would be unsafe. Turning off Deal damage prevents companion Briar bloom and Graft damage. A direct player cast still delivers the full spell. Neutral enemies stay out of the area effect.

## Verification

In an archived completed company on seed 2048, Fenn and Oren each took the healer slot across all nine tier-3 Tempest boards. A separate copied save started each attempt. The tank remained directly controlled and the healer used an automatic saved profile. Each new contract clear was verified.

| Companion | Clears | Encounters | Proactive casts started | Combat seconds | Lowest individual HP |
|---|---:|---:|---:|---:|---:|
| Fenn · Field Alchemist | 9/9 | 39 | 30 | 166.9 | 87% |
| Oren · Fen Druid | 9/9 | 39 | 15 | 165.0 | 79% |

These figures describe a developed company and an automated driver. A counted start can still be interrupted, or the allies can dodge the blast before a ward becomes useful. The two runs do not isolate the contribution of a class from its hero’s equipment or training.

From `server/cmd/mill_preview` run the following checks. The second uses the optional local fixture described in [the save soak](SAVE_MIGRATION_SOAK.md). Its local log is `client/tmp/support-verified-1797098317.log`.

```sh
go test . -run '^TestSupportShield$|^TestHybrid|^TestProfile|^TestTactic|^TestPlanGuide' -count=1
KITHLANDS_CAREER_SAVE=../../../client/tmp/accords-1797065254952/historical/af6ae0e9b0c93818.json go test . -run '^TestCompanionCareers$' -count=1 -v
```
