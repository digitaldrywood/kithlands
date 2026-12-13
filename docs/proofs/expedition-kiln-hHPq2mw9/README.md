# Ashfall kiln · December 13

At 48fb5ef0 the stone courses missed one another on the approaches. Cracks crossed the ornament, and the seed inlays doubled back. Shared boundaries, corrected winding and separate finishes for basalt, fired clay, iron and brass keep the existing two meshes and reuse the terrain maps. The [detail study](kiln.webp) shows the original, overly glossy trial and final pass. Watch for small glints at shallow angles. Chrome is darker than Metal.

| 1280 × 720 | Original HUD / clean | Revised HUD / clean |
|---|---|---|
| pre rook | [HUD](pre-rook.webp) / [clean](pre-rook-clean.webp) | [HUD](post-rook.webp) / [clean](post-rook-clean.webp) |
| pre fenn | [HUD](pre-fenn.webp) / [clean](pre-fenn-clean.webp) | [HUD](post-fenn.webp) / [clean](post-fenn-clean.webp) |
| preweb rook | [HUD](preweb-rook.webp) / [clean](preweb-rook-clean.webp) | [HUD](postweb-rook.webp) / [clean](postweb-rook-clean.webp) |
| preweb fenn | [HUD](preweb-fenn.webp) / [clean](preweb-fenn-clean.webp) | [HUD](postweb-fenn.webp) / [clean](postweb-fenn-clean.webp) |

Pre is M1 Max Metal, preweb is Chrome. Rook is Ashfall, Fenn is the unchanged Glasshouse control. Inspect the matched [kiln orbit](rook-orbit.webp), [Glasshouse orbit](fenn-orbit.webp), [attack sequence](fights.webp) and [return visits](party.webp). Visit fixtures place a completed party at each benchmark. The static benchmark HUD uses sample messages.

| HUD on | Median ms | p95 ms | Calls / primitives, unchanged |
|---|---|---|---|
| Metal Ashfall | 16.661 → 16.630 | 18.549 → 18.509 | 372 / 363144 |
| Metal Glasshouse | 16.615 → 16.674 | 18.581 → 18.001 | 460 / 373229 |
| Chrome Ashfall repeat | 33.3 → 33.3 | 34.5 → 35.2 | 294 / 264139 |
| Chrome Glasshouse repeat | 33.3 → 33.3 | 34.7 → 34.8 | 358 / 256471 |

Metal capped at 60 FPS. Chrome initially went from 120 to 30 FPS. Both versions then measured 30 FPS. Cause unresolved. First frame took 4425 → 5309 ms native, 7499 → 12061 ms web and 8952 → 9008 ms on repeat. No tablet timing.

Run each revision in isolation with a disposable save and a free port.

```sh
FIELD_PROFILE=1 FIELD_BENCHMARK=1 FIELD_ORBIT=1 PROFILE_OUT="$PWD/client/tmp/kiln-$$" FIELD_PORT=20165 scripts/expedition.command mac --resolution 1280x720 --max-fps 60
FIELD_PROFILE=1 FIELD_BENCHMARK=1 FIELD_ORBIT=1 FIELD_PORT=20166 scripts/expedition.command build
stage=$PWD/client/tmp/expedition-20166
"$stage/field" -field -shared "$PWD/shared" -port 20166 -save "$stage/demo.json" -web "$stage/web" &
pid=$!
FIELD_ORBIT=1 node client/e2e/expedition-benchmark.mjs 20166
kill "$pid"
```

Headless field_kiln_test passed both sizes and 16 approaches. Exterior, ground weather, settlement and terrain checks passed across nine regions. Client tests (880) and build passed. Local app signature verified with codesign. Browser battle and return checks used expedition-landmarks.mjs and TestRenewalJourney fixtures.
