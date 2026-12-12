# Returning to Kingfisher Camp on WebGL

Chrome on Mac, ANGLE Metal, 1280×720, Godot 4.7.2 release Web. Both builds used the same staged assets, a disposable TestPartyFixture save with Alden, Rook and Mira, and a fresh worktree-local browser profile per pair of navigations. No changes to the launcher or the live save.

| First snapshot to first rendered party | Before | After |
|---|---:|---:|
| Two concurrent hero packs held 1.6 seconds each | 6,135 ms (c5QDZu) | 4,819 ms (9NNNPC) |
| Loopback first navigation | 4,395 ms (UGOOX9) | 4,466 ms (UexZ88) |
| Same profile, second navigation | 3,689 ms | 4,142 ms |

These are single observations on a shared development machine. The overlap is measurable on a slow connection. There is no demonstrated improvement on loopback. The second navigation was slower in this sample, with most of the difference in the first draw (2,649 → 3,019 ms). Both second navigations took 13 ms to verify packs and skipped the speculative work. The timed builds predate the parallel costume gusset additions.

[Trace](trace.json) gives Playwright milliseconds from navigation on the left and Godot tick milliseconds after each JOIN marker. Subtract the **first** snap from drawn. Temporary probes bracketed the world pack check, scene construction, HUD refresh and RenderingServer.frame_post_draw. The latter measures submission, not physical display. For the delayed case Playwright held both ZIP routes for 1,600 ms before continuing. Previously scene setup started at 4,195 ms after navigation. Now both requests start at 2,534 ms, scene setup starts at 2,608 ms and the two responses complete at 4,155–4,156 ms. Only core scenery is prepared early. The party and next server step remain gated by verification.

In a separate WebGL2 probe through the first four step requests, sharing the clothing Shader across distinct ShaderMaterials reduced linkProgram calls from 215 to 203. Hashing each pair of shader sources found 198 unique programs in both builds. The remaining programs include overlapping depth (83), instancing (62) and shadow pass (52) variants. The first render is still expensive. No detail, lighting or validation settings were reduced.

## Failure and recovery

In qUkDhP, Playwright flipped a byte of the first ZIP response, keeping its size and HTTP status. The other rig loaded and the [retry screen](qUkDhP-retry.webp) appeared. No second step occurred while blocked. Clicking Try again fetched only the failed archive. The [recovered camp](qUkDhP-run0.webp) shows all three heroes. The trace has one scene setup and a single party draw marker.

Run the regression checks from the repository root against the prepared Godot project.

```sh
godot --headless --path godot --script "$PWD/scripts/field_pack_barrier_test.gd"
godot --headless --path godot --script "$PWD/scripts/field_road_rigs_test.gd"
```

The barrier check includes delayed, failed, fast and superseded frames alongside both landscape and rig completion orders.

A final [840×1020 touch run](jdW3Zu-touch.webp) included the newer clothing code, no timing probes and the same pack delays. All three heroes loaded and the server resumed stepping.
