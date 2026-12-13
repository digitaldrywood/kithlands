# The toll crossing at Brokenwatch

December 13 · `codex/old-mill-3d`, after a675019f. User request without an issue number.

Open **Range drill.command**. Let the thief throw first. Look past the
projectile to the broken wheel beside the chest. Rotate the camera to see
the remains of the Old East Road crossing Raven Trail. Press **F8** and
**Retry fight** to run the exchange again.

## From story to surface

The [memories](../../../shared/field_memories.json) at the toll road mention
discarded medicine vials and copper wire. A snapped wheel, a coil on the
remaining cart bed and three blue vials tell part of that story without
adding a marker or item. The chest is still a separate interactable.
The blocked arch has cross-braced doors and ring pulls. All the new objects
are scenery. Go still supplies the search site, arch, terrain limits, patrol
and encounter.

![A close inspection of the wheel and spilled cargo](cart.webp)

[Brokenwatch](../../../godot/broken_watch.gd) builds the crossing on the
first approach, using a fixed seed for each group. Clipped corners and a
narrow bevel give each flagstone a worn edge. A second, shorter course
runs towards the arch. The highest slab is 3 mm below the walking plane
and above the earth at −18 mm. Behind the wheel, a footprint mask shades
the ground. Each group of grass blades shares the same mesh. Individual
instances turn, vary in size and bend with the region wind.

The base terrain has no road UVs. [The shader](../../../godot/region.gdshader)
measures the distance to both roads in world space and fades out at the
district edge. The wheel tracks, mossy banks and gravel use already bound
textures. A lowland-only uniform prevents the treatment from reaching
the nine starter terrain copies.

## Inspected views

Old on the left, new on the right. Native Metal on top, desktop Chrome
below. The frames are separate attacks. Chrome's first capture precedes
the visible arrow. Chrome and WebKit each recorded projectiles in both directions at
5.4 metres before the retry.

![Ranged exchange before and after](range.webp)

The following four views have the interface hidden. The same actor and
target positions are held while the camera turns. This is a camera study,
not four separate fights.

![Views from four headings](angles.webp)

Playwright WebKit with portrait touch input completed the exchange and
the second attempt. Physical tablet performance remains open.

![Portrait fight and review](touch.jpg)

A check of the shared shader in two other regions shows the reef lighting
and cinder seams in the signed local Mac app on the left and Chrome on the
right. Both kept the selected enemy, health readout and danger indicators.

![Glasshouse Hollow and Ashfall Orchard during attacks](regions.webp)

## Cost and limits

With HUD hidden at 1280×720, the last sampled frame changed from 348
to 362 draw calls and 770,988 to 799,793 submitted primitives. The 90
present intervals averaged 6.64 ms before and 6.59 ms after on an M1 Max
with vsync disabled. These results are close enough to treat as noise.
An earlier pass with the minimap visible took 6.72 and 7.14 ms. Initial
mesh assembly and movement hitches are outside these measurements.
Three returns to the road kept its original node and the region's
2,799 direct children. The crossing stays resident after first approach.

## Repeat

Use a fresh STUDIO_OUT directory and the disposable package's lane.json.
Run the two capture scripts against separate launches of that drill.
For the reference camera angles use the prior revision's game directory
with the new capture script and append `-- --baseline`. Keep browser
and native timing tests separate.

```sh
FIELD_PORT=20360 scripts/expedition.command build
bash scripts/expedition_browser.sh 20360
node client/e2e/expedition-party-battle.mjs 20360 --lane --headless --contacts
node client/e2e/expedition-party-battle.mjs 20360 --lane --headless --touch --webkit
node client/e2e/expedition-landmarks.mjs 20360 --battle
FIELD_PORT=20361 scripts/expedition.command app
codesign --verify --deep --strict client/tmp/expedition-20361/Kithlands.app
for h in rook fenn; do
  FIELD_FOUNDER=1 FIELD_RUPTURE="$h" FIELD_PROOF="$STUDIO_OUT/$h" client/tmp/expedition-20361/Kithlands.app/Contents/MacOS/Kithlands
done
(cd client && npm test -- --maxWorkers=2 && npm run build)
```

In one terminal start this read-only server from the browser package.

```sh
./field -field -drill -create -shared "$PWD/shared" -save "$PWD/lane.json" -port 0 -report-port
```

In another terminal at the repository root, export FIELD_PORT with
the reported number and set STUDIO_OUT to a new absolute directory.

```sh
FIELD_CONTACTS=1 godot --path godot --rendering-method forward_plus --rendering-driver metal --resolution 1280x720 --max-fps 60 --script "$PWD/scripts/field_shot_capture.gd"
godot --path godot --rendering-method forward_plus --rendering-driver metal --resolution 1280x720 --disable-vsync --script "$PWD/scripts/field_watch_capture.gd"
```
