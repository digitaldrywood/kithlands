# Choosing a class and holding formation

Nine homelands offer 38 starting combinations. Each hero keeps their original three choices. The new choices follow them.

| Hero and ancestry | Tank | Damage | Healer |
| --- | --- | --- | --- |
| Alden · Riverfolk Human | Mill Warden | Pine Hunter | Springkeeper, Oathkeeper |
| Rook · Lava Cinderkin | Stonebreaker, Dusk Knight | Ember Mage | Oathkeeper |
| Mira · Brightleaf Elf | Mill Warden | Pine Hunter | Springkeeper, Fen Druid |
| Brin · Cragborn Dwarf | Stonebreaker, Mill Warden | Ember Mage, Skald | Oathkeeper |
| Kest · Skyrill Birdfolk | Ironbound | Pine Hunter, Frostblade | Fen Druid |
| Fenn · Tideglass Merfolk | Ironbound | Frostblade, Skald | Field Alchemist, Springkeeper |
| Vara · Rime Elf | Dusk Knight | Frostblade, Skald | Field Alchemist |
| Oren · Reedhart Treant | Mill Warden, Stonebreaker | Skald | Fen Druid |
| Sol · Nightforged Ogre | Dusk Knight, Stonebreaker | Ember Mage | Oathkeeper |

[Compare three new kits](classes.webp) · [See the party in combat](party.webp) · [Compare two projectiles on Mac](lane.webp)

## What to try

Start as Alden. Compare the Springkeeper’s cloth and stronger group healing with the Oathkeeper’s plate and single-ally protection. As Brin, try switching from Stonebreaker to Skald. For a tank that can hold several enemies in place, try Kest or Fenn.

| Class | Level 2 | Level 4 with a full party |
| --- | --- | --- |
| Ironbound | Heel lock pins one opponent for 1.2 seconds. | Lockdown roots engaged enemies within 4 metres for 2.5 seconds. A root stops movement. Ranged enemies with a clear shot can still fire. |
| Skald | Upbeat brings the next basic attack 0.8 seconds closer. | Quickstep hits one enemy and speeds up the party’s basic attacks for 3 seconds. Only a Pine Hunter tracks animals. |
| Oathkeeper | Pledge heals one ally and reduces their next hit by up to 3 for 4 seconds. | Intercede heals the group and reduces the most injured visible ally’s next hit by up to 8 for 5 seconds. |

Compare the base effects before spending talent points. A full Springkeeper heal restores 16 plus twice the party level per ally. Intercede restores 7 plus the party level. Oathkeepers can craft eight Dawnsteel armor pieces through Blacksmithing.

## A small game-making experiment

1. Run the class drill. Switch from Kest to Brin and watch where Kest stands. The controlled character stays under your control. In open space a bow user can fire from 8 metres and a healer can attack from 7.
2. Find `combatPosition` in [firing_lane.go](../../../server/cmd/mill_preview/firing_lane.go). It starts at the enemy and looks for a spot with a clear view. Change one spacing value in a local branch, restart the server and compare the same encounter.
3. Find the Copper Thief in [field_combat.json](../../../shared/field_combat.json). The server checks reach and obstacles and resolves damage. The [Godot shader](../../../godot/basic_shot.gdshader) shows the shot traveling. Changing the drawing cannot make a second hit.
4. Look at [field_classes.json](../../../shared/field_classes.json), [field_roster.json](../../../shared/field_roster.json) and [field_talents.json](../../../shared/field_talents.json) to see how the game connects ancestry, lessons and equipment. The stable class ID selects the career. A shared trait reuses a basic skill and save slot. A hero can never pick two classes using the same slot.

## Playtest notes

In Chrome the Ironbound held the Iron Steward at 1.4 metres. After switching to Alden the target panel showed 6.2 metres, with Kest still taking the attacks. In an isolated test encounter a Pine Hunter and Copper Thief exchanged an arrow and a stone at 5.4 metres. The native capture shows both flights. The server applies damage once when an attack resolves. The flight is visual, so moving after the shot cannot undo it.

When following a quest route, a solo melee hero closes on a ranged attacker who interrupts the trip. On a manual ground move the player keeps control and can explicitly engage instead. Guard posts and direct movement take priority over automatic formation. Obstacles and tight corridors may narrow the spacing. Wedge and spread aim for at least 1.35 metres between the rear allies. A column can pack more tightly.

The class picker was exercised for all 38 choices in desktop Chrome and with touch emulation, including creating, saving and restoring an Oathkeeper. All 38 simulated starting journeys reached level two without a down. The corresponding recruitment routes also passed. We checked the tide projectile using a substitute shooter in a private Mac scene. Its actual enemy attack is covered by the server test. Physical Android hardware was not tested.

### Reproduce the checks

```sh
FIELD_PORT=20304 scripts/expedition.command build
bash scripts/expedition_browser.sh 20304
node client/e2e/expedition-headwear.mjs 20304 --paths
node client/e2e/expedition-headwear.mjs 20304 --paths --touch
node client/e2e/expedition-party-battle.mjs 20304 --headless --hybrids
node client/e2e/expedition-party-battle.mjs 20304 --headless --hybrids --touch
node client/e2e/expedition-party-battle.mjs 20304 --headless --lane
(cd client && npx prettier --check e2e/expedition-party-battle.mjs e2e/expedition-headwear.mjs && npm test -- --maxWorkers=2 && npm run build)
make validate-data
make balance-sim
make test
(cd server && go vet ./cmd/mill_preview && go test -race ./cmd/mill_preview -run '^Test(FrontlineFallback|CombatPosition.*|Enemy.*|Ranged.*|Focus.*|HybridApprentices|HybridDrill|HybridIntercede|HybridControlAndTempo|GuardPostThreat)$' -count=1)
(cd server/cmd/mill_preview && KITHLANDS_CAREERS=1 go test . -run '^Test(CareerOrigins|RecruitAcrossCareers|TechniqueSignatures|CareerCatalog|HybridClassTraining|HybridClassIdentity|HomelandTraining|CareerFollowThrough|AllClassLessons|CompanionCareers)$' -count=1 -timeout=12m)
```

The broad balance simulator exercises the original campaign. The field tests exercise Expedition. In the parallel field run, five scenarios needed corrections. Three involved melee travel interrupted by a ranged patrol. One campaign driver needed to issue Engage after a ground click. The fifth expected a defeat the new spacing prevented. The recovery test now deliberately crowds both companions together and declines counter prompts, then resumes the defeat save and clears the fight with normal tactics. All five were rerun successfully.
