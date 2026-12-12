# Sand and volcanic glass

[Glasshouse on Metal](mac_after-fenn-clean.webp) · [Glasshouse on WebGL](web_after-fenn-clean.webp) · [Ashfall on Metal](mac_after-rook-clean.webp) · [Ashfall on WebGL](web_after-rook-clean.webp)

In Glasshouse, look at the lane below the compass rose and the bend beside
the starfish. The same curved ripple now steers highlights and darkens the
trough. The effect fades over rubble, submerged shelves and distant sand.
At Ashfall, look at the edges of the fissures below the orchard fence and
on the lower right. The lips slope toward the heat and retain the stone's
roughness under thin ash. The change is more subtle in Chrome. The
central paving has its own finish. Both effects use existing texture samples
and change surface shading only. Collision and silhouettes are unchanged.

## Matched comparison

The [local viewer](../../../client/tmp/field-comparison-we274lim/index.html)
holds 16 inspected PNGs at 1280×720. Use the renderer and region menus,
then try Show HUD. Move the slider to reveal the baseline from 033c9ff3
on the left. The actor and camera are fixed. Fish, caustics, particles and
the creature's idle motion advance between shots. These stationary samples
reuse Alden and the camp objective for both regions. They do not measure
combat, travel or tablet performance.

| HUD visible | Glasshouse p95 ms | Ashfall p95 ms |
| --- | ---: | ---: |
| [Metal baseline](before-mac.txt) | 17.575 | 17.166 |
| [Metal revised](after-mac.txt) | 17.274 | 17.047 |
| [Web callbacks baseline](before-browser.txt) | 10.0 | 10.1 |
| [Web callbacks revised](after-browser.txt) | 9.8 | 10.1 |

One pair on M1 Max. The browser intervals measure callbacks. The first
frame took 7.04 s before and 9.07 s after in Chrome. Startup varies with
compilation and workload, so repeat cold starts before drawing conclusions.
The Brotli game pack went from 24,958,945 to 24,964,783 bytes. Both
renderers kept their draw counts in each matched shot.

## Reproduce

Run once at each revision with fresh staging ports and separate prefixes.
Use a second terminal for the browser probe after the web server starts.
The original after run used 19874 and 19875.

```sh
d=$(mktemp -d "$PWD/client/tmp/relief-XXXXXXXX")
FIELD_PROFILE=1 FIELD_BENCHMARK=1 FIELD_PORT=19872 PROFILE_OUT="$d/before" ./scripts/expedition.command mac --resolution 1280x720 --max-fps 60
FIELD_PROFILE=1 FIELD_BENCHMARK=1 FIELD_PORT=19873 ./scripts/expedition.command web
node client/e2e/expedition-benchmark.mjs 19873
```

Use the printed directories with `scripts/expedition_compare.py` as
described in the [production ledger](../../EXPEDITION_PROGRESS.md).
