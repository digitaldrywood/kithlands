# Let cooldowns redraw independently

A running cooldown used to redraw the portraits, party readouts, quest
panel and nearby actions every frame. Godot now keeps their drawing
commands until a new snapshot, input event, layout change, enemy cast
or party warning calls for an update. A child canvas draws the action bar,
player cast, notices, reward card and tooltip on top. Both canvases use the
same positions and scale. The child takes no clicks or taps.

## Controlled replay

The fixture uses the live Ninth Lock party and a simulated 2.5-second
Crescent cooldown. The scene contains just the interface. The world-space
reticle needs a camera and actors, so the test hides it. The harness
advances time at 60 Hz, supplies a snapshot every sixth frame and skips
12 warmup frames. Each run measures the time spent in Godot draw callbacks
over the next 120 rendered frames. It excludes the cost of drawing the 3D
world and GPU work.

| Run | Original HUD | Both new layers |
| --- | ---: | ---: |
| 1 | 94,174 µs | 57,907 µs |
| 2 | 94,290 µs | 53,717 µs |
| 3 | 92,546 µs | 57,400 µs |

Median callback time fell by 39% in this test. In all three runs we counted
120 original HUD draws versus 20 base draws plus 120 overlay draws. This
does not measure whole-game FPS. Frequent enemy casts or incoming-hit
warnings still update the base layer.

Screenshots came from frames 39 and 111, between snapshot updates.
ImageMagick reported zero differing pixels in all six pairs. The files
below show the two new frames.

![Crescent early in cooldown](overlay-39.webp)
![Crescent late in cooldown](overlay-111.webp)

## Regular browser play

![Keyboard handoff and battle](hud-duel.jpg)
![Portrait battle with touch emulation](hud-touch.jpg)
![Mouse hover, cooldown and dismissal in headless Chrome](hover.jpg)
![Touch layout, hold, cooldown and release](touch.jpg)

The browser runs checked control handoffs, boss death, automatic return
to normal tactics, tapping an action and holding for details. Portrait
views use Chrome on Mac. Physical Android tablet testing remains open.

## Repeat the checks

Run the baseline on a disposable build from 4238dcad and the comparison
on the new build. Use separate capture prefixes. Set d to a fresh absolute
directory and use free ports. Stop the fixture server after obtaining the
frame. The automated browser tests start their own temporary servers.

~~~sh
FIELD_PORT=19968 scripts/expedition.command build
(cd server/cmd/mill_preview && KITHLANDS_BATTLE_FIXTURE="$d/duel.json" go test . -run '^TestPartyBattleFixture$' -count=1)
client/tmp/expedition-19968/field -field -create -shared "$PWD/shared" -port 19967 -save "$d/duel.json"
# In another terminal
curl -fsS -d '{"init":true}' http://127.0.0.1:19967/step >"$d/duel.frame"
game=client/tmp/expedition-19968/game
godot --path "$game" --resolution 1280x720 --max-fps 60 --script "$PWD/scripts/field_hud_cost.gd" -- "$d/duel.frame" "$d/after"
magick compare -metric AE "$d/before-39.png" "$d/after-39.png" null:
magick compare -metric AE "$d/before-111.png" "$d/after-111.png" null:
for check in action_tip finds storage reticle sections; do
  godot --headless --path "$game" --script "$PWD/scripts/field_${check}_test.gd"
done
node client/e2e/expedition-party.mjs 19968 --actions --mouse --headless
node client/e2e/expedition-party.mjs 19968 --actions
node client/e2e/expedition-party-battle.mjs 19968
node client/e2e/expedition-party-battle.mjs 19968 --touch
node client/e2e/expedition-party.mjs 19968 --workshop
FIELD_PORT=19969 scripts/expedition.command app
codesign --verify --deep --strict client/tmp/expedition-19969/Kithlands.app
FIELD_FOUNDER=1 FIELD_PROOF="$d/release" client/tmp/expedition-19969/Kithlands.app/Contents/MacOS/Kithlands
~~~
