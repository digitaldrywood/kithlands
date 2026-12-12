# Starter recruitment and party recovery

## December 12, 2026 · Go simulation

**54 career runs passed** across the nine heroes and their 27 available class selections. Each pairing completed once as the founder and once as a previously locked recruit. Each run had three encounters and zero knockdowns, for 162 encounters in the measured journeys. The setup journeys that created two reusable camp saves are outside those totals.

The founder starts at level one on the empty creation screen. The test follows every starter objective through the return to camp, checks the completed chapter count and camp controls, then saves and reopens the company. All 27 founders returned at level two.

For the recruitment test, Rook recruited Alden. Alden recruited every other hero. Each case began with a separate load of the appropriate camp save. A premature party swap had to fail. The recruit then started alone at level one, completed their story, joined the company and appeared in the selected class after saving and reloading. The 17 free-role recruits joined the active group automatically. The 10 recruits sharing a role with the founder waited in reserve and joined on an explicit party swap. All joined at company level three. Company levels sync through level ten after recruitment. Later veteran levels depend on individual training.

## Measured matrix

Each row passed both runs. HP shows the lowest remaining health percentage observed during the founder and recruit journeys. The simulator rounds down to whole percentages.

| Hero | Class | Role | Joined | Founder HP | Recruit HP |
| --- | --- | --- | --- | ---: | ---: |
| Alden | Mill Warden | Tank | Automatic | 94% | 94% |
| Alden | Pine Hunter | DPS | Party swap | 93% | 93% |
| Alden | Springkeeper | Healer | Automatic | 89% | 89% |
| Rook | Ember Mage | DPS | Automatic | 68% | 68% |
| Rook | Stonebreaker | Tank | Party swap | 51% | 51% |
| Rook | Dusk Knight | Tank | Party swap | 65% | 65% |
| Mira | Springkeeper | Healer | Automatic | 89% | 89% |
| Mira | Pine Hunter | DPS | Automatic | 93% | 93% |
| Mira | Fen Druid | Healer | Automatic | 93% | 93% |
| Brin | Stonebreaker | Tank | Party swap | 63% | 63% |
| Brin | Mill Warden | Tank | Party swap | 74% | 74% |
| Brin | Ember Mage | DPS | Automatic | 52% | 52% |
| Kest | Pine Hunter | DPS | Automatic | 70% | 70% |
| Kest | Frostblade | DPS | Automatic | 70% | 70% |
| Kest | Fen Druid | Healer | Automatic | 60% | 60% |
| Fenn | Field Alchemist | Healer | Automatic | 67% | 67% |
| Fenn | Springkeeper | Healer | Automatic | 67% | 67% |
| Fenn | Frostblade | DPS | Automatic | 80% | 80% |
| Vara | Frostblade | DPS | Automatic | 70% | 70% |
| Vara | Dusk Knight | Tank | Party swap | 74% | 74% |
| Vara | Field Alchemist | Healer | Automatic | 57% | 57% |
| Oren | Fen Druid | Healer | Automatic | 93% | 93% |
| Oren | Mill Warden | Tank | Party swap | 94% | 94% |
| Oren | Stonebreaker | Tank | Party swap | 90% | 90% |
| Sol | Dusk Knight | Tank | Party swap | 74% | 74% |
| Sol | Stonebreaker | Tank | Party swap | 63% | 63% |
| Sol | Ember Mage | DPS | Automatic | 52% | 52% |

## Defeat and return

The Ninth Lock fixture begins with three level-ten heroes at the lift and an existing Queen victory. It follows the journal through three rescue crews and the Iron Steward. The ordinary run uses spread formation and evasive companions. In the recovery run the company switches to a wedge and manual plans, then stops issuing skill commands for the first Steward attempt. Normal combat damage wipes the party.

The test checks full health and mana, no active target or pending companion casts, and the pinned rescue. It saves at camp and reloads into a new session. The same lineup, leader, crew decisions, rescue phase, gold and experience must survive. The party follows the road back to the lift, resumes the same rescue, changes tactics, defeats the Steward and checks that the reward cannot be collected twice. Three ordinary and three forced-loss runs passed. Each recovery run recorded exactly one defeat. The two-foe unit regression separately forces a last-survivor wipe to catch stale casts, targets, attack timers and guard positions.

## Reproduce

Run from `server/cmd/mill_preview`. The tests use temporary files and never read a player save.

```sh
KITHLANDS_CAREERS=1 go test . -run '^TestRecruitAcrossCareers$|^TestCareerOrigins$' -count=1 -timeout 10m -v
go test . -run '^TestNinthLockParty$|^TestDefeatClearsPendingActions$|^TestFieldLeashAndDefeat$' -count=3 -timeout 15m -v
```

## Remaining checks and design choices

- **Section 8** covers the default starter story route per class here. The driver uses the puzzle guide. Unaided puzzle comprehension, peaceful resolutions across every class, and other recruiting orders still need separate coverage. Founder naming accepts a limited Latin alphabet. Companion styling changes their look and headwear while retaining their authored names.
- **Section 9** supports remappable action keys, timed casts and party orders. The underlying action slot order stays fixed. The field party permits one active member per role. This limits experiments such as two damage dealers with one healer. Real touch input, combat effects and sound need separate device checks.
- **Section 10** has twelve profession tracks including Weaving and Logging. Materials accumulate as company-wide quantities. The personal locker manages equipment. Separate material bins and transfers between heroes would require new storage rules. These two suites do not measure profession profitability, the usefulness of crafted items across all 27 classes, or visual gathering readability.

## Live control during a veteran contract

`TestGuardianSwaps` starts a level-ten company in the final encounter of Alden’s third contract. It sends a leader change every 0.6 seconds and a party profile command every 1.1 seconds. It checks the combat clock, cast ownership, mana limits, cooldowns and the final contract credit. Each of three runs cleared the fight in 23.7 simulated seconds with 40 leader changes, six during a cast, 22 profile changes and 20 skill uses.

`TestGuardianHealerWindow` isolates one healer attack opportunity against that guardian. All other members have just attacked. With a 55-point reserve, Mira held fire at 54.2 mana and still cast Springwell for a badly injured companion, leaving 31.2 mana. She dealt 14 damage with a safe opening, held for a marked party member and resumed attacking once the party was clear. With threat protection on, Alden kept the guardian’s attention. With it off, the same 14 damage pulled the guardian onto Mira.

`TestGuardianProfilePriority` checks both orderings of guard and interrupt, a dangerous secondary caster out of interrupt range, an interrupt on cooldown and a ring the party has already escaped. A separate save test checks that a manual opening spell still hits exactly once when the player switches leader and reloads before impact.

Run from `server/cmd/mill_preview`.

```sh
go test . -run '^Test(Guardian(ProfilePriority|RelicThreat|FullHealth|CrossCast|Swaps|HealerWindow)|PlanGuide|Profile|Sentinel|Tactic|Hunt|Defeat|PartyProfile)' -count=3 -v
KITHLANDS_PILGRIMAGE=2048/profiles go test . -timeout 20m -run '^TestPilgrimage$' -count=1 -v
```

The 2048 profile campaign completed 290 encounters and 20 save checkpoints with no knockdowns. Minimum health was 33%. No aftershock triggered in this run. The coordinated party avoided that mechanic, so this seed alone cannot establish how difficult a less coordinated playthrough will be.
