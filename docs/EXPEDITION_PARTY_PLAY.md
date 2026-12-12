# Party orders and target selection

Press **T** or tap **Orders**. Choose a hero, edit **Normal** or **Boss**, tap **Target** to cycle the enemy preference, then save. **Auto** uses Boss while a boss or qualifying elite is engaged. **Shift+T** restores Auto for the whole party. **Shift+N** and **Shift+B** pin the party to Normal or Boss. A Boss pin changes the plan. A cooldown marked **Boss only** still waits for a qualifying fight.

Try **Lowest health %** on a damage dealer for ordinary packs and **Leader’s target** for a boss with adds. A healer can keep **Deal damage** and **Avoid aggro** enabled, reserve 35 mana and prioritize healing at 60% health. Healing can spend that reserve. The enemy preference only chooses whom to attack.

| Preference | Companion behavior |
| --- | --- |
| Leader’s target | Follow the party focus. This is the default for older profiles. |
| Nearest threat | Pick the closest eligible enemy to this hero. |
| Lowest health % | Finish the enemy with the smallest fraction of health left. |
| Casting first | Prefer the nearest enemy winding up an attack. |

Companions look for visible, living enemies already in combat within eight metres. Melee attacks need closer reach. Without a suitable alternative they fall back to the party focus. Movement respects formation, held positions and pursuit limits. An interrupt can cover the earliest reachable blast threatening the party even when the attack preference points elsewhere. The order of Interrupt and Guard still matters.

**Override one hero.** On their companion page, choose a target rule directly. This pins it across profile changes, retraining and reloads. **Use profile** clears that order. Existing personal orders stay pinned. Each [career](CAREER_ORDERS.md) remembers both saved profiles.

**Take over.** Press **F1**, **F2** or **F3** for the corresponding living party member, or tap their frame. Basic attacks follow your selected engaged enemy. When you switch away the hero resumes their standing orders. A cast already paid for keeps its original target and cooldown.

## Evidence and limits · December 12, 2026

- The focused Go run passed 39 tests and package vet. `TestProfileTarget*` checks automatic boss transitions, pins, reload, rejected inputs, blocked pulls, direct attacks, paid casts and emergency interrupts. `TestProfileEmergencyHandoff` starts the tank at four HP, switches to the healer, and returns during the heal while the tank interrupts. Run `go test . -run '^Test(Profile|OrdersReload|CompanionOrders|GuardianProfile|HeroRecovery)' -count=1` from `server/cmd/mill_preview`.
- [Chrome rehearsal](../client/e2e/expedition-party.mjs) with a disposable save reached `fresh-return`. Local proof in `client/tmp/party-orders-nJQgQv/` includes `before-edit.png`, `target-pinned.png`, `target-resumed.png`, `leader-2.png` and `leader-0.png`. The run checked Mira’s saved Nearest choice, a Casting first pin across a Boss switch, release to the Boss preference, direct control, return, reload and slot recovery. This was at camp.
- The earlier `client/tmp/touchqa-1797092652140.log` shows a combat handoff with Alden striking while Oren led and Oren attacking after control returned. That fight predates profile targeting. Chrome touch emulation leaves device latency and real tablet controls unverified. The new target rules have server combat coverage. A browser fight with several enemies and an actual boss transition remains a useful manual check.
