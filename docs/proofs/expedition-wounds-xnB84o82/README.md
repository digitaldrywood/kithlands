# Aftershock practice and guardian wounds

In the Mac browser package, double-click **Aftershock drill.command**. [Read the briefing](brief.webp) before pressing **Enter the fight**. The Nameless Pilot is already casting in the saved scenario. Each launch copies the fixture into a private temporary directory. Close the server with Control-C before relaunching for a new attempt. Reloading the page alone continues that copy.

## Three responses to one warning

[Chrome, top to bottom](counters.webp). The starting HP values are 89, 79 and 82.

1. **Daze (5)** interrupts the cast. Nobody takes damage. The Pilot is stunned.
2. **Bulwark (2)** protects all three. HP falls to 81, 70 and 73. No one is wounded. Enough heroes were caught to trigger a second circle.
3. **Leave the second circle** after taking the first blast. The leader escaped the aftershock. The party still has reduced healing from the initial hit.

[Mac Metal](native.webp) shows the first release, a successful dodge and recovery. [Portrait Chrome](portrait.webp) shows the briefing and the touch joystick run. [Both taps](touch.webp) produced the same health totals as the keyboard. This is touch emulation. A separate [native Android emulator run](../../EXPEDITION_ANDROID.md#december-13--aftershock-on-android) also passed the [joystick dodge and recovery](android.webp). Physical tablet timing and first-time player reactions remain unmeasured.

During a wound the health bar turns red and the party frame shows how much healing is lost and how many seconds remain. An urgent dodge timer takes priority over that text. The instruction to leave a circle [clears on resolution or interruption](notice.webp). The upper image shows the stale instruction and the lower image shows the correction after the same dodge.

## Combat rule

For a three-person company with signature abilities, a level-eight or higher multi-phase guardian inflicts a four-second wound on anyone caught unguarded by its primary warning. Leaving the area, breaking the cast or guarding the hit prevents the wound. A second primary refreshes it. The aftershock itself cannot apply or extend it.

The server reduces healing by 30% after bonuses and before limiting recovery to missing HP. Positive heals retain a one-point minimum. This covers ordinary heals, potions, technique bonuses and pulses. A full rest or knockdown clears the effect. The timer uses the existing saved cooldown map and follows the affected hero across control changes. Enemy health and base attack strength are unchanged.

## Matched Archivist replays

The driver earns the company, clears the wardens and saves at the Archivist. Each row starts from a fresh load of that seed's save with matching HP, mana, positions, clock and cooldowns. Both companions use Auto. The first two rows per seed differ only in healing reduction. The rotation without counters still spends mana on damage and emergency recovery. Each percentage is the lowest observed life fraction across the party.

| Seed | Player response | Minimum HP | Downs | Result | Seconds |
| --- | --- | ---: | ---: | --- | ---: |
| 2048 | Basic attacks with penalty disabled | 38% | 0 | Win | 45.0 |
| 2048 | Basic attacks | 0% | 3 | Wipe | 63.9 |
| 2048 | Rotation without counters | 28% | 0 | Win | 26.1 |
| 2048 | Regular rotation | 69% | 0 | Win | 21.6 |
| 9107 | Basic attacks with penalty disabled | 21% | 0 | Win | 42.3 |
| 9107 | Basic attacks | 0% | 1 | Win | 43.2 |
| 9107 | Rotation without counters | 39% | 0 | Win | 25.2 |
| 9107 | Regular rotation | 49% | 0 | Win | 19.8 |

The initial 40% trial knocked down the healer in the active wedge formation test. At 30% the party won with a low of 2% in wedge and 83% spread. The separate checkpoint test covers proactive Auto, manual rotation and a deliberate defeat followed by saving at camp, restoring orders, resuming the correct station and collecting one compass.

## All default trios

[216 replay results](trios.csv) cover all three tanks, three strikers and three healers in every role combination on seeds 9107 and 2048. Each seed starts from a single earned save at camp after round one of the contracts. The driver changes the roster through normal swaps, enables Auto and fights through the wardens with the regular rotation. Then it reloads each team's own Archivist save four times. The earlier reference pair above uses basic attacks on the way to the fight, so the two groups have different starting conditions even with Alden, Rook and Mira.

| Response | Wins out of 54 | Party wipes | Individual downs including wipes |
| --- | ---: | ---: | ---: |
| Basic attacks with healing penalty disabled | 40 | 14 | 44 |
| Basic attacks | 21 | 33 | 105 |
| Rotation without Daze or Bulwark | 54 | 0 | 1 |
| Regular rotation | 54 | 0 | 0 |

Teams with Oren wiped in all 18 basic-only runs with wounds and 14 of those runs without the penalty. Every Oren team won when the player used damage and recovery skills. This warrants checking Oren's default Boss orders under sustained damage. Gear, skill choices and encounter arrival state also vary across teams. These runs do not isolate a single healing trait.

## Whole journeys

[Selected campaign output](journeys.txt) includes eight complete fresh-start journeys and two trips to the Archivist comparison. The regular rotation took 320, 327 and 317 encounters on seeds 2048, 7331 and 9107 with minimum HP of 38%, 52% and 52% respectively. The slower rotation took 322 and 319 encounters on 7331 and 9107 with minima of 45% and 40%. Removing player counters but keeping other skills lowered the minima to 18% and 7%. No one fell on these seven routes.

On 9107 the basic-only company lost Alden against the Archivist, finished the rescue, saved, recovered at camp and completed all 335 encounters with 21 save checks. Different input timing changes patrol encounters and loot. The matched saves above are the closer comparison.

## Reproduce

Run from the repository root. The two Archivist comparisons include a deliberately losing branch and check that using counters still allows a clean win. The whole journeys also cover travel, recruitment and saved progress.

```sh
FIELD_PORT=20268 scripts/expedition.command build
bash scripts/expedition_browser.sh 20268
for response in --interrupt --guard --evade; do
  node client/e2e/expedition-party-battle.mjs 20268 --reckoning --brief "$response"
  node client/e2e/expedition-party-battle.mjs 20268 --reckoning --brief --tall "$response"
done
make validate-data
make balance-sim
GOFLAGS=-timeout=25m make test
cd server/cmd/mill_preview
go test . -run 'Test(GuardianWound|GuardianNoticeLifetime|Resonance|ReckoningRelease|PilgrimageProfilePacing|FieldConfluenceResumeEveryStation)' -count=1 -v
for mode in 2048/profiles-trios 9107/profiles-trios 2048/profiles-archivist 9107/profiles-archivist 9107/profiles-only 2048/profiles 9107/profiles 7331/profiles 7331/profiles-relaxed 9107/profiles-relaxed 7331/profiles-open 9107/profiles-open; do
  KITHLANDS_PILGRIMAGE=$mode go test . -run '^TestPilgrimage$' -count=1 -v -timeout=25m
done
```

For the Mac capture follow the [native fight procedure](../expedition-chorus-ixr3OeXN/README.md) with the current build port, FIELD_RECKONING_BOSS=wake_lord and FIELD_EVADE=1. The harness uses the right movement action after the first blast and releases it when the second lands.

## Validation notes

Two early full server runs exceeded the default ten-minute Go package timeout. An extended run took 616 seconds and exposed a stale assumption in the station recovery fixture. The manual route won, so it never exercised the intended camp recovery. We kept that victory as a separate test and had the recovery test withhold player specials on its first boss attempt. It now checks one defeat, a cold reload at camp and a successful retry. The full server suite passed with a 25-minute timeout, including a 547-second mill preview package run. The Make target now uses that timeout.

The subsequent opt-in trio extension ran separately with both seeds. The shared team helper also passed a targeted Vesper replay. Data validation, the balance simulation, focused Go race tests, vet, 880 client tests and the client production build passed. Vite still warns about large chunks in the legacy client.

```sh
(cd server && go vet ./cmd/mill_preview && go test -race ./cmd/mill_preview -run '^Test(GuardianWound|GuardianNoticeLifetime|ResonanceCounterplay|ReckoningRelease|PilgrimageProfilePacing)$' -count=1)
(cd server/cmd/mill_preview && KITHLANDS_COURT_SEED=9107 KITHLANDS_COURT_MATRIX=1 go test . -run '^TestCourtPressure$/^alden-rook-mira$' -count=1 -v)
(cd client && npx prettier --check e2e/expedition-party-battle.mjs && npm test -- --maxWorkers=2 && npm run build)
QA_AFTERSHOCK=1 QA_HEADLESS=1 scripts/expedition-android-qa.command play
```
