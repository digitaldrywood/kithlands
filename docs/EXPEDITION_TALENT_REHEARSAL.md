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

## Earned solo comparison

From server run `KITHLANDS_SOLO_TALENTS=1 go test ./cmd/mill_preview -count=1 -run '^TestPilotSoloTalents$' -v`. Seed 101 starts a fresh Alden Mill Warden, completes the bakery, origin, watch, class lesson, regional supply and winter roads, then returns to vote for the family watch. The vote reached 1,190 XP and level 10 at 1,712.8 simulated seconds. After testing the ferry and repairing the alarm, the pilot saved at camp with 1,247 XP and all talent points unspent. This isolates the effect of allocating points at level 10. It does not measure how spending them earlier changes leveling.

The route to that save took 1,813.8 seconds, including 1,112.3 moving outside combat, 320.4 in combat and 381.1 on everything else. The pilot covered 5,202 m in short movement steps, entered 53 encounters, used three rations, fell to a minimum 58% HP and had zero downs. The server clock excludes human reading and navigation decisions. The 24 replays across three schedules all fork from the same save and do not add unique playtime.

Each build spent all available points at camp and challenged the level 10 Hookmaster using active skills. The pilot alternates pilings, avoids the incoming chain and attacks during openings. The delayed response stands in the first impact, then resumes dodging. Times below run from challenge start to defeat, including movement to the first piling.

| Build | Clean live / proposed (s) | First impact taken live / proposed (s) | Minimum HP after impact live / proposed |
| --- | --- | --- | --- |
| Fortress | 19.5 / 19.5 | 26.9 / 26.9 | 44% / 41% |
| Reprisal | 18.6 / 19.5 | 26.9 / 26.9 | 41% / 41% |
| Torrent | 17.7 / 19.5 | 26.0 / 26.9 | 41% / 41% |
| Hybrid | 18.6 / 19.5 | 26.0 / 26.9 | 42% / 41% |

Clean runs kept full HP with no potion. Taking the first impact cost one potion and a third opening. The live budget was 21 points with two earned technique ranks. The proposal gave one point and no technique ranks. Techniques need a full party to activate. The eight other learned entries stayed the same. With one point, the proposed hybrid starts identically to Fortress. These results cover one timing puzzle and one class. The level 12 and 15 Reckoning enemies require a trio, so there is no equivalent solo comparison there.

## Earned party comparison

From server run `KITHLANDS_PARTY_TALENTS=1 go test ./cmd/mill_preview -count=1 -timeout=25m -run '^TestPilotPartyTalents$' -v`. The fresh seed 2048 route visits all nine origins, finishes the roads, brings Alden, Rook and Mira to the Confluence, then completes Second Tide before doing contract rounds. The usual prepared pilgrimage completes two contract rounds earlier and arrives at High Water at level 14. Delaying those assignments lets all three heroes meet its opening enemies at level 12.

Each camp save holds unspent points. Three independent copies buy all available ranks down the first tree, continue into the next tree when the first is complete, and choose the first technique if eligible. The pilot fights from spread formation with the same gear and companion orders. The original party continues to the next save without taking XP, drops or upgrades from either comparison.

The level 12 save has 2,737 company XP and 2,733 training on each hero. All three could spend 36 points and learn rank two of their technique on the live schedule. The proposal gave each hero three points and no technique. The table separates the first six encounters at equal levels from the full High Water run, which reached level 13. Combat times exclude movement outside combat.

| Encounter set | Live / proposed combat (s) | Live / proposed tank damage taken | Live / proposed minimum party HP |
| --- | --- | --- | --- |
| High Water opening | 46.8 / 51.9 | 94 / 92 | 59% / 54% |
| Entire High Water | 163.9 / 190.8 | 379 / 473 | 59% / 54% |
| Black Flood replay | 150.6 / 193.1 | 350 / 673 | 86% / 63% |

Three contract rounds brought the company to level 15 at 5,250 XP. The heroes still had 4,321, 4,472 and 4,637 training, all level 14. The first Black Flood clear raised those totals to 5,478, 5,622 and 5,780. Only the replay qualifies as a level 15 comparison. Each hero could spend 51 points and learn rank three on the live schedule. The proposal allowed six points. Spending four satisfies the minimum for a technique, but the proposed training requirement is still level 16.

The route to the final camp save took 7,709.6 simulated seconds, including 4,532.3 moving outside combat and 1,753.5 in combat. The pilot recorded 358 encounters and zero downs. The six comparison runs also had zero downs and used no potions. Combat windows can merge or split as groups die at different speeds. The live Black Flood replay counted 17 separate windows and the proposal counted 14. Compare whole runs rather than dividing by those counts.

