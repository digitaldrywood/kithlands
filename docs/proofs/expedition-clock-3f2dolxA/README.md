# Will the shield last?

Open **Aftershock drill.command** in a browser package. Watch the party
portraits while the Pilot casts. Press **2** to protect the party with
Bulwark. The blue label means the shield should last through the next
hit on that hero. The number is the time to impact. You can still take
damage. Press **F8**, retry and press **5** to interrupt instead.

![Red warnings at 2.3 seconds, then blue Guard labels at 2.1 seconds on Mac](guard.webp)

In this test the old shield had 2.31 seconds left and the cast had 2.30.
The next step of the simulation can use up to 0.05 seconds. Both timers
can reach zero together. Go removes expired shields before applying the
hit. A check for a positive shield would wrongly hide the warning.

The server now allows a full step of margin when it predicts protection.
A short shield may be refreshed slightly early. Manual Bulwark hints,
automatic tank responses and the healer's Barrier all use the same rule.
A low-health trigger by itself still waits for the current shield to end.
The warning checks who the guard actually covers. An early tank's personal
shield cannot turn a companion's warning blue.

## What happens on pause

The top image shows the previous build after closing the drill menu.
The three portraits and the Pilot all show 0.0 seconds. The server still
had 1.298 seconds left. In the new run, below, the server had 1.361
seconds left and all four clocks showed 1.4. The two encounters were
paused at slightly different times.

![Previous and current Chrome frames while the resume request is delayed](resume.webp)

The Go server sends the maximum elapsed time it will apply on the next
request. Godot uses it to limit how far it animates between replies.
For example, pause polling for 1.2 seconds at the start of a 2.3-second
cast. The display stops at 1.9 because the server can advance at most
0.4 seconds. Opening the drill menu restores the last confirmed 2.3.
Resuming this drill consumes no simulation time until the following poll.
An ordinary adventure still uses the normal server step limit on return.
The change does not rewind a real hit or extend a boss timer.

## Reproduce it

Run in the 3D checkout. Pick an unused build port and keep the package
path printed by the second command. The native test needs Godot, Python 3
and a desktop display. It writes a temporary copy and captures under
`client/tmp/aftershock-clock-*`. It never starts the normal Play launcher.

```sh
FIELD_PORT=20368 scripts/expedition.command build
bash scripts/expedition_browser.sh 20368
bash scripts/expedition_clock.sh "$PACKAGE"
node client/e2e/expedition-party-battle.mjs 20368 --reckoning --guard --retry --pause-clock --brief --headless
```

The browser test opens the review panel, visits settings, waits longer
than the incoming cast and compares the cast bar pixels. It holds the
resume request for another 700 milliseconds and checks that the first
reply still has the same warning. Using the previous build on port 20365
failed the pixel check. Both Chrome and WebKit passed with the new build.
WebKit held the same 1.230 seconds across resume. The Mac test measured
the 0.4-second limit, restored 2.3 seconds, verified Bulwark was offered
while Daze was cooling and checked coverage on all three party frames.

![Guard on the first attempt and interrupt on the second in tall touch mode](touch.webp)

## Additional checks

```sh
make balance-sim
make test
(cd server && go vet ./cmd/mill_preview)
(cd server && go test -race ./cmd/mill_preview -run 'Test(ShieldThroughImpact|SupportShield|BulwarkCoverage|CounterHint|Impact|DrillReplay|Resonance|Tactics|ProfileTarget)' -count=1)
(cd client && npx prettier --check e2e/expedition-party-battle.mjs && npm test -- --maxWorkers=2 && npm run build)
shellcheck scripts/expedition_clock.sh
godot --headless --path godot --script "$PWD/scripts/field_save_queue_test.gd"
godot --headless --path godot --script "$PWD/scripts/field_sections_test.gd"
PLAYWRIGHT_BROWSERS_PATH="$PWD/client/tmp/handles-3dv53SLp/kit" node client/e2e/expedition-party-battle.mjs 20368 --reckoning --guard --retry --pause-clock --brief --headless --webkit
node client/e2e/expedition-party-battle.mjs 20368 --reckoning --guard --retry --tall --brief --headless
node client/e2e/expedition-party-battle.mjs 20368 --hybrids --headless --touch
node client/e2e/expedition-party-battle.mjs 20368 --reckoning --interrupt --headless
node client/e2e/expedition-landmarks.mjs 20368 --battle
FIELD_PORT=20369 scripts/expedition.command app
codesign --verify --deep --strict client/tmp/expedition-20369/Kithlands.app
```

The local WebKit path above is specific to this Mac. Use Playwright's
default browser installation elsewhere. Chrome and WebKit use simulated
touch. The rehearsals measure automatic inputs, not player reaction time.

The native app passed local ad hoc signature verification and ran with
separate QA profiles. Both the app and browser showed the warning circles
over the orchard and the reef. The browser captured the reef crest after
the foe dropped loot, too late to compare the peak effect. The native
timing check uses Metal. A separate Compatibility run also passed the
clock test but logged a GL texture binding warning.

```sh
for hero in rook fenn; do
  FIELD_FOUNDER=1 FIELD_RUPTURE="$hero" FIELD_PROOF="$OUT/$hero" \
    client/tmp/expedition-20369/Kithlands.app/Contents/MacOS/Kithlands
done
godot --path godot --rendering-method forward_plus --rendering-driver metal --resolution 1280x720 --max-fps 60 --script "$PWD/scripts/field_hud_cost.gd" -- "$OUT/frame.json" "$OUT/hud"
```

OUT is a fresh scratch directory. The HUD cost test used the first init
reply from a disposable battle.json drill as frame.json. In 120 frames
the cooling slot drew 120 times, and the eight idle slots, rail, purse,
overlay and sheet each drew 20 times. The timer test is separate.

### Local captures

Under `client/tmp/` the Chrome baseline and revision are in
`party-battle-hM95QL` and `party-battle-deIIys` (pending.jpg).
`party-battle-45ZPJj` is the failing cast bar comparison on the old build.
`party-battle-kcE3jY` has WebKit covered.jpg and pending.jpg.
`party-battle-FQomGb` has the tall guarded.jpg and second.jpg.
`aftershock-clock-b96HIrKx` has stall.png, paused.png, resume.png and
covered.png. The native battle images use rook- and fenn- prefixes under
`clock-3f2dolxA`. Browser counterparts are in `landmark-rook-8CI9Zs`
and `landmark-fenn-MeNean`.

### Final check on b129fd3a

Both full Go runs passed. The final run included per-hero coverage and
took 627.172 seconds for mill_preview. The targeted race run passed in
82.208 seconds. Vet, balance simulation, all 880 client tests, the client
build, Prettier and the two headless Godot checks also passed.

```sh
node client/e2e/expedition-party-battle.mjs 20368 --reckoning --evade --tall --headless
node client/e2e/expedition-party-battle.mjs 20368 --reckoning --guard --break-echo --headless
```

The touch leader cleared the second circle by 3.73 metres and avoided
its hit. The first hit's healing penalty remained. See evaded.jpg in
party-battle-FBbW4I. In the other run a guard reduced the opening damage
and Daze cancelled the follow-up. See broken.jpg in party-battle-pvqU1Q.
