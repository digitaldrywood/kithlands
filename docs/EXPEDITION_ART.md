# The Old Mill visual benchmark

## Review standing and moving jumps

Run `node client/e2e/expedition-turn.mjs PORT --jump-study` on a browser profile export. To examine one case add `--hero=rook --motion=moving --aspect=side`. Each hero’s jumps.json records the phase, contact events, lift, travel and camera.

When a visible Mac window is acceptable, run `FIELD_JUMP_STUDY=1 scripts/expedition.command mac --resolution 1280x720`. The launch uses a private server, a temporary save directory and nine disposable slots. Leave PROFILE_OUT unset to generate a unique capture prefix. Look for nine sampled founders and PROFILE finished, then review 432 PNGs in the printed location. Match each hero, jump type, camera and phase to the browser run. Headless validation checks events and camera data only and reports PROFILE headless samples validated.

## Match Glasshouse Hollow and Ashfall Orchard across renderers

For the full comparison, run both builds from the same clean checkout. Set `FIELD_GLASS=1 FIELD_DOORWAYS=1 FIELD_CROWNS=1 FIELD_COAST_MOTION=1` on both captures and both verification commands. Set `FIELD_PAIR_REVISION=$(git rev-parse HEAD)` when running `--verify-route` and `--compare-route` to reject a pair from an older commit. The full result covers 52 views and 435 camera samples. Use `--doorways --crowns --coast` in the viewer to see the entire set.

For continuous motion review add `FIELD_COAST_RECORD=1` to both capture commands and both route verification commands. Use 1280×720 and a fresh absolute `PROFILE_OUT` prefix on Metal. Each renderer writes 145 JPEGs per turn under `DIR/coast/` for Chrome or `PREFIX-coast/` for Metal, capped at 192 MiB per renderer. Check the log for `PROFILE coast recording 435 frames` and `PROFILE finished`. The verifier checks frame names, dimensions, distinct images and byte totals. Use the separate timing windows to judge performance. Reading pixels and saving images slows the recorded turns.

Run `python3 -B scripts/expedition_compare.py --web-after DIR --recording --doorways --crowns --coast` for browser playback. Add `--mac-after PROFILE_OUT_PREFIX` after the paired route passes. In the generated page, choose Coast for Glasshouse and Ashfall, then Caldera vent for Ashfall. Play cycles through frames 0 to 144 at up to 30 frames per second. Drag the slider to pause and inspect a particular frame. Keep the viewer local because its images share files with the capture when possible.

For the standard route, use `FIELD_GLASS=1 FIELD_COAST_MOTION=1 node client/e2e/expedition-benchmark.mjs PORT` on a private profile build. Run `node client/e2e/expedition-benchmark.mjs --verify-route DIR/report.json` before opening `python3 -B scripts/expedition_compare.py --web-after DIR --glass --coast`. Each sweep saves nine stills and records all 145 camera positions. Playback steps through stills and cannot establish frame pacing. Compare a corresponding Metal run with `node client/e2e/expedition-benchmark.mjs --compare-route DIR/report.json METAL_LOG PROFILE_OUT_PREFIX`. Headless Godot cannot provide the Metal images.

To review doorway lighting, set `FIELD_DOORWAYS=1` for both captures and for the `--verify-route` and `--compare-route` commands. Replace `--glass` with `--doorways` in the viewer command. This keeps the nine architecture views and adds six captures to the Scene menu. Switch between Unlit and Lit at the Glasshouse, Dispensary and Kiln to compare the same pose with local lighting off and on.

For a full roof view alongside each close-up, set `FIELD_CROWNS=1` for both captures and verification commands. Add `--crowns` to the viewer and select Crown under Glasshouse, Dispensary or Kiln. With `--doorways --crowns --coast` the viewer expects 52 images per set. Omit `--crowns` when comparing with an older 49-image set.

Once --compare-route passes, run `python3 -B scripts/expedition_compare.py --web-after DIR --mac-after PROFILE_OUT_PREFIX --glass --coast` to inspect the same build across renderers. The left side shows Metal and the right side shows WebGL. Use the arrow keys on the divider to check framing and edges. The viewer loads images only. The route verifier checks renderer identity and camera alignment.