### Earlier technique at level 14

The early trial changes only the first technique threshold from level 16 to 14. The talent book requires its first threshold to follow the fourth point, earned at level 13. The level 10 solo fights and level 12 party departure are controls. All eight solo results and the High Water results matched the proposal exactly.

At level 15 the earlier technique kept the six-point budget. The party used Turn the mill 16 times, Cinder rain once and Undertow once. Black Flood combat took 193.9 seconds compared with 193.1 using the original proposal. Tank damage fell from 673 to 657, minimum party HP stayed at 63%, and the party needed no potions or revives. The earlier unlock added a meaningful decision without removing the challenge in this run. A second trio and an alternate technique choice would help establish how much the reward varies across classes. These results cover one prepared trio and one seed.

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

At the last checkpoint the unguarded simulation would immediately expose level 17. The rehearsal keeps lifetime XP intact and exposes it only as each cap opens. It exercises the caps 15, 16, 17 and 20, including a capped kill, a later rested kill and repeated JSON round trips. This early rehearsal isolates capped rested units. TestRestedCapKeepsUnspentCredit separately exercises the live behavior, which keeps unused credit in the save and prevents spending or earning more at the cap.

## Proposed camp rollback

The free rebuild stores the old class slot’s rank strings, forks, technique and fractional effects. A confirmed rollback at camp restores those fields only. Earned XP, newly earned levels, rested units, lesson progress, other classes and heroes, gold and paid reset history remain current. The proposed build is then held for one final return. Resuming it restores that allocation under the new budget and closes the trial. A second free reset or a second rollback is rejected.

TestTalentLegacyProjection now saves and reloads on both sides of that choice. It checks mismatched classes, missing confirmation, broken ranks, invalid fractions, duplicate commands and a rollback after capped XP and a later rested kill. The test stores both allocations in its own JSON wrapper. The shipping configuration keeps the camp migration inactive.

## Camp decision and staged levels 16–20

From server run `go test ./cmd/mill_preview -count=1 -v -run '^Test(Talent(CampOptIn|MixedCamp|DormantConversion|LegacyProjection)|BandTwenty(Matrix|Overflow)|RestedCapKeepsUnspentCredit)$'`. The staged expansion tests use cumulative thresholds of 6,300, 7,760, 9,400, 11,220 and 13,220 XP. The older level 60 allocation study above uses different spacing. The same 2,301 excess XP would reach 16 on this staged curve when opened. No live save uses either set of new thresholds.

TestTalentCampOptIn loads seven temporary saves through the game’s normal writer and loader. Existing unlocked careers keep their original talent schedule and unspent points by default. A player who declines can keep spending under the original schedule. At camp, compare spent points, unspent points, learned ranks and technique changes on read-only before and after panels. Choosing the new schedule clears that career’s allocation once for free. At level 9, that means a trial with zero points until level 10. At capped 15, a hero holding 51 points can try a six-point build. Restoring the original build brings back the old allocation and budget. Returning to the trial a final time closes the choice.

The decision belongs to one hero and class. The camp rejects cancelled or replayed decisions and confirmations made in combat, with a different class or after learning another rank. Reloading clears the pending decision. A later paid reset still advances the original fee schedule. In the reset fixture, spending 10 gold advances the fee to 15 gold. Switching back does not refund the 10 gold or restore the lower price. The dormant class test checks two careers on one hero and rejects an allocation from a different career sharing the same slot.

## Camp API rehearsal

The test supplies a private talent book when loading a temporary legacy save. The production loader has no activation option and rejects an expansion save. The optional talent_plan save field keeps career eligibility, backup allocations, earned level credit and the action sequence. The pending confirmation stays in memory. Never run the prototype against a player's normal save slot.

When enabled, each active hero at camp can have a roster[].talents.conversion entry. A missing entry means there is no decision available. Display a separate action for the mode and pass its open string unchanged through the normal mastery action channel.

| Mode | Button | Result on confirmation |
| --- | --- | --- |
| rebuild | Try a free rebuild | Save this career’s old allocation. Start with the proposed point budget. |
| restore | Restore my old build | Restore the original allocation and keep the trial for one final return. |
| resume | Keep my trial build | Return to the trial. Close this choice permanently. |

Opening the decision returns a read-only before and after talent panel for that hero. Keep the live allocation in place while comparing the columns. Show spent and available points, learned ranks and the chosen technique in each column. Warn explicitly when an ability will be lost. Separate the free decision from ordinary reset costs. Previewing costs nothing. Submit the returned confirm or cancel string. Close stale dialogs when the decision changes or disappears, including after a party handoff or reserve swap.

