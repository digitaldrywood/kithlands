# Twenty trips through nine homelands

December 12, 2026 · `codex/old-mill-3d` · baseline a0993143 with the travel profiler changes.

Mac and Chrome each reached all 180 destinations in order. All 360 samples
had zero orphan nodes. Repeated transitions still took about three quarters
of a second or more. Chrome also reached its limit of 12 simultaneous sound
effects. The run leaves browser audio and memory retention open for follow-up.

## Reproduce

Use disposable profile builds. The native and browser tests overlapped on
the same Apple M1 Max with Godot 4.7.2. Keep the native window visible.
Run these commands from the repository root in separate terminals, waiting
for the web server to start before launching the third command.

```sh
FIELD_TRAVEL_LAPS=20 FIELD_PROFILE=1 FIELD_PORT=20022 scripts/expedition.command mac --resolution 1280x720 --max-fps 60 --audio-driver Dummy
FIELD_TRAVEL_LAPS=20 FIELD_PROFILE=1 FIELD_PORT=20023 scripts/expedition.command web
(cd client && node e2e/expedition-travel.mjs 20023 20)
```

Local records are `client/tmp/travel-64ivS2UX/base-mac.log` (lines beginning
with `TRAVEL `), `client/tmp/travel-64ivS2UX/base-chrome.log` and
`client/tmp/travel-web-16x3ZS/samples.jsonl`. Each browser run prints a fresh
directory. The native log ended with `PROFILE finished`. Chrome reported
`PASS 180 visits`.

## Time to first destination frame

The profiler feeds the renderer controlled snapshots. It starts timing before
copying the snapshot and waits for the destination to be active and a frame
to finish drawing. This includes local pack loads. It excludes player input,
server travel and save writes. Memory samples follow 11 further frames.

| Client at 1280×720 | First lap median | Laps 2–5 median | Laps 16–20 median | Laps 2–20 median / p95 / max |
| --- | ---: | ---: | ---: | ---: |
| Mac Metal Forward+ | 1,087 ms | 855 ms | 852 ms | 858 / 959 / 992 ms |
| Headless Chrome | 1,197 ms | 753 ms | 749 ms | 751 / 812 / 827 ms |

Each lap has nine visits. The warm p95 uses the 163rd of 171 sorted samples.
The two clients use different renderers and audio settings. This is a check
for slowdown over repeated visits within each client.

## Memory at the same stop

These are snapshots at Sol, the last stop on each lap. Memory values are
bytes. Godot returned zero for web static memory, marked unavailable below.

| Client | Lap | Nodes | Resources | Static | GPU estimate | JS heap used | Backing storage | Voices |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Mac | 2 | 5,567 | 2,507 | 195,921,038 | 423,395,328 | — | — | 0 |
| Mac | 20 | 5,567 | 2,514 | 196,057,786 | 423,264,256 | — | — | 0 |
| Chrome | 2 | 5,585 | 1,239 | — | 217,167,608 | 24,433,172 | 50,942,977 | 2 |
| Chrome | 20 | 5,595 | 1,246 | — | 225,590,072 | 40,507,024 | 50,946,111 | 12 |

Native static usage rose 136,748 bytes at this stop. Chrome's GPU estimate
stepped up on lap 12 and held the higher value at Sol through lap 20.
A single forced collection after all browser timings left 34,793,804 bytes
of used JS heap and 50,942,963 bytes of backing storage. There was no
matching early forced collection. Chrome's developer tools counters leave
WebAssembly linear memory and full process usage unverified. A longer test
with matched collections is needed to distinguish retained growth from
cache warm-up.

Chrome reached the effect limit by the end of lap 15 and remained there
through lap 20. The increase in nodes at Sol between laps 2 and 20 matches
the increase in voices. The browser tour ran without a user gesture and
did not sample audio context state. Repeat with audio unlocked and check
that effects finish and release their players before drawing conclusions
about normal gameplay.

## Repeat checks and cleanup

With the original export, the audio probe reported a running context
before pressing Shift. The largest sampled voice count was one in 180
visits. The earlier run without a probe or input reached twelve. We
cannot attribute the difference to autoplay, distance or input alone.

The web client now gives one-shot effects a cleanup deadline of pitched
duration plus one second. Normal completion cancels that deadline.
Music is independent. Repeating the original no-input route on this
export gave 180 visits, zero orphans and at most one sampled effect.
Its warm median was 775 ms. Post-collection JS usage was 34,104,824 bytes.
This remains a limited test under varying concurrent load. The revised
harness fails if a sample reaches the effect cap, even without the probe.

The separate interactive Chrome run checked music, mute, restore,
orders and save switching on the new export. Local traces are under
`client/tmp/travel-64ivS2UX/` in `audio.log`, `fixed-chrome.log` and
`sound.log`. Chrome recorded samples under `travel-web-Unp6Qm` and
`travel-web-G7bmU5` within `client/tmp/`.

```sh
# Original profile server
(cd client && node e2e/expedition-travel.mjs 20023 20 --audio)
# Updated profile server, with the client commands in another terminal
FIELD_PROFILE=1 FIELD_PORT=20025 scripts/expedition.command web
(cd client && node e2e/expedition-travel.mjs 20025 20)
# The standard export and Go binary from the stack comparison
(cd client && node e2e/expedition-party.mjs 20026 --audio)
```

## Unload terrain away from the roads

The homeland tour does not visit the Confluence or Far Roads.
A separate headless test enters each, travels to the origin, waits
for queued deletions and returns. Both previously kept nine terrain
tiles. Both now release all nine, including 234 and 218 descendants
respectively. Each rebuild restores nine tiles and its original node
count. Fixed landmarks stay loaded. Rebuilding on return costs time,
about 19 and 33 ms in the paired test, 23 and 50 ms on a repeat.
These are CPU measurements with a test sky, not rendered frame times.

See `client/tmp/tiles-6pfQdfnM/{before,after}.log` and
`client/tmp/travel-64ivS2UX/ring.log`. To repeat with a disposable
profile on port 20025 and the imported standard build on port 20026:

```sh
frame=$(mktemp)
curl -fsS -d '{"init":true}' http://127.0.0.1:20025/step > "$frame"
godot --headless --path client/tmp/expedition-20026/game --script "$PWD/scripts/field_tile_lifetime_test.gd" -- "$frame"
```