Keep the four original PNG files alongside the browser report from `node client/e2e/expedition-benchmark.mjs PORT` on a private FIELD_PROFILE export. For a native capture, use FIELD_PROFILE=1, FIELD_BENCHMARK=1 and a fresh PROFILE_OUT prefix with the Mac launcher at 1280×720. Save its terminal output to a separate log. On macOS with the full Godot 4.7.2 editor binary, capture Metal in the background with `nice -n19 env GOMAXPROCS=1 FIELD_PROFILE=1 FIELD_BENCHMARK=1 FIELD_PORT=23363 PROFILE_OUT="$(mktemp -d "$PWD/client/tmp/field-metal-XXXXXXXX")/native" bash scripts/expedition.command mac --embedded --debug --display-driver embedded --audio-driver Dummy --resolution 1280x720 --max-fps 60`. Choose an unused staging port. Keep both --embedded and --debug. Omitting --debug crashed the standalone embedded display during initialization. The launcher still imports headlessly. The capture itself needs a real Metal device and the log must contain PROFILE renderer metal forward_plus. This tests the native rendering path in the editor executable. Check the packaged app separately.

Run `node client/e2e/expedition-benchmark.mjs --compare-arrivals PATH_TO_REPORT_JSON PATH_TO_MAC_LOG PROFILE_OUT_PREFIX`. The browser report comes first. The command checks the renderer records, HUD state, camera alignment, PNG dimensions and duplicate HUD frames. Inspect the eight images side by side for visibility, lighting, materials and framing before approving either region. Use the other comparison commands for before and after studies on the same renderer.

## December 13 · The old toll road

[Compare the road in four directions](proofs/expedition-watch-TEp2JUWE/README.md).
Use **Range drill.command** to see the Copper Thief at Brokenwatch. Look
for the broken wheel by the arch. The bottles and copper coil connect
this spot to two local stories. The chest remains a separate object.

## December 13 · Following a moving target

[Compare a hit, a heal and a target marker](proofs/expedition-flight-Rubey3Ao/README.md).
A shot follows the recipient up to contact. The trail then fades in place.
Reduced motion uses a steady line for healing. When the quest panel shrinks,
the enemy below it has room for a health marker again.

## How to weave a braid

Start with [Brin’s beard](proofs/expedition-groom-frZL4fIF/weave.webp). The three columns show the previous beard, the revised braid and its side view. Look inside `braids` in `art/forge_kin.py`. One curve moves a strand left and right. A second moves it toward you and away twice as fast. Together they draw a figure eight. Start three strands a third of a turn apart and let them descend. As they approach the tie, bring the strands closer together.

To experiment, change the number of turns in the formula for `a` and render the [same close-up](proofs/expedition-groom-frZL4fIF/README.md). Watch for the chest showing through as you turn the model. A straight line from the mouth to the tie can go through the armor. The bow in the middle leaves room for the clasp.

## How to make a cloak move

[Compare the same nine backs](proofs/expedition-drape-pZ6PBEwn/cut.webp). Start in `godot/field_ornaments.gd` with a grid that narrows at the neck. Give neighboring triangles shared corners so the light rolls across a fold. In `field_drape.gd`, measure from the top to the bottom of the actual cloth. A point halfway down a short cloak can now react like a point halfway down a tall one. Keep the first eight percent still at the collar. Watch the [turn](proofs/expedition-drape-pZ6PBEwn/turn.webp) to see where the cloth catches up. The braid in `field_attire.gd` follows the fabric coordinates so it moves with the hem.

Use **Z** for the close camera, **H** to hide the interface and **L** to open the Almanac. Scroll to adjust distance. Drag left to scan while moving, right to steer or middle to orbit and tilt. Use **[** and **]** to turn. While moving, press Home or backslash to center the camera behind your hero without changing course. At rest, either key restores the default view. The expanded map stays north-up. Close framing eases back for running, work and combat. Reduced motion keeps the close distance steady. Hide the interface for the closest view.

## Animate paired wings

[Study the wing stroke](proofs/expedition-silk-7moOeHik/README.md) in Metal and Compatibility. In `godot/ash_silk.gd`, the shape starts on the right side. When you reflect a vertex across the body, reflect its normal and reverse the triangle order too. Check the result under a single light before judging the warm kiln lighting. To change the flight path, adjust the radius and its derivative together so the nose follows the turn.

## Study a shell bed or broken basalt

Run `uv run art/strandline.py` from the repository root to rebuild the shared fragment tile. The generator places small broken slabs and ribbed shells on a two-metre patch. It wraps the edges before finding slopes. Red and green store the normal's horizontal components. Blue records how much ambient light reaches the surface. Alpha records how much of each pixel is covered by a fragment. Keep alpha border repair off so the hollows in uncovered sand survive import.