Always use the latest reset and purchase actions in the live panel. The server binds these actions to the displayed revision, hero and class. The current and subsequent ordinary reset prices are reset_cost and next_reset_cost. A free conversion, rollback or final return leaves both prices and the party wallet alone. Replaying a previous purchase or reset cannot spend another point or charge another fee.

TestTalentMixedCamp uses server input and frames, changes the controller, benches and recalls a converted hero, reloads the mixed company, simulates a failed publish and checks that the previous save is intact. It checks each party member’s ability roadmap and combat technique using that member’s own schedule. The Godot talent screen shows a free comparison only when a conversion is offered. Headless checks cover the original screen and the three comparisons at desktop and compact sizes. Browser inspection and human testing remain open.

Generate a disposable fixture from the gated test, then run the existing talent panel test with that fixture. The file must be a new path. Each mode has an open state, such as rebuild_open, and a comparison state, such as rebuild. The trial entry represents the closed decision. Each value can replace Alden’s talents in an isolated browser test frame.

```sh
export KITHLANDS_CAMP_FIXTURE="$(mktemp -d)/camp.json"
(cd server && go test ./cmd/mill_preview -count=1 -run '^TestTalentMixedCamp$')
godot --headless --path godot --script ../scripts/field_talents_test.gd
rm -- "$KITHLANDS_CAMP_FIXTURE"
rmdir "$(dirname "$KITHLANDS_CAMP_FIXTURE")"
unset KITHLANDS_CAMP_FIXTURE
```

## Hybrid and companion comparison

Run the founder command below twice. Add `KITHLANDS_STANCE_AUTO=1` on the second run to enable party profiles and restrict the driver to the leader’s skills. Each of the 38 openings now tests 11 points in each tree separately and a 4/4/3 split, each with the earned stance on and off. The private level 20 fight uses staged gear and XP. The two modes differ in both companion control and driver access.

| Orders | Fights | Mean combat seconds | Median party health floor | Lowest health | Downs | Wipes |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Manual, all builds | 304 | 25.11 | 59.5% | 0% | 4 | 0 |
| Manual, hybrid subset | 76 | 24.99 | 60.5% | 8% | 0 | 0 |
| Auto, all builds | 304 | 22.06 | 72% | 51% | 0 | 0 |
| Auto, hybrid subset | 76 | 22.23 | 72% | 51% | 0 | 0 |

In the 16 Kest and Vara Frostblade encounters, all four manual downs involved the tank. Those Auto parties stayed at or above 68% HP. Check earned equipment and different enemy groups before tuning the class. These repeated simulations add no measured campaign time.

## Founder stance comparison

Run from server with `KITHLANDS_STANCE_MATRIX=1 go test ./cmd/mill_preview -count=1 -p 1 -parallel 1 -v -timeout=75m -run '^TestFounderStanceMatrix$'`.

TestTalentBandActivation separately checks the opt-in loader. A fresh founder uses the new schedule. A previously capped trial at 7,321 XP keeps six purchased ranks and gets the seventh point on reaching level 16. An existing legacy build stays in place until the character confirms a free rebuild. A paid reset inside the trial still counts after restoring the old build. The live loader rejects trial saves.

The 38 legal founder pairings earned level 3 through normal inputs in 7,028.3 simulated seconds combined, including 977.8 in combat. From those saves, staged XP advanced three separate builds per founder through levels 9 to 20. Each had zero points at 9 and spent one per level from 10 onward, including the first technique choice at 16. This verifies 1,254 rank purchases. It does not measure time to earn levels 4 to 20.

A separate fork of each founder save started at staged level 20 with level 15 gear. All 38 completed their personal drill by player commands, selected the new stance at camp and reloaded, taking 3,183.8 simulated seconds combined. Test setup then supplied two companions and level 20 gear. Each of the three founder paths faced the same staged cf04 pursuit with and without the earned stance. Companions followed their first tree. The driver prioritized the founder’s signature skill, dodged warnings and re-engaged after melee dodges. Results include corrected reruns for the Mira brush prompt and Frostblade re-engagement.

The 228 encounters took 5,726.9 simulated combat seconds with four downs and no wipes. Every founder issued at least one signature action. Each cell gives median combat seconds / lowest party HP percentage, in the tree order above. Changed counts paired fights where the stance changed the time, health floor or founder’s remaining mana at log precision. A difference does not imply an improvement. Compare within a class, since founder and party composition vary.

