# Career playthroughs and follow-up timing

## What changes at level six

With a full trio, each personal signature now opens one five-second chance to use a class follow-up. Repeating the skill refreshes the window. A missed strike does not arm one. Attacks and heals from companions use the same checks as manual orders. Read the condition in Party → Powers. The action bar shows the name and time remaining. When a team link also becomes available on that button, its cue takes priority.

| Class | Follow-up | How to use it |
| --- | --- | --- |
| Mill Warden | Reap | Keep two engaged foes close after Crescent. Your next swing hits the other for 7. |
| Stonebreaker | Stagger | Strike before the enemy begins winding up. Delay the next attack by 0.65 seconds. |
| Dusk Knight | Defy | Strike after Eclipse while Bulwark is cooling down. Recover 1 second, doubled below half health. |
| Ember Mage | Ember | Follow Wildfire with a bolt that leaves its target below half health. Burn it for 8. |
| Pine Hunter | Draw | Shoot from at least four metres or target a rooted or stunned foe to recover 1.25 seconds on Ricochet. |
| Frostblade | Rime | Stay in melee after Cold snap. A hit during stun keeps the target rooted for another 1.4 seconds. |
| Springkeeper | Ripple | Time Springwell ahead of a hit. The first ally struck recovers up to 6 health if they survive. |
| Field Alchemist | Flux | While protected after Glass veil, strike or heal to send 6 mana to a depleted companion. |
| Fen Druid | Graft | Stay near combat. An automatic heal after Briar bloom hits the nearest engaged enemy within seven metres for 8. |

The existing save clock carries the remaining time for each hero and class. Death, Recall and changing the party clear the corresponding opportunities. An old save with no stored windows starts with none ready.

## Evidence

The origin audit started at empty character creation 27 times. Every combination reached level two after three encounters. No hero fell, with minimum health of 52% across 81 encounters. The original Rime Elf Field Alchemist spent 45.2 combat seconds in its route. Enemy damage and repeated automatic heals could cancel each other for multiple turns while an enemy had one health left. Solo healers now finish a reachable target in one hit when possible and leave an attack opportunity after a non-critical heal. The revised route spent 28.9 seconds in combat with minimum health still 57%. This remains the slowest opener.

The first veteran audit found that Defy, Draw and Ripple never triggered on any eligible path during the prepared Tempest run. The revised effects above make those triggers depend on a real defensive cooldown, spacing or control, and correctly timed pre-healing. On a repeat from the same level-15 campaign snapshot, all 27 paths completed a tier-three homeland contract on Normal and again on Tempest. Normal produced 74 activations across 18 combinations. Prepared Tempest produced 115 across all 27. Both had 117 encounters and zero knockouts. Minimum party health across the runs was 81% and 28% respectively. The assisted Normal driver saves group healing for HP below half, so no healer follow-up was needed there. The prepared driver also trains the tested hero's second specialization and spreads out the party. The two routes are different playstyles and cannot isolate difficulty alone.

The controlled battle test spends mana and resolves casting, basic attacks and damage at defined ranges and health thresholds. It exercises all 27 combinations under comparable conditions, including single-use checks and exact amounts. Separate tests cover expiry, Recall, save/reload, combat-only eligibility and the healer finisher. These checks and one route through the game cannot establish equal performance on every boss, party composition or seed.

Local proof is under `client/tmp/atelier-1797042248734/`. In a Chrome Web export, `careers-1797057050293-guide.png` shows the Reap description in Party → Powers and `careers-1797057050293-wave4.png` shows Reap and Ripple timers during Diving strike in The cracked sluice. `careers-1797057050293-battle.png` shows both flights cleared. These UI checks preceded the last three trigger adjustments. The metrics above are from `careers-1797057050293-{solo,suite,normal,tempest}.log`.

## Reproduce

From the server directory, use these opt-in commands. The last command builds a fresh campaign to the end of all third contracts, then replays each career on its own copy of the last save. It uses no XP, currency, gear or travel grants. The short controlled tests intentionally use battle fixtures.

```sh
go test ./cmd/mill_preview -run '^TestCareer(FollowThrough|Recovery|SoloMend)$' -count=1 -v
KITHLANDS_CAREERS=1 go test ./cmd/mill_preview -run '^TestCareerOrigins$' -count=1 -v
KITHLANDS_PILGRIMAGE=2048/careers go test ./cmd/mill_preview -run '^TestPilgrimage$' -count=1 -v
```

For an existing completed test campaign, use `KITHLANDS_CAREER_SAVE=/path/to/copy.json` and `KITHLANDS_CAREER_STYLE=normal`, `prepared` or `tempest` with `TestCareerContracts`. The harness copies the source before each subtest. Select a completed campaign with fresh talent choices for the training runs.
