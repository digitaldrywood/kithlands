# Party control and combat pressure

A player who times defensive skills can complete long Normal routes without a knockdown. A prepared party also recovers between pulls. The same roster can wipe on a single unguarded fight. This pass fixes two unintended ways to bypass or misapply difficulty. It leaves enemy health, attack power, healing rates, unlocks and the solo curve untouched.

## Two reproducible faults

**Guard post immunity.** Rook earned 61 threat per test shot against a tank with 22 passive threat. With the same unobstructed shot, the enemy and focus readout chose Rook at 3 and 4 m from the leader. At 4.1, 5, 6, 7 and 7.9 m they incorrectly chose the tank. The threat forecast also ignored that rival. After the fix all seven shots drew attention, challenging drew it back and a downed Rook could no longer be targeted. Outside close formation only living contributors with a clear line of sight inside the existing 11 m pursuit range are eligible. A post by itself cannot start a fight.

**Returning quarry.** Recall ends pursuit before closing a homeland visit. Previously the search for an active target skipped a returning creature. All nine paid hunts left a live enemy in the homeland after recall, where a solo replay could meet it. After the fix none did. Re-entering Visit restored each paid call at full health without a new cost. This keeps the optional encounter separate from recruitment.

## Campaign runs

The [older 438-encounter run](../../PILGRIMAGE.md) and [veteran pressure comparison](../../STORMBREAK.md) covered different routes and equipment. For this comparison both full Normal journeys use seed 9107 and the same command driver before and after the two fixes. They start at hero creation and progress through nine origins, both bells, vaults, Far Roads, Confluence, three return voyages and all third contracts with earned progression. They do not cover every side activity. Each journey includes 20 saves. The driver knows the answers, reacts about every 0.9 seconds, prioritizes interrupts, uses guard and heals injured allies. Manual means the driver chooses active skills and companions retain their basic actions. Profiles enables automatic Normal/Boss switching alongside those player actions.

| Policy | Encounters | Combat seconds | Lowest member HP | Knockdowns | Aftershocks / hits |
| --- | ---: | ---: | ---: | ---: | ---: |
| Player + Auto | 294 | 1,781.1 | 50% | 0 | 0 / 0 |
| Player + manual companions | 304 | 1,899.4 | 16% | 0 | 58 / 81 |

All 40 [checkpoint summaries](campaigns.txt) matched before and after. Neither scripted route posts its damage dealer outside formation or abandons a rare hunt. Both can still finish without a down. The manual run’s first 16% low came by completion of the nine origin journeys, well before the third contracts.

Separate fresh tests of [all careers](../../RECRUITMENT_AND_RECOVERY.md) completed 27 founder and 27 recruit journeys. Across their 162 solo fights the minimum HP ranged from 51% to 94%, with no downs. The lowest was Rook’s ward path in both roles. No changes to solo skills or enemy stats were needed.

## Controlled encounters

These smaller tests isolate decisions using synthetic companies. Each row covers nine different homelands. The level-six group brings the two lure ingredients and walks from camp to the local workshop and onward via Follow. The level-ten group has two prior clears per veteran contract and equips rolled gear through ordinary commands. Both use Alden, Rook and Mira in a column. At the start of a fight, travel input stops. With no player skill input the directly controlled hero can still use basic attacks. The player resumes navigation between fights. Auto companions select active skills using their saved Normal and Boss priorities. Manual companions keep only basic actions and the assigned target priorities. An active driver adds the same skill decisions as the campaign. A down counts a previously living slot reaching zero, including a full wipe and recovery in one tick.

| Scenario | Skills | Clears | Downs | Median low HP | Median combat |
| --- | --- | ---: | ---: | ---: | ---: |
| Hunt · Normal | Basics only | 0/9 | 27 | 0% | 19.3 s |
| Hunt · Normal | Auto only | 9/9 | 0 | 36% | 22.3 s |
| Hunt · Normal | Player only | 9/9 | 0 | 81% | 9.3 s |
| Hunt · Normal | Player + Auto | 9/9 | 0 | 70% | 9.0 s |
| Hunt · Tempest | Basics only | 0/9 | 27 | 0% | 16.3 s |
| Hunt · Tempest | Auto only | 7/9 | 9 | 10% | 26.4 s |
| Hunt · Tempest | Player only | 9/9 | 0 | 72% | 9.3 s |
| Hunt · Tempest | Player + Auto | 9/9 | 0 | 73% | 9.0 s |
| Veteran · Normal | Basics only | 0/9 | 27 | 0% | 37.9 s |
| Veteran · Normal | Auto only | 9/9 | 0 | 60% | 59.9 s |
| Veteran · Normal | Player only | 9/9 | 2 | 68% | 31.6 s |
| Veteran · Normal | Player + Auto | 9/9 | 0 | 74% | 28.3 s |
| Veteran · Tempest | Basics only | 0/9 | 27 | 0% | 27.5 s |
| Veteran · Tempest | Auto only | 9/9 | 9 | 0% | 132.3 s |
| Veteran · Tempest | Player only | 8/9 | 3 | 41% | 33.6 s |
| Veteran · Tempest | Player + Auto | 9/9 | 0 | 41% | 33.9 s |

The [144 attempts](pressure.csv) contained 390 encounters and 131 downs. Of these, 108 downs came from the deliberately weak basics-only control. With Auto alone, Rook and Mira’s Tempest hunts wiped the party and every veteran Tempest contract cost one down. The slowest Auto-only veteran fight sequence was Mira’s at 207 seconds of combat. With player skills alone, Oren’s Normal contract cost two downs and Brin’s Tempest contract wiped the party. Player + Auto cleared every controlled row with no downs. Median low HP is the median of the lowest individual percentage reached in each attempt, including zero for a down. Combat duration includes failures.

All 144 results matched across the threat correction. None of these policies manually posts a companion. A first diagnostic stopped Mira’s passive-leader Tempest run after 250 decisions. Repeating the full nine-board group with the 600-decision ceiling used here confirmed it was a slow clear. For a separate positioning comparison see [Stormbreak](../../STORMBREAK.md).

**Remaining difficulty question.** Long Normal campaigns still heavily reward highly coordinated play. These tests show a difference between playing actively and relying on companions, but do not establish a typical human failure rate. The targeted fixes correct the observable loophole and replay obstruction. They do not make skilled players take a mandatory loss.

## Reproduction

Run from `server/cmd/mill_preview`. The matrices are opt-in and use isolated saves.

```sh
GOMAXPROCS=2 go test -count=1 -run '^Test(GuardPostThreat|RecallDuringRareHunt)$' -v
GOMAXPROCS=1 KITHLANDS_CAREERS=1 go test -count=1 -timeout=10m -run '^Test(RecruitAcrossCareers|CareerOrigins)$' -v
GOMAXPROCS=2 KITHLANDS_CONTROL_PRESSURE=1 go test -timeout=15m -count=1 -run '^TestControlPressure$' -v
GOMAXPROCS=2 KITHLANDS_PILGRIMAGE='9107/profiles,9107/manual' go test -timeout=35m -count=1 -run '^TestPilgrimage$' -v
```
