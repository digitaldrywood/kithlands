# December 13 · Fighting room and travel cost

## Making room

A 5.2 by 1 metre corridor reproduced the healer stacking on the tank in
wedge and spread. With the tank at the origin, the enemy 1.5 metres ahead
and the striker 2.54 metres behind, both flanks are closed. Go now checks
the centre line every 20 cm with the column formation's 80 cm separation
before conceding the tank's position. The test checks the initial choice
and settled positions in all three formations. There is no guarantee of
separation when the entire passage is occupied.

The browser range drill recorded stones and arrows crossing 5.4 m.
The touch class drill exercised three signatures and handoffs. These are
separate from the deterministic tunnel test.

## Travel

With a frozen practice trio, slide the same 169 enemy positions past the
party three times. The old scene kept all 169 on return. The new one
peaked at eight and returned to six. The server still owns health and loot.
At the end of laps two and three the scene reported 4,289 nodes,
2,416 resources, 108 cached materials, 254,774,078 static bytes and zero
orphan nodes both times. Sampling 80 receives at fixed timestep gave
a median of 2,179 µs versus 3,788 µs before. This excludes frame rendering.
An accelerated run sometimes reported Ogg resources at shutdown. Repeating
at a real 180 FPS cap allowed the audio mixer to drain cleanly.

In Chromium with sound unlocked, 108 homeland visits passed the distance
and orphan checks. After garbage collection at the same stop, JS heap
grew from 26,208,032 to 31,999,056 bytes. Backing storage stayed at
42,789,140 bytes. A separate four-lap heap inspection traced growth in
buffers, textures, vertex arrays and sync handle arrays from 203,428 to
686,880 bytes each. The Godot web export allocates monotonically increasing
IDs across the tables. A larger array does not establish a live GPU leak.
Long-session browser memory remains open.

## Action bar

One cooling skill now redraws its own slot. For the same recorded battle
at 1280×720, the median summed drawing callback time across three runs
fell from 58,056 to 36,521 µs. All six paired frames (39 and 111) had zero
changed pixels. This measures HUD callbacks only.

![Two cooldown samples](bar.webp)

## Matched views

Metal on the left and Chromium WebGL on the right. The first pair in
each region shows the HUD and the next hides it. These static views
measured 136.6 and 145.6 FPS on M1 Max with HUD and 120 in Chrome.
They preceded the action bar split. The separate combat pairs below
used the rebuilt app and web release with the new bar. The native
player name differs. Physical Android and sustained combat remain open.

![Glasshouse Hollow](fenn.webp)
![Glasshouse Hollow combat](fenn-impact.webp)
![Ashfall Orchard](rook.webp)
![Ashfall Orchard combat](rook-impact.webp)

## Repeat

Use an isolated practice server with a copied drill save and its reported
FIELD_PORT for the residency test. See [HUD setup](../expedition-hud-CGkprO4Y/README.md)
for the recorded frame. Run web commands in separate terminals.

```sh
godot --headless --path godot --max-fps 180 --script "$PWD/scripts/field_residency_test.gd"
godot --path godot --resolution 1280x720 --max-fps 60 --script "$PWD/scripts/field_hud_cost.gd" -- "$FRAME" "$OUT"
FIELD_PROFILE=1 FIELD_BENCHMARK=1 FIELD_PORT=20345 PROFILE_OUT="$OUT" scripts/expedition.command mac --resolution 1280x720 --disable-vsync
FIELD_PROFILE=1 FIELD_PORT=20344 scripts/expedition.command web
node client/e2e/expedition-benchmark.mjs 20344
node client/e2e/expedition-travel.mjs 20344 12 --audio --checkpoint
FIELD_PORT=20346 scripts/expedition.command build
node client/e2e/expedition-landmarks.mjs 20346 --battle
node client/e2e/expedition-party.mjs 20346 --actions --mouse --headless
node client/e2e/expedition-party.mjs 20346 --actions
node client/e2e/expedition-party-battle.mjs 20346 --hybrids --headless --touch
node client/e2e/expedition-party-battle.mjs 20346 --lane --headless
(cd server/cmd/mill_preview && go test . -run 'Test(CombatPosition|MobileFiringLane|RangedExchange|FrontlineFallback)' -count=1)
make balance-sim
make test
```