| Class key | I | I alternate | II | II alternate | III | III alternate | Changed |
| --- | --- | --- | --- | --- | --- | --- | --- |
| cleave | 26.2/66 | 26.2/66 | 26.6/54.5 | 26.6/54.5 | 26.1/54.5 | 26.1/54.5 | 0/12 |
| ward | 24/83 | 24/82 | 23.9/83 | 24/83 | 24/83 | 24/83 | 11/12 |
| leech | 26.4/59 | 26.4/65 | 27.3/57 | 27.3/52 | 27.3/54 | 27.3/52 | 9/9 |
| anchor | 30.2/48 | 31.2/48 | 30.1/48 | 31.1/48 | 31.3/48 | 31.6/48 | 3/6 |
| flame | 29.2/44 | 25.8/55 | 26.9/40 | 25.9/40 | 25/55 | 22.7/56 | 9/9 |
| chain | 24.4/68 | 24.4/68 | 23.5/70 | 23.5/70 | 23.5/68 | 23.5/68 | 0/9 |
| frost | 30.7/22 | 41.4/0 | 27.6/18 | 28.3/18 | 27.1/18 | 28.1/18 | 9/9 |
| song | 19.6/62.5 | 21.6/59.5 | 21/68 | 22.2/65 | 20.9/68 | 23.1/65 | 12/12 |
| spring | 24.1/27 | 24.1/27 | 22.8/59 | 22.8/59 | 22.3/59 | 22.3/59 | 3/9 |
| barrier | 23.5/40.5 | 24/41.5 | 24.8/55 | 25.6/56 | 23.4/65.5 | 23.1/48 | 6/6 |
| bloom | 22.7/41 | 22.7/61 | 25.1/54 | 24.5/69 | 23.2/54 | 23.2/62 | 9/9 |
| oath | 23.3/57 | 23.3/57 | 23.4/60.5 | 23.4/60.5 | 24.1/56.5 | 24.1/56.5 | 4/12 |

Frostblade had all four downs. Kest lost a party member in the alternate stance on trees I and II, and Vara did on both versions of tree I. Stonebreaker parties stayed above 80% health in 23 of 24 runs. Check pressure and positioning before changing either class. The Warden and Hunter pairs showed no difference on these measures. These are deterministic headless results, with no human play hours or live balance changes.

## Warden and Hunter opening moves

Run from server with `go test ./cmd/mill_preview -count=1 -v -run '^TestMaster(OpeningTradeoffs|Thread|DrillParty)$'`. TestMasterOpeningTradeoffs compares 16 isolated casts in a staged level 20 trio with two nearby enemies. Tests use the skill readiness check and resolve a single cast without advancing companions, basic attacks or enemy movement. These figures measure the immediate decision only.

Alden spent 9 mana either way. Crescent dealt 39 damage to each foe and added 70.2 threat to the primary target. The healer kept that target’s attention. Keel strike dealt the same 39 to the primary and added 140.4 threat, drawing that foe off the healer. It left the second foe untouched. The focused strike buys threat on one target while sacrificing area damage and secondary threat. A larger threat deficit may require a taunt.

Kest spent 18 mana per successful shot. Ricochet hit for 79 and bounced for 55 against two pursuing foes at up to 9 m in the fixture. Thread the eye dealt 79 to one enemy and could open against an idle target at 9.1, 11.5 and 12 m. Ricochet could not make those shots. Both rejected 12.1 m with no mana loss or cooldown. Use the extra reach before closing in. Staying within 9 m against a nearby pair forfeits the bounce without gaining damage.

## Before integrating

- [ ] Approve a real level curve and technique unlock levels. Measure early class actions and alternative builds on solo, party, boss, retreat and resource-limited routes. Include both internal forks, both techniques, and different equipment and encounter ranges.
- [ ] Define a versioned save migration. Validate old data with its original rules first. Preserve each hero and career slot, rank strings, technique, lesson, reset history, fractional effects, active and reserve vitals, and earned level credit. Test credited heroes with partial training and validate a copy of a deployed save. The rehearsal applies previous XP credit only to heroes fully trained with the company.
- [ ] Present a choice at camp with old and new points, techniques and lost ranks visible before confirmation. Keep the existing allocation by default. A confirmed conversion consumes the free rebuild only for that career. Reject replayed, cancelled, wrong-class and stale actions. Show the old spending option and make the final return explicit.
- [ ] Use one career-aware budget for purchases, combat, validation, roadmap and HUD. Never attach old validation to unrelated careers. The headless test selects each hero’s book independently. Verify the same interactions on the rendered talent screen.
- [ ] Gate exposed levels on tested content. Bank excess company and personal XP without re-awarding it. Preserve rested fractions at the cap during kills, logins and offline stays. Check mentor and reserve rewards for duplication when a cap opens.
- [ ] Verify a production save copy, interrupted write, repeated load and rollback before release. Exercise the choice on Mac and browser. Require independent gameplay, equipment, class and profession validation for every newly playable level band.
