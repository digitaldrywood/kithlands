# Android tablet rehearsal · December 12

The exact signed debug build at `client/tmp/expedition-android-mr2HtKXM/field.apk`
installed and ran in a fresh API 36 ARM64 emulator. Both the 88,702,872-byte
source file and the installed `base.apk` had SHA-256
`40ba2e482c2707a72b972a9e190683d08997d51338f0352adc0a30ac39eee05a`.
The QA client was neither repacked nor re-signed.

## Touch observations

[Party and orders](party-UuapVk2H.webp) · [Pursuit, handoff and defeat](combat-UuapVk2H.webp)

- Tapped Rook's portrait to move control from Alden to Rook. The leader ring,
  class action, portrait and toast moved together. Opened Orders, selected
  Spread, enabled Auto for all and returned to the field.
- Tapped the target plaque and pursued the Mill Bat. Its off-screen arrow
  showed 12.6 m. At 2.2 m the bat had a floor ring, a gold pointer, an 11%
  badge and 5/45 HP. The focus panel identified Rook as the bat's target.
- Dragged the movement stick across the bridge. Selected Briar Wolf, tapped
  Find path and switched to Mira from her portrait during the fight.
  The wolf's marker remained over the target at 10/88 HP. In the next
  sampled image the wolf lay down, rewards appeared and the marker was
  gone. The fixture recorded leader index 2, Spread, no target and no HP
  on either foe. Sampling cannot rule out a stale marker for a single frame.

## Frame delivery

[Raw presentation intervals](intervals-UuapVk2H.csv) come from the second
column of `dumpsys SurfaceFlinger --latency` for the game's SurfaceView BLAST
layer. Repeated windows share a verified timestamp at each join. Counts are
positive consecutive intervals. FPS is count divided by elapsed time and
p95 uses nearest rank. These exclude the loading screen.

| Sample | Intervals | Seconds | Mean fps | Median ms | p95 ms | Worst ms |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Camp | 126 | 3.13 | 40.21 | 16.92 | 50.99 | 67.65 |
| Bridge after bat | 126 | 3.00 | 41.99 | 17.03 | 50.57 | 66.34 |
| Stationary by wheelhouse | 458 | 10.88 | 42.08 | 17.05 | 50.47 | 84.86 |
| Wolf approach, handoff and aftermath with screenshots | 152 | 13.62 | 11.16 | 67.20 | 183.60 | 1,100.53 |
| Repeat wolf approach, fight and aftermath without screenshots | 150 | 8.83 | 16.98 | 51.01 | 115.78 | 117.20 |

Combat stutter remains visible. The second fight had warmed assets and a
different approach, so the first stall cannot be attributed to capture alone.
Android reported 414,747 KiB PSS at camp and 448,836 KiB after the repeat.
These are brief emulator observations under concurrent desktop load. There
was no physical tablet, audio test, offline play or sustained thermal test.

## Isolation and build checks

A private scratch copy reused only the play portion of
`scripts/expedition-android-qa.command`. Build Tools 36.0.0 passed
`apksigner verify --verbose --print-certs` (v3, Kithlands QA),
`zipalign -c -P 16 4` and `aapt2 dump badging` (org.kithlands.fieldqa,
arm64-v8a). The bundled OFL matched the source. Only the Go host was built.
A fresh `TestPartyFixture` generated a disposable level-six trio.
The host used `-port 0 -report-port`. Its PID owned the assigned loopback
listener before ADB reverse and at the end of the run.

A separate ADB daemon restricted to the new emulator, a private AVD and
a guest identity check isolated the run. The 1280×800 guest used ANGLE
OpenGL ES 3.1 with the M1 Max host. No script or shader error, Godot
warning or crash appeared in the captured log. The emulator, private ADB
server and Go host exited and the AVD was removed. This APK still needs
a running host and a forwarded port.
