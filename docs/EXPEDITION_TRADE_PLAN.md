# Trade paths on the road to 60

These are proposals for the [leveling plan](EXPEDITION_CLASSIC_AUDIT.md). The game currently ends at 15. Existing recipes and guild projects give the proposed quests a starting point. New story beats, rewards, fallback suppliers and character-level gates below remain to be built. The IDs identify work for an agent, not new save keys.

## One journey, 30 active hours of trade play

A representative founder takes Blacksmithing and Alchemy, uses their associated Mining and Herbalism access, learns Cooking and First Aid, and buys occasional farm produce or catches a fish. The player can replace any of those choices. Track one company clock across hero switches. A player who prefers combat can spend those hours on a parallel hunting or quest route and still reach 60.

| Hero levels | Hours in band | What to measure on the example route |
|---|---:|---|
| 1–9 | 1 | Learn a trade, find the first material, make a bandage, equip a useful piece. |
| 10–19 | 3 | Repair the kiln, supply a ferry, try a different ore source and sell the surplus. |
| 20–29 | 4 | Practice a specialty, make a field upgrade, earn the lining and fill a partner order. |
| 30–39 | 6 | Choose a quench, test a remedy and route materials between two settlements. |
| 40–49 | 7 | Restore the public furnace, commission missing components and gear a companion. |
| 50–59 | 9 | Complete an Artisan trial, secure a core and assemble the final component. |
| **Total before 60** | **30** | **One route within the proposed 240 hours. Optional level-60 projects add no time to this budget.** |

Charge a profession quest to the trade budget, even if the journal tracks it. If a hunt already earned its time under combat, count only the subsequent processing and delivery. Record active gathering, crafting, planning and delivery separately. Exclude waiting for crops, AFK time and offline rest. If the route runs short, add choices and useful outputs before increasing material counts. If it runs long, shorten the repeated step.

## What carries forward

The [trade school](../shared/field_professions.json) allows two primary selections per hero. Alchemy, Weaving and Tailoring grant Herbalism access. Blacksmithing and Enchanting grant Mining access. Leatherworking grants Logging and Herbalism access. Mining, Herbalism and Logging can also be selected directly. Associated access should let a hero gather what their own trade needs without spending a third slot. Reserve specialist conclusions for heroes who invest in the relevant trade. Fishing, Farming, Cooking and First Aid use no primary slots.

Hero level below gates a proposed story offer. The second number gates the work a hero personally performs. R denotes the existing profession level used by [recipes](../shared/field_economy.json). S denotes personal skill from 1 to 300, currently used only for Cooking and First Aid. Preserve the distinction between profession level, secondary skill and guild standing. Do not put a new character-level lock on a recipe people already know. Before releasing each quest, check the actual recipe gate, station and trainer location in the running game.

## Primary work orders

Each row contains three separately resumable assignments. A → B → C gives their order. Each assignment needs its own offer, objective, confirmation, reward and re-entry point. Rows can be implemented independently using an NPC substitute for every outside component. The final column names a failure the owning agent must reproduce.

