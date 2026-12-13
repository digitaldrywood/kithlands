# Looking down a shaft of light or a volcanic vent

The old reef light vanished when the camera faced the incoming light.
Smoke over the caldera became a horizontal streak. Both effects now
retain depth as the camera turns. The shots use the same positions in
the live scenery for both renderers. The camera follows the precise
slope of the reef light and the average lean of a sulfur vent. The
vent continues to move with gusts.

## Mac views

From the top, the reef shows the original at 005c43f0, the first
projection and the revised falloff. Compare the fan of light above
the starfish on the left and its length down to the kelp on the right.
The middle pass faded too soon as it approached the sand.

![Reef above and from the side](near-fenn.webp)

The smoke comparison shows the original and final projections. Look
beside the tallest basalt column. The smoke curls around its silhouette.

![Vent above and from the side](near-rook.webp)

## Chrome views

The first two rows show the old reef and vent. The last two show the
same places after the change. The low reef angle exposes a dark horizon
and a hard terrain edge on WebGL in both passes. The new shaft reads
more faintly here than on Metal. These are still approximations of
volumes. Opaque surfaces can hide the effect at its proxy depth, and
individual props do not cast shadows through the scattered light.

![WebGL before and after](chrome.webp)

[Glasshouse Hollow](fenn.webp) and [Ashfall Orchard](rook.webp) show
the two arrivals with and without the HUD. Each starts with Metal
before and after, followed by Chrome before and after. The camera tour
places a test hero in both regions and disconnects updates. Enemy
patrols, fish and particles vary. In the browser reef capture a nymph
overlaps the hero. This is a separate combat readability concern.

## Isolated controls

The reef uses three sloped volumes behind one quad. Each pixel projects
a ray into their local frame to estimate the thickness of illuminated
water. The width increases towards the seabed. The quad turns toward
the viewer on steep approaches and its culling bounds include the
rotated corners. No additional texture sampling is needed.

![Metal and Compatibility before, then both after](light.png)

The columns are a horizontal bearing, −16°, −2°, exact alignment, +2°
and +16°. Across 37 views on each renderer the original vanished at
alignment. In the final version the lit fraction at alignment was
2.12% on Metal and 1.06% on Godot Compatibility. Those measurements
come from windowed GPU tests against black.

The vent retains two layers per source. Its projection uses a rounded
cross section as the visible length approaches zero. The middle pass
stretched the noise into stripes looking straight down, corrected in
the last row. Left is Metal and right is Compatibility.

![Plume before, intermediate and final](smoke.jpg)

The minimum area divided by the maximum across 28 views rose from zero
to 0.447 and 0.417 respectively. Both near and far fade tests were dark.

## Timings

Apple M1 Max, 1280 × 720. Each cell is the original and final reading.
The last column is the median of the eight per-view 95th percentiles
in milliseconds. Browser values measure callback intervals. These are
single runs, with some concurrent build and test activity.

| Scene | Arrival FPS | Arrival p95 ms | Eight views p95 ms |
| --- | --- | --- | --- |
| Metal reef | 60 → 60 | 17.03 → 17.17 | 17.15 → 17.11 |
| Metal orchard | 59.4 → 60 | 17.29 → 17.03 | 17.13 → 17.11 |
| Chrome reef | 118.6 → 114.4 | 10.4 → 11.5 | 10.3 → 10.15 |
| Chrome orchard | 120 → 119.9 | 9.9 → 10.2 | 10.35 → 10.15 |

Metal first frame took 5.54 → 5.74 seconds and Chrome took 7.87 → 7.58.
The initial concurrent Mac attempt lost frames when obscured. The
reported old and final passes ran one window at a time.

## Repeat

Use fresh prefixes and free ports. Run the browser capture in a separate
terminal after the web export is ready. Keep the rendering window visible.

```sh
d=$(mktemp -d "$PWD/client/tmp/columns-XXXXXXXX")
FIELD_AIR=1 FIELD_ORBIT=1 FIELD_PROFILE=1 FIELD_BENCHMARK=1 FIELD_PORT=20087 PROFILE_OUT="$d/final" scripts/expedition.command mac --resolution 1280x720 --max-fps 60
for mode in gl_compatibility forward_plus; do
  godot --path client/tmp/expedition-20087/game --rendering-method "$mode" --resolution 320x320 --script "$PWD/scripts/field_beam_test.gd"
  PLUME_OUT="$d/$mode.png" godot --path client/tmp/expedition-20087/game --rendering-method "$mode" --resolution 320x320 --script "$PWD/scripts/field_plume_test.gd"
done
FIELD_PROFILE=1 FIELD_BENCHMARK=1 FIELD_PORT=20090 scripts/expedition.command web
FIELD_AIR=1 FIELD_ORBIT=1 node client/e2e/expedition-benchmark.mjs 20090
```

The local comparison viewer in client/tmp/field-comparison-xfg8xvqn
contains all 64 full-size frames. Chrome decoded each pair and verified
the HUD, angle, links and slider in all four combinations of --air
and --orbit. Raw captures are under columns-SphbuLIG and
expedition-benchmark-{U48wBJ,KhWCtj} inside client/tmp.

## Release checks

The regular web export passed `node client/e2e/expedition-landmarks.mjs 20091 --battle`.
The locally signed Mac app completed a separate 16-frame Pine Hunter
tour through creation, combat, pickup, inventory and the village.
Ground weather, water, vegetation, streamed world packs, 880 client
tests, the Vite build and the browser script formatting check passed.
These tests ran on a Mac, without a physical Android tablet.

![Rook and Fenn during live Chrome encounters](battle.webp)
