# Expedition landscape streaming

Compact Web and Mac builds set Godot’s compression/formats/zstd/compression_level to 19 in the temporary project after imports. This shrinks compiled GDScript without changing the decoded tokens. FIELD_COMPACT=0 skips both this setting and scene compaction. Compare index.pck.br, index.pck.gz and index.pck separately because smaller raw files can still cost more to transfer. See the [release measurements](EXPEDITION_PROGRESS.md#december-24--smaller-compiled-scripts).

The browser launcher builds one archive per homeland, including the local council and heritage house, plus shared frontier and Sunwash Delta archives. The starter screen and valley work without any of the eleven downloads. The default hero, clothing, common textures and opening music remain in the initial package. Entering play fetches one shared field archive for the valley, farms and dungeon scenery. The other eight heroes and the adaptive score have separate downloads. The native Mac launcher reads the original imported models. A direct Godot editor export also retains those models.

The exporter follows [Godot's resource pack workflow](https://docs.godotengine.org/en/stable/tutorials/export/exporting_pcks.html). It deep copies the imported meshes, retaining their transforms, compressed surfaces, shadows and Godot-generated LODs. Every scene must be self-contained. The build fails on unassigned origin meshes. Add new scenery to the appropriate group in `scripts/world_export.gd` and keep shared props in COMMON. The export script modifies only the temporary project copy.

The browser checks the party location returned by Go. When a landscape is missing, it holds that snapshot, pauses outgoing gameplay requests and displays a retryable loader. It verifies the archive size and SHA-256 against a manifest inside the base PCK before mounting it. The archive cannot replace existing resources. No progress or saves are stored in the browser. Cached asset files in `user://landscapes/` are checked on reuse and removed when the manifest no longer references them. HTTP responses use [immutable caching](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Headers/Cache-Control) for hash-named archives. Upload the new packs before switching the main PCK. Keep old pack URLs available for existing clients during deployment.

## Mount previews and riding

Each mount in shared/field_economy.json has a separate archive in hero_index.json. Opening the stable requests the leader’s model. A bad download leaves the purchase disabled until the preview loads. Riding after a restart uses the same verified archive. The project’s nine mount bundles range from 136,156 to 434,256 bytes. The December 15 Web build reduced index.pck.br from 11,857,556 bytes with six bundled mounts to 10,438,593 with nine on demand. With index.wasm.br and index.js.br the initial three files total 17,405,701 bytes.

After a packed build, run `KITHLANDS_RIDER=vara node client/e2e/expedition-mount.mjs "$FIELD_PORT" --retry` to replace the first preview download with an invalid body of the correct length. The test checks for no mount downloads before opening the stable, retries the preview, cancels a purchase and checks spending and ownership after a restart.

## Shared field archive

The hero manifest also carries a `region` entry. The browser waits for its
SHA-256 check and mount before building any landscape, even on a direct
resume. The same cache and retry logic handles a corrupt or missing file.
The creator can run without it. Keep [enemy models](proofs/expedition-entry-Bb9PcisH/README.md) in the field pack and load them only after mount. Scene entries in this ZIP use stored mode
so Godot can seek directly to their compressed blocks.

Python 3.14 enables an optional export step. In the disposable staging
directory, `scripts/expedition_scenes.py` reads [Godot's compressed file
format](https://github.com/godotengine/godot/blob/4.7-stable/core/io/file_access_compressed.cpp#L112-L151)
and uses [compression.zstd](https://docs.python.org/3/library/compression.zstd.html)
to rebuild 4 KiB scene blocks at level 19. The exporter picks the next power of two above the decoded length, bounded between 64 KiB and 1 MiB. Larger scenes can now require a 1 MiB seek buffer. The landscape pass also compresses the staged origin scene generated after import. It keeps a smaller scene only after checking that decoding restores the input to the compressor exactly. Use a fresh FIELD_PORT and FIELD_COMPACT=0 for an unmodified reference import. Older Python versions use Godot's original blocks. [Measurements and retry proof](proofs/expedition-tiles-R9uk2EvM/README.md).

For smaller browser downloads, install the optional WebP tools with `brew install webp` on Mac. The default packed web export uses `cwebp` and `dwebp` when both are on PATH. It repacks lossless WebP levels of at least 4 KiB inside staged Godot textures, preserving RGB even in fully transparent pixels. A level must shrink and decode to identical dimensions and pixel values before replacement. Lossy images, Basis textures, source art and native exports stay unchanged. Builds without the tools keep Godot’s original imports. Use `FIELD_COMPACT=0` to skip both scene and texture repacking. Run `python3 -B scripts/expedition_scenes_test.py` to check the export helpers.

Godot creates new node IDs each time it imports a model. A single changed byte gives a pack a new download URL. Before compression, the compact web exporter assigns IDs in scene order to standalone field, hero and mount scenes. It accepts Godot 4.7 scenes with trailer index 8 or 124 and Godot 4.8 scenes with index 8 or 128. Both require binary format 6, matching node counts and array lengths, and empty connections, node paths, ID paths and editable instances. Unrecognized layouts keep their original IDs. This step leaves the source models, native app and save data alone.

To check cache reuse, build the same revision into two fresh ports and run `node client/e2e/expedition-pack-retry.mjs FIRST_PORT SECOND_PORT`. This compares both manifests and all referenced ZIPs byte for byte. Chrome then receives a damaged field pack on a private server, retries, saves and reloads after the server switches to the second export. The field request count should stay at two. The initial engine and core package are separate from these ZIPs.

The landscape exporter builds separate scenes after the initial import pass. With compact mode enabled, Godot stages those archives under `mesh_cache/raw`. The launcher runs `scripts/expedition_homelands.py` to apply the same block conversion, check the decoded bytes and publish only the smaller representation under its new digest. Python installations without Zstandard copy the originals. The score always passes through unchanged. [Download sizes and launch measurements](proofs/expedition-launch-KSgsfR59/README.md).

## Parallel loading and performance measurements

Town arrival asks for the rigs of the crews or residents placed on that map. Specimen and talent artwork load when their panels open. From the repository root, run node client/e2e/expedition-loot.mjs PORT --engineer --offline-art and node client/e2e/expedition-party-battle.mjs PORT --lockjaw --offline-art to check both towns with those archives unavailable. The shell and Godot use matching 2 MiB blocks for the shared region archive and 512 KiB blocks for other packs. Run node client/e2e/expedition-arrival.mjs PORT to check both stream sizes and interrupted downloads.

Hero rigs and the current landscape now download concurrently. The loader waits for every outstanding result before it applies the frame or enables retry. Retry rechecks the same frame and reuses every successfully mounted pack. A direct Sunwash load still mounts its shared frontier dependency first. Terrain generation classifies the room rectangles once per landscape and uses only their bank distance outside the seven-metre verge.

Use an isolated profile build and a disposable save. Keep the browser foregrounded.

```sh
godot --headless --path godot --script "$PWD/scripts/field_pack_barrier_test.gd"
FIELD_PROFILE=1 FIELD_PORT=19622 scripts/expedition.command build
out="$PWD/client/tmp/expedition-19622"
"$out/field" -field -port 19622 -shared "$PWD/shared" -save "$out/qa.json" -web "$out/web"

# In another terminal, run one capture at a time.
node client/e2e/expedition-benchmark.mjs 19622
FIELD_SHADER_TIMING=1 node client/e2e/expedition-benchmark.mjs 19622
```

Each run writes four images and a report under a new `client/tmp/expedition-benchmark-*` directory. The download and main-thread timing arrays use milliseconds relative to page start. The WebGL diagnostic records compile and link status calls taking at least one millisecond, with start, duration and query name. These waits overlap browser long tasks and can include driver overhead. Instrumentation changes execution costs, so use the plain capture for comparisons.

On a local Mac with Chrome Metal at 1280×720, a fresh browser profile measured Glasshouse Hollow at 3,203 ms before and 2,116 ms after this change, and Ashfall Orchard at 1,885 ms before and 1,478 ms after. Both archive requests started in the same millisecond on each revised transition. A separate diagnostic pass recorded approximately 817 ms and 300 ms of WebGL status waits respectively, plus 2.75 s at initial load. Driver cache state and competing GPU work can substantially change these single-run measurements. The benchmark isolates scene transitions using a controlled party position. It does not measure a complete journey over a remote network.

## Reproduce

```sh
FIELD_PORT=18988 ./scripts/expedition.command build
out="$PWD/client/tmp/expedition-18988"
godot --headless --path "$out/game" --script "$PWD/scripts/world_pack_test.gd" -- "$out/web/packs"
FIELD_PACKS=0 FIELD_PORT=18989 ./scripts/expedition.command build
stat -f '%N %z' client/tmp/expedition-1898{8,9}/web/index.{pck,wasm}.gz
(cd server && go test ./cmd/mill_preview -run TestWeb -count=1)
```

Use `web` with a disposable FIELD_SAVE for a live test. With a fresh browser profile, select a nondefault hero and confirm its ZIP downloads. Create it and confirm the corresponding landscape and music archives load. Reload and check that no second request occurs. On a second fresh profile, intercept the first landscape request with HTTP 503, then restore connectivity and press **Try again**. The first snapshot should render without another create action.

## Measured on Apple M1 Max, Godot 4.7.2

The compressed base PCK fell from 49,834,994 to 42,672,500 bytes, a 14.4% saving. The engine remained 10,114,291 bytes. The first field request ran after about 3.1 seconds on loopback. Alden needed another 690,025 bytes. Homeland archives ranged from 447,730 to 1,511,880 bytes. The Confluence required 3,072,323 bytes. All ten total 10,590,443 bytes because some structures appear in both a homeland and the Confluence. This trades a higher cumulative download for smaller initial and single-region downloads.

A Chrome Metal session at 1280×720 loaded the nine regions in 109–256 ms each and the frontier in 463 ms. The warm Alden mount in a subsequent browser launch took 4 ms without a network request. The HTTP 503 test recovered on retry. These timings include hashing and mounting on loopback. Wide-area latency is unmeasured. The test verified 115 distinct source models across the base kit and ten mounted archives.

For the coverage pass, Playwright replayed a field frame returned by Go with the camera subject moved to each landscape in turn. Short stationary samples averaged approximately 120 animation frames with WebGL draws per second on a 120 Hz display. WebAssembly memory capacity grew from 83,689,472 to 100,466,688 bytes and then stayed level. JavaScript heap samples ranged from 68 to 111 MB. These metrics cover rendering in quiet scenes. Combat, sustained travel, Android and peak GPU allocation need separate testing.

A separate live native Metal run reached its first field snapshot in 1.48 seconds and averaged 59.6 FPS over 3.2 seconds at the Alden entrance. Godot reported 117.5 MB of static memory and 351.2 MB of rendering memory. The native run loaded the complete source kit locally. Its verbose shutdown log exposed a stray Amber Court node from concurrent dungeon work, reported separately.

Local proof includes `client/tmp/packproof-1797042971456.log`, `client/tmp/packproof-1797042971456-grid-1797043027341.jpg`, `client/tmp/packproof-1797042971456-frontier.png`, `client/tmp/retry-1797042856179-grid-1797042889849.jpg`, `client/tmp/packs-1797042758103-warm.log` and `client/tmp/packs-metal-1797043048509.log`.

## Reducing the starting kit

The source mill includes the original demo landscape. Expedition immediately hides those terrain nodes and draws its own regional surfaces. The export script now runs `scripts/expedition_mesh.py` on the disposable staging directory only. It retains named transforms and the mill, wheel and lights, removing 168,196 redundant triangles. It rejects unsupported GLB layouts. Run the launcher again after changing the source model. The original demo retains the complete asset.

### Standalone KTX2 trial

Keep Godot’s UASTC imports for these four packed maps. On December 27 I used Blender 5.3’s libktx to encode RGBA8 textures with eight additional mip levels generated by Godot. Godot 4.8 headless recognized the KTX2 extension but failed to load all four plain RGBA8 files and all four Zstandard level 9 variants. It loaded all four ktxTexture2_CompressBasis quality 200 files with the expected dimensions and mip counts.

The smaller Basis KTX2 set used 316,861 bytes against 640,263 for the imported .ctex files in browser build 26503, before web compression. It increased the mean absolute error in every RGB channel. The table compares each decoded base level against the same 8-bit source pixels, including transparent areas. This compares two encoder settings and formats together. It does not isolate a container effect or establish the transfer savings in a browser.

| Map | UASTC bytes | KTX2 bytes | UASTC error R / G / B / A | KTX2 error R / G / B / A |
| --- | ---: | ---: | --- | --- |
| cleft | 134154 | 71656 | 6.35 / 6.12 / 4.29 / 5.72 | 11.76 / 11.64 / 9.46 / 4.40 |
| pelt | 122799 | 60325 | 2.83 / 3.84 / 2.41 / 2.35 | 7.68 / 5.78 / 6.52 / 2.02 |
| sward | 190302 | 91706 | 7.81 / 7.75 / 6.50 / 5.02 | 14.95 / 14.74 / 16.10 / 3.62 |
| swell | 193008 | 93174 | 3.26 / 4.63 / 4.73 / 5.65 | 7.43 / 12.89 / 8.59 / 6.90 |

The Web export uses lossy WebP at 0.92 for oak and moraine. Geology uses Basis Universal to retain rock data where the alpha channel is zero. The [December 26 comparison](EXPEDITION_PROGRESS.md#december-26--four-smaller-field-textures) covers the four additional Basis maps and their channel checks. Source PNGs, UI and native imports are unchanged.

Compared identical 986f05f game code before and after both optimizations. The staged mill shrank from 18,498,120 bytes to 4,231,772. Initial PCK shrank from 45,221,584 bytes to 36,070,496. Its gzip transfer size decreased from 44,043,484 to 35,284,385 bytes (19.9%). Engine and optional packs are separate. Later content additions will change these figures. Inspected live Chrome `client/tmp/light-1797044729311/liteproof-1797044762182-{start,field,kit}.png` and native Metal `mac-1797044773070-{game,zoom}.png` in the same folder.

## Valley geometry and shared materials

The expedition launcher now runs `scripts/terrain_export.gd` after import. Its staged scene separates the single valley mesh into 64 tiles. Every one of the 201,600 input triangles is copied once. Boundaries retain identical positions, tints and normals. The world-coordinate shader needs no UVs, tangents or shadow copies for this non-shadow-casting mesh. Disabling independent tile quantization and simplification prevents cracks. Camera frustum culling skips distant terrain. There is no additional runtime subdivision. The editor source project still uses its original Blender scene.

The launcher also resolves identical embedded wardrobe images to one imported texture per material. Both the embedded PNG payload and the import settings must match. A different texture or preset is preserved. Staged GLBs retain their complete meshes, pivots, surface names and animation channels. The source files are untouched. The Web export excludes unused copies and the unsplit valley mesh. The tested build shared 43 duplicate images across the heroes, wardrobe and relics.

## Field updates

An optional `X-Field-Sections: 1` request header enables content validation. Go returns `section_tags` for inventory, recipes and roster, in that order. Each is the first 16 bytes of SHA-256 over the exact JSON encoded for the section, as lowercase hex. A request carrying `1/<inventory>/<recipes>/<roster>` can omit the matching sections from the reply. Changes to computed prices, materials, availability, nested unlocks and owners participate automatically. Null and empty lists have different validators. Initial world snapshots always include the full tables. Character creation and legacy clients get ordinary frames.

Godot keeps private in-memory copies and restores complete dictionaries before delivering snapshots to any screen. An omitted field without a matching cached copy triggers the existing reconnect path. A retry clears the tables and requests the complete world. No validators or game state persist in browser storage. Go retains no per-client response cache and treats validators only as encoding hints.

Recheck with `cd server && go test -race ./cmd/mill_preview -run 'TestField(Section|Wire)'` and, from the repository root, `godot --headless --path godot --script "$PWD/scripts/field_sections_test.gd"`.

## Combat and travel measurements

Run `FIELD_PROFILE=1 FIELD_PORT=19003 ./scripts/expedition.command mac --resolution 1280x720` or `FIELD_PROFILE=1 FIELD_PORT=19003 ./scripts/expedition.command web` and open the printed loopback address. Use a fresh browser profile to include cold landscape downloads. The profile runs from a temporary save. `FIELD_SCENARIO` optionally points to a save copied into it. Native `PROFILE_OUT` can be an absolute image filename prefix. Normal builds exclude the profiling node. Keep the native window visible throughout. A hidden window can stop presenting frames.

The profile counts actual frame-post-draw intervals, with a two-second warm-up and 15 seconds of normal server play. Check `combat_frames` against `frames` before labelling a trial as combat. A routine fresh start measures idle gameplay. For sustained combat this run used a disposable geared three-member save near Mill Bat at (5.75, 0), (4, 1) and (4, −1), targeting that bat. Only the scratch server's copy of field_combat.json and the matching saved enemy were given 99,999 HP so the fight continued through sampling. No balance files in the checkout changed. Then the profile freezes network steps and uses snapshots to place the party at the human start, elf start and human start again. It measures from a new snapshot to the first presented landscape frame, then takes 3.2-second stationary samples. Scripted transitions measure rendering and pack delivery, excluding travel time and gameplay simulation.

Single matched runs on Apple M1 Max at 1280×720 in Godot 4.7.2. Chrome WebGL used fresh local profiles with Metal ANGLE. Native used Forward+ Metal with the original lossless texture settings. Times are local observations. Other app load and display pacing varied.

| Measurement | Chrome baseline | Chrome updated | Mac baseline | Mac updated |
| --- | ---: | ---: | ---: | ---: |
| First presented world frame, engine clock (ms) | 5,739 | 4,997 | 3,074 | 3,322 |
| Active combat frames | 1,319 | 1,301 | 923 | 924 |
| Combat frames/s | 87.9 | 86.7 | 61.5 | 61.6 |
| Combat median / p95 frame (ms) | 10.3 / 18.6 | 10.4 / 16.9 | 16.64 / 17.25 | 16.62 / 17.29 |
| Slowest combat frame (ms) | 32.5 | 96.4 | 18.9 | 23.9 |
| Median primitives / draw calls | 888,930 / 829 | 714,831 / 835 | 1,420,330 / 1,029 | 1,245,352 / 1,033 |
| Engine-reported combat video memory (MB) | 153.8 | 143.5 | 385.0 | 368.8 |
| Human / elf / human transition (ms) | 844 / 796 / 330 | 777 / 708 / 308 | 541 / 522 / 372 | 513 / 529 / 396 |
| Human / elf stationary frames/s | 86.9 / 89.2 | 108.3 / 112.1 | 61.7 / 59.2 | 125.0 / 110.5 |

The compressed browser PCK fell from 41,880,607 to 37,855,010 bytes (9.6%). Engine WASM was an additional 10,114,291 bytes. Human and elf packs transferred 690,026 and 1,314,735 bytes. First world frame including local navigation and engine startup took 6.61 versus 5.85 seconds. Browser WebAssembly memory capacity stayed at 100.5 MB in combat and 120.6 MB after travel. Native static allocation was 141.1 versus 141.7 MB in combat. These counters overlap and do not measure process RSS.

For a transport-only check the optimized browser also ran against the earlier full-frame server, averaging 87.7 FPS with 18.0 ms p95 combat frames. On the new server consecutive direct samples with the same party returned 153,200 bytes without validators and 50,702 with matching validators. Corresponding manually gzipped native responses measured 26,002 and 10,983 bytes. Changing inventory or progression will send larger responses. Average battle FPS remained essentially flat and one long browser frame persisted. The improvement is principally lower bandwidth, geometry and GPU memory, with a few more terrain draw calls. Native startup and the warm native return were slightly slower. Repeat the measurements before attributing stationary FPS or individual peak frames to a single optimization.

Inspected local proof in `client/tmp/measure-1797047427275/` including `web0-grid-1797047867059.jpg`, `webNew-grid-1797048170986.jpg`, `mac-run-grid-1797048169735.jpg` and `newmac-run-grid-1797048170346.jpg`. Full-frame captures and logs share the prefixes. The captured terrain, equipment and shadows remained visible across the combat and landscape views.

## Compression negotiation

The [Godot web export guide](https://docs.godotengine.org/en/stable/tutorials/export/exporting_for_web.html) recommends compressing the exported files. With the free `brotli` CLI on PATH, `scripts/expedition.command web` or `build` adds level 7 Brotli sidecars when they beat gzip. Plain downloads and original byte ranges still work. The Go server sets Vary, compares accepted weights, and ignores older or oversized variants. World packs already contain compressed data and remain content-addressed.

Chrome on localhost, cold profile then reload, 857f2cf with this delivery change. Values are bytes from the exported files, checked against Resource Timing on the Brotli path.

| File | Unencoded | gzip | Brotli |
| --- | ---: | ---: | ---: |
| WebAssembly | 39514754 | 10114291 | 8066602 |
| Base pack | 39907280 | 39016292 | 38442558 |
| Loader | 279815 | 68740 | 64824 |

Brotli transferred 46,573,984 body bytes for these three files together. Reload reported 300 transfer bytes each, with no repeat body transfer. Other shell assets and requested landscapes are additional. The biggest gain comes from the engine. On an earlier identical engine binary level 9 saved only 177,026 more bytes. Level 7 keeps local rebuilds shorter.


## Return visits

The Go preview reads the current Web export once at startup. It gives the engine, JavaScript and positional audio worklets one SHA-256 identity and the campaign PCK a separate one. The shell is always fetched fresh. Content changes invalidate only the affected group. A direct static export uses ordinary Godot names. Restart the preview on the same port after rebuilding. Browser caches are scoped to the origin, including its port.

On the M1 Max, a fresh persistent Chrome profile at 1280×720 took 5.68 seconds to reach the creator. A second tab in the same profile took 4.91 seconds. Resource Timing reported 65,124 bytes for the boot script, 8,066,902 for WebAssembly and 41,050,391 for the base game on first launch. The same three files recorded zero transferred bytes on return. Playwright checked class selection both times. This measures a local server and includes transfer overhead. Shader preparation and engine startup remain after the download. See the local proof riverbank-1797054722589/heatrun-1797054758465.log under client/tmp.

## Reusing geometry and preserving regional downloads

Web and build mode disable Godot's extra shadow meshes in the temporary GLB import presets. Shadow casting stays on. WebGL renders depth from each regular surface, with more vertex attributes to read during the depth pass. The Mac, app, editor and original demo import settings are unchanged. The original and optimized imports had matching transforms, bounding boxes, cast modes, material names, surface arrays and blend shapes across 920 mesh nodes and 1,577 surfaces. The optimized import omitted 902 duplicate depth meshes.

A fresh world export also used to change every archive hash even if only one village changed. The standalone scenes now number local mesh, material and node IDs in a stable order. Numbering applies to these generated scenes without node ID references. The launcher writes ZIP entries with standard file permissions and a constant timestamp under UTC. Cached and freshly exported indexes both serialize byte counts as integers. The SHA-256 keys are still computed from the actual bytes. Two independent caches on the same host and Godot version produced identical indexes and base scenes. Moving only aldenCourt by 0.23 m in a disposable copy invalidated only Alden. This works across rebuilds at the same browser origin. Engine or importer upgrades can change the bytes.

To repeat the identity check after an ordinary packed Web build, substitute its output directory below. Use the disposable staging project. The exporter rewrites the staged index and base scene.

```bash
out="$PWD/client/tmp/expedition-18772"
scratch=$(mktemp -d)
cp "$out/game/world_index.json" "$scratch/first.json"
TZ=UTC godot --headless --path "$out/game" --script "$PWD/scripts/world_export.gd" -- "$scratch"
cmp "$scratch/first.json" "$out/game/world_index.json"
cmp "$out/mesh_cache/origin_base.scn" "$scratch/mesh_cache/origin_base.scn"
# The independent landscape build omits the independently generated hero ZIPs.
godot --headless --path "$out/game" --script "$PWD/scripts/world_pack_test.gd" -- "$scratch/web/packs" "$out/web/packs"
```

### Browser measurements

Matched Godot 4.7.2 builds on an M1 Max using the same snapshot of the game, including a disposable combat profile. The archive test verified 11 packs, 396 models and two guardian rigs. Sizes count current content, excluding older cached builds and engine files.

| Body bytes | Baseline | Final |
| --- | ---: | ---: |
| Base PCK | 44,678,876 | 34,945,772 |
| Base PCK with gzip | 43,621,929 | 33,879,851 |
| Base PCK with Brotli | 42,776,291 | 33,005,911 |
| Alden pack | 1,623,557 | 1,010,685 |
| All optional packs | 20,822,244 | 12,736,409 |

Two loopback trials in opposite order, plus one run using Chrome's 25 Mbps download and 35 ms latency emulation, compared the shadow geometry setting before stabilizing the archive metadata. Each used a new Chrome profile, 1280×720 and Metal ANGLE. Warm runs opened a second page in the same profile. All six repeat visits transferred zero bytes for the main pack, JavaScript and WebAssembly. The local cold ranges were 7.15–7.96 seconds before and 6.99–8.88 seconds after, measured from navigation through the first presented gameplay frame. Warm times were 5.91–6.09 and 5.54–5.91 seconds respectively. With network emulation, cold times were 25.24 and 25.42 seconds and warm times were 6.58 and 7.41 seconds.

In all three pairs, the first transitions to Alden and Mira were faster. The median Alden transition fell from 1.79 to 1.50 seconds and Mira from 1.20 to 1.11 seconds. Returning to Alden rose from 0.59 to 0.62 seconds. All frames in each 15-second combat sample were fighting the same Mill Bat using the disposable three-hero scenario above. Combat ranged from 53.1–54.1 FPS before and 49.6–56.4 after, with 95th percentile frame times of 24.5–24.8 and 24.1–26.4 ms. Other apps shared this GPU. These measurements support a download size reduction of 22.8% for Brotli and 38.8% for optional packs. They do not show a consistent startup or frame rate gain.

Local proof in `client/tmp/webboot-1797059316820/` includes `baseline.txt`, `new.txt`, `19009-{2,3}.txt`, `19010-{2,3}.txt`, `verify_final.log`, `mutation.txt` and `montage-1797059586723.jpg`. A later rebuild exposed a changing resource ID for the default audio bus. Persisting the generated ID and explicit default settings cleared the console warning on both Chrome launches. See `uid.txt` and `montage-1797060155247.jpg`. The final size table includes the subsequent integer formatting fix for the index.

## Measuring geometry in the live scene

The isolated profile supports `PROFILE_GROUPS=1 FIELD_PROFILE=1 FIELD_PORT=19003 ./scripts/expedition.command mac --resolution 1280x720`. For a web profile, append `?groups=1` to the printed URL. After the timed samples the game pauses briefly in the field and in Mira's settlement. The profiler removes one group at a time from the rendering layers, waits four rendered frames for counters to update, then restores each mask. The console prints estimated changes in draw calls and primitives. Depth and shadow passes count toward totals. Small differences can come from particles and batching, so these groups do not provide additive timings. The diagnostics stay out of normal builds.

### First valley combat comparison

On an Apple M1 Max with Godot 4.7.2 at 1280 × 720, the 184 m river accounted for roughly 340k primitive submissions per Metal frame, including shadow passes. Sixteen instances now share one short mesh. They use world coordinates for continuous wave displacement, and the river still receives shadows. Only visible spans render. The atmosphere group fell to roughly 18k primitives for this view. In the same sample, the three heroes' geometry fell from 293k to 254k and nearby enemies from 46k to 22k. Field models use projected detail and skip some overlapping accessory shadow passes. The creator and inventory retain their original detail.

| Runtime | Build | Combat frames | Calls | Primitives | FPS | p95 frame ms |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| Metal | Before | 944 | 988 | 1,216,094 | 110.9 | 12.69 |
| Metal | After | 966 | 939 | 831,468 | 113.4 | 12.38 |
| Chrome WebGL | Before | 439 | 827 | 716,156 | 51.5 | 25.8 |
| Chrome WebGL | After | 463 | 806 | 578,725 | 54.3 | 24.9 |

Each pair used the same disposable save with three party members, a local test server modified to retain the Mill Bat's inflated 99,999 HP, and 8.5 seconds of sustained combat. The default profile samples 15 seconds. The production server enforces normal health caps. Every measured frame was in combat. The table reports median draw counts and primitive counts. The group estimates were collected separately after sampling using a temporary layer probe that classified skeleton attachments separately. One pair per runtime shows lower geometry submission in this view. FPS depends on background load and location. Logs and screenshots remain local under `client/tmp/scale-1797066680403/` with prefixes `native-before`, `native-after`, `chrome-before` and `chrome-after`.

## Hero packs and character creation

For Web builds with packs enabled, `scripts/expedition_heroes.py` reads the origin IDs and keeps the first rig in the core package. It writes each additional imported scene and its original resource remap to an individual ZIP. The runtime verifies the manifest in `hero_index.json` before mounting from `user://hero_packs/`. The archive test above checks the remaps and compares the scene bytes with all eight local imports. Source meshes, materials, shared textures and Mac exports are unchanged.

Character selection immediately updates the class choices and homeland. An uncached rig shows a portrait and loading message until it arrives. A failed request exposes a retry button and leaves the other heroes selectable. Class and appearance choices stay live while waiting. A delayed completion can populate the cache, but only the currently selected hero can enter the preview. The field waits for active party members, local inhabitants and requested reserve fittings before processing the corresponding snapshot. A customized save portrait can request its own rig independently.

### Matched export measurements

Godot 4.7.2, Chrome with Metal at 1280 × 720, local preview server and one browser at a time. Both exports used the same staged inputs, brand-new companies and identical imported scenes. Only the hero delivery changes differed. Bytes below exclude the shell, API responses and optional packs.

| Measurement | Original | Hero packs |
| --- | ---: | ---: |
| Main PCK | 33,948,504 | 23,589,144 |
| PCK with gzip | 33,025,895 | 22,903,533 |
| PCK with Brotli | 32,127,890 | 22,525,918 |
| Initial JS + WASM + PCK with Brotli | 40,259,316 | 30,657,344 |
| Cold creator, local runs in opposite order | 4.42 s, 4.06 s | 3.90 s, 3.77 s |
| Warm creator, same two profiles | 2.63 s, 2.66 s | 3.04 s, 3.10 s |
| Cold creator, simulated 25 Mbps and 35 ms latency | 19.00 s | 14.42 s |
| Warm creator, same constrained profiles | 2.92 s | 2.65 s |
| Retained V8 backing storage after collection, cold | 34,333,123 | 23,954,814 |
| Retained V8 backing storage after collection, warm | 34,314,174 | 23,954,814 |

The first download saved 9,601,972 bytes (23.9%). Viewing all eight additional models downloads 10,129,772 bytes, making a complete first tour 527,800 bytes larger. A first preview can therefore take longer on a constrained connection. Each archive is 1.08–1.51 MB. Warm timing varied, including slower loopback runs. These short trials support a smaller initial payload, with no general frame-rate or warm startup claim.

For a paired rerun, serve each build with a new save and an isolated persistent Chrome profile under `client/tmp/`. Record navigation start to the moment the shell sets the arrival overlay opacity to zero after the first rendered frame. This measures readiness on a fresh creator screen. Loading an existing save can require additional packs after that point. Read the three startup files' encoded body and transfer sizes from Resource Timing, then navigate again without clearing the cache. Warm runs transferred zero bytes for all three. For throttling use CDP Network emulation with 3,125,000 bytes per second downstream and 35 ms latency. For the separate retained-memory pair wait 3.5 seconds after arrival, request garbage collection via CDP and read `Runtime.getHeapUsage.backingStorageSize` 100 ms later. This measures V8 backing stores only. Browser process memory, GPU memory and peak usage remain unmeasured.

Local evidence under `client/tmp/atelier-1797042248734/boot-1797070324503/` includes b1/u1, b2/u2 (throttled), b3/u3 and retainB/retainU logs. The preview series shows an interrupted Mira request and retry, a delayed Brin request followed by selection of Fenn, Sol entering the Drowned Cloister, a new second company and return to the first. The companyA series covers a failed party request, retry, Sol/Alden/Fenn at camp, Rook and Mira reserve fittings and a warm reload without a pack request.
