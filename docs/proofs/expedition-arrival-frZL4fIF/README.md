# Returning to a saved landscape

[Chrome startup frames](return.webp) · Top row shows the previous browser export returning to Glasshouse Hollow. Kingfisher artwork gave way to a second loading panel when the first party response arrived. The same save location now keeps a compass on screen until the field renders. The bottom row shows Ashfall Orchard. Each row shows early and later loading frames and the destination.

The server identified the correct homeland on the first response in both builds. No live 3D valley appeared in the captured sequences. A downloaded archive still has to pass its digest check and mount before Godot can place the party, camera and HUD. The web shell now fades only after the first draw of the accepted scene, the character creator or a [recoverable loading failure](retry.webp). The title screen changes the handoff, not the time required to start the engine.

These Chrome runs used separate saves and profiles. The new test delays the first landscape archive by 750 ms to check that the shell remains visible. With frame recording enabled, it took 12.27 s for Fenn and 10.43 s for Rook to dismiss the overlay. Reload took 7.32 s and 7.18 s respectively. These figures include test overhead. The retry test substitutes a same-size invalid archive and checks the exact digest warning, visible retry control, successful replacement and cached reload. Browser layout passed at six viewport sizes. The Android panel was checked in Godot headless, not on a physical tablet.

```sh
FIELD_PORT=20295 scripts/expedition.command build
node client/e2e/expedition-arrival.mjs 20295
node client/e2e/expedition-return.mjs 20295 fenn
node client/e2e/expedition-return.mjs 20295 rook
node client/e2e/expedition-return.mjs 20295 fenn --retry
node client/e2e/expedition-headwear.mjs 20295 --retry-field
for check in arrival save_queue sections loot_order; do
  godot --headless --path client/tmp/expedition-20295/game --script "$PWD/scripts/field_${check}_test.gd"
done
(cd client && npx prettier --check e2e/expedition-{arrival,return}.mjs && npm test -- --maxWorkers=2 && npm run build)
```

## Measuring a normal reload

Playwright request routing turns off the HTTP cache. The delayed test above verifies the handoff and the in-game landscape cache. For launch timing, run the following commands without routing, injected delay or frame recording.

```sh
node client/e2e/expedition-return.mjs 20295 fenn --timing
node client/e2e/expedition-return.mjs 20295 rook --timing
```

Local Chrome, M1 Max, build ec0fda31, one fresh profile per hero. Times are milliseconds from navigation until the first saved response finishes and until the compass begins fading. The 400 ms fade is excluded. Each run writes resource data and field screenshots in the printed temporary folder.

| Destination | Cold response | Cold reveal | Reload response | Reload reveal | Landscape cache mount |
| --- | ---: | ---: | ---: | ---: | ---: |
| Glasshouse Hollow | 3252 | 9478 | 2279 | 6535 | 7 |
| Ashfall Orchard | 3291 | 9977 | 2165 | 6179 | 4 |

Both reloads transferred zero bytes for the versioned JavaScript, WebAssembly and core game pack. More than four seconds elapsed between the saved response and the reveal on each reload. These samples establish a baseline for profiling scene preparation and drawing. They do not establish a speedup.
