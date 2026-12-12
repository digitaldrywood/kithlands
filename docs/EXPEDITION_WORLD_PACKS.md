# Expedition landscape streaming

The browser launcher builds one archive per homeland, including the local council interior, and one for the Confluence. The starter screen and valley work without any of the ten downloads. Shared farms, valley scenery, dungeon tiles, characters, clothing and audio remain in the initial package. The native Mac launcher reads the original imported models. A direct Godot editor export also retains those models.

The exporter follows [Godot's resource pack workflow](https://docs.godotengine.org/en/stable/tutorials/export/exporting_pcks.html). It deep copies the imported meshes, retaining their transforms, compressed surfaces, shadows and Godot-generated LODs. Every scene must be self-contained. The build fails on unassigned origin meshes. Add new scenery to the appropriate group in `scripts/world_export.gd` and keep shared props in COMMON. The export script modifies only the temporary project copy.

The browser checks the party location returned by Go. When a landscape is missing, it holds that snapshot, pauses outgoing gameplay requests and displays a retryable loader. It verifies the archive size and SHA-256 against a manifest inside the base PCK before mounting it. The archive cannot replace existing resources. No progress or saves are stored in the browser. Cached asset files in `user://landscapes/` are checked on reuse and removed when the manifest no longer references them. HTTP responses use [immutable caching](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Cache-Control) for hash-named archives. Upload the new packs before switching the main PCK. Keep old pack URLs available for existing clients during deployment.

## Reproduce

```sh
FIELD_PORT=18988 ./scripts/expedition.command build
out="$PWD/client/tmp/expedition-18988"
godot --headless --path "$out/game" --script "$PWD/scripts/world_pack_test.gd" -- "$out/web/packs"
FIELD_PACKS=0 FIELD_PORT=18989 ./scripts/expedition.command build
stat -f '%N %z' client/tmp/expedition-1898{8,9}/web/index.{pck,wasm}.gz
(cd server && go test ./cmd/mill_preview -run TestWeb -count=1)
```

Use `web` with a disposable FIELD_SAVE for a live test. With a fresh browser profile, create a hero and confirm only the corresponding ZIP downloads. Reload and check that no second request occurs. On a second fresh profile, intercept the first landscape request with HTTP 503, then restore connectivity and press **Try again**. The first snapshot should render without another create action.

## Measured on Apple M1 Max, Godot 4.7.2

The compressed base PCK fell from 49,834,994 to 42,672,500 bytes, a 14.4% saving. The engine remained 10,114,291 bytes. The first field request ran after about 3.1 seconds on loopback. Alden needed another 690,025 bytes. Homeland archives ranged from 447,730 to 1,511,880 bytes. The Confluence required 3,072,323 bytes. All ten total 10,590,443 bytes because some structures appear in both a homeland and the Confluence. This trades a higher cumulative download for smaller initial and single-region downloads.

A Chrome Metal session at 1280×720 loaded the nine regions in 109–256 ms each and the frontier in 463 ms. The warm Alden mount in a subsequent browser launch took 4 ms without a network request. The HTTP 503 test recovered on retry. These timings include hashing and mounting on loopback. Wide-area latency is unmeasured. The test verified 115 distinct source models across the base kit and ten mounted archives.

For the coverage pass, Playwright replayed a field frame returned by Go with the camera subject moved to each landscape in turn. Short stationary samples averaged approximately 120 animation frames with WebGL draws per second on a 120 Hz display. WebAssembly memory capacity grew from 83,689,472 to 100,466,688 bytes and then stayed level. JavaScript heap samples ranged from 68 to 111 MB. These metrics cover rendering in quiet scenes. Combat, sustained travel, Android and peak GPU allocation need separate testing.

A separate live native Metal run reached its first field snapshot in 1.48 seconds and averaged 59.6 FPS over 3.2 seconds at the Alden entrance. Godot reported 117.5 MB of static memory and 351.2 MB of rendering memory. The native run loaded the complete source kit locally. Its verbose shutdown log exposed a stray Amber Court node from concurrent dungeon work, reported separately.

Local proof includes `client/tmp/packproof-1797042971456.log`, `client/tmp/packproof-1797042971456-grid-1797043027341.jpg`, `client/tmp/packproof-1797042971456-frontier.png`, `client/tmp/retry-1797042856179-grid-1797042889849.jpg`, `client/tmp/packs-1797042758103-warm.log` and `client/tmp/packs-metal-1797043048509.log`.
