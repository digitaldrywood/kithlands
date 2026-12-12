# Expedition rendering, world and delivery review

12 December 2026, sections 3, 7 and 13 of [the goal](EXPEDITION_GOAL.md).
This review uses the tree at `f93eb7ea` plus the in-progress storm changes
to the almanac, daylight, climate, region shader and drape. It reuses existing captures
and measurements. No new performance runs or production settings changes
were made. Most measurements predate the riverbed and storm changes.

**The largest open risks are cold WebGL compilation, Android frame times
and uneven world detail across the nine homelands.** Individual scenes
hit the desktop frame targets. That does not establish sustained play,
device coverage or consistent art quality.

## 3. Rendering

| Area | Evidence in godot/ | Remaining question |
| --- | --- | --- |
| Material maps and erosion | `region.gdshader` combines vertex color and generated grain with packed normal slopes in RG, occlusion in B and roughness in A on dressed stone. It changes sheen in rain, chips paving edges and blends snow drifts. `patina.gdshader` also responds to wetness. | Coverage differs by material. The snow mask is spatial. I found no evolving accumulation or melt cycle. |
| Projection | `region.gdshader` chooses XZ, ZY or XY from the largest absolute normal component. | This makes one projection per fragment. It can switch abruptly on tilted outcrops. There is no continuous three-axis blend in this path. |
| Light and grounding | `daylight.gd` rotates and recolors the sun, changes ambient light, fog, lamps and sky across the clock. `caldera.gd` has local spill lights and `field_actor.gd` uses a contact plane and cast lights. `graphics_profile.gd` gates SSAO to Ultra Forward+ and bloom to High/Ultra with renderer-specific thresholds. | The plane approximates contact at actor scale. Threshold bloom does not guarantee nearby illumination for every emissive item. Check ground contact on stairs and glow on neutral paving in all three profiles. |
| Atmosphere | `atmosphere.gd` uses ACES in Forward+ and environment adjustments. `field_climate.gd` supplies regional palettes, depth fog in Fenn and exponential fog elsewhere. Mist, reef shafts and caldera smoke give local depth cues. | Layered effects do not establish true volumetric light transport. Compare overlapping foliage and smoke at low angles in both renderers. |
| Water | `river.gdshader` and `stream_bed.gdshaderinc` refract the eye ray onto a gravel bed, using depth, foam and grazing-angle highlights. `region.gdshader` uses crossing ripples and shore foam. | The [Old Mill comparison](proofs/expedition-millrace/README.md) now covers the wheel, mill, bridge and lamps in Metal and WebGL. Arbitrary actors are neither mirrored nor refracted. Regional water still lacks local architectural reflections. |
| Weather and wind | `daylight.gd` resolves local fronts, tints haze and wets surfaces. The storm draft uses 720 slanted rain particles versus 460 in ordinary rain. The region shader bends foliage tips with a world-position wave. | The draft multiplies tip displacement by 2.1 during Storm and 1.45 during Rain or Swell. The storm draft needs matched motion and frame-time checks. |

