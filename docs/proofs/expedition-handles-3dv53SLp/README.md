# Returning to nine homelands without growing the graphics tables

December 13 · `codex/old-mill-3d`, following fb9e09d9. User request with no assigned issue.

## The symptom

The [previous travel test](../expedition-tempo-bjxnkK83/README.md) found
that unloading enemy scenes helped native memory but Chrome still grew.
Godot's generated JavaScript assigns a number to each WebGL object.
Travel repeatedly replaces meshes and textures. Even when old objects
are released, the next number grows and the export fills all intervening
slots with null. Four different arrays grew to 686,880 bytes each in
just four laps.

## The change

[The export step](../../../scripts/expedition_webgl.py) keeps a stack
of released IDs for each of six tables. A texture can reclaim an old
texture ID only after the WebGL deletion call and only if that slot was
live. Null gaps, repeated deletes and zero never contribute IDs. Fresh
IDs still use the original global counter. Programs, shaders and contexts
keep their original lifetimes. This only changes the staged web export,
before gzip and Brotli. The original engine installation stays untouched.

Each expected fragment must occur exactly once. If the allocator or a
deletion site changes the script leaves the entire stock file in place
and logs a warning. Recheck the export after any Godot upgrade. Set
`FIELD_GL_REUSE=0` to disable the step.

## Results

Both independent Chrome profiles visited nine homelands twelve times
with the audio context running. At the end of each circuit the test
paused at Sol, collected garbage and read the page heap. Both runs
used the same original console logging. Timing is excluded because
other test processes overlapped.

| JS heap in bytes | First circuit | Twelfth circuit | Growth |
| --- | ---: | ---: | ---: |
| Stock | 26,205,036 | 32,213,828 | 6,008,792 |
| Reuse | 25,302,392 | 25,732,936 | 430,544 |

That is 92.8% less **growth** on this route. Backing storage stayed
constant within each run. The change added 71 Brotli bytes to index.js.
These numbers do not measure total process or GPU memory.

In a separate temporary profile build I exposed the handle tables for
inspection. The next fresh ID rose from 13,819 to 13,896 and stayed
there through circuit four. At each of the last three stops, 8,966
buffers were live and 2,050 available for reuse. There were 485 live
vertex arrays and 207 available. I checked for duplicated free entries
and references to live objects. The release contains no such probe.

## Longer run and visuals

Chrome also retains the diagnostic strings written by the tour. The current
checkpoint mode discards console history after Node has received the samples
and before collection. With that change, 180 visits passed. Heap went from
25,251,164 to 25,331,656 bytes. Between laps ten and twenty it increased by
15,040 bytes. [Measurements for all three runs](laps.csv) distinguish this
test from the original comparison. For the original logging behavior use
the travel script at fb9e09d9.

The following Chrome comparisons show stock on the left and reuse on the
right, before the separate startup change. Both showed 120 FPS with HUD
on in these stationary views. Figures, lights and geometry stayed visible.
Patrols and particles move between captures.

![Glasshouse Hollow with and without its HUD](fenn.webp)

![Ashfall Orchard with and without its HUD](rook.webp)

## Regression checks

The allocator test exercises the generated engine functions on a real
WebGL 2 canvas. A duplicate deletion followed by two allocations must
produce distinct live names. After a warm-up batch, 199 more batches
must consume no new IDs. The unmodified build fails the first reuse
assertion. The new Chrome build passed without context loss or WebGL errors.
Both compressed copies decoded byte-for-byte. A modified allocator, missing
deletion site, duplicated template and second application all failed the
template check as intended.

One cold Chrome startup timed out while several GPU tests ran together.
In isolation the ranged exchange and touch party handoffs passed.

![Chrome arrows and stones](pair.jpg)

![Chrome party handoffs](party.jpg)

## Repeat on a Mac

Use separate terminals for the two profile servers. Use fresh ports if
these are occupied. Run GPU tests one at a time. All saves are disposable.

```sh
FIELD_GL_REUSE=0 FIELD_PROFILE=1 FIELD_PORT=20353 scripts/expedition.command web
FIELD_PROFILE=1 FIELD_PORT=20354 scripts/expedition.command web
node client/e2e/expedition-travel.mjs 20353 12 --audio --checkpoint
node client/e2e/expedition-travel.mjs 20354 12 --audio --checkpoint
node client/e2e/expedition-travel.mjs 20354 20 --audio --checkpoint
node client/e2e/expedition-benchmark.mjs 20353
node client/e2e/expedition-benchmark.mjs 20354
FIELD_PORT=20355 scripts/expedition.command build
bash scripts/expedition_browser.sh 20355
node client/e2e/expedition-handles.mjs 20355
node client/e2e/expedition-party-battle.mjs 20355 --lane --headless
node client/e2e/expedition-party-battle.mjs 20355 --hybrids --headless --touch
(cd client && npm test -- --maxWorkers=2 && npm run build)
```

## Startup and WebKit

A cold WebKit run rendered the world but twice reported HTTP timeout
13 on entry. Browser polling now waits for two draws on initial character
selection and on first world entry. The scene and camera can render before
another request goes out. No timeout changed. The queue test holds inputs
for a simulated 15-second stall and checks their subsequent order.

The rebuilt release passed the lane in Chrome and Playwright WebKit 26.4.
WebKit also passed the three-signature touch handoff and the WebGL allocator
test. Chrome recovered after a broken world pack and reloaded the restored
save. This does not prove that every cold launch will succeed. A warmed
driver cache may also have helped. Playwright WebKit is a separate test
browser. Safari on a physical iPad remains unverified.

![Archer and Copper Thief in WebKit](webkit.jpg)

![Touch handoffs in WebKit](wkparty.jpg)

![Chrome rejects a damaged pack and recovers](retried.jpg)

The Playwright downloader stalled during unpacking on this Mac. I tested
the downloaded archive with unzip and extracted it with ditto inside the
temporary proof directory. For a normal installation use the following
commands. Set PLAYWRIGHT_BROWSERS_PATH to a private directory if needed.

```sh
(cd client && npx playwright install webkit)
FIELD_PORT=20357 scripts/expedition.command build
bash scripts/expedition_browser.sh 20357
node client/e2e/expedition-handles.mjs 20357 --webkit
node client/e2e/expedition-party-battle.mjs 20357 --lane --headless --webkit
node client/e2e/expedition-party-battle.mjs 20357 --hybrids --headless --webkit --touch
node client/e2e/expedition-pack-retry.mjs 20357
node client/e2e/expedition-party-battle.mjs 20357 --lane --headless
for suite in loot_order save_queue sections; do
  godot --headless --path godot --script "$PWD/scripts/field_${suite}_test.gd"
done
```