Add `FIELD_SEDIMENT=1` to a Mac benchmark to photograph the same patch of each opening square at close range. Compare the two `-deposit.png` files with the ordinary clean camera. The sharpest bits should catch light at close range and blend into the path at playing distance.

## Check the Vale woods

The forest grows one column at a time. Each tree can shift up to 0.8 m
either way, so only obstacles touching that strip can affect its placement.
The final rectangle check keeps paths and buildings clear. Preserve the order
of random draws because the riverbed uses the same generator afterwards.

Use the staged game directory and a disposable field initialization response
containing the world. Run from the repository root.

```sh
godot --headless --path "$stage/game" --script "$PWD/scripts/field_woods_test.gd" -- "$frame"
```

This alternates a full scan and a filtered one across seven seeds, checks
the ordered transforms and the final generator state, then prints median
microseconds for the woodland loop alone. Time first frames separately.

## Check shafts and vents

Use `FIELD_AIR=1` on both the Mac benchmark and the Chrome driver.
The camera picks the nearest real light bundle or sulfur vent and
captures its axis and side. Add `--air` to scripts/expedition_compare.py
to compare those shots. The `--orbit` flag can be used independently.
The [study](proofs/expedition-columns-SphbuLIG/README.md) also shows
how to isolate a single effect against black on both rendering paths.

Combine `FIELD_AIR=1 FIELD_EXPOSURES=1` to hold the side camera
through noon, night and Performance weather. Pass `--air --exposures`
to the comparison tool. The [horizon study](proofs/expedition-shelf-tiWuJxEL/README.md)
explains how to check for a visible clipping line with ImageMagick.

## Shape a reef or an orchard

Start with art/reef_colonies.py, art/kelp.py and art/origin_cinder.py.
These Blender scripts build branching tubes, twisted blades and layered
crowns. Keep random choices local so changing one model leaves nearby
assets untouched. Run `python3 scripts/rebuild_field_art.py --only region_origins`
to check the output. Use Blender in background mode with art/region_origins.py to update the asset.
Godot shares maps between the new materials and their parent surfaces.
Check both renderers with the [Reef and orchard comparisons](proofs/expedition-botany-93bGkiGj/README.md).

## Give a reef building a sign

Open `reef_door` in `art/origin_spires.py`. The Glasshouse has five green blades with raised brass veins. The dispensary has nine ridges that spread out from a pearl. Both signs start on the same round bronze plate. Move one leaf tip or change a shell color, then rebuild with `python3 scripts/rebuild_field_art.py --only region_origins`. The script prints a temporary folder for inspection when the model changes.

Keep the sign and handle inside the doorway clearance at 2.8 metres along local Z. Run `field_exterior_test.gd` with an expedition init frame after importing the model. Use the entry view to check the silhouette, then switch between the lit and unlit doorway views to check the relief. Both Fenn and the frontier use the Glasshouse model.

## Grow tube sponges beside a doorway

In `sponge_cluster` in `art/origin_spires.py`, follow the rings up the outside of a sponge, over the bright lip and down into its dark center. Moving the center of each ring by the square of its height gives the stem a gentle bend. Alternating the distance from the wall keeps the shorter tubes visible from the path.

Try changing the lip color on one building. Compare the [approach](proofs/expedition-sponges-NpR5dvnJ/entry.webp) with the [view from above](proofs/expedition-sponges-NpR5dvnJ/threshold.webp). You should see a hollow opening from above and still be able to pick out the leaf or shell on the door.

## Fit a firebrick arch around the grate

In `art/origin_masons.py`, `kiln_portal` divides a half circle into thirteen wedges. The odd count puts a single keystone at the top. Each wedge extends into the curved wall. Its last two rings form a bevel so that the light catches the edges. Compare the [front](proofs/expedition-firebrick-wJ8sOjhW/entry.webp) and [side](proofs/expedition-firebrick-wJ8sOjhW/lit.webp) before and after.

When changing the shape, keep the inside edge behind the iron rim and leave the glowing surface visible. Check the [bottom course](proofs/expedition-firebrick-wJ8sOjhW/threshold.webp) against the sill. The exterior test checks eight sections of the arch, the keystone and the bounds of the fire.

## Build a coal fire in Ashfall

Start in `art/region_origins.py` with `coal_pan`. Each stand has six feet and a forged lip. The bed sits 0.409 metres above the ground. Each chunk of charcoal starts inside that bed so the pieces still touch when viewed from the side. `furnace_coal` builds a broken rim and a split in the top face. Change the local random seed to try another arrangement without shifting neighboring models.

