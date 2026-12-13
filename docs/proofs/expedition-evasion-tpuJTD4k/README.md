# Going around Stormbreak · December 13

Rook leads. The player has selected Scrip, but a red warning separates Alden and Scrip. With **Dodge blasts** enabled, Alden now follows the rim into melee range. He checks the flank for walls and other active circles before moving. He waits if both sides are closed or his destination is dangerous. A held companion stays put. The player still has to move Rook.

![Metal comparison at 1.5, 1.1 and 0.4 seconds remaining. Previous build above, revision below](metal.webp)

[Chrome desktop](desktop.webp) · [Chrome touch emulation](touch.webp)

## Interception

The disposable save places the Tempest opening in the Iron Steward hall with interrupts disabled for the tank. This deliberately combines two encounters to isolate movement. The server uses the configured Stormbreak radius of 2.4 m and duration of 2.2 seconds. No script moves Alden after load.

| Run | Observed time left when Alden entered melee range |
| --- | ---: |
| Previous server, Metal and Chrome | Never during the cast |
| Revised server, Metal | 0.72 s |
| Revised server, Chrome | 0.95 s |
| Revised server, Chrome portrait | 0.91 s |

These are sampled snapshots. Timing varies with frame delivery. On the previous server the best measured Chrome gap before impact was 6.20 m. On the revision it was 1.38 m. The leader and focus stayed unchanged. The browser trace checks every warning snapshot for exposure. Rook took damage when left standing in the circle. The native capture used a temporary frame observer in a copy of the staged game. Both native runs read copies of one save. Physical tablet testing remains open.

The six intercept and regroup cases failed before the change. The first revision stalled at a wall and an overlapping circle. The final tests cover both walls, no exit, a second warning, an unsafe destination, orders to hold position and the ordinary step limit. The local steering rule does not plan a complete path through a maze of moving hazards.

## Encounter checks

[252 Vesper results](vesper.txt) include all 27 default trios on seed 9107 and all nine Mira trios on seed 4096. Each team earned its checkpoint and reloaded it for seven scripted responses. The counts below are for seed 9107. A wipe counts as three knockdowns.

| Player response | Knockdowns | Wipes |
| --- | ---: | ---: |
| Regular or slower rotation, 27 runs each | 0 | 0 |
| Guard or interrupt, 27 runs each | 0 | 0 |
| Basic attacks, healer at 80% | 9 | 2 |
| Basic attacks, healer at 90% | 7 | 1 |
| Basic attacks, healer at 60% | 9 | 0 |

All 63 Mira runs on seed 4096 finished without a knockdown. These samples cannot establish human reaction times or a universally best healing threshold.

[108 veteran trials](contracts.txt) use level-ten fixtures on nine boards and three seeds. Normal cleared 27/27. Tempest with column orders cleared 19/27. Tempest with spread and mobile tactics cleared 27/27. The archived "previous" variant disables the Tempest opening and cleared 16/27. Several tactics change together between column and mobile. To isolate steering, a separate Go overlay restored field_march.go from 6197eb08 and omitted the new detour test file. The 27 mobile results matched across both builds for completion, combat ticks, encounter count and minimum health.

## Replay

~~~sh
FIELD_PORT=20205 scripts/expedition.command build
node client/e2e/expedition-party-battle.mjs 20205 --detour
node client/e2e/expedition-party-battle.mjs 20205 --detour --touch
node client/e2e/expedition-party-battle.mjs 20205 --brief --heritage
(cd client && npx prettier --check e2e/expedition-party-battle.mjs && npm test -- --maxWorkers=2 && npm run build)
make balance-sim
make test
cd server/cmd/mill_preview
go test . -run 'Test(Tactics|Profile|StormbreakInterception|PartyBattleFixture)' -count=1
KITHLANDS_COURT_SEED=4096 KITHLANDS_COURT_MATRIX=1 go test . -run '^TestCourtPressure$/.*-mira$' -count=1 -v -parallel=3 -timeout=20m
KITHLANDS_COURT_SEED=9107 KITHLANDS_COURT_MATRIX=1 go test . -run '^TestCourtPressure$' -count=1 -v -parallel=4 -timeout=20m
KITHLANDS_VETERAN_PRESSURE=1 go test . -run '^TestVeteranPressureMatrix$' -count=1 -v -timeout=20m
~~~

The full Go run covered the gameplay change. After refining the test fixtures, the targeted Go tests, race checks, vet, Chrome handoff and both detour replays passed. The client suite passed 880 tests. The Vite build retained its chunk size warning.

~~~sh
cd server
go vet ./cmd/mill_preview
go test -race ./cmd/mill_preview -run 'Test(TacticsPassWarning|TacticsWarningCorridor|StormbreakInterception|PartyBattleFixture)$' -count=1
~~~
