# Talent progression rehearsal

These headless simulations use temporary field sessions and in-memory JSON. The live cap is 15. No player saves or shipping progression tables change.

From server run `go test ./cmd/mill_preview -count=1 -v -run '^TestTalent(JourneyToSixty|LegacyProjection)$'`.

## Allocation and combat

TestTalentJourneyToSixty extends only its own copy of the XP curve. Above 15 it repeats the final 1,100 XP gap so every level has a distinct threshold. This spacing measures allocation correctness. It cannot estimate time to level 60. The simulation offers a point every level from 10 through 60, and retains technique ranks at the seventh, twenty-first and thirty-ninth point thresholds, now levels 16, 30 and 48.

Each class has four independent runs. Spend 31 in the named tree and 20 in the next tree cyclically, or distribute 17 in each for the hybrid. Every purchase uses the action offered by the talent book. All 2,448 purchases across 48 runs were legal. The 36 dedicated builds learned their final rank at level 40 and activated its effect at 60. All 12 hybrids gave up that effect. The test also checks the opening ability and apprentice upgrade before level 10.

The table reports one simulated level-60 primary cast at half party health on a stationary, full-health target at close range. Healers report total party HP restored, other roles report damage to the selected target. A single cast cannot establish sustained throughput, build balance or a winning specialization. The log also measures damage received from a 100-point heavy hit at low health, attack speed and threat per 100 damage. All four combinations of these measurements were distinct within every class.

| Class key | First | Second | Third | Hybrid |
| --- | --- | --- | --- | --- |
| cleave | Fortress 95 | Reprisal 96 | Torrent 83 | 93 |
| flame | Ash veil 323 | Combustion 393 | Sunfire 284 | 337 |
| spring | Wellspring 512 | Undercurrent 434 | Rapids 473 | 475 |
| ward | Mountain 87 | Quarry 91 | Rampart 82 | 91 |
| chain | Woodcraft 237 | Stalking 277 | Deadeye 213 | 233 |
| barrier | Remedies 248 | Alchemy 217 | Glasswork 238 | 235 |
| frost | Rimeguard 244 | Winter hunt 250 | Glacier 250 | 244 |
| bloom | Wildgrowth 259 | Heartwood 245 | Briars 245 | 271 |
| leech | Nightfall 94 | Bloodlust 126 | Moonfall 82 | 120 |
| oath | Mercy 254 | Vigil 212 | Judgment 224 | 223 |
| song | Ballad 229 | War chant 269 | Fanfare 219 | 237 |
| anchor | Bastion 85 | Pursuit 92 | Locksmith 80 | 82 |

## Compatibility cases

TestTalentLegacyProjection serializes legacy campaigns with a fully allocated leader, a partly allocated alternate, a reserve hero, fractional rested credit and existing reset fees. Replacing the talent schedule directly would invalidate historical allocations. The second column shows what the old schedule grants at that threshold. The third shows the new budget after a confirmed free rebuild with level 15 still the limit.

| Live level | Old points | Rebuilt points |
| --- | --- | --- |
| 1 | 0 | 0 |
| 9 | 16 | 0 |
| 10 with 4 XP of prior curve credit | 20 | 1 |
| 10 | 21 | 1 |
| 14 | 45 | 5 |
| 15 | 51 | 6 |
| 15 with 2,301 excess XP | 51 | 6 |

At the last checkpoint the unguarded simulation would immediately expose level 17. The rehearsal keeps lifetime XP intact and exposes it only as each cap opens. It exercises the caps 15, 16, 17 and 20, including a capped kill, a later rested kill and repeated JSON round trips. It isolates capped rested units because the current kill logic can discard unused bonus credit when there is no XP room.

## Before integrating

- [ ] Approve a real level curve and technique unlock levels. Measure early class actions and alternative builds on solo, party, boss, retreat and resource-limited routes. Include both internal forks, both techniques, and different equipment and encounter ranges.
- [ ] Define a versioned save migration. Validate old data with its original rules first. Preserve each hero and career slot, rank strings, technique, lesson, reset history, fractional effects, active and reserve vitals, and earned level credit. Test dormant careers and credited heroes with partial training. The rehearsal applies previous XP credit only to heroes fully trained with the company.
- [ ] Present a choice at camp with old and new points, techniques and lost ranks visible before confirmation. Keep the existing allocation by default. A confirmed conversion consumes the free rebuild only for that career. Reject replayed, cancelled, wrong-class and stale actions. Decide the policy for unspent old points and further purchases while keeping a build.
- [ ] Use one career-aware budget for purchases, combat, validation, roadmap and HUD. Never attach old validation to unrelated careers. The test wrapper models one book at a time. The live party must support mixed old and new builds concurrently.
- [ ] Gate exposed levels on tested content. Bank excess company and personal XP without re-awarding it. Preserve rested fractions at the cap during kills, logins and offline stays. Check mentor and reserve rewards for duplication when a cap opens.
- [ ] Verify a production save copy, interrupted write, repeated load and rollback before release. Exercise the choice on Mac and browser. Require independent gameplay, equipment, class and profession validation for every newly playable level band.