The mesh carries both the dark crust and the hot seams in its vertex colors. In `godot/amber_lamp.gdshader` the kiln branch uses those colors, height and distance from the centre to keep the glow inside the rim. The separate flame starts at 0.49 metres for the pan and 1.68 metres for the tall basket in `godot/homeland_outposts.gd`.

Use `kiln_torch` to change the tall baskets at the kiln and the orchard worksites. Ten ribs wrap around the bowl and curl inward above the guard. Their tips cross into the same radius as the coals, so the shader stops the charcoal effect at 1.75 metres. Keep the guard above the coals and check both sides of the doorway after edits. `scripts/world_export.gd` packs the basket with Ashfall. Other regions keep the shared torch.

Run `python3 scripts/rebuild_field_art.py --only region_origins` to compare the generated model with the tracked GLB. Include FIELD_DOORWAYS=1 in a benchmark run to inspect rook-kiln-threshold.png. Use field_exterior_test.gd to check the footprint, feet, hot seams and ash coverage.

## Grade a climate without changing the interface

Use the [lighting comparison](proofs/expedition-grade-9dE5o5Hk/README.md)
to check the same camera with the HUD visible and hidden. Set
`FIELD_EXPOSURES=1` on the native benchmark and on the Chrome capture
command to add noon, night and a storm or swell with glow disabled.
The climate curves in `godot/field_climate.gd` correct the 3D image.
For a black reflection on a belt or boot, check the lower half of
`godot/horizon.gdshader` before increasing the whole scene's exposure.
The radiance pass supplies the color reflected in metal.

## Keep quest props clear of the hero

Stand at the quest destination with the HUD on. Check the boots and the
selection ring from above and behind. If you shift a prop, use its
`work_spot` for the actor, light and click target. The [kiln comparison](proofs/expedition-kiln-8nIMRtfA/README.md)
shows why a clear circle matters and how to test the interaction.

## Check a light shaft from the side

Set `FIELD_ORBIT=1` on both the native benchmark command and the browser
capture command. Pass `--orbit` to `scripts/expedition_compare.py` with
the usual four paths. Inspect the two side angles for collapsing rays,
turn around to check their relative positions and look down to check
the hero silhouette. See the [reproduction and GPU sweep](proofs/expedition-shafts-a54hbH4E/README.md).

## Check the collar

Use the [shoulder study](proofs/expedition-mantle-4eVFQWgr/README.md)
after changing a jaw, binding or neck pivot. Hold both outer rings of
the neck fixed. Keep the garment cap below the binding so a flat surface
does not fill the space beneath the chin. Compare face codes 020000 and
030000 during a turn. Test the live creation screen as well.

## Production choices