| ID and trade | A · first useful result | B · field decision | C · optional mastery | Required test |
|---|---|---|---|---|
| TR01 Alchemy | 4/R1 · Brew mint and sage for a miller. Keep a second dose and learn the next herb source. At 10/R2 find the leak at Silver Reed Shrine and earn Moonrush draught. At level 12, test the panes at the Shares and keep one charm mould for a tank, damage dealer or healer. | 22/R2 · Distill dewheart with honey or purchase a prepared base. Test a single-use antitoxin at the infirmary. | 46/R5 · Complete a Glasswing pin order and choose an antidote or a longer ward for the expedition. | A party lacking a poison dispel can use the dose. A healthy target spends nothing. |
| TR02 Blacksmithing | 5/R1 · Forge a Stonecut edge from two iron. Offer a fitted tool to heroes who cannot wield it. | 12/R2 · Smelt blackglass from starslate and iron. Repair the cracked kiln for tongs and Cora’s fireclasp pattern. Forge the fitted belt from Nightsteel and Star slate. | 34/R3 · Test a brine or sap quench on a discarded casting, then stamp a Fired ram crest. | A wrong quench costs practice scrap only. A caster receives a usable alternative. |
| TR03 Weaving | 4/R1 · Recover the Towrope knot pattern and rig a rescue line at the mill. Keep the knot. | 18/R2 · Choose a reinforcing cord or a wider bag lining for a ferryman. Use flax linen from a tailor or the guild. | 42/R5 · Weave a Cinder sash and fit a harness that carries spare rope on rescues. | The trial works with full bags. Capacity changes cannot strand items on unequip. |
| TR04 Tailoring | 4/R1 · Spin flax and mint into linen. Dress a cold watchkeeper and keep a roll. | 21/R3 · Use dewheart or a commissioned lining for a storm cloak. Choose the next lookout by its weather. | 46/R5 · Return with the repaired cloak for a Keeper’s mantle fitting and earn a hood appearance. | A plate wearer can finish, learn the appearance and send the cloth piece to an eligible ally. |
| TR05 Enchanting | 7/R1 · Make iron ink and restore a faded ferry marker. The reopened route reveals a damaged ward. | 25/R2 · Fit a defensive or ranged brocade to a loaned item using ink and weircloth. | 48/R5 · Inscribe a River glyph on a companion’s eligible item and recover the old inscription as a pattern. | Refuse an incompatible item before consuming ink. Confirm replacement and preserve the previous choice across a cancelled preview. |
| TR06 Leatherworking | 5/R1 · Cure trout and sage into riverhide. Patch a dockhand’s boots. | 24/R3 · Follow torn tracks to a flooded trail. Make Cobbler’s runners or lend a pair to the guide. | 45/R5 · Guide a caravan over wet ground and earn an interchangeable saddle covering. | The fishing supplier is optional. A hero without a mount can bank the covering and finish. |
| TR07 Mining | 3/R1 · Compare iron seams by the mill and a quarry. Leave a survey mark and take ore home. | 19/R3 · Choose a safe shallow vein or a guarded crystal cut. Supply a Geode guard order. | 44/R5 · Brace a fault with commissioned planks or earned supports. Open a shortcut to the forge. | Depleting a seam never invalidates the clue. Rewards count only one delivered shipment. |
| TR08 Herbalism | 3/R1 · Press mint and reed samples with a blotter. Mark a safe harvesting patch. | 20/R3 · Identify dewheart in the field or grow a sample through a nursery order. Leave a cutting. | 43/R5 · Restore the patch, finish a Mothwing pendant order and unlock a nursery cutting for future brews. | An exhausted patch offers a second source immediately. Harvesting cannot duplicate a quest sample. |
| TR09 Logging | 4/R1 · Split two fallen timbers into a plank and replace a broken board at the ferry. | 23/R3 · Follow pitch marks, select a fallen heartwood trunk or salvage a stranded boat, then build a Pilgrim’s crook. | 46/R5 · Choose where to place a flood barrier. Revisit both banks and claim the surviving ferry’s timber contract. | Both choices leave a viable crossing, a timber source and a way home. Reloading never charges the lumber twice. |

## Field tests at levels 8–10

These follow-ups use earned characters and keep the production cap at 15. They do not complete the higher-level B or C assignments.

| Trade | Playable follow-up | Evidence |
|---|---|---|
| TR03 Weaving | At level 8, take a rubbing and gather reed for Tess. | [Reedshade visor](proofs/expedition-visor-QK3HwBFp/visor.webp) fits 38 starts. The time saving varied by class. |
| TR04 Tailoring | At level 10, inspect Jory’s cuff and keep a second roll of linen to stitch a poison remedy. | [Fernwick pad](proofs/expedition-fern-J8LcuUD4/fern.webp) saved 2 HP against the Rime ooze and 8 against living ink in one matched pair of encounters. |
| TR06 Leatherworking | At level 10, gather pitch with a pruning saw and choose between permanent shoulders and a temporary party coating. | [Towpath harness](proofs/expedition-haul-jyQP1mde/harness.webp) left 58 HP against the Seal cutter compared with 54 for the coating and 52 for neither. |

## Common work orders

| ID and trade | A · first useful result | B · field decision | C · optional mastery | Required test |
|---|---|---|---|---|
| TR10 Fishing | 3/R1 · Make a fly from flax and sage. Land a trout and keep the next cast. | 18/R3 · Read two currents. Send a pike to the smokehouse or a river pearl to the dock workshop. | 42/R5 · Complete a Pike scales order and chart a deep pool that offers a second pearl source. | A failed cast never completes a delivery. An interrupted trip can restart at either bank. |
| TR11 Farming | 3/R1 · Compost apple and mint, sow flax and supply the first bandage order. | 16/R3 · Divide a harvest between next season’s seed and the local kitchen. Keep enough to replant. | 40/R5 · Deliver Orchard fleece, then save a frost-struck plot and unlock a shared seed reserve. | Spending the last seed exposes a recovery job. A missed harvest never blocks the story behind a real-world timer. |
| TR12 Cooking | 2/S1 · Turn an apple into a ration and serve it after combat. Compare the result with bought food. | 20/S50 · Feed ferry hands with fish or a seasoned game dish. Name the meal bonus before serving. | 48/S225 · Deliver two orchard chowders for Artisan training, then lead a relief kitchen. Already-trained cooks get credit for the exam. | Eating interrupted food gives no bonus. Two meals replace rather than stack. Confirm one training payment and no repeated exam. |
| TR13 First Aid | 2/S1 · Make a flax bandage at a workbench. Treat an injured hero after a pull and check recovery. | 20/S50 · Choose between cover and a quick rescue. Apply a honey wrap and escort the patient to shelter. | 48/S225 · Deliver two Moonblossom bandages for Artisan training and establish a field infirmary. Honor prior certification. | Movement and incoming damage interrupt the channel. Switching leader cannot bypass the treated hero’s cooldown. A retry must not require self-harm. |

