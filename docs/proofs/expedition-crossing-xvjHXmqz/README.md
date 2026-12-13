# Getting to the back line

Mira could choose a safe spot six metres from the Steward, then walk
straight through him to get there. Watch where she ends up in the lower
right image. The top left is the old build. The other three pictures show
the route after the change.

![Mira crossing the hall in Chrome](steward.webp)

## Measure the whole walk

Use a disposable copy of the Boss drill. Set the target to lock_captain,
put Mira at (244, −108), fill Attack with 15 and give both engaged enemies
full health, 15 seconds of stun and a timer of 15. This isolates movement
from enemy pursuit. Record the distance from the healer to the Steward at
(246, −106) in each step response. His melee reach is 1.55 metres.

| Run | Closest sample | Settled |
| --- | ---: | ---: |
| Chrome at ef150614 | 0.55 m | 6.24 m |
| Chrome with the detour | 1.85 m | 6.24 m |
| Native Metal with the detour | 1.86 m | 6.24 m |

Snapshot timing varies. The Go tests also check each 50 ms movement tick.
The first detour tried to turn back when the Ink moth got in the way.
The final version uses the destination to keep the same midpoint around
the enemy as the companion turns. A trapped caster may wait if neither
side is clear. An explicit move or hold takes precedence. This does not
guarantee safety against a pursuing enemy.

![Mira at the start and finish on Mac](metal.webp)

## Try the class drill

The drill now lets the formation settle before the first swing. Kest,
Brin and Alden start 2.12, 5.99 and 6.24 metres from the Steward.
Tap each portrait to take over. The wide view in portrait orientation
accounts for nearby allies. Close zoom, reduced motion and photo mode
keep their own framing.

![Kest at the front and two allies at range on Metal](tablet.webp)

## Repeat the checks

Run from the repository root on codex/old-mill-3d. The Go tests use
the actual movement code. The browser tests use separate practice saves.

```sh
(cd server && go test ./cmd/mill_preview -run 'Test(Backline|CombatPosition|Tactics|Stormbreak|March|Ranged|Hybrid|EnemyRange|Frontline)' -count=1)
make balance-sim
make test
(cd client && npm test -- --maxWorkers=2 && npm run build)
FIELD_PORT=20365 scripts/expedition.command build
node client/e2e/expedition-party-battle.mjs 20365 --hybrids --headless --touch
```

[Before the camera adjustment](class.webp), both allies could fall off
the right edge while the tank was leading. The new camera measures how
far each nearby character stands to either side of the leader, then
centres the group. It keeps the same compass heading.

![Chrome touch switching between Kest, Brin and Alden](party.webp)

Chrome and WebKit both completed the four touch inputs. On desktop the
Copper Thief and Pine Hunter exchanged projectiles at 5.4 m. With Rook
leading, Alden still intercepted the boss during Stormbreak. These runs
use emulated touch on a Mac. They do not measure a physical tablet.

```sh
PLAYWRIGHT_BROWSERS_PATH="$PWD/client/tmp/handles-3dv53SLp/kit" node client/e2e/expedition-party-battle.mjs 20365 --hybrids --headless --touch --webkit
node client/e2e/expedition-party-battle.mjs 20365 --lane --headless
node client/e2e/expedition-party-battle.mjs 20365 --detour --headless
node client/e2e/expedition-landmarks.mjs 20365 --battle
bash scripts/expedition_browser.sh 20365
FIELD_PORT=20366 scripts/expedition.command app
codesign --verify --deep --strict client/tmp/expedition-20366/Kithlands.app
```

The local WebKit path is specific to this Mac. Omit the environment
variable to use an existing Playwright install. All saved practice
scenes were temporary copies. No personal adventure was loaded.

The native app is locally signed and occupies 146 MB on the build Mac.
The following runs start from disposable QA profiles. Set OUT to the
absolute path of an existing scratch directory.

```sh
for hero in rook fenn; do
  FIELD_FOUNDER=1 FIELD_RUPTURE="$hero" FIELD_PROOF="$OUT/$hero" \
    client/tmp/expedition-20366/Kithlands.app/Contents/MacOS/Kithlands
done
```

Reviewed warning, crest, impact and recovery in both landscapes. The web
and Mac capture scripts sample at different times. In Glasshouse Hollow
the browser crest image already showed loot, so it cannot verify the
spell peak. These are single-hero framing checks.

## Results for e4377622

Both full Go runs passed. The second covered the final movement logic
(629.793 s for mill_preview). The class drill setup changed after that
run started, so the final fixture also ran separately and under the race
detector. Balance simulation, the targeted race run, 880 client tests,
the client build and local app signature verification passed.

```sh
(cd server && go test ./cmd/mill_preview -run '^TestHybridDrill$' -count=1)
(cd server && go test -race ./cmd/mill_preview -run 'Test(Backline|CombatPosition|Tactics|Stormbreak|ResumeMarch|Ranged|Hybrid|Enemy|Focus|ProfileTarget|CompanionSafeBasic|BasicRange|GuardPost|Oathkeeper|FoundersRespond|SkillApproach)' -count=1)
node client/e2e/expedition-party-battle.mjs 20365 --cycle --tall --headless
node client/e2e/expedition-party-battle.mjs 20365 --reckoning --guard --tall --retry --brief --headless
```

The tall screen run switched enemy focus twice while keeping control of
Alden. The boss test guarded on the first attempt and interrupted on the
second. It measures automated inputs, not human reaction time.

Local proof directories under client/tmp/ include party-battle-yoCEKR
and party-battle-FA9nwi (hybrids-1.jpg through hybrids-4.jpg in Chrome
and WebKit), party-battle-AnUPnT (arrow.jpg and stone.jpg),
party-battle-4B77gU (passing.jpg and intercept.jpg), party-battle-1wTl2B
(lock_captain.jpg and lock_scribe.jpg) and party-battle-3Fo3Nh
(guarded.jpg, review.jpg and second.jpg).