The paired Metal captures `client/tmp/water{before-1797098345037,after-1797098395960}-shallows.png`
show more bed texture in the lower stream without losing the foam ring.
The [clear shallows entry](EXPEDITION_PROGRESS.md#clear-shallows) also
records a Chrome bridge check. That is a different camera. For the two
benchmark regions see [the shader comparison](EXPEDITION_SHADER_TRIAL.md)
for inspected Chrome HUD and clean frames, and [the progress log](EXPEDITION_PROGRESS.md)
for earlier native matches. These are separate builds.

### Inexpensive candidates to test first

1. A mismatch found during this review was corrected in the storm draft.
   Drape now uses the same resolved front as sound after `daylight.render`.
   The region shader also gained a foliage amplitude scalar. Compare an
   automatic storm with the sunny override and force rain during a fair
   watch. Check rooted bases, cloth direction and independent reef currents.
2. Check a stretched stone beside an unscaled one. The region shader derives
   its projection axis from the model matrix applied to a normal. Test a
   normalized normal-matrix transform before paying for extra texture samples.
   If hard seams persist, restrict a two-axis blend to natural rock near ties.
   Compare both shader waits and steady frame cost.
3. Measure Storm against Rain on the same watch and camera in Performance.
   If the extra 260 CPU particles or overdraw matter, test fewer, longer
   streaks only on that preset. Retain direction, sound and darkening. These
   are experiments, with no measured benefit claimed yet.

## 7. World development

I inspected the nine Metal arrivals in
`client/tmp/company-gallery-4xsndsbr/<id>-0.png`. The gallery also has
portraits, maps and browser outfit comparisons. Its outfit images do not
prove browser world parity. Workshop and wildlife names below come from
`shared/field_origins.json` and `shared/field_almanac.json` rather than
identification from distant pixels.

| ID | Visible arrival detail | Local workshop | Almanac wildlife |
| --- | --- | --- | --- |
| alden | Timber frontage, cobbled wheel and warm grass | The Waterwheel Bakery | Mill hare |
| rook | Heated channels and blackened kiln plaza | Emberworks | Coal newt |
| mira | Flower beds and pale garden canopies | The Rain Conservatory | Rose hare |
| brin | Blue stone, mining rails and ore piles | Copperbell Works | Ore newt |
| kest | Rain-dark clearing, pines and red pennants | Pine and Feather | Pine fox |
| fenn | Reef light shafts, shells and shoaling fish | The Pearl Distillery | Nacre crab |
| vara | Snowfield, ice and cool masonry | The Snow Loom | Snow fox |
| oren | Plank crossing, reeds and green lamps | The Willow Bindery | Reed newt |
| sol | Light paving, brass lamps and a sun motif | The Lantern Kitchen | Lamp crab |

Fenn and Rook have the clearest change in material and atmosphere.
Vara and Sol still share much of the circular center on a rectangular pad.
Several settlements reuse similar rooflines and windows. Kest's rain and
Mira's haze obscure some ground detail. Compare silhouettes on approaches,
not just the spawn view. The [creature study](EXPEDITION_NATIVE_FAUNA.md)
documents much deeper rig work for two enemies than these nine thumbnails
can establish for the roster.

* The nine origin records include roads, halls, workshops, residents and
  heritage puzzles. Each has a corresponding `shop_<id>` in
  `field_exchange.json`, a town project and a tradition. Rook sells iron
  and redcap while Mira sells sage and apples. Nine different shops and
  projects do not prove nine independent economies or exclusive recipe trees.
  See `TestTownProjects` and `TestTraditionExchanges` in the preview server.
* Weather tables distinguish ash, tide, snow and storm watches.
  [Audio](EXPEDITION_AUDIO.md) shares six musical movements and layers
  local ambience. Wildlife names also share body families. Unique scores,
  silhouettes and enemy behavior per homeland remain unproven.
* Sunspool Farm and Lantern Ruins are explicit map areas. Terrain, crosscuts
  and the individually carved hollow landmarks supplement roads, fishing,
  workshops and treasure. The [alternate approaches](EXPEDITION_PROGRESS.md#nine-alternate-approaches)
  include nine inspected byways and maps. A full traversable survey of lake,
  cave and mountain interiors is missing. A mention in quest prose is
  insufficient. Five lure targets provide rare hunts, not proof of spontaneous
  encounters throughout the world.
* The server's `vault.go` restores a seed and assigns side passages to a
  three-room spine. Bells unlock the final room. Treasure and shrine
  branches vary, while the spine and finale stay recognizable. Nine contracts,
  regional coaches and byways extend replay and travel. Further evidence
  should compare repeated seeds, route lengths and encounter variety over
  several runs, including return visits. Seamless travel between every
  homeland has not been demonstrated.

## 13. Performance and distribution

| Target | Existing evidence | Limit |
| --- | --- | --- |
| Mac and WebGL frame rates | [Combat sample](EXPEDITION_WORLD_PACKS.md) after batching, 8.5 seconds with a fixed three-hero encounter, Metal 113.4 fps at 12.38 ms p95 and Chrome 54.3 fps at 24.9 ms p95. | Separate from the later capped 60 fps Mac profile. Neither measures the latest storms, full routes or a long session. |
| Android | [Emulator samples](EXPEDITION_ANDROID.md) at 5.4–6.1 fps, p95 386–475 ms and 56–67 second arrival gaps under load. | Below target in emulation. Physical tablet, thermals and sustained play remain untested. |
| Download and caching | [Hero pack comparison](EXPEDITION_WORLD_PACKS.md) reduced initial Brotli JS, WASM and PCK from 40.26 to 30.66 MB. Simulated 25 Mbps cold creator time fell from 19.00 to 14.42 seconds. | Historical build, excludes optional packs. Repeat local creator times rose slightly. Reweigh the release artifact. |
| First frame and travel | [Streaming](EXPEDITION_STREAMING.md) reports a returning Chrome first field frame of 5.49 s and Fenn/Rook transitions of 1.504/1.134 s. [Shader trials](EXPEDITION_SHADER_TRIAL.md) found 23.52 s of status waits across one slow baseline journey. | Driver cache and host load vary. No demonstrated net prewarming gain. Camera gating and disabling shadows were rejected. |
| Memory | Active homeland release, lazy signs, shared template loads and fewer WebGL nodes are documented in [streaming](EXPEDITION_STREAMING.md). | Releasing scene nodes does not bound mounted pack memory. Chart repeated nine-stop circuits, peak resident memory and retained GPU allocations after return. |

The equipment and satchel UIs use atlases. Regional meshes have visibility
ranges and LOD bias. These do not measure frustum rejection or establish
occluder coverage. The web staging script disables extra shadow meshes and
uses Basis for geology. The [codec probe](EXPEDITION_PROGRESS.md) measured
31.99 dB versus 18.51 dB for lossy geology. Oak and moraine stayed lossy.
This supersedes the earlier three-lossy-map description in the pack notes.
Basis import alone does not establish target GPU storage or a standalone
KTX2 deployment. Packed slopes and imported tangent checks are useful.
Animation bytes, normal-map bandwidth and world atlas tradeoffs still
need separate measurements.

The [local preview](EXPEDITION.md) defaults to port 18772 while its Go
server is running. The launcher supports isolated saves. The server
validates and migrates saves, then writes via a same-directory temporary
file and rename. Verify interruption, recovery and upgrades on disposable
copies before declaring persistence complete. A permanent hosted URL
is not evidenced. [Signing notes](EXPEDITION_SIGNING.md) distinguish
local integrity checks from Developer ID and notarization. The temporary
Godot path was identified but the original alert's cause was not established.
The isolated bundle checks preserve macOS protections. Distribution signing
and real-device validation remain open.

## Follow-up on the nine arrivals

The subsequent settlement pass adds one static surface per active refuge.
It uses the existing shared Rock material, including foreground cutaway.
The market additions stay local to the zero-height refuge. The summit
keeps the original court. Regional architecture now includes a fluted
nacre vault, a heated drying kiln, bakery awning, suspended ore hoist,
garden trellis, falcon kite and paired willow branches. Vara's chamfered
clock court and long ice needles contrast with Sol's westbound limestone
procession and incomplete arcade. The changes preserve the underlying room
graph, objectives and navigable boundaries. Shared building kits remain.

After importing a staging project, run the geometry checks from the root.

```sh
godot --headless --audio-driver Dummy --path client/tmp/expedition-19662/game \
  --script "$PWD/scripts/field_settlement_test.gd"
```

The nine meshes peaked at 2,014 triangles each. The test checks finite
vertices, normalized normals, one material and clear central aisles above
the floor. A temporary three-triangle limit exited 1 as intended. The
native tour used an isolated QA party and port, Metal, 1280 × 720,
`FIELD_SHORT=1`, `FIELD_ORIGINS=fenn,rook,sol,vara,alden,mira,kest,oren,brin`
and a temporary HUD-off shot after arrival. The post-change run also used
`FIELD_VISTA=1`. Inspected the nine arrival pairs and lower angles under
`client/tmp/{archprev-1797099027370,market2-1797099292892}-<id>-clear.png`
and `market2-1797099292892-<id>-vista.png`. These Metal captures precede
the new rock projection.

Chrome/Metal ANGLE checks include the new blended rock projection, added
in `3541a4b4` after the initial projection audit above. The normal matrix
now handles nonuniform transforms. The Rock material blends three weighted
samples. Market meshes and other props assigned Rock also pay this cost.
Inspected Fenn and Rook HUD and clean screenshots in both folders below.

* `client/tmp/expedition-benchmark-khLigV` used the standard benchmark
  and `FIELD_RETURNING=1 FIELD_SHADER_TIMING=1 node client/e2e/expedition-benchmark.mjs 19664`.
  Both reports have empty error arrays. Fresh and repeat phase timings were
  10624/4371/1365 and 8904/4254/1178 ms respectively, with 261 and 260
  link status queries. Host load varied. No performance attribution to rock
  blending or the new geometry is possible from this pass.
* `client/tmp/expedition-benchmark-0NlCmR` used
  `node client/e2e/expedition-benchmark.mjs 19665` with a temporary change
  to the staged profile only. The camera subject moved by (−25, 0) for
  Fenn and (−26, −23) for Rook relative to the standard landscape centers,
  matching native refuge positions. Both show the new canopy and kiln.
  The browser retained the benchmark hero rather than the native party.
  HUD-on windows measured 90 and 109.3 fps respectively. They contain no
  combat. These runs test appearance and do not establish sustained rates.
