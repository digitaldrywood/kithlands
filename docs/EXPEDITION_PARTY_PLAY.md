# Party orders and target selection

Press **T** or tap **Orders**. Choose a hero, edit **Normal** or **Boss**, tap **Target** to cycle the enemy preference, then save. **Auto** uses Boss while a boss or qualifying elite is engaged. **Shift+T** restores Auto for the whole party. **Shift+N** and **Shift+B** pin the party to Normal or Boss. A Boss pin changes the plan. A cooldown marked **Boss only** still waits for a qualifying fight.

**Choose what to save.** The cooldown policy applies to automatic skills. Basic attacks still follow Deal damage, mana and threat rules.

| Choice | Ordinary fights | Bosses and qualifying elites |
| --- | --- | --- |
| When ready | Follow the skill list | Follow the skill list |
| Save burst | Keep heals, barriers, interrupts and guards available. Skip offensive specials and casting a spare heal just for damage. | Follow the skill list |
| Boss only | Withhold all special skills, including healing | Follow the skill list |
| Hold | Manual special skills only | Manual special skills only |

For a tank, enable interrupt and guard alongside a strike, then choose **Save burst**. Keep the Boss plan on **When ready**. A healer who needs to cover the party in every fight should use **When ready** or **Save burst**. [See the editor](proofs/expedition-party/burst.webp).

Try **Lowest health %** on a damage dealer for ordinary packs and **Leader’s target** for a boss with adds. A healer can keep **Deal damage** and **Avoid aggro** enabled, reserve 35 mana and prioritize healing at 60% health. Healing can spend that reserve. The enemy preference only chooses whom to attack.

| Preference | Companion behavior |
| --- | --- |
| Leader’s target | Follow the party focus. This is the default for older profiles. |
| Nearest threat | Pick the closest eligible enemy to this hero. |
| Lowest health % | Finish the enemy with the smallest fraction of health left. |
| Casting first | Prefer the nearest enemy winding up an attack. |

Companions look for visible, living enemies already in combat within eight metres. Melee attacks need closer reach. Without a suitable alternative they fall back to the party focus. Movement respects formation, held positions and pursuit limits. An interrupt can cover the earliest reachable blast threatening the party even when the attack preference points elsewhere. The order of Interrupt and Guard still matters.

**Override one hero.** On their companion page, choose a target rule directly. This pins it across profile changes, retraining and reloads. **Use profile** clears that order. Existing personal orders stay pinned. Each [career](CAREER_ORDERS.md) remembers both saved profiles.

**Before switching.** Hover over your own frame or tap it on a touchscreen. [On handoff](proofs/expedition-party/README.md#inspect-before-switching) shows the plan your hero will resume. Hold another frame to inspect that companion without taking over.

**Take over.** Press **F1**, **F2** or **F3** for the corresponding living party member, or tap their frame. Basic attacks follow your selected engaged enemy. When you switch away the hero resumes their standing orders. A cast already paid for keeps its original target and cooldown.

**Overlapping attacks.** With evasion enabled, companions try to leave both warning circles in one move. In a narrow space they can step past the first ring, wait for it to land, then double back before the second hit. The turn needs a clear path, enough time at the hero’s current speed and room to stay near the leader. You still have to move the hero you control.

**Healing under pressure.** If the tank finishes your target while another enemy attacks, the healer can still act on that same combat tick. A healer following a saved profile uses the same health threshold for basic healing in combat even when the enemy moves out of reach. Between fights, the healer can top up allies. A manually ordered Mend keeps that healer busy until the channel finishes, including when you take over or switch away. Other heroes remain free to act.

**Time Bulwark for the pull.** Wait until the attackers you want to draw are fighting your party and within eight metres of the tank. Bulwark holds their attention even if they move farther away. Late arrivals can still chase a healer through the shield. Watch the target frame to see who takes over when the taunt ends.

**Watch for new enemies.** Avoid aggro checks threat separately for each enemy. If a new enemy joins during an automatic chained shot, the paid first shot still lands on a valid target. The extra hit is skipped if it would break the threat limit. A downed tank’s old threat gives no protection. Directly ordering the shot leaves that decision to you.

## Evidence and limits · December 12, 2026

- The focused Go run passed 39 tests and package vet. `TestProfileTarget*` checks automatic boss transitions, pins, reload, rejected inputs, blocked pulls, direct attacks, paid casts and emergency interrupts. `TestProfileEmergencyHandoff` starts the tank at four HP, switches to the healer, and returns during the heal while the tank interrupts. Run `go test . -run '^Test(Profile|OrdersReload|CompanionOrders|GuardianProfile|HeroRecovery)' -count=1` from `server/cmd/mill_preview`.
- [Chrome rehearsal](../client/e2e/expedition-party.mjs) with a disposable save reached `fresh-return`. Local proof in `client/tmp/party-orders-nJQgQv/` includes `before-edit.png`, `target-pinned.png`, `target-resumed.png`, `leader-2.png` and `leader-0.png`. The run checked Mira’s saved Nearest choice, a Casting first pin across a Boss switch, release to the Boss preference, direct control, return, reload and slot recovery. This was at camp.
- [Live Chrome boss handoffs](proofs/expedition-party/README.md) exercised keyboard and touch-emulated controls during combat with Scrip and the Ink moth. Rook switched targets under direct control, resumed attacking Scrip on handoff and returned to Normal as soon as the boss fell. The remaining guard became the objective. Physical tablet responsiveness remains unverified.


### Save burst replay

The December 12 build at staging port 19706 passed `node client/e2e/expedition-party.mjs 19706` through fresh-return. In Chrome, tapping Save burst, changing the reserve and targeting rule, copying and undoing, then saving retained the three edits. The party switched leaders, reloaded, copied Normal to Boss and returned from a fresh slot. See `client/tmp/party-orders-5TCIUU`. Tests `TestProfileSaveBurst` and `TestProfileSaveBurstSupport` cover guarding, interrupting, saving a strike until an elite engages, holding a spare offensive bloom, emergency healing and a preemptive barrier.

### Profile edge cases

The cases in `server/cmd/mill_preview/profile_edges_test.go` cover a late extra target with and without tank attention, control changes during Mend, repeated chip damage outside attack range, an exact boss mana reserve, the tank falling and an urgent interrupt while the new leader is healing. Before the fixes a newly engaged target took an unapproved 25 damage, a basic heal spent 7 extra mana during Mend, and a single missing HP could trigger a 7-mana heal above a 60% threshold.

Replaying all 144 [control pressure trials](proofs/expedition-pressure/README.md) after this pass preserved the clear and down counts for each attempt. Sixteen individual records changed in timing or minimum HP. For example, the Auto-only Normal veteran median low moved from 60% to 55%. The linked table is the earlier threat audit.

Run from `server/cmd/mill_preview` with `go test -count=1 -run '^TestProfile(HealingWhile|MendAlready|ChainLate|BossReserve|TankDownThreat|InterruptOnHandoff)'`.