- Use [Blender in background mode](https://docs.blender.org/manual/en/latest/advanced/command_line/arguments.html)
  to build original, editable meshes using Python. This works on Apple silicon
  without a plug-in, an account or a hosted generation service. The published
  [TRELLIS.2 requirements](https://github.com/microsoft/TRELLIS.2#installation)
  call for Linux and at least 24 GB of NVIDIA GPU memory. That rules out
  its official local pipeline on this Mac.
- Use [Godot Forward+](https://docs.godotengine.org/en/stable/tutorials/rendering/renderers.html)
  on Metal for Mac. It adds ambient occlusion, ACES tone mapping, subtle bloom
  and far depth of field when zoomed in. Set FIELD_QUALITY=compatibility to
  compare the same content on the lighter renderer. Web uses Compatibility.
  On web and mobile the game lowers shadow cost and the far clipping distance,
  disables MSAA and selects simpler meshes sooner. Test Android on a physical
  device before claiming support or deciding frame budgets.
- Keep [automatic mesh LOD](https://docs.godotengine.org/en/stable/tutorials/3d/mesh_lod.html)
  on. Check fine details in motion with the regular camera. The assembled
  building shares geometry batches, the wheel rotates independently and
  woodland instances are grouped by cell. Preserve animation pivots on export.
- Separate [color, surface relief, roughness and occlusion](https://docs.godotengine.org/en/stable/tutorials/3d/standard_material_3d.html).
  The oak and moraine data maps encode XY slopes, cavity occlusion and
  diffuse variation in RGBA. Keep mipmaps on and alpha-border processing off.
  The actor textures are embedded in GLBs and extracted by Godot at import.
  Inspect vertex colors on every surface, particularly the first material.

## Rebuild and review

Run from the checkout root with uv and Godot 4.8. Use Blender 5.3.1 for `python3 scripts/rebuild_field_art.py --only wardrobe` and Blender 4.2.2 for the original recipes. Select a specific Blender binary with `--blender`. When mixing versions, compare recipes separately. Blender changed its PNG metadata between releases. The wardrobe rebuild reuses the tracked textures when the PNG headers and decompressed scanlines match so Godot can share materials with the other heroes.
The expedition uses 53 source GLBs. The mill demo also has two legacy companions. Run the full comparison or select the generators being edited.

```bash
python3 scripts/rebuild_field_art.py
python3 scripts/rebuild_field_art.py --only forge_heroes --only forge_kin
```

The script copies the local art and shared data into a fresh `client/tmp/field-art-*` directory and runs Blender with factory settings. If every rebuilt GLB matches the original byte for byte, the script removes that directory. Add `--keep` to retain a matching rebuild. Failed runs and mismatches leave the logs and output in place for inspection.

For an intentional change, inspect the new models and copy only accepted GLBs from the scratch directory’s `godot/assets` folder. Reuse the existing import sidecars. Check the result in Godot and the exported game. A Blender version change may also produce byte differences. The vault uses its own seed so adding a tree outdoors cannot alter the masonry indoors.

The two homeland predators use Blender rest poses and Godot animation.
The reef mantis has alternating leg tripods, moving eye stalks and paired
striking arms. The kiln newt has a diagonal gait, external gills and a
four-joint tail. Inspect contact and attack arcs at normal field scale,
then check each stage's crest and the dissolve on a grade.

```bash
python3 scripts/rebuild_field_art.py --only home_predators
for form in hatchling hunter guardian; do
  STUDIO_MODELS=reef_mantis,kiln_newt STUDIO_VARIANT=$form STUDIO_GRADE=.08 \
  STUDIO_OUT="$(mktemp -d "$PWD/client/tmp/creatures-$form-XXXXXXXX")" \
    godot --path godot --script "$PWD/art/creature_studies.gd"
done
```

The following map and portrait commands write directly to the checkout.
Run the relevant generators before testing the altered surfaces.

```bash
uv run art/finish_maps.py
uv run art/surface_maps.py
uv run art/geology.py
uv run art/riparian_maps.py
uv run art/weathered_stone.py
godot --headless --path godot --import
STUDIO_OUT="$PWD/godot/portraits" godot --path godot --script "$PWD/art/studio.gd" --resolution 384x384 --rendering-method forward_plus --rendering-driver metal
godot --headless --path godot --import
godot --headless --path godot --script "$PWD/art/check_expressions.gd"
godot --headless --path godot --script "$PWD/art/check_terrain.gd"
godot --headless --path godot --script "$PWD/art/check_sovereigns.gd"
mkdir -p client/tmp
STUDIO_OUT="$PWD/client/tmp/fittings-$(date +%s)" godot --path godot --script "$PWD/art/fittings.gd" --resolution 640x640 --rendering-method forward_plus --rendering-driver metal
FIELD_PORT=18965 FIELD_PROOF="$PWD/client/tmp/visual-$(date +%s)" FIELD_VISUAL=1 ./scripts/expedition.command mac --max-fps 36
```

The proof tour records the HUD and zoom on a disposable save. It then disconnects
the snapshot handler, hides live actors, and poses models with sample equipment.
The three mill views use the same camera. Compare a baseline from before editing
with the new captures. Keep the renderer fixed when isolating asset changes.
A comparison of the old Compatibility and new Metal defaults includes both
lighting and asset changes. Test creation and travel separately on a fresh
web save. Do not treat the posed captures as proof of combat or frame rate.

## Coverage

Each of the nine founders has a distinct model, a portrait rendered from that
model and a homeland. Check the silhouette at normal distance before checking
details up close. Compare the forge fissures, light on the seafloor, shaded
groves, crop beds, stalls, banners and local architecture. Decorative scenery
adds no new collision rules.

Cloth, leather, mail and plate replace the torso and upper sleeves at the
existing skeleton pivots. Inspect the pleated robe during a stride, shoulder
clearance and how the carried item stows during gathering. Check the ankle
boots when entering and leaving a robe. Check the harness, alternate hands, jewelry and mantle attachments
in the fitting room. Compare both the front and back of the outfit.
The nine named contract variants use pigments and markings supplied by the
server from `shared/field_contracts.json`.

Run these checks separately to isolate motion, contract appearances and
homeland arrivals. Use a fresh proof prefix on each run.

```bash
review_expedition_art() {
  FIELD_PORT=18965 FIELD_PROOF="$PWD/client/tmp/review-$(date +%s)" env "$@" ./scripts/expedition.command mac --max-fps 36
}
review_expedition_art FIELD_VISUAL=1 FIELD_MOTION=1
review_expedition_art FIELD_VISUAL=1 FIELD_SUBJECTS=slime,bat,goblin,wolf FIELD_ELITES="$PWD/shared/field_contracts.json"
review_expedition_art FIELD_SHORT=1 FIELD_VISTA=1 FIELD_ORIGINS=alden,rook,mira,brin,kest,fenn,vara,oren,sol
```

## Starter appearance and web delivery

Each career in `shared/field_roster.json` names a starter prop from
`art/relics.py`. Creation and field play use the same class appearance.
These are cosmetic defaults with no sale value or stat bonus. Equipped
inventory replaces each corresponding slot. The hand and charm libraries include
role defaults for records without a specific model. The initial material defaults to the proficiency ceiling
unless a class supplies `starter_armor`. Pine Hunters start in leather and
can equip earned mail. At creation compare Alden as Mill Warden, Pine Hunter
and Springkeeper, then switch back to Warden and enter the world. Check the
headpiece on the live figure after a reload. Check the live HUD cameo, level one on both screens
and the separate ancestry unlock caption.

The expedition launcher precompresses the web engine and pack using Brotli and gzip.
The HTTP server negotiates encoding and preserves the originals for range
requests. This saves transfer bytes and uses extra disk space for the copies.
Measure both sizes after exporting with the following commands.

```bash
FIELD_PORT=18964 ./scripts/expedition.command build
wc -c client/tmp/expedition-18964/web/index.{wasm,pck}{,.br,.gz}
```

See [Godot web hosting](https://docs.godotengine.org/en/stable/tutorials/export/exporting_for_web.html)
for delivery settings. For larger regions, profile the imported scenes before
splitting [resource packs](https://docs.godotengine.org/en/stable/tutorials/export/exporting_pcks.html).
See the [regional pack pipeline](EXPEDITION_WORLD_PACKS.md) for the current split.
Compare [Basis Universal](https://docs.godotengine.org/en/stable/tutorials/assets_pipeline/importing_images.html)
against the current import on color textures before changing any masks or UI.


## Settlement residency

The region builds a homeland on approach and releases its terrain, instanced
scenery, residents, wheel references and wildlife on departure. Common mesh
templates and the main valley stay loaded. This limits live scene growth.
With regional packs enabled the browser loads each homeland’s unique scenery
when needed. Shared vegetation ships in the main pack. Verify a round trip with
`FIELD_ORIGINS=alden,fenn,alden` and check for missing or duplicated residents.


## Character and settlement detail

- `art/likeness.py` supplies profile offsets for the nine founders. Apply
  each offset to both the skin and feature placement. Add lineage details
  such as horn rings, bark ridges and bill seams in `art/kin_detail.py`
  on the static head, clear of the animated eyes and brows. Rebuild
  all kin for the final comparison so Blender assigns stable mesh names.
  Compare `art/expression_studies.gd` renders under matching lights, then
  inspect the creator at full zoom. Fenn's swim cycle and custom builds
  move the live head pivot. Check the entire crest while rotating the model.
- To check [iris visibility](proofs/expedition-faces-U44OHObQ/README.md), run
  `art/check_gaze.gd` against the imported models. Compare both directions
  in `art/expression_studies.gd` with `STUDIO_LIDS=1`. The mesh check can
  catch a pupil hidden behind the sclera even when the animation plays.
- Run both forge generators after editing `art/facial_motion.py`. The eyes
  and brows live in a small mesh under each Cowl. Blender writes Blink and
  Focus as sparse shape keys and Release on the left wrist. The equipment
  grip stays closed while the off hand is occupied. The headless expression
  check covers four face contours for each ancestry, including a spell cast
  with an empty and occupied hand. Inspect the character creator at close
  zoom after editing these models.
- Run `art/menagerie.py` again after changing livery keys in the shared
  contracts, chronicles, hunts or Ninth Lock data. It adds geometry to
  existing body, head and wing pivots. Compare the mounted shapes in
  [the enemy review](proofs/expedition-enemies/README.md). Include `FIELD_ELITES="$PWD/shared/field_contracts.json"`
  and `FIELD_MOTION=1` in a visual proof run for all nine contract variants.
- `art/council_halls.py` uses local +Z for the approach. Keep six by five
  metres clear for movement and leave two metres through the door. Placement
  and resident positions come from the server, using each hall's outward
  direction from the square and lateral offset in `shared/field_origins.json`.
  Verify door connectivity and the resident interaction with
  `cd server && go test ./cmd/mill_preview -run 'Test(CouncilHallRoutes|Residents)'`.
- `art/civic.py` builds occupational clothing and tools in the hero rest pose.
  Inspect couriers in daylight and after dark to verify their scroll and lamp
  swap. `art/hedgerow.py` builds animals with named pivots for
  `hedgerow.gd`. Keep patrols in pedestrian clearings. These animals are
  ambient scenery and have no interaction or combat targets.
- `art/weathered_stone.py` packs tangent slopes in RG, cavity occlusion
  in B and microsurface roughness in A. Keep mipmaps on, alpha-border
  correction off and the texture linear. Use `cleft.png` for masonry and
  `moraine.png` for loose gravel. The stone tile is shared across regions.
- `godot/hollow_coffer.gd` builds one surface per hollow chest. The opaque
  vertex color stores half alpha on stained boards so the regional shader
  can apply oak grain along the plank even when it is painted teal.
  `godot/harvest_contact.gd` projects low vertices onto a small grayscale
  image, then spreads two bands of shade around the feet. Attach it to
  the harvest mesh after choosing its final geometry. The parent controls
  visibility, the source mesh owns the reusable mask, and the shader
  samples the homeland grade at each grid vertex. Keep fishing pools and
  raised planters separate from the ground plane. In garden_plot.gd the
  soil shade uses a second copy of the bed mesh. The shader bounds it to
  the furrows so wet soil stays inside the wooden frame. The crop and its
  shadow share a scale and disappear together at harvest.
- `art/origin_evidence.py` uses the same linear pigment encoding as
  `art/region.py`. Keep glass, brass and bloom pigments in sync with
  `godot/regional_materials.gdshaderinc` to retain per-face finishes on
  the batched props. Check every trace with `FIELD_OBJECTS=1` alongside
  `FIELD_SHORT=1` and the nine `FIELD_ORIGINS` listed above.
- Terrain heights come from the rendered triangle split, including the
  two extended intervals around the distant skyline. Keep raised terrain
  outside every playable room. Check a disposable server's initial frame
  with `scripts/field_terrain_test.gd` using the command in its header.
- `art/verge.py` builds eight ground-cover meshes and a tree-root island.
  Keep mesh LOD generation enabled. The renderer groups clusters into
  MultiMeshes, with reduced range for low foliage and gravel.
  `art/riparian_maps.py` bakes linear data. RG stores surface slopes,
  B stores brightness and A holds coverage, foam breakup or grass density.
  Use mipmaps and disable alpha-border processing for all three.
- Starter terrain stores the road blend in UV.x and the ground elevation
  in UV.y. Keep the same grid and triangle order for the water surface.
  Check the first path at play distance, especially the flooded banks
  in Alden and Oren. Review shadows separately on Metal and in a browser.
- `art/sovereigns.py` exports mounted anatomy for bosses and the returning
  tide. Use `kind__joint__style` as each mesh name. Styles named `Phase2`
  and higher follow the server's phase and hide on disengage. The checker
  traverses each encounter and confirms a return to the first stage.
  Keep Vesper separate from the Pale Runner, who shares a coat colour.
- `art/artisan.py` builds one shop kit for all nine homelands. The
  `<origin>Trade` meshes describe local work, including bell casting,
  herb drying, spinning and basket weaving. The kit faces +Z. Keep the
  central 6 × 5 m free for foot traffic and the 2 m entrance centered.
  `artisan_house.gd` uses room and porch coordinates from Go for placement
  and applies the council cutaway as the party crosses the threshold.
  Check doors, trade, crafting, rest and return to council with
  `cd server && go test ./cmd/mill_preview -run 'TestWorkshopServices|TestFieldStationNames'`.

## Homeland portraits

The founder and equipment turntables share low-resolution background renders of the playable settlements. The foreground is a live rig with a separate camera and lighting. To regenerate the backgrounds on Metal, run this from the checkout root.

```sh
proof="$PWD/client/tmp/portraits-$(date +%s)"
mkdir -p "$proof"
FIELD_PORT=18906 FIELD_GALLERY="$proof" FIELD_PROOF="$proof/visit" \
FIELD_ORIGINS=alden,rook,mira,brin,kest,fenn,vara,oren,sol \
FIELD_SHORT=1 ./scripts/expedition.command mac
```

Inspect all nine WebP files for a clear center, correct scenery, absence of UI and stray actors. Copy the accepted images to `godot/gallery/`, keeping the existing import settings. Verify in both the creation preview and equipment close-up. The portrait renders do not require downloading the nine landscape archives during character creation.

## Wild harvest identification

Rebuild the twelve harvest meshes with Blender 4.2 in the checkout root.

```sh
/Applications/Blender.app/Contents/MacOS/Blender -b -t 2 --factory-startup --python-exit-code 1 -P art/specimens.py
proof="$PWD/client/tmp/field-plates-$(date +%s)"
mkdir -p "$proof/plates"
FIELD_PORT=19034 FIELD_PROOF="$proof/study" FIELD_SPECIMENS=1 ./scripts/expedition.command mac
godot --headless --path godot --script "$PWD/scripts/field_specimens.gd" -- "$proof/study" "$proof/plates"
```

Each mesh name matches the base site ID. The Go recipe guide publishes a shared specimen key for the same plant or mineral outside the Vale. All sites retain independent availability. Mint uses its original asset and fishing pools use the animated shoal shader. The 16 notebook plates show the actual harvest in its habitat. The first pass includes every loaded remote node for inspection. For reproducible lighting use FIELD_SCENARIO with a copy of a daytime camp save and no recently depleted nodes.

Inspect the near and normal-distance views and the square WebP exports. Check each silhouette, legibility at 42 pixels, terrain clipping and vegetation in front of the subject. Copy accepted WebP files into godot/specimens/ and retain import metadata. Recheck Crafting → Recipes and Crafting → Professions on desktop and tablet. No marker, compass overlay or coordinate belongs in these pictures.

## Reproducible local tooling

The game runs without a model service or networked editor plug-in. The project uses local Blender Python recipes with a limited export directory, the Godot command line, the Godot GDScript Patterns and Game Studio playtest workflows, and project-owned validation scripts. The actor and environment generators have direct access to mesh data, pivots and material assignments. An additional editor automation server would duplicate those capabilities for this pipeline.

| Work | Local tools and evidence |
|---|---|
| Modeling, rigging and animation | Blender batch mode, art/forge_heroes.py, forge_kin.py and facial_motion.py, Godot field_skeleton.gd and the stride and support suites |
| Terrain, vegetation and materials | art/region.py, hedgerow.py and weathered_stone.py, Godot shader imports, field_terrain_test.gd and field_finish_test.gd |
| Texture processing and transfer size | ImageMagick, Godot imports, field_codec_probe.py, Brotli and gzip. Keep masks lossless where channel error changes material boundaries. |
| Rendering and interface review | Metal, GL Compatibility, Playwright Chromium in isolated profiles, expedition-benchmark.mjs and expedition-party.mjs |
| Profiling and simulation | scripts/field_profile.gd, the Go campaign and balance simulators, browser cold and repeat loads described in [streaming results](EXPEDITION_STREAMING.md) |

The optional [Khronos validator](https://github.com/KhronosGroup/glTF-Validator) and [GDToolkit](https://pypi.org/project/gdtoolkit/) live under client/tmp. Neither is included in game packages. Install and run from the repository root. The project path in the last command must be an imported staging copy.

```sh
mkdir -p client/tmp/field-tools
npm install --prefix client/tmp/field-tools --ignore-scripts --no-audit --no-fund gltf-validator@2.0.0-dev.3.10
uv venv client/tmp/field-tools/venv
uv pip install --python client/tmp/field-tools/venv/bin/python gdtoolkit==4.5.0
client/tmp/field-tools/venv/bin/gdparse godot/party_orders.gd godot/companion_profiles.gd
node scripts/field_validate_models.cjs
godot --headless --path client/tmp/expedition-19591/game --script "$PWD/scripts/field_tangent_test.gd"
```

On December 12 the validator found 1,619 out-of-range COLOR_0 components in 15 of 46 GLBs. Rebuilding those recipes with normalized vertex colors changed exactly those components. Projected geometry, material indices and texture bytes stayed identical. A second pass reported zero errors. Three warnings on wardrobe.glb indicate normal maps without stored tangents. Enabling Blender's tangent exporter alone produced identical bytes because some faces require triangulation. Native and web staging both imported four finite tangent components per vertex for all three affected surfaces. Keep the import check alongside the source check when switching engines or exporters.