TR13 · Before the next horn requires level 11, First Aid 25 and the Weaver’s Wrap lesson. Compare the quickstrip with flax after consecutive pulls. Check interruption, the shared one-minute cooldown and reloading a pinned recipe.

For TR12 and TR13 test 49/50, 124/125 and 224/225 before and after reload. Journeyman costs 3 gold at 50. Expert requires the matching manual at 125. Artisan requires two matching samples at 225. Verify caps 75/150/225/300 and gains 5/3/1/0 on orange/yellow/green/gray recipes. Try paying with exactly the fee, one gold short, a different hero’s training and the wrong manual. A town work order should cover the fee if the player is broke. Buying the finished product should satisfy an ordinary delivery but never award personal craft skill.

TR08 adds a level 12 Herbalism lesson for Coldpenny salve after A White Ribbon. Test both stains, a spent coating, expiry and handing control to a companion. A protected hit should cost health and spare the healer a cleanse. A second curse should require normal treatment.

TR07 adds a level 12 Mining lesson for Star filings. Test both survey orders and a missed cut. A miner can reinforce an item with the result. An enchanter can instead use a crystal or amber socket. Compare identical encounters before treating an upgrade as useful.

TR10 has an extra level 12 lesson between the first cast and current reading. Elin teaches the Reed chime after a steady release at the Silver pike jetty. Verify that landing the second fish gives no credit, reloading keeps the line, the owner receives the pattern, and a healthy party keeps the chime.

TR11 adds a level 11 order at Cider Row. Test both compost and an irrigated neighboring bed. The apple must yield root gold before sage can follow it on the original plot. Tess teaches seed preparation at Farming 2, with planting at Farming 3.

## Optional epic conclusions

**The Kiln That Remembers** continues TR02 through the [audit’s six milestones](EXPEDITION_CLASSIC_AUDIT.md#7-crafting-that-tells-a-story). At 22 recover a lining from a shed plate or a salvage order. At 46 reopen the furnace with one personal component and two commissions. At 55 take the guardian route or assemble the heartstone from five guaranteed contract fragments. At 60 demonstrate the level-34 quench and sign a fitted sidegrade. The protective quench guards an ally after a successful interrupt. The second quench refunds part of a resource cost. Compare both against a same-band boss item on the same encounter before setting percentages.

**The Last Ferry** continues TR12 or TR13. At 55/S250 accept the evacuation manifest and choose a kitchen or a field ward. At 60/S300 provision three crossings, or triage passengers on three boats. Each successful crossing earns a permanent checkpoint. An optional dangerous shortcut saves a boat trip. The ferry town remembers the decision with a feast table or a staffed aid station. Award a reusable feast pattern or a decorated medic kit. Neither grants a permanent combat advantage over an untrained party.

A hero with the required craft can finish either applicable chain without another human or an alt. Outside partners supply components, never a personal mastery demonstration. Every other trade can contribute an order and earn a maker’s mark. Missing a rare roll always awards one fragment toward its stated fallback. For each five-fragment objective test four, five and six qualifying clears, direct drop plus fragments, abandoning, a full bag and replaying the turn-in.

## Agent assignments and release criteria

| Owner | Deliver independently | Integration check |
|---|---|---|
| Trade rules | Shared gates, trainer offers, commission quotes and saved checkpoints. Publish example inputs first. | Two primary slots remain intact. A common skill never consumes one. Associated gathering cannot silently confer unrelated mastery. |
| Food and recovery | TR12 + TR13 and their exam recognition. Start with the two first assignments. | A new founder earns, uses and replenishes both supplies, then reloads with correct counts and skill. |
| River and forest | TR07–TR11, alternate sources, supply and depletion checks. | The materials needed by other teams remain obtainable on a new save, a depleted map and a route without a specialist. |
| Workshops | TR01–TR06 using the common order format and supplied test materials. | Repeat with earned materials, a limited purse, no shared gear, and each unsupported armor type. |
| Journey and economy tests | Run independently with no content edits. Report source, amount, cost, XP and final use for each component. | Check all 36 distinct primary pairs plus single-trade and trade-free runs. Verify each pairing permitted by training rules. Test solo, trio, specialist in reserve and class changes. |

One integrator owns shared catalogs, localization IDs and save schema. Each content owner supplies isolated records, expected payouts and focused tests. Connect records through the server, then verify the same costs and available actions in Godot. Do not award an order twice after a crash. If a delivery takes the last item required by another accepted order, explain which order will be short before confirming.

Record time to first useful output, paid orders versus harvested ingredients, unused materials, gold after resupply, hours worn per upgrade and the longest run without progress. Compare the self-found and funded versions of the same path. If buying inputs and selling the result back to the same NPC can create unlimited profit, revise the quote. If an item becomes obsolete before a first-time player can make it, move its lead earlier or add a use for its materials.

Implementation references include [guild projects](../shared/field_projects.json), [discovered patterns](../shared/field_patterns.json), [guild exchange](../shared/field_exchange.json), [training rules](../server/cmd/mill_preview/field_school.go) and [provision checks](../server/cmd/mill_preview/field_provisions_test.go).
